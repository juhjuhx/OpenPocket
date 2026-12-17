#!/usr/bin/env python3
"""Owner Candidate private delivery contract — signing & verification (R150).

Run locally on an Owner-authorized machine WITH the Owner keystore.
The Owner private key never leaves the machine; apksigner reads the keystore
directly and the password is passed only via an environment-variable reference
(never on the command line, never logged).

Safety properties enforced by this script:
- Password is read from an environment variable (default OPENPOCKET_KS_PASS)
  or interactive getpass, then handed to apksigner as `env:NAME`. The password
  never appears in argv, in any printed command, or in any error message.
- --expected-input-sha256 is REQUIRED: the input candidate must match the
  trusted expected digest before anything is signed.
- Input identity is checked against the product contract: package
  app.openpocket.client, versionCode 19 (--expected-version-code required),
  minSdk 26, targetSdk 35, arm64-v8a, INTERNET-only permission, single signer,
  and every payload entry (17 native/rootfs entries) matching the runtime
  asset lock (lock SHA256 pinned in this script).
- Signing writes to a temporary output (apksigner --in --out). The input APK is
  never modified. The signed output is verified for the expected signer
  fingerprint and for byte-identical payload entries (every non-META-INF entry
  unchanged), then zipalign is required and its output parsed.
- Publishing is atomic: the signed temp file is renamed to --out-apk only if
  --out-apk does not already exist and is not the input path. Input and any
  existing output are never overwritten.

Usage:
  export OPENPOCKET_KS_PASS='...'
  python3 scripts/ci/delivery_sign.py \
    --apk candidate.apk --out-apk delivered-signed.apk \
    --keystore owner.keystore --alias androiddebugkey \
    --expected-input-sha256 <sha256> \
    --expected-signer-sha256 7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92 \
    --expected-version-code 19 --receipt delivery_receipt.json
"""
import argparse
import getpass
import hashlib
import json
import os
import pathlib
import re
import subprocess
import sys
import tempfile
import zipfile

EXPECTED_OWNER_CERT_SHA256 = "7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92"
EXPECTED_PACKAGE = "app.openpocket.client"
EXPECTED_MIN_SDK = 26
EXPECTED_TARGET_SDK = 35
EXPECTED_ABI = "arm64-v8a"
EXPECTED_PERMISSIONS = ["android.permission.INTERNET"]
LOCK_PATH = pathlib.Path(__file__).resolve().parents[2] / "mobile/android/app/runtime-assets.lock.json"
LOCK_SHA256 = "ed53cb0690e4ad110580dde8dd4abb2259cc56e682fe93bbfb6105a0f42413a9"
BRIDGE_KEY = "jniLibs/arm64-v8a/libopenpocket_bridge.so"
PASSWORD_ENV_DEFAULT = "OPENPOCKET_KS_PASS"


def fail(msg: str) -> None:
    raise SystemExit("DELIVERY FAILED: " + msg)


