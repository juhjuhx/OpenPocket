from pathlib import Path
import json,subprocess,hashlib
def git(*args): return subprocess.check_output(['git','--no-optional-locks',*args],text=True).strip()
head=git('rev-parse','HEAD')
if head!='49325e7c44bf6ad3cffa852683cd27e4b91083c3' or git('status','--porcelain','-uno'): raise SystemExit('baseline drift; reconcile')
if Path.cwd().resolve()!=Path(git('rev-parse','--show-toplevel')).resolve(): raise SystemExit('expected product root')
if Path('dist').is_symlink(): raise SystemExit('linked output')
for n in ('darwin-amd64','darwin-arm64','linux-amd64','linux-arm64','windows-amd64.exe'):
    p=Path('dist/openpocket-'+n)
    if p.is_symlink() or not p.is_file() or git('ls-files','--',str(p)):
        print(n,'HOLD missing/linked/tracked'); continue
    s=p.stat()
    print(json.dumps(dict(name=n,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=s.st_size,allocated=s.st_blocks*512 if hasattr(s,'st_blocks') else None,links=s.st_nlink,approval=False,state='HOLD')))
