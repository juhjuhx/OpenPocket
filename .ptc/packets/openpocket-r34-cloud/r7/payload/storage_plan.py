#!/usr/bin/env python3
# Read-only inventory. No deletion; never follow symlinks or mount crossings.
import os, stat, json, shutil, pathlib
def local_path(path, dev):
    for x in [*reversed(path.parents), path]:
        s=x.lstat()
        if stat.S_ISLNK(s.st_mode): return False
    return path.lstat().st_dev==dev
def usage(root, dev):
    total=0; skipped=0; seen=set(); stack=[root]
    while stack:
        x=stack.pop()
        try:
            s=x.lstat()
            if stat.S_ISLNK(s.st_mode) or s.st_dev!=dev: skipped+=1; continue
            k=(s.st_dev,s.st_ino)
            if k in seen: continue
            seen.add(k); total+=s.st_blocks*512
            if stat.S_ISDIR(s.st_mode): stack.extend(x.iterdir())
        except OSError: skipped+=1
    return total,skipped
def main():
    home=pathlib.Path.home()
    roots=[home/'Desktop'/'OpenPocket', home/'Library'/'Caches', home/'.gradle', home/'Library'/'Developer', home/'Library'/'Android', home/'opocket-avd', home/'Downloads']
    dev=home.lstat().st_dev
    if not local_path(home,dev): raise SystemExit('Unsafe home path')
    rows=[]; unavailable=[]
    for root in roots:
        try:
            if not local_path(root,dev): unavailable.append(str(root)); continue
            for child in root.iterdir():
                n,skip=usage(child,dev); rows.append({'root':str(root),'entry':child.name,'allocated_bytes':n,'skipped':skip})
        except OSError: unavailable.append(str(root))
    print(json.dumps({'free_bytes':shutil.disk_usage(home).free,'entries':sorted(rows,key=lambda x:-x['allocated_bytes'])[:40],'unavailable_roots':unavailable},indent=2))
if __name__=='__main__': main()
# Raw names are private. Post only aggregate categories, before/after bytes and hashes.
