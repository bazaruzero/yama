#!/bin/bash

#rm -rf ./logs ./data
cd ../ && make build && cd ./sandbox
mkdir -p ./logs ./data
pkill yama && sleep 2
nohup ../bin/yama -config config.yaml -metrics metrics.yaml >> ./logs/yama.log 2>&1 </dev/null &
nohup ../bin/yama -config config_uat.yaml -metrics metrics.yaml >> ./logs/yama2.log 2>&1 </dev/null &
nohup ../bin/yama-web -config webui.yaml -graphs graphs.yaml >> ./logs/yama-web.log 2>&1 </dev/null &
