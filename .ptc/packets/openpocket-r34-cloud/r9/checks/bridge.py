"""Read-only: inspect a bridge or APK; optionally print the reviewed two-pin diff."""
from pathlib import Path
import hashlib,json,zipfile,difflib,sys
KEY='jniLibs/arm64-v8a/libopenpocket_bridge.so'
OLD='676c9abc2577497f436e960aa17e2d2942d863a3f5d6e46663646405044f189a'
NEW='67cf4248095039c2c80813cb481eb7659dfe15694699b7760c9dd61c47e64c24'
def require(ok,reason):
    if not ok: raise SystemExit(reason)
def verify(blob):
    require(blob[:6]==b'\x7fELF\x02\x01' and blob[18:20]==b'\xb7\x00','ELF64 AArch64 required')
    h=hashlib.sha256(blob).hexdigest()
    require(h==NEW,'wrong bridge '+h)
def check_apk(p,lock):
    with zipfile.ZipFile(p) as z:
        names=z.namelist()
        require(len(set(names))==len(names),'duplicate APK path')
        expected={'lib/'+k[8:] for k in lock['native_inventory']}
        require({n for n in names if n.startswith('lib/') and n.endswith('.so')}==expected,'native inventory mismatch')
        verify(z.read('lib/'+KEY[8:]))
        for section in ('required','native_inventory'):
            for k,spec in lock[section].items():
                name='lib/'+k[8:] if k.startswith('jniLibs/') else k
                require(z.getinfo(name).file_size==spec['bytes'],'size '+name)
                h=hashlib.sha256()
                with z.open(name) as inp:
                    for b in iter(lambda:inp.read(1048576),b''): h.update(b)
                require(h.hexdigest()==spec['sha256'],'digest '+name)
    print('APK content verified only; still verify signer, source, device, runtime')
def main():
    mode,path,lockpath=sys.argv[1:]
    p=Path(path)
    require(not p.is_symlink() and p.is_file(),'missing or linked input')
    raw=Path(lockpath).read_text()
    lock=json.loads(raw)
    if mode=='apk': return check_apk(p,lock)
    require(mode=='diff','usage: bridge.py diff|apk input lock')
    blob=p.read_bytes();verify(blob)
    for section in ('required','native_inventory'):
        v=lock[section][KEY]
        require(v['sha256']==OLD and v['bytes']==6684824,'unexpected old pin')
        v.update(sha256=NEW,bytes=len(blob))
    name='mobile/android/app/runtime-assets.lock.json'
    import re
    updated,n=re.subn(r'("jniLibs/arm64-v8a/libopenpocket_bridge\.so":\s*\{\s*"bytes":\s*)6684824',lambda m:m[1]+str(len(blob)),raw)
    updated=updated.replace(OLD,NEW)
    require(n==2 and json.loads(updated)==lock,'unexpected format; no patch')
    print(''.join(difflib.unified_diff(raw.splitlines(True),updated.splitlines(True),'a/'+name,'b/'+name)),end='')
if __name__=='__main__': main()
