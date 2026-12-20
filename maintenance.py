import ctypes, fcntl, hashlib, io, json, os, platform, re, shutil, sqlite3, subprocess, sys, tarfile, tempfile, time, urllib.request, zipfile
from pathlib import Path
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

home = Path.home()
root = home/'.config/linka'
vault = home/'.local/state/linka-maint'
target = home/'.local/bin/linka'
unit = home/'.config/systemd/user'
running = Path(sys.argv[1])
version = sys.argv[2]
os.umask(0o077)
vault.mkdir(parents=True, exist_ok=True, mode=0o700)
if vault.is_symlink() or vault.stat().st_uid != os.getuid():
    raise ValueError("unsafe maintenance directory")
vault.chmod(0o700)
lock = (vault/'lock').open('a')
fcntl.flock(lock, fcntl.LOCK_EX|fcntl.LOCK_NB)

def atomic(path, data, mode=0o600):
    path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=path.parent,delete=False) as f:
        f.write(data)
        os.fchmod(f.fileno(),mode)
        f.flush()
        os.fsync(f.fileno())
    os.replace(f.name,path)

def cipher(create=False):
    key=vault/'key'
    if create and not key.exists():
        if copies():
            raise ValueError("missing backup key")
        atomic(key,os.urandom(32))
    return AESGCM(key.read_bytes())

def copies():
    return sorted(vault.glob('snapshot-*.lka'),reverse=True)

def check(path):
    try:
        with sqlite3.connect(path.as_uri()+'?mode=ro',uri=True) as db:
            return path.stat().st_size>0 and db.execute('pragma quick_check').fetchall()==[('ok',)]
    except sqlite3.DatabaseError as e:
        if getattr(e,'sqlite_errorcode',0)&255 in (11,26):
            return False
        raise

def snapshot():
    if not (root/'linka.db').is_file() or root.is_symlink():
        raise ValueError("no local LINKA database")
    buf=io.BytesIO()
    with tempfile.TemporaryDirectory(dir=vault) as temp, zipfile.ZipFile(buf,'w',zipfile.ZIP_DEFLATED) as z:
        for p in root.rglob('*'):
            if p.is_symlink():
                raise ValueError("symlinks not supported in configuration")
            if not p.is_file() or p.name.endswith(('.lock','-shm','-wal','-journal')):
                continue
            name=p.relative_to(root).as_posix()
            if p.suffix=='.db':
                dest=Path(temp)/name
                dest.parent.mkdir(parents=True,exist_ok=True)
                if not check(p):
                    raise ValueError("damaged "+name)
                with sqlite3.connect(p.as_uri()+'?mode=ro',uri=True) as src,sqlite3.connect(dest) as out:
                    src.backup(out)
                    out.execute('pragma journal_mode=DELETE')
                if not check(dest):
                    raise ValueError("invalid snapshot")
                p=dest
            z.write(p,name)
    nonce=os.urandom(12)
    data=nonce+cipher(True).encrypt(nonce,buf.getvalue(),b'linka-1')
    path=vault/('snapshot-'+str(time.time_ns())+'.lka')
    atomic(path,data)
    for old in copies()[7:]:
        old.unlink()
    print(path.name)

