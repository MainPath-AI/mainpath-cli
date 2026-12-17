.PHONY: build install test clean

LDFLAGS ?=
VERSION_LDFLAGS ?=

build:
	go build -ldflags "$(LDFLAGS) $(VERSION_LDFLAGS)" -o bin/mainpath ./cmd/ap
	ln -sfn mainpath bin/mp
	ln -sfn mainpath bin/ap

install:
	bin_dir="$$(go env GOBIN)"; : "$${bin_dir:=$$(go env GOPATH)/bin}"; \
		go build -ldflags "$(LDFLAGS) $(VERSION_LDFLAGS)" -o "$$bin_dir/mainpath" ./cmd/ap && \
		ln -sfn mainpath "$$bin_dir/mp" && ln -sfn mainpath "$$bin_dir/ap"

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
