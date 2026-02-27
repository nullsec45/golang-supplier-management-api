package dto

type StageStatusData struct {
	ID 	     string `json:"id"`
	StageID  string `json:"stage_id"`
	Name     string `json:"name"`
	Sla 	 int `json:"sla"`
	Uom  	 string `json:"uom"`
	IsActive bool 	`json:"is_active"`
}

type CreateStageStatusRequest struct {
	ID       string `json:"id"`
	StageID  string `json:"stage_id" validate:"required"`
	Name     string `json:"name" validate:"required"`
	Sla 	 int    `json:"sla"`
	Uom  	 string `json:"uom" validate:"required"`
	IsActive  *bool `json:"is_active" validate:"required"`
}


type UpdateStageStatusRequest struct {
	ID       string  `json:"id"`
	StageID  string  `json:"stage_id" validate:"required"`
	Name     string  `json:"name" validate:"required"`
	Sla 	 int     `json:"sla"`
	Uom  	 string  `json:"uom" validate:"required"`
	IsActive  *bool  `json:"is_active" validate:"required"`
}