#!/bin/sh
echo 'starting build...' 
set -e

FILE="$(pwd)/cascade"

if [[ -e "$FILE" ]]; then
    echo "removing build artifacts..."
    rm -rf ./cascade
fi

go build ./cmd/cascade
