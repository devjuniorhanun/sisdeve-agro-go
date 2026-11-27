package database

import (
	"context"
	"errors"

	"github.com/devjuniorhanun/sisdeve-agro-go/internal/platform/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, cfg config.DatabaseConfig) (*pgxpool.Pool, error) {
	settings, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, errors.New("configuração PostgreSQL inválida")
	}
	connectCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(connectCtx, settings)
	if err != nil {
		return nil, errors.New("não foi possível criar o pool PostgreSQL")
	}
	if err := pool.Ping(connectCtx); err != nil {
		pool.Close()
		return nil, errors.New("não foi possível conectar ao PostgreSQL")
	}
	return pool, nil
}
