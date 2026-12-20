#!/bin/sh

set -e

echo "build:"
go build -v ./...

# echo "test:"
# go test -v ./...

echo "vet:"
go vet ./...
