#!/usr/bin/env python3
"""AVD private migration and restore verification (R14-C / C133 / R152).

The b1_avd Android emulator data (userdata-qemu.img.qcow2, ~6.2 GiB) holds the
only copy of the emulator app state and test evidence. It must NOT be deleted
or treated as a cache. This script only ever COPIES; it never deletes the
source AVD.

Safety properties enforced by this script:
- Refuses to run if an emulator/qemu process is using the source AVD.
- Fails on empty source (no silent success).
- Rejects overlapping source/dest paths (dest inside src or src inside dest).
- Detects symlinks in the source and fails closed (never follows symlinks).
- Collects ALL files recursively (including hidden files) for copy and verify.
- Verify is bidirectional: every source file must exist in dest with matching
  sha256, and every dest file must exist in source (no extra files).

Subcommands:
  plan   --avd-dir DIR [--hash-data]
         Classify files (regenerable config / unique userdata / cache) with
         sizes and optional sha256 of the large unique files.
  copy   --src DIR --dest DIR [--manifest FILE]
         Require no running emulator; copy the AVD, write a sha256 manifest,
         and verify the copy byte-for-byte against the source.
  verify --src DIR --dest DIR
         Bidirectionally recompute and compare every file sha256 between
         source and copy.
"""
import argparse
import hashlib
import json
import os
import pathlib
import shutil
import subprocess
import sys

BIG_UNIQUE = {"userdata-qemu.img.qcow2", "userdata-qemu.img"}
CONFIG_SUFFIXES = (".ini", ".txt", ".cache", ".lock", ".tmp")
REGENERABLE = {"cache.img", "cache.img.qcow2", "snapshots", "tmpAdbCmds"}


def fail(msg: str) -> None:
    raise SystemExit("AVD FAIL-CLOSED: " + msg)


