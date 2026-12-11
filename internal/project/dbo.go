package project

import "github.com/google/uuid"

type ProjectDBO struct {
	ID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name string    `gorm:"not null"`
}

func (ProjectDBO) TableName() string {
	return "projects"
}

func (dbo ProjectDBO) ToModel() Project {
	return Project{
		ID:   dbo.ID,
		Name: dbo.Name,
	}
}

func projectDBOFromModel(p *Project) ProjectDBO {
	return ProjectDBO{
		ID:   p.ID,
		Name: p.Name,
	}
}
