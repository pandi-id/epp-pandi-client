.PHONY: test test-race vet fmt tidy lint bench certs eppctl ci

test:            ## Unit tests (offline; uses an in-process fake EPP server)
	go test ./...

test-race:       ## Unit tests with the race detector
	go test -race -count=1 ./...

vet:
	go vet ./...

fmt:
	gofmt -w epp frames examples test

tidy:
	go mod tidy

bench:
	go test -bench=. -benchmem ./epp/

certs:           ## Self-signed certs for local testing (ssl-certs/)
	bash ssl-generator.sh

eppctl:          ## Build the per-command CLI into ./bin/eppctl
	mkdir -p bin && go build -o bin/eppctl ./examples/cmd/eppctl

ci: vet test-race       ## What to run before tagging a release
	test -z "$$(gofmt -l .)"
	go mod tidy -diff
	go build ./examples/...
