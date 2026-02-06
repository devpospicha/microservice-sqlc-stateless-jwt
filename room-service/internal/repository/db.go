package repository

import (
	"log"
	"room-service/config"
	db "room-service/internal/db/core"
	"room-service/internal/db/models"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Store struct {
	*db.Queries
	GormDB *gorm.DB
}

func NewStore(cfg *config.Config) *Store {
	var gormDB *gorm.DB
	var err error

	// 1. Open Connection with GORM based on Driver
	switch cfg.DBDriver {
	case "mysql":
		gormDB, err = gorm.Open(mysql.Open(cfg.DBSource), &gorm.Config{})
	case "postgres", "pgsql", "pgx":
		gormDB, err = gorm.Open(postgres.Open(cfg.DBSource), &gorm.Config{})
	default:
		log.Fatalf("Critical: Unsupported driver: %s", cfg.DBDriver)
	}

	if err != nil {
		log.Fatalf("Critical: Failed to connect to DB: %v", err)
	}

	// 2. Automigrate - This handles MySQL vs Postgres differences automatically
	log.Println("Running AutoMigrations...")
	err = gormDB.AutoMigrate(
		&models.RoomType{},
		&models.Room{},
	)
	if err != nil {
		log.Fatalf("Critical: Migration failed: %v", err)
	}

	// 3. Configure connection pool
	sqlDB, err := gormDB.DB()
	if err != nil {
		log.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 4. Return Store with sqlc Queries attached
	return &Store{
		Queries: db.New(sqlDB), // sqlc needs the *sql.DB
		GormDB:  gormDB,        // Keep GORM for CUD operations if desired
	}
}
