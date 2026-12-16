#!/usr/bin/env python3
"""Build a redacted, machine-readable receipt for a CI-packaged release APK.

Run from the repository root after the Gradle package job:

  python3 scripts/ci/apk_receipt.py --apk mobile/android/app/build/outputs/apk/release/app-release.apk

The receipt proves the APK bytes, embedded bridge, runtime assets, manifest
identity and CI test signer. It never contains private paths, credentials or
signing secrets. A CI test signer is NOT the owner upgrade signer, so the
receipt always reports release_ready=false.
"""
import argparse
import hashlib
import json
import os
import pathlib
import re
import subprocess
import sys
import zipfile
from collections import Counter

ROOT = pathlib.Path(__file__).resolve().parents[2]
LOCK_PATH = ROOT / "mobile/android/app/runtime-assets.lock.json"
LOCK_SHA256 = "ed53cb0690e4ad110580dde8dd4abb2259cc56e682fe93bbfb6105a0f42413a9"
BRIDGE_KEY = "jniLibs/arm64-v8a/libopenpocket_bridge.so"


def fail(msg: str) -> None:
    raise SystemExit("APK RECEIPT FAILED: " + msg)


def sha256_file(path: pathlib.Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def run(cmd: list) -> str:
    r = subprocess.run(cmd, capture_output=True, text=True)
    if r.returncode != 0:
        fail(f"command failed ({r.returncode}): {' '.join(cmd)}\n{r.stderr[-2000:]}")
    return r.stdout


def find_apk(explicit: str) -> pathlib.Path:
    if explicit:
        p = pathlib.Path(explicit)
        if not p.is_file():
            fail(f"APK not found: {explicit}")
        return p
    out = ROOT / "mobile/android/app/build/outputs/apk"
    apks = sorted(out.rglob("*release*.apk"))
    if len(apks) != 1:
        fail(f"expected exactly one release APK under {out}, found {len(apks)}")
    return apks[0]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--apk", default="")
    ap.add_argument("--build-tools", default=os.environ.get("ANDROID_HOME", "") + "/build-tools/35.0.0")
    ap.add_argument("--out", default="")
    args = ap.parse_args()

    lock_raw = LOCK_PATH.read_bytes()
    if hashlib.sha256(lock_raw).hexdigest() != LOCK_SHA256:
        fail("runtime-assets.lock.json drift")
    lock = json.loads(lock_raw)

    apk = find_apk(args.apk)
    apk_bytes = apk.stat().st_size
    apk_sha = sha256_file(apk)
    if apk_bytes < 50 * 1024 * 1024:
        fail(f"APK too small: {apk_bytes} bytes")

    rows = dict(lock["native_inventory"])
    rows.update(lock["required"])
    bad = []
    native_hashes = {}
    with zipfile.ZipFile(apk) as zf:
        names = zf.namelist()
        counts = Counter(names)
        if any(v != 1 for v in counts.values()):
            bad.append("duplicate zip entries")
        expected = {k.replace("jniLibs/", "lib/", 1): k for k in rows}
        for name in counts:
            if name.startswith("lib/") and name.endswith(".so") and name not in expected:
                bad.append("unexpected native entry " + name)
        for entry, key in sorted(expected.items()):
            if counts.get(entry, 0) != 1:
                bad.append(f"missing/ambiguous {entry}")
                continue
            info = zf.getinfo(entry)
            if info.file_size != rows[key]["bytes"]:
                bad.append(f"{entry}: size {info.file_size} != {rows[key]['bytes']}")
                continue
            h = hashlib.sha256()
            with zf.open(entry) as f:
                for chunk in iter(lambda: f.read(1 << 20), b""):
                    h.update(chunk)
            got = h.hexdigest()
            if got != rows[key]["sha256"]:
                bad.append(f"{entry}: sha256 {got} != {rows[key]['sha256']}")
            if key == BRIDGE_KEY:
                native_hashes["bridge"] = {"entry": entry, "bytes": info.file_size, "sha256": got}
        native_entries = [n for n in counts if n.startswith("lib/") and n.endswith(".so")]
        if len(native_entries) != len(lock["native_inventory"]):
            bad.append(f"native entry count {len(native_entries)} != inventory {len(lock['native_inventory'])}")
    if bad:
        fail("packaged payload mismatch: " + "; ".join(bad))

    bt = pathlib.Path(args.build_tools)
    apksigner = bt / "apksigner"
    aapt2 = bt / "aapt2"
    if not apksigner.is_file():
        fail(f"apksigner not found under {bt}")
    if not aapt2.is_file():
        fail(f"aapt2 not found under {bt}")

    signer_out = run([str(apksigner), "verify", "--verbose", "--print-certs", str(apk)])
    scheme_v2 = re.search(r"Verified using v2 scheme \(APK Signature Scheme v2\): (\w+)", signer_out)
    if not scheme_v2 or scheme_v2.group(1) != "true":
        fail("APK is not verified with APK Signature Scheme v2")
    cert_sha = re.search(r"Signer #1 certificate SHA-256 digest: ([0-9a-f]+)", signer_out)
    cert_dn = re.search(r"Signer #1 certificate DN: (.+)", signer_out)
    if not cert_sha or not cert_dn:
        fail("could not parse signer certificate identity")

    badging = run([str(aapt2), "dump", "badging", str(apk)])
    pkg = re.search(r"package: name='([^']+)' versionCode='(\d+)' versionName='([^']*)'", badging)
    sdk = re.search(r"minSdkVersion:'(\d+)'", badging) or re.search(r"sdkVersion:'(\d+)'", badging)
    target = re.search(r"targetSdkVersion:'(\d+)'", badging)
    native_code = re.search(r"native-code: (.+)", badging)
    perms = sorted(re.findall(r"uses-permission: name='([^']+)'", badging))
    if not pkg or not sdk or not target:
        fail("could not parse aapt2 badging output")
    manifest_xml = run([str(aapt2), "dump", "xmltree", "--file", "AndroidManifest.xml", str(apk)])
    extract_native = "extractNativeLibs(0x0101055a)=true" in manifest_xml or "extractNativeLibs" in manifest_xml

    env_info = {}
    for name, cmd in (("go", ["go", "version"]), ("java", ["java", "-version"])):
        try:
            r = subprocess.run(cmd, capture_output=True, text=True)
            env_info[name] = (r.stdout or r.stderr).strip().splitlines()[0]
        except OSError:
            env_info[name] = "unavailable"

    receipt = {
        "schema": "openpocket-apk-receipt-v1",
        "source_sha": os.environ.get("GITHUB_SHA", ""),
        "run": os.environ.get("GITHUB_RUN_ID", ""),
        "attempt": os.environ.get("GITHUB_RUN_ATTEMPT", ""),
        "workflow": os.environ.get("GITHUB_WORKFLOW", ""),
        "toolchain": env_info,
        "build_tools": bt.name,
        "apk": {
            "bytes": apk_bytes,
            "sha256": apk_sha,
            "package": pkg.group(1),
            "version_code": int(pkg.group(2)),
            "version_name": pkg.group(3),
            "min_sdk": int(sdk.group(1)),
            "target_sdk": int(target.group(1)),
            "native_code": native_code.group(1).strip() if native_code else "",
            "permissions": perms,
            "extract_native_libs": extract_native,
            "native_entries": len(native_entries),
        },
        "bridge": native_hashes.get("bridge", {}),
        "signer": {
            "scheme_v2": True,
            "cert_sha256": cert_sha.group(1),
            "cert_dn": cert_dn.group(1).strip(),
            "scope": "ci-test-ephemeral",
            "owner_upgrade_signer": False,
        },
        "package_verified": True,
        "release_ready": False,
        "note": "CI test signer; not an owner upgrade signer. No public artifact uploaded.",
    }
    text = json.dumps(receipt, sort_keys=True)
    summary = os.environ.get("GITHUB_STEP_SUMMARY", "")
    if summary:
        with open(summary, "a") as out:
            out.write("### Android package receipt\n\n    " + text + "\n")
    if args.out:
        pathlib.Path(args.out).write_text(text + "\n")
    print(text)
    return 0


if __name__ == "__main__":
    sys.exit(main())
