package httpx

import (
	"net/http"

	apperrors "Bouwtje-lopen/internal/errors"
	"github.com/google/uuid"
)

func ParseID(r *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperrors.ErrInvalidID
	}

	return id, nil
}
