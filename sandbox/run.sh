#!/usr/bin/env bash
set -e

cd "$(dirname "$0")"
make -C .. build
mkdir -p ./logs ./data

# Stop existing sandbox processes
for pid in $(pgrep -x 'yama|yama-web'); do
    [[ /proc/$pid/cwd -ef . ]] || continue
    kill -TERM "$pid"
    timeout 20s tail --pid="$pid" -f /dev/null
done

# Start agents
nohup ../bin/yama -config config.yaml -metrics metrics.yaml </dev/null >/dev/null 2>&1 &
nohup ../bin/yama -config config_uat.yaml -metrics metrics.yaml </dev/null >/dev/null 2>&1 &

# Start dashboard
nohup ../bin/yama-web -config webui.yaml -graphs graphs.yaml </dev/null >>./logs/yama-web.log 2>&1 &
