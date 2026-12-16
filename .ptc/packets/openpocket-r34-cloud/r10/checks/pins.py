"""Read only. Run in product root. Exit 2 for mismatches. No APK extraction."""
import hashlib,json,sys,zipfile
from pathlib import Path
from collections import Counter
lock=Path("mobile/android/app/runtime-assets.lock.json").read_bytes()
if hashlib.sha256(lock).hexdigest()!="ed53cb0690e4ad110580dde8dd4abb2259cc56e682fe93bbfb6105a0f42413a9": raise SystemExit("STOP lock drift")
d=json.loads(lock)
native=d["native_inventory"]
req=d["required"]
key="jniLibs/arm64-v8a/libopenpocket_bridge.so"
if any(any(native[k][a]!=v[a] for a in ("bytes","sha256")) for k,v in req.items() if k.startswith("jniLibs/")): raise SystemExit("conflicting pins")
rows={**native,**req}
def sha(f):
    h=hashlib.sha256()
    for block in iter(lambda:f.read(1<<20),b""): h.update(block)
    return h.hexdigest()
def check(mode,root):
    bad=[]
    def verify(k,n,opener):
        row=rows[k]
        if n!=row["bytes"]: bad.append(k+":size");return
        with opener() as f:
            if sha(f)!=row["sha256"]: bad.append(k+":digest")
    if mode=="apk":
        with zipfile.ZipFile(root) as z:
            counts=Counter(z.namelist())
            if any(v!=1 for v in counts.values()): bad.append("duplicate")
            expected={k.replace("jniLibs/","lib/",1):k for k in rows}
            if any(k.startswith("lib/") and not k.endswith("/") and k not in expected for k in counts): bad.append("unexpected native")
            for name,k in expected.items():
                if counts[name]!=1: bad.append(k+":missing/ambiguous");continue
                verify(k,z.getinfo(name).file_size,lambda:z.open(name))
    elif mode in ("assets","donor","bridge"):
        for k in rows:
            if (mode=="donor" and k==key) or (mode=="bridge" and k!=key):continue
            p=root if mode=="bridge" else root/k
            if p.is_symlink() or p.absolute()!=p.resolve() or not p.is_file():bad.append(k+":missing or link");continue
            verify(k,p.stat().st_size,lambda:p.open("rb"))
    else:raise SystemExit("assets|donor|bridge|apk PATH")
    return bad
if __name__=="__main__":
    mode,path=sys.argv[1:]
    bad=check(mode,Path(path))
    print(json.dumps(dict(mode=mode,bad=bad,pins_ok=not bad,package_verified=False)))
    sys.exit(2 if bad else 0)
