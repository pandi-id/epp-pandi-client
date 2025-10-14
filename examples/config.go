package examples

const HOST string = "localhost"
const PORT string = "700"
const USERNAME string = "test"
const PASSWORD string = "password"
const CERTPATH string = "test/public_2025.pem"
const KEYPATH string = "test/private_2025.pem"

// Set to true to skip server certificate verification (for development/testing with self-signed certs)
const INSECURE_SKIP_VERIFY bool = true
