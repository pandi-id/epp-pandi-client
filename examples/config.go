package examples

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	HOST                 string
	PORT                 string
	USERNAME             string
	PASSWORD             string
	CERTPATH             string
	KEYPATH              string
	INSECURE_SKIP_VERIFY bool
	DEBUG                bool
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment")
	}

	HOST                 = getEnv("EPP_HOST", "localhost")
	PORT                 = getEnv("EPP_PORT", "700")
	USERNAME             = getEnv("EPP_USERNAME", "test")
	PASSWORD             = getEnv("EPP_PASSWORD", "test")
	CERTPATH             = getEnv("EPP_CERT_PATH", "ssl-certs/localhost.crt")
	KEYPATH              = getEnv("EPP_KEY_PATH", "ssl-certs/localhost.key")
	INSECURE_SKIP_VERIFY = getEnvBool("EPP_INSECURE_SKIP_VERIFY", false)
	DEBUG                = getEnvBool("EPP_DEBUG", false)
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		log.Printf("warning: invalid bool for %s, using default %v", key, defaultValue)
		return defaultValue
	}
	return b
}
