package app

import (
	"log/slog"

	"ysc-talenthub/internal/auth"
	"ysc-talenthub/internal/db"
)

type AppConfig struct {
	Logger   *slog.Logger
	DB       *db.Queries
	Sessions *auth.SessionManager
}
