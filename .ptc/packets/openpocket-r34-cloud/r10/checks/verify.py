import hashlib,json,pathlib
p=pathlib.Path(__file__).resolve().parents[1]
m=json.loads((p/"manifest.json").read_bytes())
paths={x.relative_to(p).as_posix() for x in p.rglob("*") if x.is_file()}
if paths!=set(m["files"])|{"manifest.json"}: raise SystemExit("file set")
for k,v in m["files"].items():
 if (p/k).is_symlink() or hashlib.sha256((p/k).read_bytes()).hexdigest()!=v:raise SystemExit("drift: "+k)
q=json.loads((p/"queue.json").read_bytes())
seen=set()
for t in q["tasks"]:
 if t["instruction"] not in paths or set(t["depends_on"])-seen or t["id"] in seen:raise SystemExit("queue")
 seen.add(t["id"])
if q["revision"]!=10 or len(seen)!=6:raise SystemExit("revision")
print("verified",len(paths),"files;",len(seen),"tasks")
