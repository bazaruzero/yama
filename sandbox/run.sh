#!/usr/bin/env bash
#set -e

cd "$(dirname "$0")"
make -C .. build
mkdir -p ./logs ./data

# Stop all yama agents
pkill yama
sleep 3

# Start agents
nohup ../bin/yama -config config.yaml -metrics metrics.yaml </dev/null >/dev/null 2>&1 &
nohup ../bin/yama -config config_uat.yaml -metrics metrics.yaml </dev/null >/dev/null 2>&1 &

# Start dashboard
nohup ../bin/yama-web -config webui.yaml -graphs graphs.yaml </dev/null >/dev/null 2>&1 &
