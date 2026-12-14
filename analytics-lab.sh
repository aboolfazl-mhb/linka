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
cp -r "$HOME" "$d/b"
ka=$(l tunnel key "$x")
kb=$(HOME=$d/b l tunnel key "$y")
l tunnel peer "$y" "$kb" -
l budget "$net" 40KiB
HOME=$d/b l tunnel peer "$x" "$ka" 192.0.2.1:51828
ip netns exec $a "$bin" mesh tunnel run "$x" 51828 >"$d/a.log" 2>&1 &
pa=$!
sleep .4
HOME=$d/b ip netns exec $b "$bin" mesh tunnel run "$y" 51828 >"$d/b.log" 2>&1 &
pb=$!
sleep .5

ip netns exec $b ping -c2 -W2 10.96.77.1
ip netns exec $a ping -c1 -W2 10.96.77.2
ip netns exec $a python3 -c 'import socket;s=socket.socket();s.bind(("10.96.77.1",43210));s.listen();s.settimeout(4);c,_=s.accept();c.sendall(b"Linka"*8192);c.close()' &
server=$!
sleep .2
ip netns exec $b python3 -c 'import socket;s=socket.create_connection(("10.96.77.1",43210),3);assert s.makefile("rb").read()==b"Linka"*8192;print("TCP 40960 bytes OK")'
wait $server
sleep 1.2
l devices "$m" disable "$y" >/dev/null
sleep 1.2
if ip netns exec $b ping -c1 -W1 10.96.77.1 >/dev/null;then exit 9;fi
echo 'device blocked'
l devices "$m" enable "$y" >/dev/null
sleep 1.2
ip netns exec $b ping -c1 -W8 10.96.77.1
for ns in $a $b;do
ip netns exec "$ns" sh -c 'cat /sys/class/net/lk*/statistics/tx_bytes /sys/class/net/lk*/statistics/rx_bytes' >>"$d/counts"
done
l members "$net" disable "$m" >/dev/null
sleep 1.2
test -z "$(ip -n $a -o link show type wireguard)"
kill -TERM $pb
wait $pb
test -z "$(ip -n $b -o link show type wireguard)"
echo 'local disable and teardown OK'
wait "$pa" || true
l history "$net"
l history "$net" --json | python3 -c 'import json,sys;r=json.load(sys.stdin);assert r["TX"]>=40960 and r["RX"]>0 and r["Starts"]==1;assert {"Direct up","Direct down","Handshake recent","Peer removed"}<={e["Kind"] for e in r["Events"]}'
HOME=$d/b l history "$net" --json | python3 -c 'import json,sys;r=json.load(sys.stdin);assert r["RX"]>=40960 and r["TX"]>0;print("guest RX",r["RX"])'
l budget "$net"
l usage "$net" week --csv >"$d/test.csv"
l usage "$net" month --json >"$d/test.json"
l history "$net" --json >"$d/events.json"
python3 - "$d" <<'PY'
import sys,json,csv
p=sys.argv[1]
a=json.load(open(p+'/test.json'))
b=list(csv.DictReader(open(p+'/test.csv')))
assert a['TX']==int(b[-1]['tx_bytes'])>=40960
assert [e['Kind'] for e in json.load(open(p+'/events.json'))['Events']].count('Budget 100%')==1
print("CSV, JSON, 100% alert OK")
PY

l usage "$net" month --devices-csv >"$d/local.csv"
HOME=$d/b l usage "$net" month --devices-csv >"$d/peer.csv"
python3 - "$d" <<'PY'
import sys,json,csv
p=sys.argv[1]
a=json.load(open(p+'/test.json'))
b=list(csv.DictReader(open(p+'/local.csv')))
c=list(csv.DictReader(open(p+'/peer.csv')))
print('TX RX',[(d['tx_bytes'],d['rx_bytes'],d['name']) for d in b+c],a['TX'],a['RX'])
assert len(b)==len(c)==1
assert b[0]['name']=='First' and c[0]['name']=='Second'
assert int(b[0]['tx_bytes'])==a['TX']==int(c[0]['rx_bytes'])
assert int(b[0]['rx_bytes'])==a['RX']
assert list(map(int,open(p+'/counts')))==[int(d[k]) for d in b+c for k in ('tx_bytes','rx_bytes')]
assert float(b[0]['percent'])==100
print('device totals matched Linux',a['TX'],a['RX'])
PY
