package notitie

import "github.com/google/uuid"

type Urgentie string

const (
	GEEN   Urgentie = "GEEN"
	LAAG   Urgentie = "LAAG"
	MIDDEL Urgentie = "MIDDEL"
	HOOG   Urgentie = "HOOG"
)

type Notitie struct {
	ID       uuid.UUID
	WoningID uuid.UUID
	Titel    string
	Tekst    string
	Urgentie Urgentie
	FotoUrl  *string
}

type CreateNotitieInput struct {
	Notitie    *Notitie
	FotoBase64 string
}
