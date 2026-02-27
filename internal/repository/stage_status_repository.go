package repository

import (
	"database/sql"
	"supplier-management/domain"
	"github.com/doug-martin/goqu/v9"
	"context"
)

type StageStatusRepository struct {
	db *goqu.Database
}

func NewStageStatus(conf *sql.DB) (domain.StageStatusRepository){
	return &StageStatusRepository{
		db:goqu.New("default", conf),
	}
}

func (sgr *StageStatusRepository) FindAll(ctx context.Context) (result []domain.StageStatus, err error) {
	dataset := sgr.db.From("stage_status")
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (sgr *StageStatusRepository) FindById(ctx context.Context, id string) (result domain.StageStatus, err error) {
	dataset := sgr.db.From("stage_status").Where(
		goqu.C("id").Eq(id),
	)

	found, err := dataset.ScanStructContext(ctx, &result)
	if 	!found {
		return result, sql.ErrNoRows
	}
	
	return result, err
}


func (sgr *StageStatusRepository) Save(ctx context.Context, anm *domain.StageStatus) error {
	executor := sgr.db.Insert("stage_status").Rows(anm).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (sgr *StageStatusRepository) Update(ctx context.Context, b *domain.StageStatus) error {
    executor := sgr.db.Update("stage_status").Set(b).Where(goqu.C("id").Eq(b.ID)).Executor()
    _, err := executor.ExecContext(ctx)
    return err
}

func (sgr *StageStatusRepository) Delete(ctx context.Context, id string) error {
	executor := sgr.db.Delete("stage_status").
							Where(goqu.C("id").Eq(id)).
							Executor()
	_, err := executor.ExecContext(ctx)
	return err
}