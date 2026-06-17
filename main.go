package main

import (
	"database/sql"
	"log"

	krogerPriceTrackerConfig "kroger-price-tracker-database/config"
	krogerPriceTrackerDatabase "kroger-price-tracker-database/database"
)

func main() {
	databaseConfig, err := krogerPriceTrackerConfig.LoadEnv()
	if err != nil {
		log.Fatal(err)
	}

	database, err := sql.Open("postgres", databaseConfig.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	if err := database.Ping(); err != nil {
		log.Fatal("database unreachable:", err)
	}

	if err := krogerPriceTrackerDatabase.CreateTables(database); err != nil {
		log.Fatal(err)
	}
}
