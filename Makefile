LOCAL_BIN:=$(CURDIR)/bin
PATH:=$(PATH):$(PWD)/bin

.PHONY: bin-deps
bin-deps:
	$(info bin)
	mkdir -p $(LOCAL_BIN) 
	GOBIN=$(LOCAL_BIN) go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	GOBIN=$(LOCAL_BIN) go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	GOBIN=$(LOCAL_BIN) go install github.com/easyp-tech/easyp/cmd/easyp@latest
	

.PHONY: generate
generate:
	@$(LOCAL_BIN)/easyp generate