import hashlib,sys,zipfile,json
def digest(f):
    h=hashlib.sha256()
    for b in iter(lambda:f.read(1048576),b''): h.update(b)
    return h.hexdigest()
def inspect(z):
    rows=[]
    for i in z.infolist():
        if i.is_dir(): continue
        with z.open(i) as f:
            if f.read(4)!=b'\x7fELF': continue
        with z.open(i) as f: rows.append(digest(f))
    return rows
if __name__=='__main__':
    with open(sys.argv[1],'rb') as f:
        if digest(f)!='56688d9c6a95e10fe19f0327f8cf4a40ba7a581fe0337ba0b65a47bc188fea1b' or f.tell()!=183934066: sys.exit('v19 identity mismatch')
        with zipfile.ZipFile(f) as z: rows=inspect(z)
    a=rows.count('676c9abc2577497f436e960aa17e2d2942d863a3f5d6e46663646405044f189a')
    b=rows.count('fd71ccf14cab7c410282b7606fa1c88fb0e72a318d84c2e935293ab9b035809f')
    print(json.dumps(dict(direct_elf=len(rows),reported_bridge=a,ci71_bridge=b)))
    if a!=1: sys.exit('reported bridge not uniquely confirmed as direct ELF; inspect packaging chain')
