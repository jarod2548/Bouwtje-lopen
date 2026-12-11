package woning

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
	woningen map[uuid.UUID]Woning
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{woningen: make(map[uuid.UUID]Woning)}
}

func (r *memoryRepository) Create(_ context.Context, w *Woning) error {
	w.ID = uuid.New()
	r.woningen[w.ID] = *w
	return nil
}

func (r *memoryRepository) List(context.Context) ([]Woning, error) {
	woningen := make([]Woning, 0, len(r.woningen))
	for _, w := range r.woningen {
		woningen = append(woningen, w)
	}
	return woningen, nil
}

func (r *memoryRepository) ListByProjectID(_ context.Context, projectID uuid.UUID) ([]Woning, error) {
	woningen := make([]Woning, 0)
	for _, w := range r.woningen {
		if w.ProjectID == projectID {
			woningen = append(woningen, w)
		}
	}
	return woningen, nil
}

func (r *memoryRepository) Get(_ context.Context, id uuid.UUID) (*Woning, error) {
	w, ok := r.woningen[id]
	if !ok {
		return nil, ErrWoningNotFound
	}
	return &w, nil
}

func (r *memoryRepository) Update(_ context.Context, w *Woning) error {
	if _, ok := r.woningen[w.ID]; !ok {
		return ErrWoningNotFound
	}
	r.woningen[w.ID] = *w
	return nil
}

func (r *memoryRepository) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := r.woningen[id]; !ok {
		return ErrWoningNotFound
	}
	delete(r.woningen, id)
	return nil
}

func TestRESTWoningLifecycle(t *testing.T) {
	handler := NewHandler(NewService(newMemoryRepository()))
	projectID := uuid.New()

	create := httptest.NewRequest(http.MethodPost, "/woningen", strings.NewReader(
		`{"naam":"Woning 1","adres":"Voorbeeldstraat 1","type":"rijtjeshuis","project_id":"`+projectID.String()+`"}`,
	))
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, create)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /woningen status = %d, want %d", createResponse.Code, http.StatusCreated)
	}
	var created WoningDTO
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created woning: %v", err)
	}
	if created.ID == uuid.Nil || created.Naam != "Woning 1" || created.ProjectID != projectID {
		t.Fatalf("unexpected created woning: %+v", created)
	}

	list := httptest.NewRequest(http.MethodGet, "/woningen", nil)
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, list)
	var listed []WoningDTO
	if err := json.Unmarshal(listResponse.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode woning list: %v", err)
	}
	if listResponse.Code != http.StatusOK || len(listed) != 1 {
		t.Fatalf("GET /woningen returned status %d and %d woningen, want 200 and 1", listResponse.Code, len(listed))
	}

	update := httptest.NewRequest(http.MethodPut, "/woningen/"+created.ID.String(), strings.NewReader(
		`{"naam":"Woning 1A","adres":"Voorbeeldstraat 1","type":"hoekwoning","project_id":"`+projectID.String()+`"}`,
	))
	updateResponse := httptest.NewRecorder()
	handler.ServeHTTP(updateResponse, update)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PUT /woningen/1 status = %d, want %d", updateResponse.Code, http.StatusOK)
	}

	remove := httptest.NewRequest(http.MethodDelete, "/woningen/"+created.ID.String(), nil)
	removeResponse := httptest.NewRecorder()
	handler.ServeHTTP(removeResponse, remove)
	if removeResponse.Code != http.StatusNoContent {
		t.Fatalf("DELETE /woningen/1 status = %d, want %d", removeResponse.Code, http.StatusNoContent)
	}

	get := httptest.NewRequest(http.MethodGet, "/woningen/"+created.ID.String(), nil)
	getResponse := httptest.NewRecorder()
	handler.ServeHTTP(getResponse, get)
	if getResponse.Code != http.StatusNotFound {
		t.Fatalf("GET /woningen/1 after delete status = %d, want %d", getResponse.Code, http.StatusNotFound)
	}
}

func TestListWoningenByProjectID(t *testing.T) {
	repository := newMemoryRepository()
	projectID := uuid.New()
	otherProjectID := uuid.New()
	woning1ID, woning2ID, woning3ID := uuid.New(), uuid.New(), uuid.New()
	repository.woningen[woning1ID] = Woning{ID: woning1ID, Naam: "Woning 1", Adres: "Straat 1", Type: "rijtjeshuis", ProjectID: projectID}
	repository.woningen[woning2ID] = Woning{ID: woning2ID, Naam: "Woning 2", Adres: "Straat 2", Type: "appartement", ProjectID: otherProjectID}
	repository.woningen[woning3ID] = Woning{ID: woning3ID, Naam: "Woning 3", Adres: "Straat 3", Type: "hoekwoning", ProjectID: projectID}
	handler := NewHandler(NewService(repository))

	request := httptest.NewRequest(http.MethodGet, "/woningen/project/"+projectID.String(), nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	var listed []WoningDTO
	if err := json.Unmarshal(response.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode filtered woning list: %v", err)
	}
	if response.Code != http.StatusOK || len(listed) != 2 {
		t.Fatalf("GET /woningen/project/%s returned status %d and %d woningen, want 200 and 2", projectID, response.Code, len(listed))
	}
	for _, woning := range listed {
		if woning.ProjectID != projectID {
			t.Errorf("returned woning with project_id %s, want %s", woning.ProjectID, projectID)
		}
	}
}

func TestListWoningenByInvalidProjectID(t *testing.T) {
	handler := NewHandler(NewService(newMemoryRepository()))

	for _, projectID := range []string{"not-a-uuid", uuid.Nil.String()} {
		request := httptest.NewRequest(http.MethodGet, "/woningen/project/"+projectID, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("GET /woningen/project/%s status = %d, want %d", projectID, response.Code, http.StatusBadRequest)
		}
	}
}

var _ Repository = (*memoryRepository)(nil)
