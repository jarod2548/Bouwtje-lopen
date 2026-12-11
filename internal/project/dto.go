package project

import "github.com/google/uuid"

type ProjectDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func projectDTOFromModel(p Project) ProjectDTO {
	return ProjectDTO{
		ID:   p.ID,
		Name: p.Name,
	}
}
