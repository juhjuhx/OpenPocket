#!/usr/bin/env python3
"""AVD private migration and restore verification (R14-C / C133).

The b1_avd Android emulator data (userdata-qemu.img.qcow2, ~6.2 GiB) holds the
only copy of the emulator app state and test evidence. It must NOT be deleted
or treated as a cache. This script only ever COPIES; it never deletes the
source AVD.

Subcommands:
  plan   --avd-dir DIR [--hash-data]
         Classify files (regenerable config / unique userdata / cache) with
         sizes and optional sha256 of the large unique files.
  copy   --src DIR --dest DIR [--manifest FILE]
         Require no running emulator; copy the AVD, write a sha256 manifest,
         and verify the copy byte-for-byte against the source.
  verify --src DIR --dest DIR
         Recompute and compare every file sha256 between source and copy.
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


def emulator_running(avd_name: str = "b1_avd") -> bool:
    try:
        r = subprocess.run(["pgrep", "-fl", "qemu|emulator"], capture_output=True, text=True)
        return bool(r.stdout.strip())
    except OSError:
        return False


def classify(name: str) -> str:
    if name in REGENERABLE:
        return "regenerable"
    if name in BIG_UNIQUE:
        return "unique-userdata"
    if name.endswith(CONFIG_SUFFIXES):
        return "config"
    return "other"


def cmd_plan(args) -> int:
    avd = pathlib.Path(args.avd_dir)
    if not avd.is_dir():
        fail(f"AVD dir not found: {avd}")
    rows = []
    for p in sorted(avd.iterdir()):
        if p.is_file():
            size = p.stat().st_size
            row = {"name": p.name, "kind": "file", "class": classify(p.name), "bytes": size}
            if args.hash_data and p.name in BIG_UNIQUE:
                row["sha256"] = sha256_file(p)
            rows.append(row)
        elif p.is_dir():
            total = sum(f.stat().st_size for f in p.rglob("*") if f.is_file())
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


def walk_files(root: pathlib.Path) -> list[pathlib.Path]:
    return sorted(p for p in root.rglob("*") if p.is_file())


def cmd_copy(args) -> int:
    src = pathlib.Path(args.src)
    dest = pathlib.Path(args.dest)
    if not src.is_dir():
        fail(f"source AVD dir not found: {src}")
    if emulator_running():
        fail("an emulator process is running; stop it before copying the AVD")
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
    bad = []
    for f in walk_files(src):
        rel = f.relative_to(src).as_posix()
        g = dest / rel
        if not g.is_file():
            bad.append(f"{rel}:missing")
            continue
        if sha256_file(f) != sha256_file(g):
            bad.append(f"{rel}:sha256")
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
