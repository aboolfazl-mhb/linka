set -eu
bin="$PWD/linka"
d=$(mktemp -d)
echo "$d"
a=la$$
b=lb$$
ip netns add $a
cleanup(){ set +e; for n in $a $b;do ip netns pids $n | xargs -r kill; done; sleep .2; cat "$d"/*.log; ip netns del $a; ip netns del $b; rm -rf -- "${d:?}"; }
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
l tunnel key "$x" >/dev/null
l access "$m" icmp,tcp:43210
ip netns exec $a "$bin" mesh tunnel run "$x" 51828 >"$d/a.log" 2>&1 &
pa=$!
ip netns exec $a "$bin" mesh invite "$x" "$y" 192.0.2.1:51828 >"$d/invite" &
inv=$!
sleep .5
sed -n '2p' "$d/invite" >"$d/code"
test -s "$d/code"
sed "s@/[^/]*\$@/AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA@" "$d/code" | HOME=$d/c ip netns exec $b "$bin" mesh join >/dev/null 2>&1 && exit 10 || true
HOME=$d/b ip netns exec $b "$bin" mesh join <"$d/code" >"$d/b.log" 2>&1 &
pb=$!
sleep 2.2
if kill -0 "$inv" 2>/dev/null;then exit 55;fi
wait "$inv"
if HOME=$d/c ip netns exec $b "$bin" mesh join <"$d/code" >/dev/null 2>&1;then exit 8;fi
echo 'replay refused'
ip netns exec $b ping -c1 -W2 10.96.77.1
ip netns exec $a python3 -c 'import socket,time
s=[]
for port in [43210,43211]:
 a=socket.socket();a.bind(("10.96.77.1",port));a.listen();s.append(a)
time.sleep(15)' &
sleep .25
probe(){ ip netns exec $b python3 -c 'import socket,sys;s=socket.socket();s.settimeout(.6);ok=s.connect_ex(("10.96.77.1",int(sys.argv[1])))==0;print(sys.argv[1],ok);assert ok==(sys.argv[2]=="yes")' "$1" "$2"; }
probe 43210 yes
probe 43211 no
l access "$m" tcp:43211
sleep 1.3
probe 43210 no
probe 43211 yes
if ip netns exec $b ping -c1 -W1 10.96.77.1 >/dev/null;then exit 9;fi
kill -TERM "$pa" "$pb"
wait "$pa"; wait "$pb"
for n in "$a" "$b";do test -z "$(ip -n "$n" -o link show type wireguard)";test -z "$(ip netns exec "$n" nft list tables)";done
echo 'policy change, cleanup OK'
