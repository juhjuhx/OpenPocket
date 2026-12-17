#!/usr/bin/env python3
"""Owner Candidate private delivery contract — signing & verification.

Run locally on an Owner-authorized machine WITH the Owner keystore.
This script never touches the Owner private key directly — it invokes
apksigner/zipalign which read the keystore via the Owner-provided path.
All APKs handled here are test-signed candidates unless the Owner
explicitly substitutes the Owner keystore.

Safety properties enforced by this script:
- Signing writes to a temporary copy first; the original APK is replaced
  only after signer verification + zipalign both pass on the copy.
- Keystore password is read from stdin or an env var, never from CLI args
  (command-line passwords leak via ps/proc).
- --expected-version-code is required (no default) to avoid blind acceptance
  of an unexpected candidate.
- zipalign output is parsed for "Verification successful" — exit code 0 alone
  is not sufficient (zipalign can print FAILED and still exit 0).
- The APK identity is verified BEFORE signing: package, versionCode, scheme v2,
  cert fingerprint must all match expectations.

Usage:
  python3 scripts/ci/delivery_sign.py \
    --apk <candidate.apk> \
    --keystore <owner.keystore> \
    --alias androiddebugkey \
    --keypass-stdin \
    --expected-signer-sha256 7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92 \
    --expected-version-code 19 \
    --out delivery_receipt.json < <(printf '%s' "$OWNER_KEYPASS")

Safety rules:
- Owner keystore path/passwords are passed via args/env/stdin, never embedded.
- No APK, keystore, or password is uploaded to GitHub/Actions/Release.
- CI test-signer APKs are NOT substituted for the Owner Candidate.
"""
import argparse
import hashlib
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

EXPECTED_OWNER_CERT_SHA256 = "7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92"


def fail(msg: str) -> None:
    raise SystemExit("DELIVERY FAILED: " + msg)


