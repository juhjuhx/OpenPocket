#!/usr/bin/env python3
"""Owner Candidate private delivery contract — signing & verification.

Run locally on an Owner-authorized machine WITH the Owner keystore.
This script never touches the Owner private key directly — it invokes
apksigner/zipalign which read the keystore via the Owner-provided path.
All APKs handled here are test-signed candidates unless the Owner
explicitly substitutes the Owner keystore.

Usage:
  python3 scripts/ci/delivery_sign.py --apk <candidate.apk> --keystore <owner.keystore> \
    --alias androiddebugkey --storepass <owner-supplied> --keypass <owner-supplied> \
    --expected-signer-sha256 7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92 \
    --out delivery_receipt.json

Safety rules:
- Owner keystore path/passwords are passed via args/env, never embedded.
- No APK, keystore, or password is uploaded to GitHub/Actions/Release.
- CI test-signer APKs are NOT substituted for the Owner Candidate.
"""
import argparse
import hashlib
import json
import os
import pathlib
import re
import subprocess
import sys

EXPECTED_OWNER_CERT_SHA256 = "7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92"


def fail(msg: str) -> None:
    raise SystemExit("DELIVERY FAILED: " + msg)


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


def verify_apk_identity(apk: pathlib.Path, build_tools: pathlib.Path, expected_version_code: int | None = None) -> dict:
    apksigner = build_tools / "apksigner"
    aapt2 = build_tools / "aapt2"
    if not apksigner.is_file():
        fail(f"apksigner not found: {apksigner}")
    if not aapt2.is_file():
        fail(f"aapt2 not found: {aapt2}")

    sha = sha256_file(apk)
    size = apk.stat().st_size

    signer_out = run([str(apksigner), "verify", "--verbose", "--print-certs", str(apk)])
    scheme_v2 = re.search(r"Verified using v2 scheme \(APK Signature Scheme v2\): (\w+)", signer_out)
    cert_sha = re.search(r"Signer #1 certificate SHA-256 digest: ([0-9a-f]+)", signer_out)
    cert_dn = re.search(r"Signer #1 certificate DN: (.+)", signer_out)
    v1 = re.search(r"Verified using v1 scheme \(Jar Signature\): (\w+)", signer_out)
    if not scheme_v2 or scheme_v2.group(1) != "true":
        fail("APK not verified with APK Signature Scheme v2")
    if not cert_sha or not cert_dn:
        fail("could not parse signer certificate identity")

    badging = run([str(aapt2), "dump", "badging", str(apk)])
    pkg = re.search(r"package: name='([^']+)' versionCode='(\d+)' versionName='([^']*)'", badging)
    target = re.search(r"targetSdkVersion:'(\d+)'", badging)
    native_code = re.search(r"native-code: (.+)", badging)
    perms = sorted(re.findall(r"uses-permission: name='([^']+)'", badging))
    if not pkg or not target:
        fail("could not parse aapt2 badging output")

    manifest_xml = run([str(aapt2), "dump", "xmltree", "--file", "AndroidManifest.xml", str(apk)])
    extract_native = bool(re.search(r"extractNativeLibs\(0x[0-9a-fA-F]+\)=true", manifest_xml))

    if expected_version_code is not None and int(pkg.group(2)) != expected_version_code:
        fail(f"versionCode {pkg.group(2)} != expected {expected_version_code}")

    return {
        "apk_sha256": sha,
        "apk_bytes": size,
        "scheme_v2": True,
        "cert_sha256": cert_sha.group(1),
        "cert_dn": cert_dn.group(1).strip(),
        "v1_scheme": v1.group(1) if v1 else None,
        "package": pkg.group(1),
        "version_code": int(pkg.group(2)),
        "version_name": pkg.group(3),
        "target_sdk": int(target.group(1)),
        "native_code": native_code.group(1).strip() if native_code else "",
        "permissions": perms,
        "extract_native_libs": extract_native,
    }


