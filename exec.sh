#!/usr/bin/env bash

if [ $# -eq 0 ]; then
    echo "please enter file name"
    exit
fi

filename="$1"

cd ./build/ && go build ../"$filename.go" && ./"$filename"
