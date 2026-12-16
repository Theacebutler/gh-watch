BINARY := gh-watch-runs

.PHONY: build clean test fmt vet tidy

build:
	go build -o $(BINARY) .

clean:
	rm -f $(BINARY)
	rm -rf dist/

test:
	go test ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy
