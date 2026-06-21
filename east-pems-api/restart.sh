#!/bin/bash
echo "go build"
go mod tidy
go build -tags sqlite3 -o east-pems main.go
chmod +x ./east-pems
echo "kill east-pems service"
killall east-pems
nohup ./east-pems server -c=config/settings.dev.yml >> access.log 2>&1 &
echo "run east-pems success"
ps -aux | grep east-pems
