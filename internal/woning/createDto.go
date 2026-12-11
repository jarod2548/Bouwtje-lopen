package woning

import "github.com/google/uuid"

type CreateWoningDTO struct {
	Naam      string       `json:"naam"`
	Adres     string       `json:"adres"`
	Type      BuildingType `json:"type"`
	ProjectID uuid.UUID    `json:"project_id"`
}

func (dto CreateWoningDTO) ToModel() *Woning {
	return &Woning{
		Naam:      dto.Naam,
		Adres:     dto.Adres,
		Type:      dto.Type,
		ProjectID: dto.ProjectID,
	}
}
