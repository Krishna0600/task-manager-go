package main

import (
	"context"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var database *pgxpool.Pool

const defaultDatabaseURL = "postgres://taskmanager:devpassword@localhost:5432/taskmanager"

func connectDatabase() (*pgxpool.Pool, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = defaultDatabaseURL
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}
