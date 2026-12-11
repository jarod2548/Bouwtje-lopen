package woning

import "github.com/google/uuid"

type WoningDTO struct {
	ID         uuid.UUID    `json:"id"`
	Naam       string       `json:"naam"`
	Adres      string       `json:"adres"`
	Type       BuildingType `json:"type"`
	HasLogbook bool         `json:"hasLogbook"`
	ProjectID  uuid.UUID    `json:"project_id"`
}

func woningDTOFromModel(w Woning) WoningDTO {
	return WoningDTO{
		ID:         w.ID,
		Naam:       w.Naam,
		Adres:      w.Adres,
		Type:       w.Type,
		ProjectID:  w.ProjectID,
		HasLogbook: false,
	}
}
