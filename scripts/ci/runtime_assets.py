#!/usr/bin/env python3
"""GitHub-hosted runtime asset restoration and fail-closed verification.

Subcommands (run from the product repository root):

  restore --dest DIR   Fetch the pinned runtime assets from their pinned public
                       upstream sources, verify every archive and per-file
                       SHA256/size, and stage the 17 assets into DIR.
  verify  --dest DIR   Verify every pinned asset in DIR against the Android
                       runtime lock (used after the bridge build).
  mutate  --dest DIR --kind missing-asset|corrupt-asset|wrong-bridge
                       Apply a deliberate fault for CI negative controls.
  assert-negative --kind K --rc N --log FILE
                       Require that a negative control actually failed the
                       Gradle verifyRuntimeAssets gate with the right reason.

The bridge (jniLibs/arm64-v8a/libopenpocket_bridge.so) is built from source
by the workflow; this script never downloads it.

Provenance (see docs/security/RUNTIME_LOCK.json):
  * 12 native libraries come from the pinned a2heng/androc git tag v0.7.5
    commit bd01929841ab00068bbcaba769bb496381a28f29 (the GitHub release
    asset androc-0.7.5-oc.apk was withdrawn upstream; the tag tree carries
    the identical files, verified byte for byte against the lock).
  * libzstd-jni-1.5.6-8.so comes from com.github.luben:zstd-jni:1.5.6-8 AAR.
  * libjni_cb_term.so comes from org.connectbot:termlib:0.3.14 AAR.
  * libandroidx.graphics.path.so comes from androidx.graphics:graphics-path:1.0.1 AAR.
  * libopencode2_bin.so comes from the official anomalyco/opencode v2.4.2
    linux-arm64-musl archive, cross-checked against the lock.
  * rootfs.tar.zst is repacked from the pinned androc-market runtime-rootfs-1
    tar.xz with zstd -19 -T0, exactly as RUNTIME_LOCK.json documents.

Pins come from docs/security/RUNTIME_LOCK.json and the Android asset lock
mobile/android/app/runtime-assets.lock.json. Both are checked against the
constants below so silent drift fails closed.
"""
import argparse
import hashlib
import json
import pathlib
import shutil
import subprocess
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
NATIVE_DIR = "jniLibs/arm64-v8a/"

OPENCODE = {
    "id": "opencode-linux-arm64-musl",
    "url": "https://github.com/anomalyco/opencode/releases/download/v2.4.2/opencode-linux-arm64-musl.tar.gz",
    "sha256": "0e818d340b8185938b614e0011cd845f1523533abe695f1f9a5cc2f78ddb3cf8",
    "bytes": 127701019,
}
ANDROC_COMMIT = "bd01929841ab00068bbcaba769bb496381a28f29"
ANDROC = {
    "id": "androc-oc-apk",
    "url": "https://github.com/a2heng/androc/releases/download/v0.7.5/androc-0.7.5-oc.apk",
    "sha256": "6c3c1f9d1d523869b0df47bb292ce697b8911d8c5e0b124ec6804383ebd637c9",
    "bytes": 185730584,
    "commit": ANDROC_COMMIT,
}
ROOTFS_XZ = {
    "id": "androc-runtime-rootfs",
    "url": "https://github.com/a2heng/androc-market/releases/download/runtime-rootfs-1/runtime-rootfs.tar.xz",
    "sha256": "b8fd57b6bc06967a2a41e51b35fc8d02120c2e5c46c0ae4af8800080506ad2b2",
    "bytes": 48836824,
}
ROOTFS_REPACK = {
    "sha256": "64941a3f329023186c806e2760ad33e3b51f24ff4270d0a21fff6f818d3c24a8",
    "bytes": 45973945,
}

# 12 native libraries from the androc v0.7.5 tag tree. Paths are relative to
# the repository root at ANDROC_COMMIT.
ANDROC_TREE_FILES = {
    "libandroid-shmem.so": "app/src/main/jniLibs/arm64-v8a/libandroid-shmem.so",
    "libgcc_s.so": "app/src/main/jniLibs/arm64-v8a/libgcc_s.so",
    "libld_musl.so": "app/src/main/jniLibs/arm64-v8a/libld_musl.so",
    "libproot.so": "app/src/main/jniLibs/arm64-v8a/libproot.so",
    "libproot_loader.so": "app/src/main/jniLibs/arm64-v8a/libproot_loader.so",
    "libstdcxx.so": "app/src/main/jniLibs/arm64-v8a/libstdcxx.so",
    "libtalloc.so": "app/src/main/jniLibs/arm64-v8a/libtalloc.so",
    "libc++_shared.so": "app/src/oc/jniLibs/arm64-v8a/libc++_shared.so",
    "libgit.so": "app/src/oc/jniLibs/arm64-v8a/libgit.so",
    "libocshell.so": "app/src/oc/jniLibs/arm64-v8a/libocshell.so",
    "librg.so": "app/src/oc/jniLibs/arm64-v8a/librg.so",
    "libtagfix.so": "app/src/oc/jniLibs/arm64-v8a/libtagfix.so",
}
ANDROC_RAW = "https://raw.githubusercontent.com/a2heng/androc/" + ANDROC_COMMIT + "/"

