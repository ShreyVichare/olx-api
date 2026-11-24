.PHONY: build run

build:
	@go build -o bin/main.exe main.go

run: build
	@./bin/main.exe