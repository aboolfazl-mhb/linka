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
HOME=$d/r ip netns exec $r "$bin" mesh relay 198.51.100.10:44220 >"$d/pass" &
pr=$!
sleep .3
sed -n '1p' "$d/pass" >"$d/one"
sed -n '2p' "$d/pass" >"$d/two"
ip netns exec $a "$bin" mesh via "$u" "$v" 51828 <"$d/one" >"$d/a.log" 2>&1 &
pa=$!
sleep .3
if HOME=$d/b ip netns exec $b timeout 2 "$bin" mesh via "$v" "$u" 51828 <"$d/one" >/dev/null 2>&1;then exit 90;fi
echo 'duplicate ticket rejected' 
HOME=$d/b ip netns exec $b "$bin" mesh via "$v" "$u" 51828 <"$d/two" >"$d/b.log" 2>&1 &
pb=$!
sleep 1
ip netns exec $a ping -c1 -W7 10.96.77.2
ip netns exec $b ping -c1 -W2 10.96.77.1
ip netns exec $a python3 -c 'import socket;s=socket.socket();s.bind(("10.96.77.1",43210));s.listen();s.settimeout(4);c,_=s.accept();c.sendall(b"Linka"*65536);c.close()' &
server=$!
sleep .25
ip netns exec $b python3 -c 'import socket;s=socket.create_connection(("10.96.77.1",43210),4);assert s.makefile("rb").read()==b"Linka"*65536;print("TCP 327680 bytes verified")'
wait $server
kill "$pr" 
sleep 1
for n in $a $b;do test -z "$(ip -n "$n" -o link show type wireguard)";test -z "$(ip netns exec "$n" nft list tables)";done
echo 'relay shutdown cleanup OK'
