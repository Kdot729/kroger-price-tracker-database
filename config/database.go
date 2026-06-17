package config

import (
	"github.com/joho/godotenv"

	coreModuleEnv "go-core-module/config/env"
)

type DatabaseConfig struct {
	DatabaseURL string
}

func LoadEnv() (DatabaseConfig, error) {
	_ = godotenv.Load()

	env := coreModuleEnv.OsEnv{}

	databaseUrl, err := coreModuleEnv.RequiredEnv(env, "DATABASE_URL")
	if err != nil {
		return DatabaseConfig{}, err
	}

	return DatabaseConfig{
		DatabaseURL: databaseUrl,
	}, nil
}
