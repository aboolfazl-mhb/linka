.PHONY: build test vet install clean

BINARY := linka
PKG := ./cmd/linka

build:
	go build -o $(BINARY) $(PKG)

vet:
	go vet ./...

test:
	go test -count=1 ./...

install: build
	install -m 755 $(BINARY) /usr/local/bin/$(BINARY)

clean:
	rm -f $(BINARY)
