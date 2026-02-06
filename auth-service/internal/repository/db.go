package repository

import (
	"auth-service/config"
	db "auth-service/db/sqlc"
	"database/sql"
	"log"
	"time"

	// Drivers - the "_" allows the drivers to register themselves
	_ "github.com/go-sql-driver/mysql" // MySQL driver
	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver (pgx)
	_ "github.com/lib/pq"              // Alternative Postgres driver
	_ "modernc.org/sqlite"             // SQLite driver (if needed)
)

type Store struct {
	*db.Queries
	DB *sql.DB
}

func NewStore(cfg *config.Config) *Store {
	// sql.Open is generic and works for any registered driver
	conn, err := sql.Open(cfg.DBDriver, cfg.DBSource)
	if err != nil {
		log.Fatalf("Critical: Failed to open DB (%s): %v", cfg.DBDriver, err)
	}
	conn.SetMaxOpenConns(100)          // Max active connections
	conn.SetMaxIdleConns(25)           // Max idle connections in pool
	conn.SetConnMaxLifetime(time.Hour) // Recycle connections to avoid stale links

	if err := conn.Ping(); err != nil {
		log.Fatalf("Critical: %s Connection failed: %v", cfg.DBDriver, err)
	}

	return &Store{
		Queries: db.New(conn),
		DB:      conn,
	}
}
