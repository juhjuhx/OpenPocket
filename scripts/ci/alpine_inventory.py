#!/usr/bin/env python3
"""CI-side Alpine rootfs 116-package inventory tracer (C132).

Runs on GitHub-hosted ubuntu-latest runner. Downloads the pinned
runtime-rootfs.tar.xz, verifies SHA256, safely reads
/lib/apk/db/installed without executing rootfs binaries or extracting to
host system directories, parses P/V/A/L/o/c fields, and maps each package
to its Alpine aports APKBUILD for license + source URL + build recipe.

Outputs:
  - stdout: machine-readable JSON summary per package
  - --out FILE: full inventory JSON (updates docs/security/ALPINE_ROOTFS_PACKAGES.json)
  - GITHUB_STEP_SUMMARY: redacted summary
"""
import argparse
import hashlib
import json
import os
import pathlib
import re
import subprocess
import sys
import tarfile
import tempfile
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parents[2]
INVENTORY_PATH = ROOT / "docs/security/ALPINE_ROOTFS_PACKAGES.json"
ROOTFS_URL = "https://github.com/a2heng/androc-market/releases/download/runtime-rootfs-1/runtime-rootfs.tar.xz"
ROOTFS_SHA256 = "b8fd57b6bc06967a2a41e51b35fc8d02120c2e5c46c0ae4af8800080506ad2b2"
ROOTFS_BYTES = 48836824

APKBUILD_BASE = "https://gitlab.alpinelinux.org/alpine/aports/-/raw/{branch}/main/{pkg}/APKBUILD"


def fail(msg: str) -> None:
    raise SystemExit("FAIL-CLOSED: " + msg)


