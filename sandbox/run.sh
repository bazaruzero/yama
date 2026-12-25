#!/usr/bin/env bash

cd "$(dirname "$0")"
make -C .. build
pkill yama && sleep 3
chmod -R 700 configs
nohup ../bin/yama -config ./configs/config.yaml -metrics ./configs/metrics.yaml </dev/null >/dev/null 2>&1 &
nohup ../bin/yama-web -config ./configs/webui.yaml -graphs ./configs/graphs.yaml </dev/null >/dev/null 2>&1 &