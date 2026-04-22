package db

import (
	"context"
	"log"
	"reservation-service/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgres(cfg config.Config) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), cfg.PostgresDSN)
	if err != nil {
		log.Fatal("failed to connect postgres: ", err)

	}

	err = pool.Ping(context.Background())
	if err != nil {
		log.Fatal("postgres ping failed: ", err)
	}
	log.Println("connected to postgres DONE")
	return pool
}
