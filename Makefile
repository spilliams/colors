build:
	go build -o ./bin/colors ./src/cmd/colors/*.go
.PHONY: build

test:
	go test ./...
.PHONY: test
