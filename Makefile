.PHONY: generate deps

# Generate protobuf and connectrpc code
generate:
	buf generate

# Install dependencies
deps:
	go install github.com/bufbuild/buf/cmd/buf@latest
	go install connectrpc.com/connect/cmd/protoc-gen-connect-go@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@echo "Make sure protoc-gen-go and protoc-gen-connect-go are in your PATH"

run:
	go run main.go