def offline():
    if root.is_symlink() or any(Path('/sys/class/net').glob('lk%x_*'%os.getuid())):
        raise ValueError("stop Access Server first")
    global access_lock
    if 'access_lock' not in globals():
        access_lock=(root.parent/'.linka-use.lock').open('a')
        try:
            fcntl.flock(access_lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
        except BlockingIOError:
            raise ValueError("close other LINKA windows first")

def exchange(a,b):
    libc=ctypes.CDLL(None,use_errno=True)
    if libc.renameat2(-100,os.fsencode(a),-100,os.fsencode(b),2):
        raise OSError(ctypes.get_errno(),"atomic exchange failed")

def restore(bad=None,chosen=None):
    offline()
    key=cipher()
    for path in copies():
        if chosen and chosen!=path.name:
            continue
        try:
            data=path.read_bytes()
            data=key.decrypt(data[:12],data[12:],b'linka-1')
            with zipfile.ZipFile(io.BytesIO(data)) as z:
                if 'linka.db' not in z.namelist() or not set(bad or []).issubset(z.namelist()) or z.testzip():
                    continue
                files={n:z.read(n) for n in z.namelist() if not bad or n in bad}
        except Exception:
            continue
        stage=Path(tempfile.mkdtemp(prefix='linka-recovery-',dir=root.parent))
        try:
            if bad:
                shutil.copytree(root,stage,dirs_exist_ok=True,symlinks=True)
            for n,data in files.items():
                if not n or '..' in Path(n).parts or Path(n).is_absolute():
                    raise ValueError("invalid backup entry")
                p=stage/n
                if n.endswith('.db'):
                    for suffix in ('-wal','-shm','-journal'):
                        Path(str(p)+suffix).unlink(missing_ok=True)
                atomic(p,data)
                if n.endswith('.db') and not check(p):
                    raise ValueError("invalid database")
            offline()
            if root.exists():
                exchange(root,stage)
                print('Previous data retained:',stage)
            else:
                os.rename(stage,root)
        except Exception:
            shutil.rmtree(stage,ignore_errors=True)
            raise
        print('Recovered',path.name,bad or 'all')
        return
    raise ValueError('no verified snapshot available')

def health():
    bad=[n for n in ('linka.db','mesh.db') if (root/n).exists() and not check(root/n)]
    if bad:
        restore(bad)
    else:
        print("SQLite OK")

def fetch(url,limit):
    with urllib.request.urlopen(url,timeout=30) as r:
        if not r.geturl().startswith('https://'):
            raise ValueError("insecure redirect")
        data=r.read(limit+1)
        if len(data)>limit:
            raise ValueError("oversize response")
        return data

def verify(path,expected):
    with tempfile.TemporaryDirectory(dir=vault) as test:
        env=dict(os.environ,HOME=test)
        actual=subprocess.check_output([path,'version'],env=env,timeout=15,text=True).strip()
        if actual!=expected:
            raise ValueError("version mismatch")
        subprocess.run([path,'access','list'],env=env,timeout=15,check=True,stdout=subprocess.DEVNULL)

def install(data,expected):
    if target.is_symlink():
        raise ValueError("refusing symlink")
    target.parent.mkdir(parents=True,exist_ok=True)
    with tempfile.TemporaryDirectory(dir=target.parent) as tmp:
        binary=Path(tmp)/'linka'
        atomic(binary,data,0o700)
        verify(binary,expected)
        if target.exists():
            if target.read_bytes()==data:
                print('Already installed',expected)
                return
            if (root/'linka.db').exists():
                snapshot()
            atomic(vault/'previous',target.read_bytes(),0o700)
        os.replace(binary,target)
        try:
            verify(target,expected)
        except Exception:
            if (vault/'previous').exists():
                atomic(target,(vault/'previous').read_bytes(),0o700)
            raise
        print('Installed',target,expected)

def unpack(data,new,digest):
    if hashlib.sha256(data).hexdigest()!=digest:
        raise ValueError('release digest mismatch')
    with tarfile.open(fileobj=io.BytesIO(data),mode='r:gz') as tf:
        member=tf.getmember('linka')
        if not member.isfile() or member.size>128<<20:
            raise ValueError('unexpected release file')
        install(tf.extractfile(member).read(),new)

def release(apply):
    pending=vault/'pending.json'
    if pending.exists():
        new,digest=json.loads(pending.read_text())
        print('Local',version,'Staged',new)
        if apply:
            if tuple(map(int,new.split('.'))) > tuple(map(int,version.split('.'))):
                unpack((vault/'pending.tar.gz').read_bytes(),new,digest)
            pending.unlink()
            (vault/'pending.tar.gz').unlink(missing_ok=True)
        return
    base='https://api.github.com/repos/aboolfazl-mhb/linka/releases/latest'
    meta=json.loads(fetch(base,2<<20))
    tag=meta['tag_name']
    if not re.fullmatch(r'v?\d+\.\d+\.\d+',tag) or meta.get('prerelease') or meta.get('draft'):
        raise ValueError('unexpected version')
    new=tag.lstrip('v')
    print('Local',version,'GitHub',new)
    if not apply or tuple(map(int,new.split('.'))) <= tuple(map(int,version.split('.'))):
        return
    arch={'x86_64':'amd64','aarch64':'arm64'}[platform.machine()]
    name=f'linka_{new}_linux_{arch}.tar.gz'
    asset=next((a for a in meta['assets'] if a['name']==name),None)
    if not asset or not re.fullmatch('sha256:[0-9a-f]{64}',asset.get('digest') or ''):
        raise ValueError('required Linux asset or GitHub SHA256 missing')
    data=fetch('https://github.com/aboolfazl-mhb/linka/releases/download/'+tag+'/'+name,128<<20)
    unpack(data,new,asset['digest'][7:])

def timer(kind,on):
    if kind not in ('backup','recover','update'):
        raise ValueError('choose backup, recover or update')
    name='linka-auto-'+kind
    def ctl(*args):
        subprocess.run(['systemctl','--user',*args],check=True)
    if not on:
        ctl('disable','--now',name+'.timer')
        return
    if not target.is_file():
        raise ValueError('install first')
    interval={'backup':'*-*-* 02:30:00','recover':'hourly','update':'*-*-* 04:30:00'}[kind]
    atomic(unit/(name+'.service'),f"""[Unit]
Description=LINKA {kind}
[Service]
Type=oneshot
UMask=0077
NoNewPrivileges=true
ExecStart="%h/.local/bin/linka" maintenance {kind}
""".encode())
    atomic(unit/(name+'.timer'),f"""[Unit]
Description=Automatic LINKA {kind}
[Timer]
OnCalendar={interval}
Persistent=true
RandomizedDelaySec=180
[Install]
WantedBy=timers.target
""".encode())
    ctl('daemon-reload')
    ctl('enable','--now',name+'.timer')

def main(args):
    if args==['backup']: snapshot()
    elif args==['recover']: health()
    elif args==['list']:
        for p in copies(): print(p.name,time.ctime(p.stat().st_mtime))
    elif len(args)==3 and args[0]=='restore' and args[2]=='--confirm': restore(chosen=args[1])
    elif args==['install']: install(running.read_bytes(),version)
    elif len(args)==4 and args[0]=='stage':
        data=Path(args[2]).read_bytes()
        if not re.fullmatch(r'[0-9]+[.][0-9]+[.][0-9]+',args[1]) or len(data)>128<<20 or hashlib.sha256(data).hexdigest()!=args[3]:
            raise ValueError('invalid version or SHA256')
        if tuple(map(int,args[1].split('.'))) <= tuple(map(int,version.split('.'))):
            raise ValueError('newer version required')
        atomic(vault/'pending.tar.gz',data)
        atomic(vault/'pending.json',json.dumps([args[1],args[3]]).encode())
        print('Staged',args[1])
    elif args==['check']: release(False)
    elif args==['update']: release(True)
    elif args==['rollback','--confirm']:
        atomic(target,(vault/'previous').read_bytes(),0o700)
        print('Restored previous binary')
    elif len(args)==2 and args[0] in ('enable','disable'): timer(args[1],args[0]=='enable')
    elif args==['status']:
        subprocess.run(['systemctl','--user','list-timers','linka-auto-*','--all'],check=True)
    else: raise ValueError("maintenance backup|list|recover|restore NAME --confirm|stage VERSION FILE SHA256|install|check|update|rollback --confirm|status|enable/disable backup/recover/update")

if __name__=='__main__':
    try: main(sys.argv[3:])
    except Exception as exc:
        print("Maintenance failed:",str(exc) or type(exc).__name__,file=sys.stderr)
        sys.exit(1)
