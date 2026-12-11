package project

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
	mux.HandleFunc("POST /projects", handler.create)
	mux.HandleFunc("GET /projects", handler.list)
	mux.HandleFunc("GET /projects/{id}", handler.get)
	mux.HandleFunc("PUT /projects/{id}", handler.update)
	mux.HandleFunc("DELETE /projects/{id}", handler.delete)
	return mux
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var input CreateProjectDTO
	if err := decodeProject(w, r, &input); err != nil {
		writeProjectError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}
	created, err := h.service.Create(r.Context(), input.ToModel())
	if err != nil {
		writeProjectServiceError(w, err)
		return
	}
	w.Header().Set("Location", "/projects/"+created.ID.String())
	writeProjectJSON(w, http.StatusCreated, projectDTOFromModel(*created))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	projects, err := h.service.List(r.Context())
	if err != nil {
		writeProjectServiceError(w, err)
		return
	}
	dtos := make([]ProjectDTO, 0, len(projects))
	for _, p := range projects {
		dtos = append(dtos, projectDTOFromModel(p))
	}
	writeProjectJSON(w, http.StatusOK, dtos)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r, "id")
	if err != nil {
		writeProjectError(w, http.StatusBadRequest, "invalid ID")
		return
	}
	p, err := h.service.Get(r.Context(), id)
	if err != nil {
		writeProjectServiceError(w, err)
		return
	}
	writeProjectJSON(w, http.StatusOK, projectDTOFromModel(*p))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r, "id")
	if err != nil {
		writeProjectError(w, http.StatusBadRequest, "invalid ID")
		return
	}
	var input CreateProjectDTO
	if err := decodeProject(w, r, &input); err != nil {
		writeProjectError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}
	updated, err := h.service.Update(r.Context(), id, input.ToModel())
	if err != nil {
		writeProjectServiceError(w, err)
		return
	}
	writeProjectJSON(w, http.StatusOK, projectDTOFromModel(*updated))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r, "id")
	if err != nil {
		writeProjectError(w, http.StatusBadRequest, "invalid ID")
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		writeProjectServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeProject(w http.ResponseWriter, r *http.Request, p *CreateProjectDTO) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(p); err != nil {
		return err
	}
	var extra interface{}
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON value")
	}
	return nil
}

func writeProjectServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidProject), errors.Is(err, ErrInvalidProjectName):
		writeProjectError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrProjectNotFound):
		writeProjectError(w, http.StatusNotFound, err.Error())
	default:
		writeProjectError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeProjectError(w http.ResponseWriter, status int, message string) {
	writeProjectJSON(w, status, map[string]string{"error": message})
}

func writeProjectJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