def sha256_file(path: pathlib.Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def redact(text: str, secret: str) -> str:
    if secret:
        text = text.replace(secret, "***")
    return text


def run(cmd: list, secret: str = "", env: dict | None = None) -> str:
    r = subprocess.run(cmd, capture_output=True, text=True, env=env)
    if r.returncode != 0:
        err = redact((r.stderr or "")[-2000:], secret)
        fail(f"command failed ({r.returncode}): {redact(' '.join(cmd), secret)}\n{err}")
    return r.stdout


def load_lock() -> dict:
    raw = LOCK_PATH.read_bytes()
    got = hashlib.sha256(raw).hexdigest()
    if got != LOCK_SHA256:
        fail(f"runtime-assets.lock.json drift: sha256 {got} != pinned {LOCK_SHA256}")
    return json.loads(raw)


def expected_payload(lock: dict) -> dict:
    """Map APK zip entry -> expected sha256/bytes for all 17 pinned entries."""
    rows = dict(lock["native_inventory"])
    rows.update(lock["required"])
    out = {}
    for key, spec in rows.items():
        entry = key.replace("jniLibs/", "lib/", 1)
        out[entry] = {"sha256": spec["sha256"], "bytes": spec["bytes"]}
    return out


def verify_payload(apk: pathlib.Path, expected: dict) -> dict:
    """Verify every pinned entry in the APK zip matches the lock; no extras/dupes."""
    bad = []
    hashes = {}
    with zipfile.ZipFile(apk) as zf:
        names = zf.namelist()
        if len(names) != len(set(names)):
            bad.append("duplicate zip entries")
        counts = set(names)
        expected_entries = set(expected.keys())
        for entry in sorted(expected_entries):
            if entry not in counts:
                bad.append(f"missing {entry}")
                continue
            info = zf.getinfo(entry)
            if info.file_size != expected[entry]["bytes"]:
                bad.append(f"{entry}: size {info.file_size} != {expected[entry]['bytes']}")
                continue
            h = hashlib.sha256()
            with zf.open(entry) as f:
                for chunk in iter(lambda: f.read(1 << 20), b""):
                    h.update(chunk)
            got = h.hexdigest()
            if got != expected[entry]["sha256"]:
                bad.append(f"{entry}: sha256 {got} != {expected[entry]['sha256']}")
            hashes[entry] = got
        for name in counts:
            if name.startswith("lib/") and name.endswith(".so") and name not in expected_entries:
                bad.append(f"unexpected native entry {name}")
    if bad:
        fail("packaged payload mismatch: " + "; ".join(bad))
    return hashes


def verify_apk_identity(apk: pathlib.Path, build_tools: pathlib.Path, expected_version_code: int) -> dict:
    apksigner = build_tools / "apksigner"
    aapt2 = build_tools / "aapt2"
    if not apksigner.is_file():
        fail(f"apksigner not found: {apksigner}")
    if not aapt2.is_file():
        fail(f"aapt2 not found: {aapt2}")

    signer_out = run([str(apksigner), "verify", "--verbose", "--print-certs", str(apk)])
    scheme_v2 = re.search(r"Verified using v2 scheme \(APK Signature Scheme v2\): (\w+)", signer_out)
    cert_shas = re.findall(r"Signer #\d+ certificate SHA-256 digest: ([0-9a-f]+)", signer_out)
    cert_dns = re.findall(r"Signer #\d+ certificate DN: (.+)", signer_out)
    if not scheme_v2 or scheme_v2.group(1) != "true":
        fail("APK not verified with APK Signature Scheme v2")
    if len(cert_shas) != 1 or len(cert_dns) != 1:
        fail(f"expected exactly one signer, found {len(cert_shas)}")

    badging = run([str(aapt2), "dump", "badging", str(apk)])
    pkg = re.search(r"package: name='([^']+)' versionCode='(\d+)' versionName='([^']*)'", badging)
    min_sdk = re.search(r"minSdkVersion:'(\d+)'", badging) or re.search(r"sdkVersion:'(\d+)'", badging)
    target = re.search(r"targetSdkVersion:'(\d+)'", badging)
    native_code = re.search(r"native-code: (.+)", badging)
    perms = sorted(re.findall(r"uses-permission: name='([^']+)'", badging))
    if not pkg or not min_sdk or not target:
        fail("could not parse aapt2 badging output")

    if pkg.group(1) != EXPECTED_PACKAGE:
        fail(f"package {pkg.group(1)} != expected {EXPECTED_PACKAGE}")
    if int(pkg.group(2)) != expected_version_code:
        fail(f"versionCode {pkg.group(2)} != expected {expected_version_code}")
    if int(min_sdk.group(1)) != EXPECTED_MIN_SDK:
        fail(f"minSdk {min_sdk.group(1)} != expected {EXPECTED_MIN_SDK}")
    if int(target.group(1)) != EXPECTED_TARGET_SDK:
        fail(f"targetSdk {target.group(1)} != expected {EXPECTED_TARGET_SDK}")
    abi = (native_code.group(1).strip().strip("'\"") if native_code else "")
    if abi != EXPECTED_ABI:
        fail(f"native-code {abi!r} != expected {EXPECTED_ABI}")
    if perms != EXPECTED_PERMISSIONS:
        fail(f"permissions {perms} != expected {EXPECTED_PERMISSIONS}")

    manifest_xml = run([str(aapt2), "dump", "xmltree", "--file", "AndroidManifest.xml", str(apk)])
    extract_native = bool(re.search(r"extractNativeLibs\(0x[0-9a-fA-F]+\)=true", manifest_xml))

    return {
        "apk_sha256": sha256_file(apk),
        "apk_bytes": apk.stat().st_size,
        "scheme_v2": True,
        "signer_count": len(cert_shas),
        "cert_sha256": cert_shas[0],
        "cert_dn": cert_dns[0].strip(),
        "package": pkg.group(1),
        "version_code": int(pkg.group(2)),
        "version_name": pkg.group(3),
        "min_sdk": int(min_sdk.group(1)),
        "target_sdk": int(target.group(1)),
        "native_code": abi,
        "permissions": perms,
        "extract_native_libs": extract_native,
    }


def check_zipalign(apk: pathlib.Path, build_tools: pathlib.Path) -> None:
    """Require zipalign executable and a successful 4-byte + 16KB-page alignment check."""
    zipalign = build_tools / "zipalign"
    if not zipalign.is_file():
        fail(f"zipalign not found under {build_tools}")
    r = subprocess.run([str(zipalign), "-c", "-v", "-P", "16", "4", str(apk)],
                       capture_output=True, text=True)
    combined = (r.stdout + r.stderr).strip()
    if r.returncode != 0 or ("succesful" not in combined.lower() and "successful" not in combined.lower()):
        fail(f"zipalign check failed (rc={r.returncode}): {combined[-2000:]}")


def compare_payload_entries(input_apk: pathlib.Path, signed_apk: pathlib.Path) -> None:
    """Every non-META-INF entry must be byte-identical between input and signed output."""
    def entries(p: pathlib.Path) -> dict:
        d = {}
        with zipfile.ZipFile(p) as zf:
            for n in zf.namelist():
                if n.startswith("META-INF/"):
                    continue
                h = hashlib.sha256()
                with zf.open(n) as f:
                    for chunk in iter(lambda: f.read(1 << 20), b""):
                        h.update(chunk)
                d[n] = h.hexdigest()
        return d
    a = entries(input_apk)
    b = entries(signed_apk)
    if set(a) != set(b):
        missing = sorted(set(a) - set(b))
        extra = sorted(set(b) - set(a))
        fail(f"payload entry set changed: missing={missing} extra={extra}")
    changed = [n for n in a if a[n] != b[n]]
    if changed:
        fail(f"payload entries changed after signing: {changed}")


def get_password(env_name: str) -> str:
    pw = os.environ.get(env_name, "")
    if not pw:
        if sys.stdin.isatty():
            pw = getpass.getpass("Keystore password: ")
        else:
            fail(f"password environment variable {env_name} is not set")
    if not pw:
        fail("empty keystore password")
    return pw


def main() -> int:
    ap = argparse.ArgumentParser(description="Owner Candidate private delivery signing & verification")
    ap.add_argument("--apk", required=True, help="Input candidate APK (never modified)")
    ap.add_argument("--out-apk", required=True, help="New signed APK path (must not exist; never input)")
    ap.add_argument("--keystore", required=True, help="Owner keystore path (never uploaded)")
    ap.add_argument("--alias", required=True, help="Signing alias")
    ap.add_argument("--password-env", default=PASSWORD_ENV_DEFAULT,
                    help=f"Environment variable holding keystore password (default {PASSWORD_ENV_DEFAULT})")
    ap.add_argument("--build-tools", default=os.environ.get("ANDROID_BUILD_TOOLS", ""))
    ap.add_argument("--expected-input-sha256", required=True, help="Trusted SHA256 of the input candidate APK")
    ap.add_argument("--expected-signer-sha256", default=EXPECTED_OWNER_CERT_SHA256,
                    help="Expected signer certificate SHA256")
    ap.add_argument("--expected-version-code", type=int, required=True, help="Expected versionCode")
    ap.add_argument("--receipt", required=True, help="Output receipt JSON path")
    args = ap.parse_args()

    apk = pathlib.Path(args.apk)
    out_apk = pathlib.Path(args.out_apk)
    if not apk.is_file():
        fail(f"APK not found: {apk}")
    if not pathlib.Path(args.keystore).is_file():
        fail(f"Keystore not found: {args.keystore}")
    try:
        if out_apk.resolve() == apk.resolve():
            fail("--out-apk must not be the input APK")
    except OSError:
        pass
    if out_apk.exists():
        fail(f"output already exists (refusing to overwrite): {out_apk}")
    out_apk.parent.mkdir(parents=True, exist_ok=True)

    bt = pathlib.Path(args.build_tools) if args.build_tools else None
    if bt is None:
        for cand in [pathlib.Path(os.environ.get("ANDROID_HOME", "")) / "build-tools" / "35.0.0",
                     pathlib.Path("/opt/homebrew/share/android-commandlinetools/build-tools/35.0.0")]:
            if cand.is_dir():
                bt = cand
                break
    if bt is None or not bt.is_dir():
        fail("Android build-tools 35.0.0 not found; set ANDROID_BUILD_TOOLS")

    # 1. Trusted input digest
    input_sha = sha256_file(apk)
    if input_sha != args.expected_input_sha256:
        fail(f"input sha256 {input_sha} != expected {args.expected_input_sha256}")

    # 2. Input identity + payload vs runtime lock
    lock = load_lock()
    expected = expected_payload(lock)
    verify_payload(apk, expected)
    identity = verify_apk_identity(apk, bt, args.expected_version_code)

    # 3. Sign to a temp file; password via env: reference (never argv)
    password = get_password(args.password_env)
    env = dict(os.environ)
    env["OPENPOCKET_KS_PASS"] = password
    tmp_fd, tmp_name = tempfile.mkstemp(suffix=".apk", dir=str(out_apk.parent))
    os.close(tmp_fd)
    os.unlink(tmp_name)
    tmp_signed = pathlib.Path(tmp_name)
    published = False
    try:
        run([
            str(bt / "apksigner"), "sign",
            "--ks", args.keystore,
            "--ks-key-alias", args.alias,
            "--ks-pass", "env:OPENPOCKET_KS_PASS",
            "--key-pass", "env:OPENPOCKET_KS_PASS",
            "--in", str(apk),
            "--out", str(tmp_signed),
        ], secret=password, env=env)

        # 4. Signed identity + payload unchanged
        signed_identity = verify_apk_identity(tmp_signed, bt, args.expected_version_code)
        if signed_identity["cert_sha256"] != args.expected_signer_sha256:
            fail(f"signer fingerprint {signed_identity['cert_sha256']} != expected {args.expected_signer_sha256}")
        verify_payload(tmp_signed, expected)
        compare_payload_entries(apk, tmp_signed)

        # 5. zipalign required
        check_zipalign(tmp_signed, bt)

        # 6. Atomic publish without overwriting input or existing output
        if out_apk.exists():
            fail(f"output appeared during run (refusing to overwrite): {out_apk}")
        os.rename(tmp_signed, out_apk)
        published = True

        final_identity = verify_apk_identity(out_apk, bt, args.expected_version_code)
    finally:
        if tmp_signed.exists() and not published:
            tmp_signed.unlink()

    receipt = {
        "schema": "openpocket-delivery-receipt-v1",
        "input_apk": apk.name,
        "input_apk_sha256": input_sha,
        "output_apk": out_apk.name,
        "apk_sha256": final_identity["apk_sha256"],
        "apk_bytes": final_identity["apk_bytes"],
        "package": final_identity["package"],
        "version_code": final_identity["version_code"],
        "version_name": final_identity["version_name"],
        "min_sdk": final_identity["min_sdk"],
        "target_sdk": final_identity["target_sdk"],
        "native_code": final_identity["native_code"],
        "permissions": final_identity["permissions"],
        "extract_native_libs": final_identity["extract_native_libs"],
        "signer_cert_sha256": final_identity["cert_sha256"],
        "signer_cert_dn": final_identity["cert_dn"],
        "signer_count": final_identity["signer_count"],
        "owner_signer_match": final_identity["cert_sha256"] == EXPECTED_OWNER_CERT_SHA256,
        "scheme_v2": final_identity["scheme_v2"],
        "payload_entries_unchanged": True,
        "zipalign_4": True,
        "page_align_16kb": True,
        "note": "Signed on an Owner-authorized machine; not uploaded to GitHub/Actions/Release.",
    }
    pathlib.Path(args.receipt).write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
