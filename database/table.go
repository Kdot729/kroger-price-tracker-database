package database

import (
	"database/sql"

	coreModuleType "go-core-module/types"

	_ "github.com/lib/pq"
)

func CreateTables(database *sql.DB) error {
	queries := coreModuleType.StringSlice{
		`CREATE TABLE IF NOT EXISTS products (
			upc VARCHAR(20) PRIMARY KEY,
			brand TEXT NOT NULL,
			description TEXT NOT NULL,
			regular_price NUMERIC(10,2),
			promo_price NUMERIC(10,2),
			category TEXT NOT NULL,
			serving_quantity DOUBLE PRECISION NOT NULL,
			serving_unit TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS category_upc (
			category TEXT NOT NULL,
			target_upc VARCHAR(20) NOT NULL,
			PRIMARY KEY (category, target_upc)
		);`,
	}

	for _, query := range queries {
		if _, err := database.Exec(query); err != nil {
			return err
		}
	}

	return nil
}
