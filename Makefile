.PHONY: build run clean

build:
	go build -o go-tasker main.go

run: build
	./go-tasker

clean:
	rm -f go-tasker go-tasker.exe

test:
	go test ./...