def sha256_file(path: pathlib.Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def emulator_running() -> bool:
    """Return True if any emulator/qemu process is running.

    Uses adb if available, otherwise falls back to pgrep. Broad pgrep patterns
    like 'emulator' can match unrelated processes; we check both adb (precise)
    and pgrep (fallback) but require either to confirm.
    """
    # Precise check via adb
    try:
        r = subprocess.run(["adb", "devices", "-l"], capture_output=True, text=True, timeout=10)
        if r.returncode == 0 and r.stdout.strip():
            lines = [l for l in r.stdout.strip().splitlines()[1:] if l.strip()]
            if lines:
                return True
    except (OSError, subprocess.TimeoutExpired):
        pass

    # Fallback: check for qemu/emulator processes (narrow pattern)
    try:
        r = subprocess.run(["pgrep", "-fl", "qemu-system"], capture_output=True, text=True, timeout=10)
        if r.returncode == 0 and r.stdout.strip():
            return True
    except (OSError, subprocess.TimeoutExpired):
        pass

    return False


def classify(name: str) -> str:
    if name in REGENERABLE:
        return "regenerable"
    if name in BIG_UNIQUE:
        return "unique-userdata"
    if name.endswith(CONFIG_SUFFIXES):
        return "config"
    return "other"


def check_path_overlap(src: pathlib.Path, dest: pathlib.Path) -> None:
    """Fail if dest is inside src or src is inside dest (path overlap)."""
    try:
        src_resolved = src.resolve()
        dest_resolved = dest.resolve()
    except OSError:
        src_resolved = src
        dest_resolved = dest

    # dest inside src?
    try:
        dest_resolved.relative_to(src_resolved)
        fail(f"destination {dest} is inside source {src} (path overlap)")
    except ValueError:
        pass

    # src inside dest?
    try:
        src_resolved.relative_to(dest_resolved)
        fail(f"source {src} is inside destination {dest} (path overlap)")
    except ValueError:
        pass


def check_no_symlinks(root: pathlib.Path) -> None:
    """Fail if any symlink is found under root (never follow symlinks)."""
    for p in root.rglob("*"):
        if p.is_symlink():
            fail(f"symlink detected in source: {p} — refusing to follow symlinks")


def walk_files(root: pathlib.Path) -> list[pathlib.Path]:
    """Collect ALL files recursively, including hidden files, excluding symlinks."""
    files = []
    for p in root.rglob("*"):
        if p.is_file() and not p.is_symlink():
            files.append(p)
    return sorted(files)


def cmd_plan(args) -> int:
    avd = pathlib.Path(args.avd_dir)
    if not avd.is_dir():
        fail(f"AVD dir not found: {avd}")
    rows = []
    for p in walk_files(avd):
        size = p.stat().st_size
        row = {"name": p.name, "kind": "file", "class": classify(p.name), "bytes": size}
        if args.hash_data and p.name in BIG_UNIQUE:
            row["sha256"] = sha256_file(p)
        rows.append(row)
    # Include directories too
    for p in sorted(avd.rglob("*")):
        if p.is_dir():
            total = sum(f.stat().st_size for f in p.rglob("*") if f.is_file() and not f.is_symlink())
            rows.append({"name": p.name + "/", "kind": "dir", "class": classify(p.name), "bytes": total})
    total = sum(r["bytes"] for r in rows)
    out = {
        "schema": "openpocket-avd-migration-plan-v1",
        "avdDir": str(avd),
        "running": emulator_running(),
        "files": rows,
        "totalBytes": total,
        "totalGiB": round(total / (1024 ** 3), 3),
        "note": "Unique userdata is not cache. Copy + verify before any removal; removal requires Owner authorization with a verified private backup.",
    }
    if args.out:
        pathlib.Path(args.out).write_text(json.dumps(out, indent=2) + "\n")
    print(json.dumps(out, indent=2, sort_keys=True))
    return 0


def cmd_copy(args) -> int:
    src = pathlib.Path(args.src)
    dest = pathlib.Path(args.dest)
    if not src.is_dir():
        fail(f"source AVD dir not found: {src}")
    if emulator_running():
        fail("an emulator process is running; stop it before copying the AVD")
    # Empty source guard
    src_files = walk_files(src)
    if not src_files:
        fail(f"source directory is empty: {src}")
    # Path overlap check
    check_path_overlap(src, dest)
    # Symlink detection
    check_no_symlinks(src)
    if dest.exists() and any(dest.iterdir()):
        fail(f"destination is not empty: {dest}")
    dest.parent.mkdir(parents=True, exist_ok=True)
    shutil.copytree(src, dest, dirs_exist_ok=True, copy_function=shutil.copy2)
    manifest = {"schema": "openpocket-avd-migration-manifest-v1", "files": {}}
    for f in walk_files(src):
        rel = f.relative_to(src).as_posix()
        h_src = sha256_file(f)
        f_dst = dest / rel
        if not f_dst.is_file():
            fail(f"copy missing file: {rel}")
        h_dst = sha256_file(f_dst)
        if h_src != h_dst:
            fail(f"copy verification failed for {rel}")
        manifest["files"][rel] = {"sha256": h_src, "bytes": f.stat().st_size}
    if args.manifest:
        pathlib.Path(args.manifest).write_text(json.dumps(manifest, indent=2, sort_keys=True) + "\n")
    print(json.dumps({"copied": len(manifest["files"]), "verified": True, "dest": str(dest)}, sort_keys=True))
    return 0


def cmd_verify(args) -> int:
    src = pathlib.Path(args.src)
    dest = pathlib.Path(args.dest)
    if not src.is_dir():
        fail(f"source dir not found: {src}")
    if not dest.is_dir():
        fail(f"destination dir not found: {dest}")
    src_files = walk_files(src)
    dest_files = walk_files(dest)
    bad = []
    # Every source file must exist in dest with matching sha256
    src_map = {f.relative_to(src).as_posix(): f for f in src_files}
    dest_map = {f.relative_to(dest).as_posix(): f for f in dest_files}
    for rel, f in src_map.items():
        g = dest_map.get(rel)
        if g is None:
            bad.append(f"{rel}:missing-in-dest")
            continue
        if sha256_file(f) != sha256_file(g):
            bad.append(f"{rel}:sha256")
    # Every dest file must exist in src (no extra files)
    for rel in dest_map:
        if rel not in src_map:
            bad.append(f"{rel}:extra-in-dest")
    print(json.dumps({"verify": "ok" if not bad else "failed", "bad": bad}, sort_keys=True))
    return 0 if not bad else 2


def main() -> int:
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    p = sub.add_parser("plan")
    p.add_argument("--avd-dir", required=True)
    p.add_argument("--hash-data", action="store_true")
    p.add_argument("--out", default="")
    p.set_defaults(func=cmd_plan)
    p = sub.add_parser("copy")
    p.add_argument("--src", required=True)
    p.add_argument("--dest", required=True)
    p.add_argument("--manifest", default="")
    p.set_defaults(func=cmd_copy)
    p = sub.add_parser("verify")
    p.add_argument("--src", required=True)
    p.add_argument("--dest", required=True)
    p.set_defaults(func=cmd_verify)
    args = ap.parse_args()
    return args.func(args)


if __name__ == "__main__":
    sys.exit(main())
