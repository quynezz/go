#!/usr/bin/env bash

if [ $# -eq 0 ]; then
    echo "please enter chapter and file name"
    exit
fi

chapter="$1"
filename="$2"

cd ./build/ && go build ../"ch$chapter/$filename.go" && ./"$filename"
