package config

import (
	"errors"
	"os"
)

const defaultListenAddr = ":8080"

var ErrDatabaseURLUnset = errors.New("DATABASE_URL is not set")

type Config struct {
	DatabaseURL string
	ListenAddr  string
}

func Load() (Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, ErrDatabaseURLUnset
	}
	listenAddr := os.Getenv("LISTEN_ADDR")
	if listenAddr == "" {
		listenAddr = defaultListenAddr
	}
	return Config{DatabaseURL: databaseURL, ListenAddr: listenAddr}, nil
}
