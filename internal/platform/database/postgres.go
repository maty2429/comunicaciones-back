package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func MustConnect(dsn string) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("database: no se pudo crear el pool: %v", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("database: no se pudo conectar: %v", err)
	}
	fmt.Println("  \033[32m✓\033[0m base de datos conectada")
	return pool
}
