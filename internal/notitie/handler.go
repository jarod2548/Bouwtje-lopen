package notitie

import (
	"Bouwtje-lopen/internal/httpx"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) http.Handler {
	handler := &Handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notities", handler.create)
	mux.HandleFunc("GET /notities/woningen/{woningid}", handler.listByWoningID)
	mux.HandleFunc("GET /notities/{id}", handler.get)
	mux.HandleFunc("PUT /notities/{id}", handler.update)
	mux.HandleFunc("DELETE /notities/{id}", handler.delete)
	return mux
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var input CreateNotitieDTO
	if err := decodeNotitie(w, r, &input); err != nil {
		writeNotitieError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	created, err := h.service.Create(r.Context(), input.ToInput())
	if err != nil {
		writeNotitieServiceError(w, err)
		return
	}
	w.Header().Set("Location", "/notities/"+created.ID.String())
	writeNotitieJSON(w, http.StatusCreated, notitieDTOFromModel(*created))
}

func (h *Handler) listByWoningID(w http.ResponseWriter, r *http.Request) {
	woningIDValue := r.PathValue("woningid")

	woningID, err := uuid.Parse(woningIDValue)
	if err != nil || woningID == uuid.Nil {
		writeNotitieError(w, http.StatusBadRequest, "invalid woningid")
		return
	}

	notities, err := h.service.ListByWoningID(r.Context(), woningID)
	if err != nil {
		writeNotitieServiceError(w, err)
		return
	}

	if notities == nil {
		notities = []Notitie{}
	}

	dtos := make([]NotitieDTO, 0, len(notities))
	for _, n := range notities {
		dtos = append(dtos, notitieDTOFromModel(n))
	}

	writeNotitieJSON(w, http.StatusOK, dtos)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r, "id")
	if err != nil {
		writeNotitieError(w, http.StatusBadRequest, "invalid ID")
		return
	}
	n, err := h.service.Get(r.Context(), id)
	if err != nil {
		writeNotitieServiceError(w, err)
		return
	}
	writeNotitieJSON(w, http.StatusOK, notitieDTOFromModel(*n))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r, "id")
	if err != nil {
		writeNotitieError(w, http.StatusBadRequest, "invalid ID")
		return
	}
	var input CreateNotitieDTO
	if err := decodeNotitie(w, r, &input); err != nil {
		writeNotitieError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}
	updated, err := h.service.Update(r.Context(), id, input.ToModel())
	if err != nil {
		writeNotitieServiceError(w, err)
		return
	}
	writeNotitieJSON(w, http.StatusOK, notitieDTOFromModel(*updated))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r, "id")
	if err != nil {
		writeNotitieError(w, http.StatusBadRequest, "invalid ID")
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		writeNotitieServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeNotitie(w http.ResponseWriter, r *http.Request, n *CreateNotitieDTO) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(n); err != nil {
		return err
	}
	var extra interface{}
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON value")
	}
	return nil
}

func writeNotitieServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidNotitie), errors.Is(err, ErrInvalidTitel), errors.Is(err, ErrInvalidTekst),
		errors.Is(err, ErrInvalidWoningID):
		writeNotitieError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotitieNotFound):
		writeNotitieError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrWoningNotFound):
		writeNotitieError(w, http.StatusNotFound, err.Error())
	default:
		writeNotitieError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeNotitieError(w http.ResponseWriter, status int, message string) {
	writeNotitieJSON(w, status, map[string]string{"error": message})
}

func writeNotitieJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
