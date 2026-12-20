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
cp -r "$HOME" "$d/b"
kb=$(HOME=$d/b l tunnel key "$y")
export kb a b x y bin d m
python3 - <<'PY'
import os,pty,subprocess as sp,time,select,fcntl,termios,struct,re
a,b,x,y,exe,d,kb=[os.environ[k] for k in 'a b x y bin d kb'.split()]
pid,fd=pty.fork()
if pid==0:
 os.environ['TERM']='xterm-256color'
 fcntl.ioctl(0,termios.TIOCSWINSZ,struct.pack("HHHH",26,96,0,0))
 os.execvp('ip',['ip','netns','exec',a,exe])
buf=b''
def send(k='',delay=.12):
 global buf
 if k:os.write(fd,k.encode())
 time.sleep(delay)
 while select.select([fd],[],[],.02)[0]:
  try:buf+=os.read(fd,65000)
  except OSError:break
def keys(*ks):
 for k in ks:send(k)
E=chr(13)
send('',.6)
keys('M',E,'L',chr(127),chr(127),chr(127),'icmp',E,E,'T','G')
assert sp.check_output([exe,'mesh','access',os.environ['m']]).strip()==b'icmp'
assert b'Public key' in buf,repr(buf[-250:])
ka=sp.check_output([exe,'mesh','tunnel','key',x]).decode().strip()
assert ka.encode() in buf
keys(chr(27),'j','T','P',kb,E,'-',E)
assert kb.encode() in buf,repr(buf[-240:])
keys(chr(27),'k','T',E,E)
send('',.5)
print('panel started',b'Interface UP' in buf,flush=True)
env=dict(os.environ,HOME=d+'/b')
sp.check_call([exe,'mesh','tunnel','peer',x,ka,'192.0.2.1:51828'],env=env)
p=sp.Popen(['ip','netns','exec',b,exe,'mesh','tunnel','run',y,'51828'],env=env)
time.sleep(.4)
sp.check_call(['ip','netns','exec',b,'ping','-c1','-W2','10.96.77.1'])
send('r',.35)
assert re.search(rb'RX [1-9][0-9]* B',buf),re.findall(rb'Interface .{1,62}',buf)[-3:]
send('D',.6)
assert not sp.check_output(['ip','-n',a,'-o','link','show','type','wireguard'])
keys(chr(27),'j','t','f','FORGET',E)
assert b'Unconfigured' in buf
send('q')
p.terminate();p.wait()
print("panel public keys, peer, start, ping, counters and stop OK")
PY
