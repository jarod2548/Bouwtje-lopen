package woning

import (
	"Bouwtje-lopen/internal/project"

	"github.com/google/uuid"
)

type WoningDBO struct {
	ID         uuid.UUID    `gorm:"type:uuid;primaryKey"`
	Name       string       `gorm:"not null"`
	Address    string       `gorm:"not null"`
	Type       BuildingType `gorm:"not null"`
	HasLogbook bool         `gorm:"not null;default:false"`

	ProjectID uuid.UUID          `gorm:"type:uuid;not null"`
	Project   project.ProjectDBO `gorm:"foreignKey:ProjectID"`
}

func (WoningDBO) TableName() string {
	return "woningen"
}

func (dbo WoningDBO) ToModel() Woning {
	return Woning{
		ID:        dbo.ID,
		Naam:      dbo.Name,
		Adres:     dbo.Address,
		Type:      dbo.Type,
		ProjectID: dbo.ProjectID,
	}
}

func WoningDBOFromModel(w Woning) WoningDBO {
	return WoningDBO{
		ID:        w.ID,
		Name:      w.Naam,
		Address:   w.Adres,
		Type:      w.Type,
		ProjectID: w.ProjectID,
	}
}
