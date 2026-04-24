package main

import (
	database "mein_todo_api/database/models"
	"mein_todo_api/internal/configuration"
	"mein_todo_api/internal/internal_db"
	"mein_todo_api/internal/server"
	"mein_todo_api/pkg/flags"
	"mein_todo_api/pkg/logging"

	_ "mein_todo_api/docs"

	"go.uber.org/zap"
)

var (
	appFlags         *flags.AppFlags          = flags.NewFlags()
	logger           *zap.Logger              = logging.DefaultLogger()
	config           *configuration.AppConfig = configuration.ReadConfig(logger, appFlags.IsDebug)
	internalDatabase *internal_db.Database    = internal_db.NewDatabaseAndConnect(logger, config)
	queries          *database.Queries        = database.New(internalDatabase.GetDB())
)

// @title			Mein-Td API
// @version		1.0.0
// @description	API documentation for Mein-Td API services
// @termsOfService	http://swagger.io/terms/
func main() {
	defer internalDatabase.Close()

	server.ListenAndServe(logger, config, queries, internalDatabase)
}
