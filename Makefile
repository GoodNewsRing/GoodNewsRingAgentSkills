.PHONY: build run clean vet

build:
	go build -o mcp-server ./cmd/mcp-server

run:
	./mcp-server

clean:
	rm -f mcp-server

vet:
	go vet ./...