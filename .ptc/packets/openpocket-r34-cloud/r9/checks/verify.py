from pathlib import Path
import json,hashlib,sys
def check(ok,msg):
    if not ok: raise SystemExit(msg)
root=Path(__file__).resolve().parents[1]
m=json.loads((root/'manifest.json').read_text())
check(m['schema']=='ptc-workpack/2.0' and m['revision']==9 and m['packet_id']=='openpocket-r34-cloud','identity')
check(not any(x.is_symlink() for x in root.rglob('*')),'linked entry')
actual={x.relative_to(root).as_posix():hashlib.sha256(x.read_bytes()).hexdigest() for x in root.rglob('*') if x.is_file() and x!=root/'manifest.json'}
check(actual==m['files'],'manifest mismatch')
seen=set()
for t in json.loads((root/'queue.json').read_text())['tasks']:
    check(t['id'] not in seen and set(t['depends_on'])<=seen and t['instruction'] in actual,'queue')
    check(t['checks'] and all(c['argv'] and type(c['expected_exit']) is int and c['timeout_sec']>0 for c in t['checks']),'checks')
    seen.add(t['id'])
check(len(seen)==6,'task count')
print('verified',len(actual),'files;',len(seen),'tasks')
