package main

import (
	"fmt"
	"os"
	"time"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB connects to the Postgres database, auto-migrates schemas, and runs seeds.
func InitDB() *gorm.DB {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "5432"
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, password, dbname, port)

	var db *gorm.DB
	var err error

	// Retry connection loop for docker-compose startup
	for i := 0; i < 10; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err == nil {
			break
		}
		log.Warn().Err(err).Msg("Database connection failed, retrying in 2 seconds...")
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal().Err(err).Msg("Could not connect to database after 10 retries")
	}

	log.Info().Msg("Successfully connected to the database")

	// Auto Migrate the schemas
	if err := db.AutoMigrate(&Bane{}, &Boon{}, &Feat{}, &Character{}); err != nil {
		log.Fatal().Err(err).Msg("Failed to migrate database schemas")
	}

	log.Info().Msg("Database schemas migrated")

	// Seed YAML data into database
	if err := SeedData(db); err != nil {
		log.Fatal().Err(err).Msg("Failed to seed data")
	}

	return db
}
