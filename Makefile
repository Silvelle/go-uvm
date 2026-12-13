.PHONY: build run test

ARGS ?= -in tests/spec.uvm -out build/spec.bin -test

build:
	mkdir -p build
	go build -o build/assembler ./src

run: build
	./build/assembler $(ARGS)

test:
	go test ./...
