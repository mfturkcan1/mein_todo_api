package handlers

import (
	database "mein_todo_api/database/models"
	"mein_todo_api/internal/internal_db"

	"go.uber.org/zap"
)

type Handler struct {
	logger   *zap.Logger
	queries  *database.Queries
	database *internal_db.Database
}

func NewHandler(logger *zap.Logger, queries *database.Queries, internalDatabase *internal_db.Database) *Handler {
	return &Handler{
		logger:   logger,
		queries:  queries,
		database: internalDatabase,
	}
}
