
# GOOS=linux GOARCH=amd64

build:
	rm -rf bin/
	mkdir bin/
	go build -o ./bin/tasko ./cmd
	go build -o ./bin/websvr ./web

test:
	got test