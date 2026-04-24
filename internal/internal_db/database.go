package internal_db

import (
	"context"
	"mein_todo_api/internal/configuration"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Database struct {
	logger *zap.Logger
	db     *pgxpool.Pool
	config *configuration.AppConfig
}

func NewDatabase(logger *zap.Logger,
	config *configuration.AppConfig) *Database {
	return &Database{
		logger: logger,
		config: config,
	}
}

func NewDatabaseAndConnect(logger *zap.Logger,
	config *configuration.AppConfig) *Database {
	db := NewDatabase(logger, config)

	// connect to plain sql_queries database
	db.Connect()

	return db
}

func (pg *Database) Connect() {
	pg.logger.Info("connecting postgres db")

	cfg, err := pgxpool.ParseConfig(pg.config.ConnectionString)
	if err != nil {
		pg.logger.Fatal("could not parse postgres config", zap.Error(err))
	}

	cfg.MinConns = 10
	cfg.MaxConns = 100
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.HealthCheckPeriod = 1 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		pg.logger.Fatal("could not create postgres pool", zap.Error(err))
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		pg.logger.Fatal("could not ping postgres db", zap.Error(err))
	}

	pg.db = db

	pg.logger.Info("connected postgres db successfully")
}

func (pg *Database) GetDB() *pgxpool.Pool {
	return pg.db
}

func (pg *Database) Close() {
	if pg.db != nil {
		pg.logger.Info("closing postgres pool")

		stats := pg.db.Stat()
		pg.logger.Info("postgres pool stats (total_conns=açık toplam, idle_conns=boşta, acquired_conns=kullanımda) before close",
			zap.Int32("total_conns", stats.TotalConns()),
			zap.Int32("idle_conns", stats.IdleConns()),
			zap.Int32("acquired_conns", stats.AcquiredConns()),
		)

		pg.db.Close()
		pg.logger.Info("postgres pool closed")
	}
}
