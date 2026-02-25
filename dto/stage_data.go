package dto

type StageData struct {
	ID 	     string `json:"id"`
	Name     string `json:"name"`
	IsActive bool `json:"is_active"`
}

type CreateStageRequest struct {
	ID       string  `json:"id"`
	Name     string  `json:"name" validate:"required"`
	IsActive  *bool  `json:"is_active" validate:"required"`
}


type UpdateStageRequest struct {
	ID       string `json:"id"`
	Name     string  `json:"name" validate:"required"`
	IsActive  *bool `json:"is_active" validate:"required"`
}