.PHONY: test test-race vet fmt tidy lint vuln bench certs eppctl ci validate-xml

test:            ## Unit tests (offline; uses an in-process fake EPP server)
	go test ./...

test-race:       ## Unit tests with the race detector
	go test -race -count=1 ./...

vet:
	go vet ./...

lint:            ## golangci-lint (errcheck, staticcheck, unused, ...)
	golangci-lint run --timeout 5m ./...

vuln:            ## govulncheck against the Go vulnerability database
	govulncheck ./...

validate-xml:    ## Validate every template and fixture against the IANA XSDs (needs xmllint)
	@fail=0; for f in $$(find xml test/testdata/golden -name '*.xml' | sort); do \
	  xmllint --noout --nonet --schema test/testdata/xsd/all.xsd $$f >/dev/null 2>&1 || { echo "FAIL $$f"; fail=1; }; done; \
	  test $$fail -eq 0 && echo "all XML templates validate"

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

ci: vet test-race validate-xml  ## What to run before tagging a release
	test -z "$$(gofmt -l .)"
	go mod tidy -diff
	go build ./examples/...
