#!/usr/bin/env python3
"""CI-side Alpine rootfs 116-package inventory tracer (C132 / R14-A).

Runs on a GitHub-hosted ubuntu-latest runner. Downloads the pinned
runtime-rootfs.tar.xz, verifies SHA256, safely reads
/lib/apk/db/installed (and /etc/alpine-release) without executing rootfs
binaries or extracting to host system directories, parses the apk database
fields (including lowercase o/c), and maps each package to its *historical*
Alpine aports APKBUILD (pinned to the package's recorded commit when
available, with the matching release branch as a fallback — never the
moving master branch).

Guarantees:
  - package count must equal --expected-count (default 116)
  - package identity (name+version+arch) must be unique
  - license/origin/commit come from the apk db, APKBUILD is evidence only
  - full JSON is written to --out and printed (no secrets; metadata only)
  - negative-control self-test proves every guard fails closed

Subcommands:
  trace    --out FILE [--expected-count N]
  selftest (runs guard tests on synthetic databases; no network)
"""
import argparse
import hashlib
import json
import os
import pathlib
import re
import sys
import tarfile
import tempfile
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parents[2]
INVENTORY_PATH = ROOT / "docs/security/ALPINE_ROOTFS_PACKAGES.json"
ROOTFS_URL = "https://github.com/a2heng/androc-market/releases/download/runtime-rootfs-1/runtime-rootfs.tar.xz"
ROOTFS_SHA256 = "b8fd57b6bc06967a2a41e51b35fc8d02120c2e5c46c0ae4af8800080506ad2b2"
ROOTFS_BYTES = 48836824
EXPECTED_COUNT = 116

# Alpine aports is mirrored on GitHub (alpinelinux/aports) and hosted on GitLab.
# The GitHub raw mirror is preferred (reliable from GitHub-hosted runners).
APORTS_MIRROR_RAW = "https://raw.githubusercontent.com/alpinelinux/aports/{ref}/{repo}/{pkg}/APKBUILD"
APORTS_GITLAB_RAW = "https://gitlab.alpinelinux.org/alpine/aports/-/raw/{ref}/{repo}/{pkg}/APKBUILD"
APORTS_REPOS = ("main", "community")

# apk db single-letter fields we care about. Note lowercase o (origin) and
# c (commit) are real fields and must be parsed — they are NOT uppercase.
FIELD_MAP = {
    "P": "name",
    "V": "version",
    "A": "arch",
    "L": "license",
    "o": "origin",
    "c": "commit",
    "T": "description",
    "U": "url",
    "S": "size",
    "I": "install_if",
    "p": "provides",
    "D": "depends",
    "k": "provider_priority",
    "t": "builddate",
    "m": "maintainer",
}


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
    """Parse /lib/apk/db/installed.

    Records are blank-line separated. Field lines are '<letter>:<value>' where
    letters may be uppercase (P,V,A,L,T,U,S,I,D,p,k,t,r,...) OR lowercase
    (o=origin, c=commit, m=maintainer, ...). Continuation lines start with a
    space and belong to the previous field.
    """
    text = db_bytes.decode("utf-8", errors="replace")
    records = []
    current = {}
    last_key = None
    for line in text.splitlines():
        if not line.strip():
            if current:
                records.append(current)
                current = {}
                last_key = None
            continue
        m = re.match(r"^([A-Za-z]):(.*)$", line)
        if m:
            key = m.group(1)
            val = m.group(2).strip()
            # Each apk db record normally starts with C: before P:. A new P:
            # inside a non-empty record means the blank separator was absent.
            if key == "P" and "name" in current:
                records.append(current)
                current = {}
                last_key = None
            norm = FIELD_MAP.get(key, "raw_" + key)
            current[norm] = val
            last_key = norm
        elif line.startswith(" ") and last_key:
            current[last_key] = (current[last_key] + "\n" + line.strip()).strip()
    if current:
        records.append(current)
    return records


