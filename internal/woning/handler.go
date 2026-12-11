package woning

import (
	"Bouwtje-lopen/internal/httpx"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) http.Handler {
	handler := &Handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /woningen", handler.create)
	mux.HandleFunc("GET /woningen", handler.list)
	mux.HandleFunc("GET /woningen/project/{projectID}", handler.listByProjectID)
	mux.HandleFunc("GET /woningen/{id}", handler.get)
	mux.HandleFunc("PUT /woningen/{id}", handler.update)
	mux.HandleFunc("DELETE /woningen/{id}", handler.delete)
	return mux
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var input CreateWoningDTO
	if err := decodeWoning(w, r, &input); err != nil {
		writeWoningError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}
	created, err := h.service.Create(r.Context(), input.ToModel())
	if err != nil {
		writeWoningServiceError(w, err)
		return
	}
	w.Header().Set("Location", "/woningen/"+created.ID.String())
	writeWoningJSON(w, http.StatusCreated, woningDTOFromModel(*created))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	woningen, err := h.service.List(r.Context())
	if err != nil {
		writeWoningServiceError(w, err)
		return
	}
	dtos := make([]WoningDTO, 0, len(woningen))
	for _, w := range woningen {
		dtos = append(dtos, woningDTOFromModel(w))
	}
	writeWoningJSON(w, http.StatusOK, dtos)
}

func (h *Handler) listByProjectID(w http.ResponseWriter, r *http.Request) {
	projectID, err := httpx.ParseID(r, "projectID")
	if err != nil {
		writeWoningError(w, http.StatusBadRequest, "invalid project ID")
		return
	}
	woningen, err := h.service.ListByProjectID(r.Context(), projectID)
	if err != nil {
		writeWoningServiceError(w, err)
		return
	}
	dtos := make([]WoningDTO, 0, len(woningen))
	for _, w := range woningen {
		dtos = append(dtos, woningDTOFromModel(w))
	}
	writeWoningJSON(w, http.StatusOK, dtos)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r, "id")
	if err != nil {
		writeWoningError(w, http.StatusBadRequest, "invalid ID")
		return
	}
	woning, err := h.service.Get(r.Context(), id)
	if err != nil {
		writeWoningServiceError(w, err)
		return
	}
	writeWoningJSON(w, http.StatusOK, woningDTOFromModel(*woning))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r, "id")
	if err != nil {
		writeWoningError(w, http.StatusBadRequest, "invalid ID")
		return
	}
	var input CreateWoningDTO
	if err := decodeWoning(w, r, &input); err != nil {
		writeWoningError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}
	updated, err := h.service.Update(r.Context(), id, input.ToModel())
	if err != nil {
		writeWoningServiceError(w, err)
		return
	}
	writeWoningJSON(w, http.StatusOK, woningDTOFromModel(*updated))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r, "id")
	if err != nil {
		writeWoningError(w, http.StatusBadRequest, "invalid ID")
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		writeWoningServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeWoning(w http.ResponseWriter, r *http.Request, woning *CreateWoningDTO) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(woning); err != nil {
		return err
	}
	var extra interface{}
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON value")
	}
	return nil
}

func writeWoningServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidWoning), errors.Is(err, ErrInvalidWoningNaam),
		errors.Is(err, ErrInvalidWoningAdres), errors.Is(err, ErrInvalidWoningType),
		errors.Is(err, ErrInvalidProjectID):
		writeWoningError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrWoningNotFound):
		writeWoningError(w, http.StatusNotFound, err.Error())
	default:
		writeWoningError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeWoningError(w http.ResponseWriter, status int, message string) {
	writeWoningJSON(w, status, map[string]string{"error": message})
}

func writeWoningJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
