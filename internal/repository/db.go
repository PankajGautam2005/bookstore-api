package repository

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect opens a PostgreSQL connection through GORM.
func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return db, nil
}

// AutoMigrate creates or updates tables for all entities.
// authorEntity must come first so books can reference it.
func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&authorEntity{}, &bookEntity{}); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	return nil
}
