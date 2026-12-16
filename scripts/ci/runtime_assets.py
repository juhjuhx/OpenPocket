#!/usr/bin/env python3
"""GitHub-hosted runtime asset restoration and fail-closed verification.

Subcommands (run from the product repository root):

  restore --dest DIR   Download the pinned upstream archives, verify every
                       archive and per-file SHA256/size, and stage the 16
                       native libraries plus the rootfs into DIR.
  verify  --dest DIR   Verify every pinned asset in DIR against the Android
                       runtime lock (used after the bridge build).
  mutate  --dest DIR --kind missing-asset|corrupt-asset|wrong-bridge
                       Apply a deliberate fault for CI negative controls.
  assert-negative --kind K --rc N --log FILE
                       Require that a negative control actually failed the
                       Gradle verifyRuntimeAssets gate with the right reason.

The bridge (jniLibs/arm64-v8a/libopenpocket_bridge.so) is built from source
by the workflow; this script never downloads it.

Pins come from docs/security/RUNTIME_LOCK.json and the Android asset lock
mobile/android/app/runtime-assets.lock.json. Both are checked against the
constants below so silent drift fails closed.
"""
import argparse
import hashlib
import json
import os
import pathlib
import shutil
import sys
import tarfile
import tempfile
import urllib.request
import zipfile

ROOT = pathlib.Path(__file__).resolve().parents[2]
LOCK_PATH = ROOT / "mobile/android/app/runtime-assets.lock.json"
LOCK_SHA256 = "ed53cb0690e4ad110580dde8dd4abb2259cc56e682fe93bbfb6105a0f42413a9"
BRIDGE_KEY = "jniLibs/arm64-v8a/libopenpocket_bridge.so"
ROOTFS_KEY = "assets/runtime/rootfs.tar.zst"
ROOTFS_APK_ENTRY = "assets/runtime/rootfs.tar.zst"

# Pinned upstream archives. Verified against docs/security/RUNTIME_LOCK.json.
OPENCODE = {
    "id": "opencode-linux-arm64-musl",
    "url": "https://github.com/anomalyco/opencode/releases/download/v2.4.2/opencode-linux-arm64-musl.tar.gz",
    "sha256": "0e818d340b8185938b614e0011cd845f1523533abe695f1f9a5cc2f78ddb3cf8",
    "bytes": 127701019,
}
ANDROC = {
    "id": "androc-oc-apk",
    "url": "https://github.com/a2heng/androc/releases/download/v0.7.5/androc-0.7.5-oc.apk",
    "sha256": "6c3c1f9d1d523869b0df47bb292ce697b8911d8c5e0b124ec6804383ebd637c9",
    "bytes": 185730584,
}
ROOTFS_XZ = {
    "id": "androc-runtime-rootfs",
    "url": "https://github.com/a2heng/androc-market/releases/download/runtime-rootfs-1/runtime-rootfs.tar.xz",
    "sha256": "b8fd57b6bc06967a2a41e51b35fc8d02120c2e5c46c0ae4af8800080506ad2b2",
    "bytes": 48836824,
}


def fail(msg: str) -> None:
    raise SystemExit("FAIL-CLOSED: " + msg)