def validate_records(records: list[dict], expected_count: int) -> None:
    if len(records) != expected_count:
        fail(f"package count {len(records)} != expected {expected_count}")
    seen = set()
    for rec in records:
        name = rec.get("name", "")
        if not name:
            fail("package record without name (P field)")
        identity = (name, rec.get("version", ""), rec.get("arch", ""))
        if identity in seen:
            fail(f"duplicate package identity: {identity}")
        seen.add(identity)


def apkbuild_candidates(pkg_name: str, commit: str, branch: str) -> list[tuple[str, str, str]]:
    """Ordered candidate URLs: historical aports commit first (GitHub mirror,
    then GitLab), then the matching release branch. Never moving master."""
    candidates = []
    if commit and commit != "UNRESOLVED":
        for repo in APORTS_REPOS:
            candidates.append((APORTS_MIRROR_RAW.format(ref=commit, repo=repo, pkg=pkg_name), "commit", commit))
        for repo in APORTS_REPOS:
            candidates.append((APORTS_GITLAB_RAW.format(ref=commit, repo=repo, pkg=pkg_name), "commit", commit))
    for repo in APORTS_REPOS:
        candidates.append((APORTS_MIRROR_RAW.format(ref=branch, repo=repo, pkg=pkg_name), "branch", branch))
    for repo in APORTS_REPOS:
        candidates.append((APORTS_GITLAB_RAW.format(ref=branch, repo=repo, pkg=pkg_name), "branch", branch))
    return candidates


def fetch_apkbuild_historical(pkg_name: str, commit: str, branch: str) -> dict:
    """Fetch the historical APKBUILD: try the pinned aports commit first, then
    the matching release branch. Never fetch moving master."""
    tried = []
    for url, kind, ref in apkbuild_candidates(pkg_name, commit, branch):
        tried.append({"url": url, "kind": kind, "ref": ref})
        try:
            req = urllib.request.Request(url, headers={"User-Agent": "openpocket-ci-alpine/1"})
            with urllib.request.urlopen(req, timeout=20) as resp:
                content = resp.read().decode("utf-8", errors="replace")
            return {"fetched": True, "url": url, "kind": kind, "ref": ref, "content": content, "tried": tried}
        except Exception as e:  # noqa: BLE001
            tried[-1]["error"] = str(e)[:160]
    return {"fetched": False, "url": "", "kind": "none", "ref": "", "tried": tried}


def extract_field(content: str, key: str) -> str | None:
    m = re.search(r'^' + re.escape(key) + r'="([^"]*)"', content, re.MULTILINE)
    if m:
        return m.group(1)
    m = re.search(r"^" + re.escape(key) + r"=([^\s]+)", content, re.MULTILINE)
    if m:
        return m.group(1).strip('"')
    return None


def read_alpine_release(tf: tarfile.TarFile) -> str:
    for member in tf.getmembers():
        if not member.isfile():
            continue
        if member.name in ("etc/alpine-release", "rootfs/etc/alpine-release") or member.name.endswith("/etc/alpine-release"):
            f = tf.extractfile(member)
            if f is None:
                continue
            return f.read().decode("utf-8", errors="replace").strip()
    return ""


def read_installed_db(tf: tarfile.TarFile) -> bytes | None:
    for member in tf.getmembers():
        if not member.isfile():
            continue
        if member.name == "lib/apk/db/installed" or member.name.endswith("/lib/apk/db/installed"):
            f = tf.extractfile(member)
            if f is None:
                continue
            return f.read()
    return None


def release_branch(alpine_version: str) -> str:
    m = re.match(r"^(\d+)\.(\d+)", alpine_version or "")
    if not m:
        return ""
    # Alpine aports stable branches are named like "3.20-stable".
    return f"{m.group(1)}.{m.group(2)}-stable"


