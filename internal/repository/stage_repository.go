package repository

import (
	"database/sql"
	"supplier-management/domain"
	"github.com/doug-martin/goqu/v9"
	"context"
)

type StageRepository struct {
	db *goqu.Database
}

func NewStage(conf *sql.DB) (domain.StageRepository){
	return &StageRepository{
		db:goqu.New("default", conf),
	}
}

func (sgr *StageRepository) FindAll(ctx context.Context) (result []domain.Stage, err error) {
	dataset := sgr.db.From("stages")
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (sgr *StageRepository) FindById(ctx context.Context, id string) (result domain.Stage, err error) {
	dataset := sgr.db.From("stages").Where(
		goqu.C("id").Eq(id),
	)
	found, err := dataset.ScanStructContext(ctx, &result)
	if 	!found {
		return result, sql.ErrNoRows
	}
	return result, err
}

// func (sgr *StageRepository) FindBySlug(ctx context.Context, slug string) (result domain.Stage, err error) {
// 	dataset := sgr.db.From("stages").Where(
// 		goqu.I("stages.slug").Eq(slug),															
// 		goqu.I("stages.deleted_at").IsNull(),
// 	)

// 	found, scanErr := dataset.ScanStructContext(ctx, &result)
	
// 	if scanErr != nil {
// 		return result, scanErr
// 	}

// 	if !found {
// 		return result, sql.ErrNoRows
// 	}

// 	return result, err
// }

func (sgr *StageRepository) Save(ctx context.Context, anm *domain.Stage) error {
	executor := sgr.db.Insert("stages").Rows(anm).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (sgr *StageRepository) Update(ctx context.Context, b *domain.Stage) error {
    executor := sgr.db.Update("stages").Set(b).Where(goqu.C("id").Eq(b.ID)).Executor()
    _, err := executor.ExecContext(ctx)
    return err
}

func (sgr *StageRepository) Delete(ctx context.Context, id string) error {
	executor := sgr.db.Delete("stages").
							Where(goqu.C("id").Eq(id)).
							Executor()
	_, err := executor.ExecContext(ctx)
	return err
}