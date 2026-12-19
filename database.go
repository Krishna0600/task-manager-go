package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

var database *pgxpool.Pool

const databaseURL = "postgres://taskmanager:devpassword@localhost:5432/taskmanager"

func connectDatabase() (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return nil, err
	}

	err = pool.Ping(context.Background())
	if err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
