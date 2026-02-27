package domain

import (
	"context"
	"database/sql"
	"supplier-management/dto"
)

type StageStatus struct {
	ID        string        `db:"id"`
	StageID   string 	    `db:"stage_id"`
	Name      string        `db:"name"`
	Sla 	  int    		`db:"sla"`
	Uom  	  string 		`db:"uom"`
	IsActive  bool          `db:"is_active"`
	CreatedAt sql.NullTime  `db:"created_at"`
	UpdatedAt sql.NullTime  `db:"updated_at"`
}

type StageStatusRepository interface {
	FindAll(ctx context.Context) ([]StageStatus, error)
	FindById(ctx context.Context, id string) (StageStatus, error)
	Save(ctx context.Context, stage *StageStatus) error
	Update(ctx context.Context, stage *StageStatus) error
	Delete(ctx context.Context, id string) error
}


type StageStatusService interface {

	Index(ctx context.Context) ([]dto.StageStatusData, error)
	Show(ctx context.Context, id string) (dto.StageStatusData, error)
	Create(ctx context.Context, req dto.CreateStageStatusRequest) error
	Update(ctx context.Context, req dto.UpdateStageStatusRequest) error
	Delete(ctx context.Context, id string) error
}