package notitie

import "github.com/google/uuid"

type NotitieDTO struct {
	ID       uuid.UUID `json:"id"`
	WoningID uuid.UUID `json:"woning_id"`
	Titel    string    `json:"titel"`
	Tekst    string    `json:"tekst"`
	Urgentie Urgentie  `json:"urgentie"`
}

func notitieDTOFromModel(n Notitie) NotitieDTO {
	return NotitieDTO{
		ID:       n.ID,
		WoningID: n.WoningID,
		Titel:    n.Titel,
		Tekst:    n.Tekst,
		Urgentie: n.Urgentie,
	}
}
