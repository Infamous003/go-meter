package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT int
	HOST string

	ADMIN_API_KEY string
}

func GetConfig() (Config, error) {
	godotenv.Load(".env") // can ignore errors, in prod you have env vars set anyway

	port, err := getIntEnv("PORT")
	if err != nil {
		return Config{}, fmt.Errorf("error reading PORT: %w", err)
	}

	host := os.Getenv("HOST")
	if host == "" {
		host = "localhost"
	}

	adminAPIKey := os.Getenv("ADMIN_API_KEY")
	if adminAPIKey == "" {
		return Config{}, fmt.Errorf("env variable ADMIN_API_KEY is required")
	}

	return Config{
		PORT: port,
		HOST: host,

		ADMIN_API_KEY: adminAPIKey,
	}, nil
}

func getIntEnv(key string) (int, error) {
	val := os.Getenv(key)
	if val == "" {
		return 0, fmt.Errorf("%s is required", key)
	}
	return strconv.Atoi(val)
}
