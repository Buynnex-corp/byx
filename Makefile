APP := byx
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null)
COMMIT := $(shell git log -1 --format=%H 2>/dev/null)
SDK := github.com/cosmos/cosmos-sdk/version
LDFLAGS := -X $(SDK).Name=$(APP) -X $(SDK).AppName=$(APP)d -X $(SDK).Version=$(VERSION) -X $(SDK).Commit=$(COMMIT)

.PHONY: build install test-unit vet proto-gen

build:
	go build -mod=readonly -ldflags '$(LDFLAGS)' -o build/$(APP)d ./cmd/$(APP)d

install:
	go install -mod=readonly -ldflags '$(LDFLAGS)' ./cmd/$(APP)d

# The tests write node configuration under HOME, so they get a temporary one.
test-unit:
	@tmp=$$(mktemp -d); \
	GOPATH="$$(go env GOPATH)" GOMODCACHE="$$(go env GOMODCACHE)" GOCACHE="$$(go env GOCACHE)" HOME="$$tmp" \
	go test -mod=readonly -count=1 -timeout 30m ./...; status=$$?; \
	rm -rf "$$tmp"; exit $$status

vet:
	go vet -mod=readonly ./...

proto-gen:
	./scripts/proto_gen.sh
