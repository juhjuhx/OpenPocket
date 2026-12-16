from pathlib import Path
import json,hashlib,io,zipfile
from apk import inspect
root=Path(__file__).resolve().parents[1]
files={str(p.relative_to(root)):hashlib.sha256(p.read_bytes()).hexdigest() for p in root.rglob('*') if p.is_file() and p!=root/'manifest.json' and '__pycache__' not in p.parts}
if files!=json.loads((root/'manifest.json').read_text()):raise SystemExit('manifest mismatch')
buf=io.BytesIO()
with zipfile.ZipFile(buf,'w') as z:
    z.writestr('assets/a',b'\x7fELFx')
    z.writestr('assets/b',b'other')
with zipfile.ZipFile(buf) as z:
    if inspect(z)!=[hashlib.sha256(b'\x7fELFx').hexdigest()]:raise SystemExit('ELF fixture failure')
print('PASS',len(files),'files + ELF fixture')
