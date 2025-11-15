package db

import (
    "context"
    "database/sql"
    "os"
    "time"

    _ "github.com/lib/pq"
)

type DB struct {
    SQL *sql.DB
}

func Open() (*DB, error) {
    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" {
        dsn = "postgres://postgres:postgres@localhost:5432/posmini?sslmode=disable"
    }

    db, err := sql.Open("postgres", dsn)
    if err != nil {
        return nil, err
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := db.PingContext(ctx); err != nil {
        return nil, err
    }

    return &DB{SQL: db}, nil
}
