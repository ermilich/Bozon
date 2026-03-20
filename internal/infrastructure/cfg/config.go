package cfg

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	JWTSecret   []byte
	DatabaseURL string
	StoreType   string
}

var localConfig *Config

func Load() *Config {
	if localConfig != nil {
		return localConfig
	}

	_ = godotenv.Load()

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET environment variable is not set")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	storeType := os.Getenv("STORE_TYPE")
	if storeType == "" {
		log.Fatal("STORE_TYPE environment variable is not set")
	}

	localConfig = &Config{
		JWTSecret:   []byte(secret),
		DatabaseURL: databaseURL,
		StoreType:   storeType,
	}

	return localConfig
}
