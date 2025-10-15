package examples

const HOST string = "epp-sandbox.pandi.id"
const PORT string = "700"
const USERNAME string = "test"
const PASSWORD string = "password"
const CERTPATH string = "ssl-certs/localhost.crt"
const KEYPATH string = "ssl-certs/localhost.key"

// Set to true to skip server certificate verification (for development/testing with self-signed certs)
const INSECURE_SKIP_VERIFY bool = true
