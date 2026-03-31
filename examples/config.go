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
		log.Println("No .env file found, using default values or environment variables")
	}

	HOST = getEnv("EPP_HOST", "localhost")
	PORT = getEnv("EPP_PORT", "700")
	USERNAME = getEnv("EPP_USERNAME", "test")
	PASSWORD = getEnv("EPP_PASSWORD", "test")
	CERTPATH = getEnv("EPP_CERT_PATH", "ssl-certs/localhost.crt")
	KEYPATH = getEnv("EPP_KEY_PATH", "ssl-certs/localhost.key")
	INSECURE_SKIP_VERIFY = getEnvBool("EPP_INSECURE_SKIP_VERIFY", false)
	DEBUG = getEnvBool("EPP_DEBUG", false)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		boolValue, err := strconv.ParseBool(value)
		if err != nil {
			log.Printf("Warning: Invalid boolean value for %s, using default: %v", key, defaultValue)
			return defaultValue
		}
		return boolValue
	}
	return defaultValue
}
