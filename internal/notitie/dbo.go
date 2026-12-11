package notitie

import (
	"Bouwtje-lopen/internal/woning"

	"github.com/google/uuid"
)

type NotitieDBO struct {
	ID       uuid.UUID        `gorm:"type:uuid;primaryKey"`
	WoningID uuid.UUID        `gorm:"type:uuid;not null;index"`
	Woning   woning.WoningDBO `gorm:"foreignKey:WoningID;references:ID"`
	Titel    string           `gorm:"not null"`
	Tekst    string           `gorm:"not null"`
	Urgentie Urgentie         `gorm:"not null"`
	FotoUrl  string           `gorm:"null"`
}

func (NotitieDBO) TableName() string {
	return "notities"
}

func (dbo NotitieDBO) ToModel() Notitie {
	return Notitie{
		ID:       dbo.ID,
		WoningID: dbo.WoningID,
		Titel:    dbo.Titel,
		Tekst:    dbo.Tekst,
		Urgentie: dbo.Urgentie,
	}
}

func notitieDBOFromModel(n *Notitie) NotitieDBO {
	return NotitieDBO{
		ID:       n.ID,
		WoningID: n.WoningID,
		Titel:    n.Titel,
		Tekst:    n.Tekst,
		Urgentie: n.Urgentie,
	}
}
