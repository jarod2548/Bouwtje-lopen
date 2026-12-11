package notitie

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type memoryRepository struct {
	notities map[uuid.UUID]Notitie
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{notities: make(map[uuid.UUID]Notitie)}
}

func (r *memoryRepository) Create(_ context.Context, n *Notitie) error {
	n.ID = uuid.New()
	r.notities[n.ID] = *n
	return nil
}

func (r *memoryRepository) List(context.Context) ([]Notitie, error) {
	notities := make([]Notitie, 0, len(r.notities))
	for _, n := range r.notities {
		notities = append(notities, n)
	}
	return notities, nil
}

func (r *memoryRepository) ListByWoningID(_ context.Context, woningID uuid.UUID) ([]Notitie, error) {
	notities := make([]Notitie, 0)
	for _, n := range r.notities {
		if n.WoningID == woningID {
			notities = append(notities, n)
		}
	}
	return notities, nil
}

func (r *memoryRepository) Get(_ context.Context, id uuid.UUID) (*Notitie, error) {
	n, ok := r.notities[id]
	if !ok {
		return nil, ErrNotitieNotFound
	}
	return &n, nil
}

func (r *memoryRepository) Update(_ context.Context, n *Notitie) error {
	if _, ok := r.notities[n.ID]; !ok {
		return ErrNotitieNotFound
	}
	r.notities[n.ID] = *n
	return nil
}

func (r *memoryRepository) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := r.notities[id]; !ok {
		return ErrNotitieNotFound
	}
	delete(r.notities, id)
	return nil
}

func TestRESTNotitieLifecycle(t *testing.T) {
	handler := NewHandler(NewService(newMemoryRepository()))
	woningID := uuid.New()
	secondWoningID := uuid.New()

	invalidCreate := httptest.NewRequest(http.MethodPost, "/notities", strings.NewReader(
		`{"titel":"Zonder woning","tekst":"Inhoud"}`,
	))
	invalidCreateResponse := httptest.NewRecorder()
	handler.ServeHTTP(invalidCreateResponse, invalidCreate)
	if invalidCreateResponse.Code != http.StatusBadRequest {
		t.Fatalf("POST /notities without woning_id status = %d, want %d", invalidCreateResponse.Code, http.StatusBadRequest)
	}

	create := httptest.NewRequest(http.MethodPost, "/notities", strings.NewReader(
		`{"woning_id":"`+woningID.String()+`","titel":"Eerste notitie","tekst":"Inhoud"}`,
	))
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, create)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /notities status = %d, want %d", createResponse.Code, http.StatusCreated)
	}
	var created NotitieDTO
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created notitie: %v", err)
	}
	if created.ID == uuid.Nil || created.WoningID != woningID || created.Titel != "Eerste notitie" {
		t.Fatalf("unexpected created notitie: %+v", created)
	}

	secondCreate := httptest.NewRequest(http.MethodPost, "/notities", strings.NewReader(
		`{"woning_id":"`+secondWoningID.String()+`","titel":"Andere notitie","tekst":"Andere inhoud"}`,
	))
	secondCreateResponse := httptest.NewRecorder()
	handler.ServeHTTP(secondCreateResponse, secondCreate)
	if secondCreateResponse.Code != http.StatusCreated {
		t.Fatalf("second POST /notities status = %d, want %d", secondCreateResponse.Code, http.StatusCreated)
	}

	list := httptest.NewRequest(http.MethodGet, "/notities/woningen/"+woningID.String(), nil)
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, list)
	var listed []NotitieDTO
	if err := json.Unmarshal(listResponse.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode notitie list: %v", err)
	}
	if listResponse.Code != http.StatusOK || len(listed) != 1 || listed[0].WoningID != woningID {
		t.Fatalf("GET /notities/woningen/%s returned status %d and %d notities, want 200 and 1", woningID, listResponse.Code, len(listed))
	}

	invalidFilter := httptest.NewRequest(http.MethodGet, "/notities/woningen/invalid", nil)
	invalidFilterResponse := httptest.NewRecorder()
	handler.ServeHTTP(invalidFilterResponse, invalidFilter)
	if invalidFilterResponse.Code != http.StatusBadRequest {
		t.Fatalf("GET /notities with invalid woningid status = %d, want %d", invalidFilterResponse.Code, http.StatusBadRequest)
	}

	update := httptest.NewRequest(http.MethodPut, "/notities/"+created.ID.String(), strings.NewReader(
		`{"woning_id":"`+woningID.String()+`","titel":"Bijgewerkt","tekst":"Nieuwe inhoud"}`,
	))
	updateResponse := httptest.NewRecorder()
	handler.ServeHTTP(updateResponse, update)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PUT /notities/1 status = %d, want %d", updateResponse.Code, http.StatusOK)
	}

	remove := httptest.NewRequest(http.MethodDelete, "/notities/"+created.ID.String(), nil)
	removeResponse := httptest.NewRecorder()
	handler.ServeHTTP(removeResponse, remove)
	if removeResponse.Code != http.StatusNoContent {
		t.Fatalf("DELETE /notities/1 status = %d, want %d", removeResponse.Code, http.StatusNoContent)
	}

	get := httptest.NewRequest(http.MethodGet, "/notities/"+created.ID.String(), nil)
	getResponse := httptest.NewRecorder()
	handler.ServeHTTP(getResponse, get)
	if getResponse.Code != http.StatusNotFound {
		t.Fatalf("GET /notities/1 after delete status = %d, want %d", getResponse.Code, http.StatusNotFound)
	}
}

var _ Repository = (*memoryRepository)(nil)