def sha256_file(path: pathlib.Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def load_lock() -> dict:
    raw = LOCK_PATH.read_bytes()
    got = hashlib.sha256(raw).hexdigest()
    if got != LOCK_SHA256:
        fail(f"runtime-assets.lock.json drift: sha256 {got} != pinned {LOCK_SHA256}")
    return json.loads(raw)


def check_runtime_lock_doc() -> None:
    doc_path = ROOT / "docs/security/RUNTIME_LOCK.json"
    if not doc_path.is_file():
        fail("docs/security/RUNTIME_LOCK.json is missing")
    doc = json.loads(doc_path.read_text())
    by_id = {a["id"]: a for a in doc.get("artifacts", [])}
    for pin in (OPENCODE, ANDROC, ROOTFS_XZ):
        row = by_id.get(pin["id"])
        if not row:
            fail(f"RUNTIME_LOCK.json has no artifact {pin['id']}")
        if row.get("sha256") != pin["sha256"] or row.get("bytes") != pin["bytes"]:
            fail(f"RUNTIME_LOCK.json disagrees with pinned constants for {pin['id']}")
        if row.get("url") != pin["url"]:
            fail(f"RUNTIME_LOCK.json url drift for {pin['id']}")
    rootfs = by_id[ROOTFS_XZ["id"]]
    lock = load_lock()
    if rootfs.get("repack_sha256") != lock["required"][ROOTFS_KEY]["sha256"]:
        fail("rootfs repack digest differs between RUNTIME_LOCK.json and asset lock")
    if rootfs.get("repack_bytes") != lock["required"][ROOTFS_KEY]["bytes"]:
        fail("rootfs repack size differs between RUNTIME_LOCK.json and asset lock")
    oc = by_id[OPENCODE["id"]]
    if oc.get("unpacked_binary_sha256") != lock["required"]["jniLibs/arm64-v8a/libopencode2_bin.so"]["sha256"]:
        fail("opencode binary digest differs between RUNTIME_LOCK.json and asset lock")
    if oc.get("unpacked_binary_bytes") != lock["required"]["jniLibs/arm64-v8a/libopencode2_bin.so"]["bytes"]:
        fail("opencode binary size differs between RUNTIME_LOCK.json and asset lock")


def download(pin: dict, dest: pathlib.Path) -> pathlib.Path:
    dest.parent.mkdir(parents=True, exist_ok=True)
    req = urllib.request.Request(pin["url"], headers={"User-Agent": "openpocket-ci-assets/1"})
    h = hashlib.sha256()
    size = 0
    with urllib.request.urlopen(req, timeout=300) as resp, dest.open("wb") as out:
        while True:
            chunk = resp.read(1 << 20)
            if not chunk:
                break
            h.update(chunk)
            out.write(chunk)
            size += len(chunk)
    if size != pin["bytes"]:
        fail(f"{pin['id']}: size {size} != pinned {pin['bytes']}")
    got = h.hexdigest()
    if got != pin["sha256"]:
        fail(f"{pin['id']}: sha256 {got} != pinned {pin['sha256']}")
    print(json.dumps({"archive": pin["id"], "bytes": size, "sha256": got, "verified": True}, sort_keys=True))
    return dest


def zip_entry_bytes(zf: zipfile.ZipFile, name: str) -> bytes:
    info = zf.getinfo(name)
    mode = (info.external_attr >> 16) & 0o170000
    if mode == 0o120000:
        fail(f"{name}: symlink entry rejected")
    return zf.read(name)


def extract_androc(apk: pathlib.Path, dest: pathlib.Path, lock: dict) -> None:
    expected = {
        k.replace("jniLibs/", "lib/", 1): k
        for k in lock["native_inventory"]
        if k != BRIDGE_KEY
    }
    if len(expected) != 16:
        fail(f"expected 16 non-bridge native assets, lock has {len(expected)}")
    with zipfile.ZipFile(apk) as zf:
        names = zf.namelist()
        native = sorted(n for n in names if n.startswith("lib/arm64-v8a/") and n.endswith(".so"))
        if set(native) != set(expected):
            fail("androc APK native entry set differs from lock: " + ",".join(sorted(set(native) ^ set(expected))))
        for entry, key in sorted(expected.items()):
            data = zip_entry_bytes(zf, entry)
            spec = lock["native_inventory"][key]
            if len(data) != spec["bytes"]:
                fail(f"{key}: extracted size {len(data)} != pinned {spec['bytes']}")
            got = hashlib.sha256(data).hexdigest()
            if got != spec["sha256"]:
                fail(f"{key}: extracted sha256 {got} != pinned {spec['sha256']}")
            out = dest / key
            out.parent.mkdir(parents=True, exist_ok=True)
            out.write_bytes(data)
            print(json.dumps({"asset": key, "bytes": len(data), "sha256": got, "source": ANDROC["id"], "verified": True}, sort_keys=True))
        rootfs = zip_entry_bytes(zf, ROOTFS_APK_ENTRY)
        spec = lock["required"][ROOTFS_KEY]
        if len(rootfs) != spec["bytes"] or hashlib.sha256(rootfs).hexdigest() != spec["sha256"]:
            fail("rootfs entry in androc APK does not match pinned repack digest")
        out = dest / ROOTFS_KEY
        out.parent.mkdir(parents=True, exist_ok=True)
        out.write_bytes(rootfs)
        print(json.dumps({"asset": ROOTFS_KEY, "bytes": len(rootfs), "sha256": spec["sha256"], "source": ANDROC["id"], "verified": True}, sort_keys=True))


def cross_check_opencode(tar_path: pathlib.Path, dest: pathlib.Path, lock: dict) -> None:
    """Prove the official upstream binary is byte-identical to the packaged one."""
    spec = lock["required"]["jniLibs/arm64-v8a/libopencode2_bin.so"]
    found = 0
    with tarfile.open(tar_path, "r:gz") as tf:
        for member in tf.getmembers():
            if not member.isfile():
                continue
            if member.size != spec["bytes"]:
                continue
            h = hashlib.sha256()
            f = tf.extractfile(member)
            if f is None:
                continue
            for chunk in iter(lambda: f.read(1 << 20), b""):
                h.update(chunk)
            if h.hexdigest() == spec["sha256"]:
                found += 1
    if found != 1:
        fail(f"official opencode archive did not yield exactly one matching binary (found {found})")
    staged = (dest / "jniLibs/arm64-v8a/libopencode2_bin.so").read_bytes()
    if hashlib.sha256(staged).hexdigest() != spec["sha256"]:
        fail("staged libopencode2_bin.so differs from official upstream binary")
    print(json.dumps({"asset": "jniLibs/arm64-v8a/libopencode2_bin.so", "cross_checked": "official opencode-linux-arm64-musl v2.4.2 archive", "verified": True}, sort_keys=True))


def verify(dest: pathlib.Path, lock: dict, allow_missing_bridge: bool = False) -> list:
    rows = dict(lock["native_inventory"])
    rows.update(lock["required"])
    bad = []
    for key, spec in sorted(rows.items()):
        if allow_missing_bridge and key == BRIDGE_KEY:
            continue
        p = dest / key
        if p.is_symlink() or not p.is_file():
            bad.append(f"{key}:missing")
            continue
        if p.stat().st_size != spec["bytes"]:
            bad.append(f"{key}:size")
            continue
        if sha256_file(p) != spec["sha256"]:
            bad.append(f"{key}:digest")
    native_dir = dest / "jniLibs/arm64-v8a"
    if native_dir.is_dir():
        expected = {pathlib.Path(k).name for k in rows if k.startswith("jniLibs/")}
        actual = {p.name for p in native_dir.iterdir() if p.is_file() or p.is_symlink()}
        extra = actual - expected
        if extra:
            bad.append("unexpected:" + ",".join(sorted(extra)))
    return bad


def cmd_restore(args) -> int:
    lock = load_lock()
    check_runtime_lock_doc()
    dest = pathlib.Path(args.dest)
    if not dest.is_absolute():
        dest = ROOT / dest
    if dest.exists():
        shutil.rmtree(dest)
    dest.mkdir(parents=True)
    with tempfile.TemporaryDirectory(prefix="openpocket-assets-") as tmp:
        tmpd = pathlib.Path(tmp)
        opencode = download(OPENCODE, tmpd / "opencode.tar.gz")
        androc = download(ANDROC, tmpd / "androc.apk")
        rootfs_xz = download(ROOTFS_XZ, tmpd / "rootfs.tar.xz")
        if shutil.which("xz"):
            import subprocess
            r = subprocess.run(["xz", "-t", str(rootfs_xz)], capture_output=True, text=True)
            if r.returncode != 0:
                fail("runtime-rootfs.tar.xz failed xz integrity test")
        extract_androc(androc, dest, lock)
        cross_check_opencode(opencode, dest, lock)
    bad = verify(dest, lock, allow_missing_bridge=True)
    if bad:
        fail("staged assets failed verification: " + ", ".join(bad))
    print(json.dumps({"restore": "ok", "assets_staged": 17, "bridge": "built separately"}, sort_keys=True))
    return 0


def cmd_verify(args) -> int:
    lock = load_lock()
    dest = pathlib.Path(args.dest)
    if not dest.is_absolute():
        dest = ROOT / dest
    bad = verify(dest, lock)
    print(json.dumps({"verify": "ok" if not bad else "failed", "bad": bad}, sort_keys=True))
    return 0 if not bad else 2


def cmd_mutate(args) -> int:
    dest = pathlib.Path(args.dest)
    if not dest.is_absolute():
        dest = ROOT / dest
    kind = args.kind
    if kind == "missing-asset":
        target = dest / "jniLibs/arm64-v8a/libproot.so"
        target.unlink()
    elif kind == "corrupt-asset":
        target = dest / "jniLibs/arm64-v8a/libproot.so"
        data = bytearray(target.read_bytes())
        data[-1] ^= 0xFF
        target.write_bytes(bytes(data))
    elif kind == "wrong-bridge":
        target = dest / BRIDGE_KEY
        data = bytearray(target.read_bytes())
        data[-1] ^= 0xFF
        target.write_bytes(bytes(data))
    else:
        fail(f"unknown negative control kind: {kind}")
    print(json.dumps({"mutated": kind, "target": target.relative_to(dest).as_posix()}, sort_keys=True))
    return 0


def cmd_assert_negative(args) -> int:
    rc = int(args.rc)
    if rc == 0:
        fail(f"negative control {args.kind} did NOT fail the gate (rc=0)")
    log = pathlib.Path(args.log).read_text(errors="replace")
    expect = {
        "missing-asset": ["jniLibs/arm64-v8a/libproot.so: MISSING", "pinned runtime assets failed verification"],
        "corrupt-asset": ["jniLibs/arm64-v8a/libproot.so: sha256", "pinned runtime assets failed verification"],
        "wrong-bridge": ["jniLibs/arm64-v8a/libopenpocket_bridge.so: sha256", "pinned runtime assets failed verification"],
    }[args.kind]
    missing = [e for e in expect if e not in log]
    if missing:
        fail(f"negative control {args.kind} failed for the wrong reason (missing {missing})")
    print(json.dumps({"negative_control": args.kind, "gate_exit": rc, "fail_closed": True}, sort_keys=True))
    return 0


def main() -> int:
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    p = sub.add_parser("restore")
    p.add_argument("--dest", required=True)
    p.set_defaults(func=cmd_restore)
    p = sub.add_parser("verify")
    p.add_argument("--dest", required=True)
    p.set_defaults(func=cmd_verify)
    p = sub.add_parser("mutate")
    p.add_argument("--dest", required=True)
    p.add_argument("--kind", required=True, choices=["missing-asset", "corrupt-asset", "wrong-bridge"])
    p.set_defaults(func=cmd_mutate)
    p = sub.add_parser("assert-negative")
    p.add_argument("--kind", required=True)
    p.add_argument("--rc", required=True)
    p.add_argument("--log", required=True)
    p.set_defaults(func=cmd_assert_negative)
    args = ap.parse_args()
    return args.func(args)


if __name__ == "__main__":
    sys.exit(main())
