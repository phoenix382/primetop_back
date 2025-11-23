package service

import (
	"errors"
	"primetop_back/internal/repository"

	"github.com/sirupsen/logrus"
)

type DyeService interface {
}

var (
	ErrNotImplemented = errors.New("not implemented")
)

type dyeService struct {
	logger        *logrus.Logger
	dyeRepository repository.DyeRepository
}

func NewDyeService(dyeRepository *repository.DyeRepository, logger *logrus.Logger) DyeService {
	return &dyeService{
		dyeRepository: dyeRepository,
		logger:        logger,
	}
}
