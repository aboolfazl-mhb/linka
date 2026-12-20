set -eu
bin="$PWD/linka"
d=$(mktemp -d)
echo "$d"
a=la$$
b=lb$$
ip netns add $a
cleanup(){ set +e; for n in $a $b;do ip netns pids $n | xargs -r kill; done; sleep .2; cat "$d"/*.log 2>/dev/null || true; ip netns del $a; ip netns del $b; rm -rf -- "${d:?}"; }
trap cleanup EXIT
ip netns add $b
ip link add va$$ type veth peer name vb$$
ip link set va$$ netns $a
ip link set vb$$ netns $b
for k in a b; do
n=l$k$$
i=1; if [ "$k" = b ];then i=2;fi
ip -n $n link set lo up
ip -n $n addr add 192.0.2.$i/24 dev v$k$$
ip -n $n link set v$k$$ up
done
export HOME=$d/a
mkdir "$HOME"
l(){ "$bin" mesh "$@"; }
net=$(l create Test 10.96.77.0/24 | awk 'NR==1{print $1}')
m=$(l members "$net" add Owner | awk 'NR==2{print $1}')
x=$(l devices "$m" add First | awk 'NR==2{print $1}')
y=$(l devices "$m" add Second | awk 'NR==3{print $1}')
export a b bin d
python3 - <<'PY'
import os,pty,subprocess as sp,time,select,fcntl,termios,struct,re
a,b,exe,d=[os.environ[k] for k in 'a b bin d'.split()]
def start(n,home):
 pid,fd=pty.fork()
 if pid==0:
  os.environ['TERM']='xterm-256color'
  os.environ['HOME']=home
  fcntl.ioctl(0,termios.TIOCSWINSZ,struct.pack("HHHH",26,96,0,0))
  os.execvp('ip',['ip','netns','exec',n,exe])
 return fd
def send(fd,*keys,delay=.1):
 buf=b''
 for k in keys:
  if k:os.write(fd,k.encode())
  time.sleep(delay)
  while select.select([fd],[],[],.01)[0]:
   try:buf+=os.read(fd,65000)
   except OSError:break
 return buf
E=chr(13)
h=start(a,d+'/a')
g=start(b,d+'/guest')
time.sleep(.65)
send(h,'M',E,E,'T','G',E,E)
time.sleep(.35)
r=send(h,chr(27),'j','T','I','192.0.2.1',E,'')
link=re.search(rb'linka://join/[A-Za-z0-9_:/.-]+',r)
assert link,'host invitation missing'
print('invitation displayed',flush=True)
link=link.group().decode()
out=send(g,'M','J',chr(27)+'[200~'+link+chr(27)+'[201~',E)
assert link.encode() not in out
time.sleep(2.2)
out+=send(g,'r')
assert b'Interface UP' in out,repr(out[-260:])
sp.check_call(['ip','netns','exec',b,'ping','-c1','-W2','10.96.77.1'])
time.sleep(2.2)
out=send(h,'r')
assert b'Last handshake:' in out,repr(out[-250:])
print('masked join and peer handshake OK')
send(h,'q')
send(g,'q')
PY
