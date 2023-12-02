package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	DatabaseURL     string
	PriceCheckEvery time.Duration
	WorkerCount     int
	CoinGeckoURL    string
}

func Load() Config {
	workerCount := 10
	if v := os.Getenv("WORKER_COUNT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			workerCount = n
		}
	}

	checkEvery := time.Minute
	if v := os.Getenv("PRICE_CHECK_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			checkEvery = d
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost user=postgres password=postgres dbname=price_tracker port=5432 sslmode=disable"
	}

	coingeckoURL := os.Getenv("COINGECKO_URL")
	if coingeckoURL == "" {
		coingeckoURL = "https://api.coingecko.com/api/v3/simple/price"
	}

	return Config{
		Port:            port,
		DatabaseURL:     dbURL,
		PriceCheckEvery: checkEvery,
		WorkerCount:     workerCount,
		CoinGeckoURL:    coingeckoURL,
	}
}
