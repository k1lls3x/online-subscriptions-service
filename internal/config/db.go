package config

import (
	"context"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

type Pools struct {
	DB *pgxpool.Pool
}

func openPool(ctx context.Context, url string, tag string) *pgxpool.Pool {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		log.Fatal().Err(err).Str("db", tag).Msg("parse db url failed")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal().Err(err).Str("db", tag).Msg("create pool failed")
	}
	ctxPing, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctxPing); err != nil {
		log.Fatal().Err(err).Str("db", tag).Msg("db ping failed")
	}
	log.Info().Str("db", tag).Msg("db connected")
	return pool
}

func OpenPools(ctx context.Context, cfg Config) *Pools {
	if cfg.DatabaseURL == "" {
		log.Fatal().Msg("DATABASE_URL (or DATABASE_URL) is required")
	}

	databaseURL := openPool(ctx, cfg.DatabaseURL, "subscriptions")

	return &Pools{DB: databaseURL}
}
