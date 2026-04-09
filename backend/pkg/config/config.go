package config

import (
	"os"
	"path/filepath"
	"strconv"
)

type Config struct {
	HTTPAddr     string
	StorageDir   string
	DatabaseURL  string
	MigrationDir string
	PostgresHost string
	PostgresPort int
}

func Load() Config {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	storageDir := os.Getenv("STORAGE_DIR")
	if storageDir == "" {
		storageDir = "./data/ingest"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://wavecode:wavecode123@127.0.0.1:5432/wavecode?sslmode=disable"
	}

	migrationDir := os.Getenv("MIGRATION_DIR")
	if migrationDir == "" {
		migrationDir = filepath.Clean("./migrations")
	}

	postgresHost := os.Getenv("POSTGRES_HOST")
	if postgresHost == "" {
		postgresHost = "127.0.0.1"
	}

	postgresPort := 5432
	if value := os.Getenv("POSTGRES_PORT"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			postgresPort = parsed
		}
	}

	return Config{
		HTTPAddr:     addr,
		StorageDir:   storageDir,
		DatabaseURL:  databaseURL,
		MigrationDir: migrationDir,
		PostgresHost: postgresHost,
		PostgresPort: postgresPort,
	}
}
