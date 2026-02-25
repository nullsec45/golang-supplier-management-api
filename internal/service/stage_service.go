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
	"fmt"
)

type StageService struct {
	stageRepository domain.StageRepository
}

func NewStage(
	stageRepository domain.StageRepository,
) domain.StageService {
	return &StageService{
		stageRepository: stageRepository,
	}
}

func (sgs StageService) Index(ctx context.Context) ([]dto.StageData, error) {
	stages, err := sgs.stageRepository.FindAll(ctx)

	if err != nil {
		return nil, err
	}

	var stageData []dto.StageData

	for _, v:= range stages {
		stageData = append(stageData, dto.StageData{
			ID: v.ID,
			Name: v.Name,
			IsActive: v.IsActive,
		})
	}


	return stageData, nil
}

func (sgs StageService) Show (ctx context.Context, param string) (dto.StageData, error) {
	// exist, err := func() (domain.Stage, error) {
	// 	if utility.IsUUID(param) {
	// 		return sgs.stageRepository.FindById(ctx, param)
	// 	}

	// 	// return sgs.animeGenreRepository.FindBySlug(ctx, param)
	// }()

	exist, err := sgs.stageRepository.FindById(ctx, param)

	fmt.Println(exist)


    if err != nil && exist.ID == "" {
        return dto.StageData{}, utility.NewNotFound("Stage")
    }
    
    if err != nil {
        return dto.StageData{}, err
    }

    return dto.StageData{
		ID:exist.ID,
		Name:exist.Name,
		IsActive:exist.IsActive,
	}, nil
}

func (sgs StageService) Create(ctx context.Context, req dto.CreateStageRequest) error {
	// animeSlug := req.Slug

    // if animeSlug == "" {
    //     animeSlug = slug.Make(req.Name) 
    // }
	
 	stage := domain.Stage{
        ID: uuid.New().String(),
		Name:req.Name,
		IsActive:*req.IsActive,
		CreatedAt: sql.NullTime{Time: time.Now(), Valid: true},
    }

	return sgs.stageRepository.Save(ctx, &stage)
}

func (sgs StageService) Update(ctx context.Context, req dto.UpdateStageRequest)  error {
    exist, err := sgs.stageRepository.FindById(ctx, req.ID)

    if err != nil && exist.ID == "" {
        return utility.NewNotFound("Stage")
    }
    
    if err != nil {
        return  err
    }

	// animeSlug := req.Slug
    // if animeSlug == "" {
    //     animeSlug = slug.Make(req.Name) 
    // }

	exist.Name=req.Name
	exist.IsActive = *req.IsActive	
	exist.UpdatedAt = sql.NullTime{Time: time.Now(), Valid: true}

	return sgs.stageRepository.Update(ctx, &exist)

}

func (sgs StageService) Delete (ctx context.Context, id string) error {
    exist, err := sgs.stageRepository.FindById(ctx, id)

    if err != nil && exist.ID == "" {
        return  utility.NewNotFound("Stage")
    }
    
    if err != nil {
        return err
    }

    return sgs.stageRepository.Delete(ctx, id)
} 