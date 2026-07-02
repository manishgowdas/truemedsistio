#!/usr/bin/env bash
# Generates Go stubs (proto/hello.pb.go and proto/hello_grpc.pb.go)
# from the shared ../proto/hello.proto definition.
#
# Prerequisites (one-time):
#   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
#   (make sure $(go env GOPATH)/bin is on your PATH)
#   protoc must also be installed (apt install -y protobuf-compiler / brew install protobuf)

set -e

mkdir -p proto

protoc \
  --go_out=proto --go_opt=paths=source_relative \
  --go-grpc_out=proto --go-grpc_opt=paths=source_relative \
  -I ../proto \
  ../proto/hello.proto

echo "Generated Go stubs in ./proto"
