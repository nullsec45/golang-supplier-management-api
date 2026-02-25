package domain

import (
	"context"
	"database/sql"
	"supplier-management/dto"
)

type Stage struct {
	ID        string        `db:"id"`
	Name      string        `db:"name"`
	IsActive  bool          `db:"is_active"`
	CreatedAt sql.NullTime  `db:"created_at"`
	UpdatedAt sql.NullTime  `db:"updated_at"`
}

type StageRepository interface {
	FindAll(ctx context.Context) ([]Stage, error)
	FindById(ctx context.Context, id string) (Stage, error)
	Save(ctx context.Context, stage *Stage) error
	Update(ctx context.Context, stage *Stage) error
	Delete(ctx context.Context, id string) error
}


type StageService interface {

	Index(ctx context.Context) ([]dto.StageData, error)
	Show(ctx context.Context, id string) (dto.StageData, error)
	Create(ctx context.Context, req dto.CreateStageRequest) error
	Update(ctx context.Context, req dto.UpdateStageRequest) error
	Delete(ctx context.Context, id string) error
}