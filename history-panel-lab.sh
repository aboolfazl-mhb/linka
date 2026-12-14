set -eu
bin=$PWD/linka
d=$(mktemp -d)
a=la$$; b=lb$$; r=lr$$; x=lx$$; y=ly$$
cleanup(){
 set +e
 for n in $a $b $x $y $r;do ip netns pids "$n" | xargs -r kill; done
 sleep .3
 for n in $a $b $x $y $r;do ip netns del "$n";done
 cat "$d"/*.log 2>/dev/null || true
 rm -rf -- "${d:?}"
}
trap cleanup EXIT
for n in $a $b $r $x $y;do ip netns add "$n";ip -n "$n" link set lo up;done
pair(){
 ip -n "$1" link add "$2" type veth peer name "$4" netns "$3"
 ip -n "$1" addr add "$5"/24 dev "$2"
 ip -n "$3" addr add "$6"/24 dev "$4"
 ip -n "$1" link set "$2" up;ip -n "$3" link set "$4" up
}
for i in 1 2;do
 n=$a;g=$x;if [ "$i" = 2 ];then n=$b;g=$y;fi
 pair "$n" lan "$g" inside 10.55.$i.2 10.55.$i.1
 pair "$g" outside "$r" wan$i 192.0.$i.2 192.0.$i.1
 ip -n "$n" route add default via 10.55.$i.1
 ip -n "$g" route add default via 192.0.$i.1
 ip netns exec "$g" sysctl -qw net.ipv4.ip_forward=1
 ip netns exec "$g" nft -f - <<'END'
table ip testnat {
 chain post { type nat hook postrouting priority srcnat; oifname outside masquerade; }
 chain forward { type filter hook forward priority 0; policy drop; ct state established,related accept; iifname inside tcp dport 44220 accept; }
}
END
done
ip -n $r addr add 198.51.100.10/32 dev lo
if ip netns exec $a ping -c1 -W1 10.55.2.2 >/dev/null;then exit 99;fi
echo 'direct blocked'
export HOME=$d/a
mkdir "$HOME"
l(){ "$bin" mesh "$@"; }
net=$(l create Test 10.96.77.0/24 | awk 'NR==1{print $1}')
m=$(l members "$net" add Owner | awk 'NR==2{print $1}')
u=$(l devices "$m" add First | awk 'NR==2{print $1}')
v=$(l devices "$m" add Second | awk 'NR==3{print $1}')
cp -r "$HOME" "$d/b"
ka=$(l tunnel key "$u")
kb=$(HOME=$d/b l tunnel key "$v")
l tunnel peer "$v" "$kb" -
HOME=$d/b l tunnel peer "$u" "$ka" -
export r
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
r=start(os.environ['r'],d+'/r')
h=start(a,d+'/a')
g=start(b,d+'/b')
time.sleep(.65)
out=send(r,'M','Y',E,'198.51.100.10:44220',E,'')
assert b'linka://relay/' not in out and b'private ticket' in out
def getTicket(n):
 raw=send(r,n)
 text=re.sub(rb'\x1b\[[0-9;?]*[a-zA-Z]',b'',raw)
 idx=text.find(b'linka://relay/')
 assert idx>=0,'no ticket displayed'
 t=b"".join(text[idx:].splitlines()[:2]).decode()
 p=re.match(r'linka://relay/198.51.100.10:44220/[0-9a-f]{64}/[a-zA-Z0-9_-]{43}',t)
 assert p,'bad ticket format'
 send(r,n)
 return p.group()
one=getTicket('1')
two=getTicket('2')
assert one!=two
print('ticket masking and reveal OK')
def connect(fd,ticket,move):
 out=send(fd,'M',E,E,move,'T','V',E,chr(27)+'[200~'+ticket[:94]+'\n'+ticket[94:]+chr(27)+'[201~',E,delay=.075)
 assert ticket.encode() not in out and b'Relay ticket' in out,'ticket prompt missing'
connect(h,one,'j')
connect(g,two,'')
time.sleep(.8)
sp.check_call(['ip','netns','exec',a,'ping','-c1','-W1','10.96.77.2'])
out=send(h,chr(27),chr(27),chr(27),'H','')
assert b'Interfaces UP 1/1' in out,'health interface mismatch'
time.sleep(1.2)
out=send(h,'')
assert b'KiB/s' in out,'no rate'
print('health and live counters OK')
send(r,'D',delay=.55)
for n in (a,b):
 assert not sp.check_output(['ip','-n',n,'-o','link','show','type','wireguard'])
print('panel shutdown OK')
out=send(h,chr(27),'B','')
assert b'History' in out and b'Relay down' in out and b'Relay up' in out,'history display missing'
out=send(h,'p','')
assert b'No activity recorded' in out
out=send(h,'t','')
assert b'Relay down' in out
out=send(h,chr(27),'n','')
assert b'Relay down' in out and b'Notifications' in out,'notification missing'
print('History, date navigation, alerts OK')
send(h,chr(27))
for fd in (h,g,r):send(fd,'q')
PY
