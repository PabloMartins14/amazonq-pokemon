#!/bin/bash

set -e

echo "Building Pokemon Game..."

mkdir -p bin
go build -o bin/pokemon-game cmd/main.go

echo "Build completed!"