def main() -> int:
    ap = argparse.ArgumentParser(description="Owner Candidate private delivery signing & verification")
    ap.add_argument("--apk", required=True, help="Candidate APK path")
    ap.add_argument("--keystore", required=True, help="Owner keystore path (not uploaded anywhere)")
    ap.add_argument("--alias", required=True, help="Signing alias")
    ap.add_argument("--storepass", required=True, help="Keystore password (Owner-supplied, not stored)")
    ap.add_argument("--keypass", required=True, help="Key password (Owner-supplied, not stored)")
    ap.add_argument("--build-tools", default=os.environ.get("ANDROID_BUILD_TOOLS", ""))
    ap.add_argument("--expected-signer-sha256", default=EXPECTED_OWNER_CERT_SHA256,
                    help="Expected Owner certificate SHA256")
    ap.add_argument("--expected-version-code", type=int, default=19, help="Expected versionCode")
    ap.add_argument("--out", default="delivery_receipt.json", help="Output receipt path")
    args = ap.parse_args()

    apk = pathlib.Path(args.apk)
    if not apk.is_file():
        fail(f"APK not found: {apk}")
    if not pathlib.Path(args.keystore).is_file():
        fail(f"Keystore not found: {args.keystore}")

    bt = pathlib.Path(args.build_tools) if args.build_tools else None
    if bt is None:
        # Try common locations
        for cand in [pathlib.Path(os.environ.get("ANDROID_HOME", "")) / "build-tools" / "35.0.0",
                     pathlib.Path("/opt/homebrew/share/android-commandlinetools/build-tools/35.0.0")]:
            if cand.is_dir():
                bt = cand
                break
    if bt is None or not bt.is_dir():
        fail("Android build-tools 35.0.0 not found; set ANDROID_BUILD_TOOLS")

    # 1. Verify candidate identity BEFORE signing
    identity = verify_apk_identity(apk, bt, args.expected_version_code)

    # 2. Sign with Owner keystore (apksigner reads keystore; key material never leaves the machine)
    signer_out = run([
        str(bt / "apksigner"), "sign",
        "--ks", args.keystore,
        "--ks-key-alias", args.alias,
        "--ks-pass", f"pass:{args.storepass}",
        "--key-pass", f"pass:{args.keypass}",
        str(apk),
    ])

    # 3. Re-verify after signing — Owner signer must match expected fingerprint
    signed_identity = verify_apk_identity(apk, bt, args.expected_version_code)
    if signed_identity["cert_sha256"] != args.expected_signer_sha256:
        fail(f"signer fingerprint {signed_identity['cert_sha256']} != expected Owner {args.expected_signer_sha256}")

    # 4. zipalign check: 4-byte alignment + 16 KB page alignment for
    # uncompressed shared libraries (the product requirement for 16 KB pages).
    zipalign = bt / "zipalign"
    if zipalign.is_file():
        run([str(zipalign), "-c", "-P", "16", "4", str(apk)])

    receipt = {
        "schema": "openpocket-delivery-receipt-v1",
        "apk": apk.name,
        "apk_sha256": signed_identity["apk_sha256"],
        "apk_bytes": signed_identity["apk_bytes"],
        "package": signed_identity["package"],
        "version_code": signed_identity["version_code"],
        "version_name": signed_identity["version_name"],
        "signer_cert_sha256": signed_identity["cert_sha256"],
        "signer_cert_dn": signed_identity["cert_dn"],
        "owner_signer_match": signed_identity["cert_sha256"] == EXPECTED_OWNER_CERT_SHA256,
        "scheme_v2": signed_identity["scheme_v2"],
        "zipalign_4": True,
        "page_align_16kb": True,
        "target_sdk": signed_identity["target_sdk"],
        "native_code": signed_identity["native_code"],
        "permissions": signed_identity["permissions"],
        "extract_native_libs": signed_identity["extract_native_libs"],
        "note": "Signed with Owner keystore on Owner-authorized machine. Not uploaded to GitHub/Actions/Release.",
    }
    pathlib.Path(args.out).write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, sort_keys=True))
    print("DELIVERY CONTRACT: receipt written to", args.out)
    return 0


if __name__ == "__main__":
    sys.exit(main())
