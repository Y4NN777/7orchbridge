.PHONY: check build integration
check:
	python3 -B tests/handshake.py
	python3 -B tests/context.py
	python3 -B tests/capture.py
	PYTHONPATH=assets python3 -B tests/capture_probe.py
	PYTHONPATH=assets python3 -B tests/delegate_probe.py
	PYTHONPATH=assets python3 -B tests/probe_test.py
	PYTHONPATH=assets python3 -B tests/context_probe.py
	PYTHONPATH=assets python3 -B tests/settings_test.py
	bash -n tests/qualification.sh
	bash -n tests/restart.sh
	bash -n tests/configuration.sh
	bash -n tests/session.sh
	bash -n tests/browser.sh
	bash -n tests/message-auth.sh
	bash -n scripts/notices.sh
	bash -n scripts/cache-tokenizer.sh
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test -race -count=1 ./...
	CGO_ENABLED=0 go build ./...
build:
	CGO_ENABLED=0 go build -o bin/7orchbridge ./cmd/7orchbridge
integration: build
	tests/qualification.sh

.PHONY: package
package:
	mkdir -p bin/linux-amd64
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o bin/linux-amd64/7orchbridge ./cmd/7orchbridge
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 scripts/notices.sh >bin/linux-amd64/THIRD_PARTY_NOTICES
	cp assets/configs/release.json assets/schemas/discovery-v1.json README.md NOTICE bin/linux-amd64/
	cd bin/linux-amd64 && sha256sum 7orchbridge release.json discovery-v1.json README.md NOTICE THIRD_PARTY_NOTICES > SHA256SUMS && sha256sum -c SHA256SUMS
	tar -czf bin/7orchbridge-linux-amd64.tar.gz -C bin/linux-amd64 7orchbridge release.json discovery-v1.json README.md NOTICE THIRD_PARTY_NOTICES SHA256SUMS
