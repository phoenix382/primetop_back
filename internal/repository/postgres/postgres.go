package postgres

import (
	"primetop_back/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

type dyeRepository struct {
	db *pgxpool.Pool
}

func NewDyeRepository(db *pgxpool.Pool) repository.DyeRepository {
	return &dyeRepository{db: db}
}
