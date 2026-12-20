#!/bin/bash
set -eu
sleep 45 &
child=$!
trap 'kill -TERM "$child" 2>/dev/null || true; wait "$child" || true; exit 0' TERM INT
misses=0
while kill -0 "$child" 2>/dev/null; do
  sleep 0.1 &
  wait $!
  if /usr/bin/ss -H -ltn 'sport = :27987' | /usr/bin/grep -qF '127.0.0.1:27987'; then
    misses=0
  else
    misses=$((misses+1))
    if (( misses >= 4 )); then
      kill -TERM "$child" 2>/dev/null || true
      break
    fi
  fi
done
wait "$child"
