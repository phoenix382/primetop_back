package app

import (
	"primetop_back/internal/config"
	"primetop_back/internal/repository"
	"primetop_back/internal/service"

	"github.com/sirupsen/logrus"
)

type App struct {
	Config     *config.Config
	Logger     *logrus.Logger
	DyeService service.DyeService
}

func NewApp(
	cfg *config.Config,
	dyeRepo *repository.DyeRepository,
	Logger *logrus.Logger,
) *App {
	baseURL := cfg.PublicURL
	if baseURL == "" {
		baseURL = "http://" + cfg.Domain + ":" + cfg.HttpServerConfig.Port
	}
	return &App{
		Config:     cfg,
		Logger:     Logger,
		DyeService: service.NewDyeService(dyeRepo, Logger),
	}
}