def cmd_trace(args) -> int:
    expected = args.expected_count
    with tempfile.TemporaryDirectory(prefix="openpocket-alpine-") as tmp:
        tmpd = pathlib.Path(tmp)
        rootfs_xz = fetch(ROOTFS_URL, tmpd / "runtime-rootfs.tar.xz", ROOTFS_SHA256, ROOTFS_BYTES, "runtime-rootfs-1")
        with tarfile.open(rootfs_xz, "r:xz") as tf:
            alpine_release = read_alpine_release(tf)
            installed_db = read_installed_db(tf)

        if installed_db is None:
            fail("rootfs does not contain lib/apk/db/installed")
        branch = release_branch(alpine_release)
        if not branch:
            fail(f"could not determine Alpine release branch from /etc/alpine-release: {alpine_release!r}")

        records = parse_installed_db(installed_db)
        validate_records(records, expected)
        print(json.dumps({"rootfs_packages_found": len(records), "alpine_release": alpine_release,
                          "aports_branch": branch}, sort_keys=True))

        inventory = {
            "schema": "openpocket-alpine-rootfs-inventory-v1",
            "generated": "",
            "rootfsSHA256": ROOTFS_SHA256,
            "rootfsBytes": ROOTFS_BYTES,
            "source": "apk db /lib/apk/db/installed inside rootfs.tar.zst",
            "alpineRelease": alpine_release,
            "aportsBranch": branch,
            "expectedCount": expected,
            "actualCount": len(records),
            "packages": [],
        }

        for rec in records:
            pkg_name = rec["name"]
            entry = {
                "name": pkg_name,
                "version": rec.get("version", "UNRESOLVED"),
                "arch": rec.get("arch", "UNRESOLVED"),
                "license": rec.get("license", "UNRESOLVED"),
                "origin": rec.get("origin", "UNRESOLVED"),
                "commit": rec.get("commit", "UNRESOLVED"),
            }
            origin = entry["origin"] if entry["origin"] != "UNRESOLVED" else pkg_name
            apkbuild = fetch_apkbuild_historical(origin, entry["commit"], branch)
            entry["apkbuild_origin"] = origin
            entry["apkbuild_url"] = apkbuild["url"]
            entry["apkbuild_ref"] = apkbuild["ref"]
            entry["apkbuild_kind"] = apkbuild["kind"]
            entry["apkbuild_fetched"] = apkbuild["fetched"]
            if apkbuild["fetched"]:
                entry["apkbuild_license"] = extract_field(apkbuild["content"], "license")
                entry["apkbuild_source"] = extract_field(apkbuild["content"], "source")
                entry["apkbuild_pkgver"] = extract_field(apkbuild["content"], "pkgver")
                entry["apkbuild_pkgrel"] = extract_field(apkbuild["content"], "pkgrel")
            else:
                entry["apkbuild_error"] = "all refs failed"
                entry["apkbuild_tried"] = len(apkbuild["tried"])
            inventory["packages"].append(entry)
            print(json.dumps({"pkg": pkg_name, "ver": entry["version"], "lic": entry["license"],
                              "origin": entry["origin"], "commit": entry["commit"][:12],
                              "apkbuild_kind": entry["apkbuild_kind"],
                              "apkbuild_fetched": entry["apkbuild_fetched"]}, sort_keys=True))

        fetched = sum(1 for p in inventory["packages"] if p["apkbuild_fetched"])
        print(json.dumps({"total": len(inventory["packages"]), "apkbuild_fetched": fetched,
                          "unresolved": len(inventory["packages"]) - fetched}, sort_keys=True))

    inventory["generated"] = args.date or ""
    if args.out:
        out = pathlib.Path(args.out)
        out.parent.mkdir(parents=True, exist_ok=True)
        out.write_text(json.dumps(inventory, indent=2) + "\n")
        print(json.dumps({"written": args.out, "packages": len(inventory["packages"])}, sort_keys=True))

    summary = os.environ.get("GITHUB_STEP_SUMMARY", "")
    if summary:
        with open(summary, "a") as out:
            out.write("### Alpine rootfs 116-package inventory\n\n")
            out.write(f"- packages: {len(inventory['packages'])} (expected {expected})\n")
            out.write(f"- alpine release: {alpine_release} -> aports branch {branch}\n")
            out.write(f"- apkbuild fetched: {fetched}\n")
            out.write(f"- unresolved: {len(inventory['packages']) - fetched}\n")
    return 0


