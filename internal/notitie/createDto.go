package notitie

import "github.com/google/uuid"

type CreateNotitieDTO struct {
	WoningID   uuid.UUID `json:"woning_id"`
	Titel      string    `json:"titel"`
	Tekst      string    `json:"tekst"`
	Urgentie   Urgentie  `json:"urgentie"`
	FotoBase64 string    `json:"foto_base64"`
}

func (dto CreateNotitieDTO) ToModel() *Notitie {
	return &Notitie{
		WoningID: dto.WoningID,
		Titel:    dto.Titel,
		Tekst:    dto.Tekst,
		Urgentie: dto.Urgentie,
	}
}
func (dto CreateNotitieDTO) ToInput() *CreateNotitieInput {
	return &CreateNotitieInput{
		Notitie:    dto.ToModel(),
		FotoBase64: dto.FotoBase64,
	}
}
