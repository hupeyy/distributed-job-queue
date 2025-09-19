package db

import (
  "context"
  "database/sql"
  "fmt"
  _ "github.com/jackc/pgx/v5/stdlib"
  "time"
)

type Config struct {
	Host	 string
	Port	 int
	User	 string
	Password string
	DBName	 string
	SSLMode	 string
}

func (c Config) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
	c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

func Open(ctx context.Context, cfg Config) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil { return nil, err }

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxIdleTime(30 * time.Minute)
	
	ctx, cancel := context.WithTimeout(ctx, 5 * time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}