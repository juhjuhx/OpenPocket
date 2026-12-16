import io,sys,zipfile,runpy,json,subprocess
from pathlib import Path
m=runpy.run_path(str(Path(__file__).with_name('bridge.py')))
def refused(fn,token):
    try: fn()
    except SystemExit as e:
        if token not in str(e): raise
    else: raise RuntimeError('unexpected success')
refused(lambda:m['verify'](b'test'),'ELF64')
refused(lambda:m['verify'](b'\x7fELF\x02\x01'+bytes(12)+b'\xb7\x00'),'wrong bridge')
import warnings
buf=io.BytesIO()
with warnings.catch_warnings(),zipfile.ZipFile(buf,'w') as z:
    warnings.simplefilter('ignore',UserWarning)
    z.writestr('lib/x.so','a'); z.writestr('lib/x.so','b')
refused(lambda:m['check_apk'](buf,{}),'duplicate APK path')
print('3 negative controls passed; no positive Android claim')
