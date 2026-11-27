.PHONY: build test vet vectors clean

build:
	go build -trimpath -ldflags "-s -w" -o bin/attest ./cmd/attest

test:
	go test ./...

vet:
	go vet ./...

vectors:
	go run ./cmd/attest vectors

clean:
	rm -rf bin
