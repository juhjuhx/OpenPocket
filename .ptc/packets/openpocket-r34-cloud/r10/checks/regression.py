import textwrap,json,tempfile,zipfile
from pathlib import Path
from pins import check,key,rows
y=Path(".github/workflows/verify.yml").read_text()
s=y.split('          matches=pair("required")== (digest,len(binary))\n')[1].split('          PY\n')[0]
# Execute only the exact bounded gate, not the rest of workflow or remote commands.
g=textwrap.dedent(s[s.index("          if not matches:"):])
expected='if not matches:\n    raise SystemExit("Bridge lock differs; package verification remains blocked")\n'
if g!=expected:raise SystemExit("gate not patched")
exec(g,{"matches":True})
try:exec(g,{"matches":False})
except SystemExit as e:
    if not e.code:raise
else:raise SystemExit("green mismatch")
with tempfile.TemporaryDirectory() as t:
    f=Path(t)/"red.apk"
    with zipfile.ZipFile(f,"w") as z:
        z.writestr("lib/arm64-v8a/libopenpocket_bridge.so",b"x"*rows[key]["bytes"],compress_type=zipfile.ZIP_DEFLATED)
        z.writestr("lib/x/extra.so",b"x")
    bad=check("apk",f)
    for item in (key+":digest","unexpected native","assets/runtime/rootfs.tar.zst:missing/ambiguous"):
        if item not in bad:raise SystemExit("missed "+item)
print("5 controls pass; no real APK built")
