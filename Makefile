.PHONY: gen lint build test

# Regenerate Go bindings from scannerpb/scanner.proto.
# Requires buf + protoc-gen-go + protoc-gen-go-grpc on PATH.
gen:
	buf generate

lint:
	buf lint

build:
	go build ./...

test:
	go test ./...