# Native libraries shipped by Maven AARs, pinned by archive digest.
AAR_SOURCES = [
    {
        "id": "zstd-jni-1.5.6-8",
        "url": "https://repo1.maven.org/maven2/com/github/luben/zstd-jni/1.5.6-8/zstd-jni-1.5.6-8.aar",
        "sha256": "d56f847e4d53d3486e46045cc0ca042b8f6cf52ab2ec3ad04f2be4188dbcea57",
        "bytes": 1106738,
        "entry": "jni/arm64-v8a/libzstd-jni-1.5.6-8.so",
        "asset": "libzstd-jni-1.5.6-8.so",
    },
    {
        "id": "termlib-0.3.14",
        "url": "https://repo1.maven.org/maven2/org/connectbot/termlib/0.3.14/termlib-0.3.14.aar",
        "sha256": "5eb7af40ce270c24239960643a8b565b4a03abb2d08f2a8c0677a6ba46bb62f2",
        "bytes": 4269218,
        "entry": "jni/arm64-v8a/libjni_cb_term.so",
        "asset": "libjni_cb_term.so",
    },
    {
        "id": "graphics-path-1.0.1",
        "url": "https://dl.google.com/dl/android/maven2/androidx/graphics/graphics-path/1.0.1/graphics-path-1.0.1.aar",
        "sha256": "8ca4032b6d79b351f0b59ad4b580eddbb9423e1652f7c958830687f1eee2ec03",
        "bytes": 39380,
        "entry": "jni/arm64-v8a/libandroidx.graphics.path.so",
        "asset": "libandroidx.graphics.path.so",
    },
]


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
    if by_id[ANDROC["id"]].get("commit") != ANDROC_COMMIT:
        fail("RUNTIME_LOCK.json androc commit drift")
    rootfs = by_id[ROOTFS_XZ["id"]]
    lock = load_lock()
    if rootfs.get("repack_sha256") != ROOTFS_REPACK["sha256"] or rootfs.get("repack_bytes") != ROOTFS_REPACK["bytes"]:
        fail("RUNTIME_LOCK.json rootfs repack pin drift")
    if lock["required"][ROOTFS_KEY]["sha256"] != ROOTFS_REPACK["sha256"] or lock["required"][ROOTFS_KEY]["bytes"] != ROOTFS_REPACK["bytes"]:
        fail("asset lock rootfs pin drift")
    oc = by_id[OPENCODE["id"]]
    if oc.get("unpacked_binary_sha256") != lock["required"]["jniLibs/arm64-v8a/libopencode2_bin.so"]["sha256"]:
        fail("opencode binary digest differs between RUNTIME_LOCK.json and asset lock")
    if oc.get("unpacked_binary_bytes") != lock["required"]["jniLibs/arm64-v8a/libopencode2_bin.so"]["bytes"]:
        fail("opencode binary size differs between RUNTIME_LOCK.json and asset lock")


def fetch(url: str, dest: pathlib.Path, sha256: str, size: int, label: str) -> pathlib.Path:
    dest.parent.mkdir(parents=True, exist_ok=True)
    req = urllib.request.Request(url, headers={"User-Agent": "openpocket-ci-assets/1"})
    h = hashlib.sha256()
    got_size = 0
    with urllib.request.urlopen(req, timeout=300) as resp, dest.open("wb") as out:
        while True:
            chunk = resp.read(1 << 20)
            if not chunk:
                break
            h.update(chunk)
            out.write(chunk)
            got_size += len(chunk)
    if got_size != size:
        fail(f"{label}: size {got_size} != pinned {size}")
    got = h.hexdigest()
    if got != sha256:
        fail(f"{label}: sha256 {got} != pinned {sha256}")
    print(json.dumps({"source": label, "bytes": got_size, "sha256": got, "verified": True}, sort_keys=True))
    return dest


def download(pin: dict, dest: pathlib.Path) -> pathlib.Path:
    return fetch(pin["url"], dest, pin["sha256"], pin["bytes"], pin["id"])


