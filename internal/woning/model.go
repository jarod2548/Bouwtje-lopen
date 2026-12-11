package woning

import "github.com/google/uuid"

type BuildingType string

const (
	APPARTEMENT BuildingType = "APPARTEMENT"
	HUIS        BuildingType = "HUIS"
)

type Woning struct {
	ID        uuid.UUID
	Naam      string
	Adres     string
	Type      BuildingType
	ProjectID uuid.UUID
}
