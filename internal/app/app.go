package app

import (
	"primetop_back/internal/config"

	"github.com/sirupsen/logrus"
)

type App struct {
	Config *config.Config
	Logger *logrus.Logger
}

func NewApp(
	cfg *config.Config,
	Logger *logrus.Logger,
) *App {
	baseURL := cfg.PublicURL
	if baseURL == "" {
		baseURL = "http://" + cfg.Domain + ":" + cfg.HttpServerConfig.Port
	}
	return &App{
		Config: cfg,
		Logger: Logger,
	}
}
