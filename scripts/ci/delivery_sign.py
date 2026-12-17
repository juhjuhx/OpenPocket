#!/usr/bin/env python3
"""Owner Candidate private delivery contract — signing & verification (R150/R160).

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
- --expected-source-sha and --ci-run-id are REQUIRED and verified against the
  GitHub Actions API (head_sha == source sha, completed/success, Android
  package workflow). The receipt binds source sha, CI run id, lock sha and
  input hash — these are not merely user-supplied labels.
- Input identity is checked against the product contract: package
  app.openpocket.client, versionCode (--expected-version-code required),
  minSdk 26, targetSdk 35, arm64-v8a, INTERNET-only permission, single signer,
  and every payload entry (17 native/rootfs entries) matching the runtime
  asset lock (lock SHA256 pinned in this script).
- Destination paths: --out-apk and --receipt must not exist (including
  dangling symlinks), must not collide with the input APK, keystore, runtime
  lock, or each other (canonical path comparison), and must live in a trusted
  private directory (owned by the current user, not group/world writable).
- Signing writes to a private staging directory (0700) inside the output
  directory via apksigner --in --out. The input APK is never modified.
- Publication uses atomic no-clobber `os.link` (same filesystem) for both the
  signed APK and the staged receipt; it fails closed when hard links are
  unsupported. A partial publication (APK linked, receipt link failed) is
  reported explicitly and the just-created APK is removed only if its inode
  is the one this run linked. Preexisting files are never deleted.

Usage:
  export OPENPOCKET_KS_PASS='...'
  python3 scripts/ci/delivery_sign.py \
    --apk candidate.apk --out-apk delivered-signed.apk \
    --keystore owner.keystore --alias androiddebugkey \
    --expected-input-sha256 <sha256> \
    --expected-source-sha <40-hex commit> --ci-run-id <github run id> \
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
import shutil
import stat
import subprocess
import sys
import tempfile
import urllib.request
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
EXPECTED_REPO = "juhjuhx/OpenPocket"
EXPECTED_WORKFLOW_SUBSTR = "Android package"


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


def canonical(p: pathlib.Path) -> str:
    return os.path.realpath(os.path.abspath(str(p)))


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


def check_private_dir(dir_path: pathlib.Path, label: str) -> None:
    """Require an existing, real (non-symlink) directory owned by the current user
    and not group/world writable (trusted private output directory)."""
    try:
        st = os.lstat(str(dir_path))
    except OSError:
        fail(f"{label} directory does not exist: {dir_path}")
    if not stat.S_ISDIR(st.st_mode):
        fail(f"{label} directory is not a real directory (symlink or file): {dir_path}")
    if st.st_uid != os.getuid():
        fail(f"{label} directory is not owned by the current user: {dir_path}")
    if st.st_mode & 0o022:
        fail(f"{label} directory is group/world writable (mode {oct(st.st_mode & 0o777)}): {dir_path}")


def validate_destination(path: pathlib.Path, label: str, forbidden: dict) -> None:
    """Reject existing destinations (including dangling symlinks) and canonical
    collisions with protected paths."""
    if os.path.lexists(str(path)):
        fail(f"{label} already exists (refusing to overwrite, including dangling symlink): {path}")
    cp = canonical(path)
    for name, other in forbidden.items():
        if cp == other:
            fail(f"{label} collides with {name}: {path}")


def verify_ci_correspondence(source_sha: str, run_id: str) -> dict:
    """Verify via GitHub Actions API that run_id is a successful Android package
    run whose head_sha equals source_sha. Fails closed when it cannot be verified."""
    if not re.fullmatch(r"[0-9a-f]{40}", source_sha or ""):
        fail(f"--expected-source-sha is not a 40-hex commit: {source_sha!r}")
    if not re.fullmatch(r"[0-9]+", str(run_id or "")):
        fail(f"--ci-run-id is not numeric: {run_id!r}")
    url = f"https://api.github.com/repos/{EXPECTED_REPO}/actions/runs/{run_id}"
    data = None
    err = ""
    try:
        req = urllib.request.Request(url, headers={"User-Agent": "openpocket-delivery/1",
                                                    "Accept": "application/vnd.github+json"})
        with urllib.request.urlopen(req, timeout=30) as resp:
            data = json.load(resp)
    except Exception as e:  # noqa: BLE001 - fall back to gh CLI, then fail closed
        err = str(e)
        gh = shutil.which("gh")
        if gh:
            try:
                r = subprocess.run([gh, "api", f"repos/{EXPECTED_REPO}/actions/runs/{run_id}"],
                                   capture_output=True, text=True, timeout=60)
                if r.returncode == 0 and r.stdout.strip():
                    data = json.loads(r.stdout)
                    err = ""
            except Exception as e2:  # noqa: BLE001
                err = f"{err}; gh: {e2}"
    if data is None:
        fail(f"could not verify CI run {run_id} against GitHub API: {err[:300]}")
    head = data.get("head_sha", "")
    if head != source_sha:
        fail(f"CI run {run_id} head_sha {head} != expected source {source_sha}")
    if data.get("status") != "completed" or data.get("conclusion") != "success":
        fail(f"CI run {run_id} is not a successful completed run "
             f"(status={data.get('status')}, conclusion={data.get('conclusion')})")
    name = data.get("name") or ""
    if EXPECTED_WORKFLOW_SUBSTR not in name:
        fail(f"CI run {run_id} is not the Android package workflow: {name!r}")
    return {"ci_run_id": str(run_id), "ci_run_url": data.get("html_url", ""),
            "ci_workflow": name, "source_sha": source_sha}


def publish_no_clobber(staged: pathlib.Path, dest: pathlib.Path, label: str) -> tuple:
    """Atomically publish staged -> dest without overwriting anything.

    Uses os.link (fails if dest exists) and fails closed when hard links are
    unsupported (EPERM/ENOTSUP/EXDEV). Returns (dev, ino) of the published file.
    """
    try:
        os.link(str(staged), str(dest))
    except FileExistsError:
        fail(f"{label} already exists at publish time (concurrent creation): {dest}")
    except OSError as e:
        fail(f"atomic no-clobber publish unsupported or failed for {label}: {e}")
    st_staged = os.stat(str(staged))
    st_dest = os.stat(str(dest))
    if (st_staged.st_dev, st_staged.st_ino) != (st_dest.st_dev, st_dest.st_ino):
        fail(f"{label} publish verification failed: inode mismatch")
    os.unlink(str(staged))
    return (st_dest.st_dev, st_dest.st_ino)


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
    ap.add_argument("--expected-source-sha", required=True, help="Trusted source commit SHA (40-hex) of the CI build")
    ap.add_argument("--ci-run-id", required=True, help="GitHub Actions run ID that built the candidate")
    ap.add_argument("--expected-signer-sha256", default=EXPECTED_OWNER_CERT_SHA256,
                    help="Expected signer certificate SHA256")
    ap.add_argument("--expected-version-code", type=int, required=True, help="Expected versionCode")
    ap.add_argument("--receipt", required=True, help="Output receipt JSON path")
    args = ap.parse_args()

    apk = pathlib.Path(args.apk)
    keystore = pathlib.Path(args.keystore)
    out_apk = pathlib.Path(args.out_apk)
    receipt_path = pathlib.Path(args.receipt)
    if not apk.is_file():
        fail(f"APK not found: {apk}")
    if not keystore.is_file():
        fail(f"Keystore not found: {keystore}")

    # 0. Destination validation BEFORE any signing (no side effects on failure)
    protected = {"input APK": canonical(apk), "keystore": canonical(keystore),
                 "runtime lock": canonical(LOCK_PATH)}
    validate_destination(out_apk, "--out-apk", protected)
    validate_destination(receipt_path, "--receipt", protected)
    if canonical(out_apk) == canonical(receipt_path):
        fail("--out-apk and --receipt collide (same canonical path)")
    check_private_dir(out_apk.parent, "output")
    check_private_dir(receipt_path.parent, "receipt")

    # 0b. Source/CI correspondence (verified separately, not just user labels)
    ci = verify_ci_correspondence(args.expected_source_sha, args.ci_run_id)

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
    verify_apk_identity(apk, bt, args.expected_version_code)

    # 3. Sign to a private staging dir inside the output dir; password via env: ref
    password = get_password(args.password_env)
    env = dict(os.environ)
    env["OPENPOCKET_KS_PASS"] = password
    staging = pathlib.Path(tempfile.mkdtemp(prefix=".openpocket-delivery-", dir=str(out_apk.parent)))
    os.chmod(staging, 0o700)
    staged_apk = staging / "signed.apk"
    staged_receipt = staging / "receipt.json"
    try:
        run([
            str(bt / "apksigner"), "sign",
            "--ks", str(keystore),
            "--ks-key-alias", args.alias,
            "--ks-pass", "env:OPENPOCKET_KS_PASS",
            "--key-pass", "env:OPENPOCKET_KS_PASS",
            "--in", str(apk),
            "--out", str(staged_apk),
        ], secret=password, env=env)

        # 4. Signed identity + payload unchanged
        signed_identity = verify_apk_identity(staged_apk, bt, args.expected_version_code)
        if signed_identity["cert_sha256"] != args.expected_signer_sha256:
            fail(f"signer fingerprint {signed_identity['cert_sha256']} != expected {args.expected_signer_sha256}")
        verify_payload(staged_apk, expected)
        compare_payload_entries(apk, staged_apk)

        # 5. zipalign required
        check_zipalign(staged_apk, bt)

        # 6. Stage the receipt BEFORE publishing anything
        receipt = {
            "schema": "openpocket-delivery-receipt-v1",
            "source_sha": ci["source_sha"],
            "ci_run_id": ci["ci_run_id"],
            "ci_run_url": ci["ci_run_url"],
            "ci_workflow": ci["ci_workflow"],
            "lock_sha256": LOCK_SHA256,
            "expected_input_sha256": args.expected_input_sha256,
            "input_apk": apk.name,
            "input_apk_sha256": input_sha,
            "output_apk": out_apk.name,
            "apk_sha256": signed_identity["apk_sha256"],
            "apk_bytes": signed_identity["apk_bytes"],
            "package": signed_identity["package"],
            "version_code": signed_identity["version_code"],
            "version_name": signed_identity["version_name"],
            "min_sdk": signed_identity["min_sdk"],
            "target_sdk": signed_identity["target_sdk"],
            "native_code": signed_identity["native_code"],
            "permissions": signed_identity["permissions"],
            "extract_native_libs": signed_identity["extract_native_libs"],
            "signer_cert_sha256": signed_identity["cert_sha256"],
            "signer_cert_dn": signed_identity["cert_dn"],
            "signer_count": signed_identity["signer_count"],
            "owner_signer_match": signed_identity["cert_sha256"] == EXPECTED_OWNER_CERT_SHA256,
            "scheme_v2": signed_identity["scheme_v2"],
            "payload_entries_unchanged": True,
            "zipalign_4": True,
            "page_align_16kb": True,
            "note": "Signed on an Owner-authorized machine; not uploaded to GitHub/Actions/Release.",
        }
        fd = os.open(str(staged_receipt), os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
        with os.fdopen(fd, "w") as f:
            f.write(json.dumps(receipt, indent=2) + "\n")

        # 7. Re-check destinations (concurrent creation guard) then publish atomically
        for p, label in ((out_apk, "--out-apk"), (receipt_path, "--receipt")):
            if os.path.lexists(str(p)):
                fail(f"{label} appeared during run (refusing to overwrite): {p}")
        published_ino = publish_no_clobber(staged_apk, out_apk, "--out-apk")
        try:
            publish_no_clobber(staged_receipt, receipt_path, "--receipt")
        except SystemExit as e:
            # Partial publication: remove ONLY the APK this run linked (inode check)
            try:
                st_now = os.stat(str(out_apk))
                if (st_now.st_dev, st_now.st_ino) == published_ino:
                    os.unlink(str(out_apk))
                    detail = "rolled back the just-published APK"
                else:
                    detail = "APK inode changed; left in place"
            except OSError:
                detail = "APK state unknown"
            fail(f"partial publication: receipt publish failed ({e}); {detail}")
        final_identity = verify_apk_identity(out_apk, bt, args.expected_version_code)
        if final_identity["apk_sha256"] != receipt["apk_sha256"]:
            fail("published APK digest differs from receipt digest")
    finally:
        shutil.rmtree(staging, ignore_errors=True)

    print(json.dumps(receipt, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