def verify_staged(dest: pathlib.Path, key: str, data: bytes, lock: dict, source: str) -> None:
    spec = lock["native_inventory"][key]
    if len(data) != spec["bytes"]:
        fail(f"{key}: extracted size {len(data)} != pinned {spec['bytes']}")
    got = hashlib.sha256(data).hexdigest()
    if got != spec["sha256"]:
        fail(f"{key}: extracted sha256 {got} != pinned {spec['sha256']}")
    out = dest / key
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_bytes(data)
    print(json.dumps({"asset": key, "bytes": len(data), "sha256": got, "source": source, "verified": True}, sort_keys=True))


def restore_androc_tree(dest: pathlib.Path, lock: dict, tmp: pathlib.Path) -> None:
    if len(ANDROC_TREE_FILES) != 12:
        fail(f"expected 12 androc tree assets, have {len(ANDROC_TREE_FILES)}")
    for asset, rel in sorted(ANDROC_TREE_FILES.items()):
        spec = lock["native_inventory"][NATIVE_DIR + asset]
        target = tmp / asset
        fetch(ANDROC_RAW + rel, target, spec["sha256"], spec["bytes"], f"androc@{ANDROC_COMMIT[:12]}:{rel}")
        verify_staged(dest, NATIVE_DIR + asset, target.read_bytes(), lock, "androc-tree@" + ANDROC_COMMIT[:12])


def restore_aar_assets(dest: pathlib.Path, lock: dict, tmp: pathlib.Path) -> None:
    for src in AAR_SOURCES:
        aar = fetch(src["url"], tmp / (src["id"] + ".aar"), src["sha256"], src["bytes"], src["id"])
        with zipfile.ZipFile(aar) as zf:
            data = zf.read(src["entry"])
        verify_staged(dest, NATIVE_DIR + src["asset"], data, lock, src["id"])


def cross_check_opencode(tar_path: pathlib.Path, dest: pathlib.Path, lock: dict) -> None:
    """Extract the official upstream binary and prove it matches the lock."""
    key = NATIVE_DIR + "libopencode2_bin.so"
    spec = lock["required"][key]
    found = 0
    with tarfile.open(tar_path, "r:gz") as tf:
        for member in tf.getmembers():
            if not member.isfile() or member.size != spec["bytes"]:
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
    data = tarfile.open(tar_path, "r:gz")
    try:
        for member in data.getmembers():
            if member.isfile() and member.size == spec["bytes"]:
                f = data.extractfile(member)
                if f is None:
                    continue
                blob = f.read()
                if hashlib.sha256(blob).hexdigest() == spec["sha256"]:
                    verify_staged(dest, key, blob, lock, "opencode-linux-arm64-musl@2.4.2")
                    return
    finally:
        data.close()
    fail("opencode binary extraction failed")


def restore_rootfs(xz_path: pathlib.Path, dest: pathlib.Path, lock: dict) -> None:
    zstd = shutil.which("zstd")
    if not zstd:
        fail("zstd CLI not found; required to repack rootfs.tar.zst")
    out = dest / ROOTFS_KEY
    out.parent.mkdir(parents=True, exist_ok=True)
    # xz -dc | zstd -19 -T0, exactly as RUNTIME_LOCK.json documents.
    with open(out, "wb") as fout:
        p1 = subprocess.Popen(["xz", "-dc", str(xz_path)], stdout=subprocess.PIPE)
        p2 = subprocess.Popen([zstd, "-19", "-T0", "-f", "-q", "-o", "-"], stdin=p1.stdout, stdout=fout, stderr=subprocess.PIPE)
        if p1.stdout is not None:
            p1.stdout.close()
        _, err = p2.communicate()
        rc1 = p1.wait()
        if rc1 != 0 or p2.returncode != 0:
            fail(f"rootfs repack failed (xz={rc1}, zstd={p2.returncode}): {err.decode(errors='replace')[-500:]}")
    got = sha256_file(out)
    size = out.stat().st_size
    if size != ROOTFS_REPACK["bytes"] or got != ROOTFS_REPACK["sha256"]:
        fail(f"rootfs repack digest differs: got {got} {size}, pinned {ROOTFS_REPACK['sha256']} {ROOTFS_REPACK['bytes']}")
    print(json.dumps({"asset": ROOTFS_KEY, "bytes": size, "sha256": got, "source": "androc-market runtime-rootfs-1", "verified": True}, sort_keys=True))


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
        rootfs_xz = download(ROOTFS_XZ, tmpd / "rootfs.tar.xz")
        r = subprocess.run(["xz", "-t", str(rootfs_xz)], capture_output=True, text=True)
        if r.returncode != 0:
            fail("runtime-rootfs.tar.xz failed xz integrity test")
        restore_androc_tree(dest, lock, tmpd)
        restore_aar_assets(dest, lock, tmpd)
        cross_check_opencode(opencode, dest, lock)
        restore_rootfs(rootfs_xz, dest, lock)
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