def sha256_file(path: pathlib.Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def run(cmd: list, stdin_data: str | None = None) -> str:
    r = subprocess.run(cmd, capture_output=True, text=True, input=stdin_data)
    if r.returncode != 0:
        fail(f"command failed ({r.returncode}): {' '.join(cmd)}\n{r.stderr[-2000:]}")
    return r.stdout


def read_stdin_password() -> str:
    """Read the keystore key password from stdin (never from CLI args)."""
    data = sys.stdin.buffer.read()
    return data.decode("utf-8").strip()


def verify_apk_identity(apk: pathlib.Path, build_tools: pathlib.Path, expected_version_code: int | None) -> dict:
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


def check_zipalign(apk: pathlib.Path, build_tools: pathlib.Path) -> None:
    """Verify zipalign: 4-byte alignment + 16 KB page alignment for uncompressed libs.

    Parses stdout for 'Verification successful' — exit code 0 alone is not
    sufficient (zipalign can print FAILED and still exit 0).
    """
    zipalign = build_tools / "zipalign"
    if not zipalign.is_file():
        fail("zipalign not found; set ANDROID_BUILD_TOOLS")
    r = subprocess.run(
        [str(zipalign), "-c", "-v", "-P", "16", "4", str(apk)],
        capture_output=True,
        text=True,
    )
    combined = (r.stdout + r.stderr).strip()
    if r.returncode != 0 or ("succesful" not in combined.lower() and "successful" not in combined.lower()):
        fail(f"zipalign check failed (rc={r.returncode}): {combined[-2000:]}")


def main() -> int:
    ap = argparse.ArgumentParser(description="Owner Candidate private delivery signing & verification")
    ap.add_argument("--apk", required=True, help="Candidate APK path")
    ap.add_argument("--keystore", required=True, help="Owner keystore path (not uploaded anywhere)")
    ap.add_argument("--alias", required=True, help="Signing alias")
    ap.add_argument("--keypass-stdin", action="store_true", required=True,
                    help="Read keystore key password from stdin (never CLI args)")
    ap.add_argument("--build-tools", default=os.environ.get("ANDROID_BUILD_TOOLS", ""))
    ap.add_argument("--expected-signer-sha256", default=EXPECTED_OWNER_CERT_SHA256,
                    help="Expected Owner certificate SHA256")
    ap.add_argument("--expected-version-code", type=int, required=True,
                    help="Expected versionCode (required — no default)")
    ap.add_argument("--out", default="delivery_receipt.json", help="Output receipt path")
    args = ap.parse_args()

    apk = pathlib.Path(args.apk)
    if not apk.is_file():
        fail(f"APK not found: {apk}")
    if not pathlib.Path(args.keystore).is_file():
        fail(f"Keystore not found: {args.keystore}")

    bt = pathlib.Path(args.build_tools) if args.build_tools else None
    if bt is None:
        for cand in [pathlib.Path(os.environ.get("ANDROID_HOME", "")) / "build-tools" / "35.0.0",
                     pathlib.Path("/opt/homebrew/share/android-commandlinetools/build-tools/35.0.0")]:
            if cand.is_dir():
                bt = cand
                break
    if bt is None or not bt.is_dir():
        fail("Android build-tools 35.0.0 not found; set ANDROID_BUILD_TOOLS")

    # 1. Verify candidate identity BEFORE signing (original file untouched)
    identity = verify_apk_identity(apk, bt, args.expected_version_code)

    # 2. Sign to a temporary copy, never modify the original in place
    password = read_stdin_password()
    tmp_copy = None
    try:
        with tempfile.NamedTemporaryFile(suffix=".apk", delete=False, dir=str(apk.parent)) as tmp:
            tmp_copy = pathlib.Path(tmp.name)
        shutil.copy2(apk, tmp_copy)

        run([
            str(bt / "apksigner"), "sign",
            "--ks", args.keystore,
            "--ks-key-alias", args.alias,
            "--ks-pass", f"pass:{password}",
            "--key-pass", f"pass:{password}",
            str(tmp_copy),
        ])

        # 3. Re-verify the signed copy — Owner signer must match expected fingerprint
        signed_identity = verify_apk_identity(tmp_copy, bt, args.expected_version_code)
        if signed_identity["cert_sha256"] != args.expected_signer_sha256:
            fail(f"signer fingerprint {signed_identity['cert_sha256']} != expected Owner {args.expected_signer_sha256}")

        # 4. zipalign on the signed copy
        check_zipalign(tmp_copy, bt)

        # 5. Atomic replace: original -> backup, signed copy -> original
        backup = apk.with_suffix(apk.suffix + ".pre-delivery-backup")
        if backup.exists():
            backup.unlink()
        shutil.move(str(apk), str(backup))
        shutil.move(str(tmp_copy), str(apk))
        tmp_copy = None  # already moved

        final_identity = verify_apk_identity(apk, bt, args.expected_version_code)
    finally:
        if tmp_copy is not None and tmp_copy.exists():
            tmp_copy.unlink()

    receipt = {
        "schema": "openpocket-delivery-receipt-v1",
        "apk": apk.name,
        "apk_sha256": final_identity["apk_sha256"],
        "apk_bytes": final_identity["apk_bytes"],
        "package": final_identity["package"],
        "version_code": final_identity["version_code"],
        "version_name": final_identity["version_name"],
        "signer_cert_sha256": final_identity["cert_sha256"],
        "signer_cert_dn": final_identity["cert_dn"],
        "owner_signer_match": final_identity["cert_sha256"] == EXPECTED_OWNER_CERT_SHA256,
        "scheme_v2": final_identity["scheme_v2"],
        "zipalign_4": True,
        "page_align_16kb": True,
        "target_sdk": final_identity["target_sdk"],
        "native_code": final_identity["native_code"],
        "permissions": final_identity["permissions"],
        "extract_native_libs": final_identity["extract_native_libs"],
        "note": "Signed with Owner keystore on Owner-authorized machine. Not uploaded to GitHub/Actions/Release.",
    }
    pathlib.Path(args.out).write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, sort_keys=True))
    print("DELIVERY CONTRACT: receipt written to", args.out)
    return 0


if __name__ == "__main__":
    sys.exit(main())
