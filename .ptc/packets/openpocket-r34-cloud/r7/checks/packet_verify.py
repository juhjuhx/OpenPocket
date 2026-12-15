import pathlib,hashlib,json,sys
p=pathlib.Path(sys.argv[1]).resolve()
m=json.loads((p/'manifest.json').read_text())
a={}
for f in p.rglob('*'):
    if f.is_symlink(): raise SystemExit('symlink')
    if f.is_file() and f.name!='manifest.json': a[f.relative_to(p).as_posix()]=hashlib.sha256(f.read_bytes()).hexdigest()
assert a==m['files'], 'manifest mismatch'
q=json.loads((p/'queue.json').read_text()); seen=set()
for t in q:
    assert t['id'] not in seen and set(t['depends_on'])<=seen
    assert t['instruction'] in a and set(t['inputs'])<=set(a)
    seen.add(t['id'])
assert q[-1]['kind']=='FINAL_REGRESSION' and set(q[-1]['depends_on'])==seen-{q[-1]['id']}
print('PACKET_OK',len(a),len(q))
