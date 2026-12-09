.PHONY: build install test clean

BINARY ?= mp
LDFLAGS ?=
VERSION_LDFLAGS ?=

build:
	go build -ldflags "$(LDFLAGS) $(VERSION_LDFLAGS)" -o bin/mp ./cmd/ap
	ln -sfn mp bin/ap

install:
	go install ./cmd/ap
	ln -sfn ap "$$(go env GOPATH)/bin/mp"

test:
	go test ./...

clean:
	rm -rf bin out

cross-linux:
	GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS) $(VERSION_LDFLAGS)" -o out/linux/ap-amd64 ./cmd/ap
	GOOS=linux GOARCH=arm64 go build -ldflags "$(LDFLAGS) $(VERSION_LDFLAGS)" -o out/linux/ap-arm64 ./cmd/ap

cross-darwin:
	GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS) $(VERSION_LDFLAGS)" -o out/darwin/ap-amd64 ./cmd/ap
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS) $(VERSION_LDFLAGS)" -o out/darwin/ap-arm64 ./cmd/ap

cross-windows:
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS) $(VERSION_LDFLAGS)" -o out/windows/ap-amd64.exe ./cmd/ap

cross: cross-linux cross-darwin cross-windows