def _synthetic_db(records: list[dict]) -> bytes:
    parts = []
    for r in records:
        lines = []
        for k, v in r.items():
            lines.append(f"{k}:{v}")
        parts.append("\n".join(lines))
    return ("\n\n".join(parts) + "\n").encode()


def _selftest_records() -> None:
    # Real apk db records start with C: before P:. A C:-prefixed record must
    # still parse as exactly one package (the old parser produced 232 for 116).
    db = _synthetic_db([
        {"C": "QchecksumA", "P": "musl", "V": "1.2.5-r0", "A": "aarch64", "L": "MIT", "o": "musl", "c": "abc123"},
        {"C": "QchecksumB", "P": "busybox", "V": "1.36.1-r0", "A": "aarch64", "L": "GPL-2.0-only", "o": "busybox", "c": "def456"},
    ])
    recs = parse_installed_db(db)
    if len(recs) != 2 or any(not r.get("name") for r in recs):
        fail("selftest: C:-prefixed records mis-parsed")


def cmd_selftest(args) -> int:
    _selftest_records()
    # 1. lowercase o/c fields must parse
    db = _synthetic_db([
        {"P": "musl", "V": "1.2.5-r0", "A": "aarch64", "L": "MIT", "o": "musl", "c": "abc123"},
        {"P": "busybox", "V": "1.36.1-r0", "A": "aarch64", "L": "GPL-2.0-only", "o": "busybox", "c": "def456"},
    ])
    recs = parse_installed_db(db)
    if recs[0].get("origin") != "musl" or recs[0].get("commit") != "abc123":
        fail("selftest: lowercase o/c fields not parsed")
    if recs[1].get("origin") != "busybox" or recs[1].get("commit") != "def456":
        fail("selftest: second record o/c fields not parsed")

    # 2. count guard
    try:
        validate_records(recs, 116)
        fail("selftest: count guard did not fire")
    except SystemExit as e:
        if "FAIL-CLOSED" not in str(e):
            raise

    # 3. unique identity guard
    dup = [{"name": "x", "version": "1", "arch": "a"}, {"name": "x", "version": "1", "arch": "a"}]
    try:
        validate_records(dup, 2)
        fail("selftest: duplicate identity guard did not fire")
    except SystemExit as e:
        if "FAIL-CLOSED" not in str(e):
            raise

    # 4. missing P guard
    try:
        validate_records([{"version": "1"}], 1)
        fail("selftest: missing name guard did not fire")
    except SystemExit as e:
        if "FAIL-CLOSED" not in str(e):
            raise

    # 5. historical ref preference: commit must be preferred over branch, never master
    commit, branch = "deadbeef", "3.20-stable"
    candidates = apkbuild_candidates("musl", commit, branch)
    if candidates[0][1] != "commit" or "/deadbeef/" not in candidates[0][0]:
        fail("selftest: historical commit is not preferred")
    if any("/master/" in c[0] for c in candidates):
        fail("selftest: moving master branch must never be a candidate")

    # 6. release branch parser
    if release_branch("3.21.3") != "3.21-stable" or release_branch("") != "":
        fail("selftest: release branch parser failed")

    print(json.dumps({"selftest": "ok", "checks": 6}, sort_keys=True))
    return 0


def main() -> int:
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    p = sub.add_parser("trace")
    p.add_argument("--out", default="")
    p.add_argument("--expected-count", type=int, default=EXPECTED_COUNT)
    p.add_argument("--date", default="")
    p.set_defaults(func=cmd_trace)
    p = sub.add_parser("selftest")
    p.set_defaults(func=cmd_selftest)
    args = ap.parse_args()
    return args.func(args)


if __name__ == "__main__":
    sys.exit(main())
