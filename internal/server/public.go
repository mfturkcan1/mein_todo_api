package server

import (
	"mein_todo_api/internal/handlers"
)

func (server *Server) RegisterPublicEndpoints() {
	_ = handlers.NewHandler(server.logger, server.queries, server.database)

}
