.PHONY: check build integration
check:
	python3 -B tests/handshake.py
	PYTHONPATH=assets python3 -B tests/probe_test.py
	bash -n tests/qualification.sh
	bash -n tests/restart.sh
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test -race -count=1 ./...
	CGO_ENABLED=0 go build ./...
build:
	CGO_ENABLED=0 go build -o bin/7orchbridge ./cmd/7orchbridge
integration: build
	tests/qualification.sh
