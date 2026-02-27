package service

import(
	"supplier-management/domain"
	"supplier-management/dto"
	"supplier-management/internal/utility"
	"context"
	"github.com/google/uuid"
	"database/sql"
	"time"
	// "github.com/gosimple/slug"
	
)

type StageStatusService struct {
	stageStatusRepository domain.StageStatusRepository
	stageRepository domain.StageRepository
}

func NewStageStatus(
	stageStatusRepository domain.StageStatusRepository,
	stageRepository domain.StageRepository,
) domain.StageStatusService {
	return &StageStatusService{
		stageStatusRepository: stageStatusRepository,
		stageRepository:       stageRepository,
	}
}

func (sgs StageStatusService) Index(ctx context.Context) ([]dto.StageStatusData, error) {
	stages, err := sgs.stageStatusRepository.FindAll(ctx)

	if err != nil {
		return nil, err
	}

	var stageData []dto.StageStatusData

	for _, v:= range stages {
		// slaInt, _ := strconv.Atoi(v.Sla)
		
		stageData = append(stageData, dto.StageStatusData{
			ID: v.ID,
			StageID: v.StageID,
			Name: v.Name,
			Sla: v.Sla,
			Uom: v.Uom,
			IsActive: v.IsActive,
		})
	}


	return stageData, nil
}

func (sgs StageStatusService) Show (ctx context.Context, param string) (dto.StageStatusData, error) {
	exist, err := sgs.stageStatusRepository.FindById(ctx, param)

    if err != nil && exist.ID == "" {
        return dto.StageStatusData{}, utility.NewNotFound("Stage Status")
    }
    
    if err != nil {
        return dto.StageStatusData{}, err
    }


    return dto.StageStatusData{
		ID:exist.ID,
		StageID:exist.StageID,
		Name:exist.Name,
		Sla:exist.Sla,
		Uom:exist.Uom,
		IsActive:exist.IsActive,
	}, nil
}

func (sgs StageStatusService) Create(ctx context.Context, req dto.CreateStageStatusRequest) error {
	stage, err := sgs.stageRepository.FindById(ctx, req.StageID)
	
	if err != nil && stage.ID == "" {
		return utility.NewNotFound("Stage")
	}


	stageStatus := domain.StageStatus{
		ID: uuid.New().String(),
		StageID:stage.ID,
		Name:req.Name,
		Sla:req.Sla,
		Uom:req.Uom,
		IsActive:*req.IsActive,
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
	}

	return sgs.stageStatusRepository.Save(ctx, &stageStatus)
}

func (sgs StageStatusService) Update(ctx context.Context, req dto.UpdateStageStatusRequest)  error {
    exist, err := sgs.stageStatusRepository.FindById(ctx, req.ID)

    if err != nil && exist.ID == "" {
        return utility.NewNotFound("Stage Status")
    }
	
	stage, err := sgs.stageRepository.FindById(ctx, req.StageID)
	
	if err != nil && stage.ID == "" {
		return utility.NewNotFound("Stage")
	}

	exist.Name=req.Name
	exist.Sla=req.Sla
	exist.Uom=req.Uom
	exist.IsActive=*req.IsActive	
	exist.UpdatedAt = sql.NullTime{Time: time.Now(), Valid: true}

	return sgs.stageStatusRepository.Update(ctx, &exist)
}

func (sgs StageStatusService) Delete (ctx context.Context, id string) error {
    exist, err := sgs.stageStatusRepository.FindById(ctx, id)

    if err != nil && exist.ID == "" {
        return  utility.NewNotFound("Stage Status")
    }
    
    if err != nil {
        return err
    }

    return sgs.stageStatusRepository.Delete(ctx, id)
} 