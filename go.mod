module github.com/pandi-id/epp-pandi-client/v2

go 1.23.0

require (
	github.com/joho/godotenv v1.5.1
	github.com/stretchr/testify v1.8.1
	go.uber.org/zap v1.27.1
	golang.org/x/time v0.12.0
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	go.uber.org/multierr v1.10.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

// v2.0.3 declares the github.com/teknispandi module path and cannot be
// fetched from github.com/pandi-id; use v2.0.4 or newer.
retract v2.0.3

// v2.0.0 and v2.0.1 emitted schema-invalid XML for contact transfer, RGP
// restore reports and <login> without extensions; use v2.0.2 or newer.
retract [v2.0.0, v2.0.1]
