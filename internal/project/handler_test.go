package project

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
	projects map[uuid.UUID]Project
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{projects: make(map[uuid.UUID]Project)}
}

func (r *memoryRepository) Create(_ context.Context, p *Project) error {
	p.ID = uuid.New()
	r.projects[p.ID] = *p
	return nil
}

func (r *memoryRepository) List(context.Context) ([]Project, error) {
	projects := make([]Project, 0, len(r.projects))
	for _, p := range r.projects {
		projects = append(projects, p)
	}
	return projects, nil
}

func (r *memoryRepository) Get(_ context.Context, id uuid.UUID) (*Project, error) {
	p, ok := r.projects[id]
	if !ok {
		return nil, ErrProjectNotFound
	}
	return &p, nil
}

func (r *memoryRepository) Update(_ context.Context, p *Project) error {
	if _, ok := r.projects[p.ID]; !ok {
		return ErrProjectNotFound
	}
	r.projects[p.ID] = *p
	return nil
}

func (r *memoryRepository) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := r.projects[id]; !ok {
		return ErrProjectNotFound
	}
	delete(r.projects, id)
	return nil
}

func TestRESTProjectLifecycle(t *testing.T) {
	handler := NewHandler(NewService(newMemoryRepository()))

	create := httptest.NewRequest(http.MethodPost, "/projects", strings.NewReader(`{"name":"Renovatie"}`))
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, create)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /projects status = %d, want %d", createResponse.Code, http.StatusCreated)
	}
	var created ProjectDTO
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created project: %v", err)
	}
	if created.ID == uuid.Nil || created.Name != "Renovatie" {
		t.Fatalf("unexpected created project: %+v", created)
	}

	list := httptest.NewRequest(http.MethodGet, "/projects", nil)
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, list)
	var listed []ProjectDTO
	if err := json.Unmarshal(listResponse.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode project list: %v", err)
	}
	if listResponse.Code != http.StatusOK || len(listed) != 1 {
		t.Fatalf("GET /projects returned status %d and %d projects, want 200 and 1", listResponse.Code, len(listed))
	}

	update := httptest.NewRequest(http.MethodPut, "/projects/"+created.ID.String(), strings.NewReader(`{"name":"Uitbouw"}`))
	updateResponse := httptest.NewRecorder()
	handler.ServeHTTP(updateResponse, update)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PUT /projects/%s status = %d, want %d", created.ID, updateResponse.Code, http.StatusOK)
	}

	remove := httptest.NewRequest(http.MethodDelete, "/projects/"+created.ID.String(), nil)
	removeResponse := httptest.NewRecorder()
	handler.ServeHTTP(removeResponse, remove)
	if removeResponse.Code != http.StatusNoContent {
		t.Fatalf("DELETE /projects/1 status = %d, want %d", removeResponse.Code, http.StatusNoContent)
	}

	get := httptest.NewRequest(http.MethodGet, "/projects/"+created.ID.String(), nil)
	getResponse := httptest.NewRecorder()
	handler.ServeHTTP(getResponse, get)
	if getResponse.Code != http.StatusNotFound {
		t.Fatalf("GET /projects/%s after delete status = %d, want %d", created.ID, getResponse.Code, http.StatusNotFound)
	}
}

var _ Repository = (*memoryRepository)(nil)