def sha256_file(path: pathlib.Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def fetch(url: str, dest: pathlib.Path, sha256: str, size: int, label: str) -> pathlib.Path:
    dest.parent.mkdir(parents=True, exist_ok=True)
    req = urllib.request.Request(url, headers={"User-Agent": "openpocket-ci-alpine/1"})
    h = hashlib.sha256()
    got_size = 0
    with urllib.request.urlopen(req, timeout=600) as resp, dest.open("wb") as out:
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


def parse_installed_db(db_bytes: bytes) -> list[dict]:
    """Parse /lib/apk/db/installed format.

    Each package record is a sequence of lines:
      P: name
      V: version
      A: architecture
      L: license
      o: origin
      c: commit
      (blank line separates records, or next P: starts new record)
    Records may span multiple lines per field (continuation lines start with space).
    """
    text = db_bytes.decode("utf-8", errors="replace")
    records = []
    current = {}
    for line in text.splitlines():
        if not line.strip():
            if current:
                records.append(current)
                current = {}
            continue
        if line.startswith("P:") and current:
            # New record started without blank separator
            records.append(current)
            current = {}
        m = re.match(r"^([A-Z]):(.*)$", line)
        if m:
            key = m.group(1)
            val = m.group(2).strip()
            # Map single-letter fields
            field_map = {"P": "name", "V": "version", "A": "arch", "L": "license", "o": "origin", "c": "commit"}
            current[field_map.get(key, key.lower())] = val
    if current:
        records.append(current)
    return records


def fetch_apkbuild(pkg_name: str, branch: str = "master") -> dict:
    """Try to fetch APKBUILD from Alpine aports for a package."""
    url = APKBUILD_BASE.format(branch=branch, pkg=pkg_name)
    try:
        req = urllib.request.Request(url, headers={"User-Agent": "openpocket-ci-alpine/1"})
        with urllib.request.urlopen(req, timeout=30) as resp:
            content = resp.read().decode("utf-8", errors="replace")
        return {"url": url, "fetched": True, "content": content, "branch": branch}
    except Exception as e:
        return {"url": url, "fetched": False, "error": str(e)[:200], "branch": branch}


def extract_license_from_apkbuild(content: str) -> str | None:
    m = re.search(r'^license="([^"]*)"', content, re.MULTILINE)
    if m:
        return m.group(1)
    m = re.search(r"^license=([^\s]+)", content, re.MULTILINE)
    if m:
        return m.group(1).strip('"')
    return None


def extract_source_from_apkbuild(content: str) -> str | None:
    m = re.search(r'^source="([^"]*)"', content, re.MULTILINE)
    if m:
        return m.group(1)
    return None


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default="")
    ap.add_argument("--branch", default="master", help="Alpine aports branch")
    args = ap.parse_args()

    with tempfile.TemporaryDirectory(prefix="openpocket-alpine-") as tmp:
        tmpd = pathlib.Path(tmp)
        rootfs_xz = fetch(ROOTFS_URL, tmpd / "runtime-rootfs.tar.xz", ROOTFS_SHA256, ROOTFS_BYTES, "runtime-rootfs-1")

        # Safely read /lib/apk/db/installed without extracting to host system dirs
        installed_db = None
        with tarfile.open(rootfs_xz, "r:xz") as tf:
            for member in tf.getmembers():
                if not member.isfile():
                    continue
                if member.name == "lib/apk/db/installed" or member.name.endswith("/lib/apk/db/installed"):
                    f = tf.extractfile(member)
                    if f is None:
                        continue
                    installed_db = f.read()
                    break

        if installed_db is None:
            fail("rootfs does not contain lib/apk/db/installed")

        records = parse_installed_db(installed_db)
        print(json.dumps({"rootfs_packages_found": len(records)}, sort_keys=True))

        inventory = {"schema": "openpocket-alpine-rootfs-inventory-v1",
                     "rootfsSHA256": ROOTFS_SHA256,
                     "rootfsBytes": ROOTFS_BYTES,
                     "source": "apk db /lib/apk/db/installed inside rootfs.tar.zst",
                     "analyzedOn": args.branch,
                     "packages": []}

        for rec in records:
            pkg_name = rec.get("name", "UNKNOWN")
            entry = {
                "name": pkg_name,
                "version": rec.get("version", "UNRESOLVED"),
                "arch": rec.get("arch", "UNRESOLVED"),
                "license": rec.get("license", "UNRESOLVED"),
                "origin": rec.get("origin", "UNRESOLVED"),
                "commit": rec.get("commit", "UNRESOLVED"),
            }

            # Map to Alpine aports APKBUILD for authoritative license/source/build recipe
            apkbuild = fetch_apkbuild(pkg_name, args.branch)
            entry["apkbuild_url"] = apkbuild["url"]
            entry["apkbuild_fetched"] = apkbuild["fetched"]
            if apkbuild["fetched"]:
                entry["apkbuild_license"] = extract_license_from_apkbuild(apkbuild["content"])
                entry["apkbuild_source"] = extract_source_from_apkbuild(apkbuild["content"])
            else:
                entry["apkbuild_error"] = apkbuild["error"]

            inventory["packages"].append(entry)
            print(json.dumps({"pkg": pkg_name, "ver": entry["version"], "lic": entry["license"],
                              "apkbuild": apkbuild["fetched"]}, sort_keys=True))

        unresolved = [p for p in inventory["packages"] if not p["apkbuild_fetched"]]
        print(json.dumps({"total": len(inventory["packages"]), "apkbuild_fetched": len(inventory["packages"]) - len(unresolved), "unresolved": len(unresolved)}, sort_keys=True))

    if args.out:
        pathlib.Path(args.out).write_text(json.dumps(inventory, indent=2) + "\n")
        print(json.dumps({"written": args.out, "packages": len(inventory["packages"])}, sort_keys=True))

    summary = os.environ.get("GITHUB_STEP_SUMMARY", "")
    if summary:
        with open(summary, "a") as out:
            out.write("### Alpine rootfs 116-package inventory\n\n```json\n" + json.dumps(inventory, sort_keys=True)[:5000] + "\n```\n")

    return 0


if __name__ == "__main__":
    sys.exit(main())
