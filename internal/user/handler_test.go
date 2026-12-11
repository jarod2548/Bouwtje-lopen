package user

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
	users map[uuid.UUID]User
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{users: make(map[uuid.UUID]User)}
}

func (r *memoryRepository) Create(_ context.Context, u *User) error {
	for _, existing := range r.users {
		if existing.Email == u.Email {
			return ErrEmailExists
		}
	}
	u.ID = uuid.New()
	r.users[u.ID] = *u
	return nil
}

func (r *memoryRepository) List(_ context.Context) ([]User, error) {
	users := make([]User, 0, len(r.users))
	for _, u := range r.users {
		users = append(users, u)
	}
	return users, nil
}

func (r *memoryRepository) Get(_ context.Context, id uuid.UUID) (*User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return &u, nil
}

func (r *memoryRepository) Update(_ context.Context, u *User) error {
	if _, ok := r.users[u.ID]; !ok {
		return ErrUserNotFound
	}
	for id, existing := range r.users {
		if id != u.ID && existing.Email == u.Email {
			return ErrEmailExists
		}
	}
	r.users[u.ID] = *u
	return nil
}

func (r *memoryRepository) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := r.users[id]; !ok {
		return ErrUserNotFound
	}
	delete(r.users, id)
	return nil
}

func TestRESTUserLifecycle(t *testing.T) {
	handler := NewHandler(NewService(newMemoryRepository()))

	create := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(
		`{"name":"Ada Lovelace","email":"ada@example.com"}`,
	))
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, create)

	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /users status = %d, want %d", createResponse.Code, http.StatusCreated)
	}
	var created UserDTO
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created user: %v", err)
	}
	if created.ID == uuid.Nil || created.Name != "Ada Lovelace" {
		t.Fatalf("unexpected created user: %+v", created)
	}
	if got, want := createResponse.Header().Get("Location"), "/users/"+created.ID.String(); got != want {
		t.Fatalf("POST /users Location = %q, want %q", got, want)
	}

	getCreated := httptest.NewRequest(http.MethodGet, "/users/"+created.ID.String(), nil)
	getCreatedResponse := httptest.NewRecorder()
	handler.ServeHTTP(getCreatedResponse, getCreated)
	if getCreatedResponse.Code != http.StatusOK {
		t.Fatalf("GET /users/1 status = %d, want %d", getCreatedResponse.Code, http.StatusOK)
	}

	list := httptest.NewRequest(http.MethodGet, "/users", nil)
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, list)
	var listed []UserDTO
	if err := json.Unmarshal(listResponse.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode user list: %v", err)
	}
	if listResponse.Code != http.StatusOK || len(listed) != 1 {
		t.Fatalf("GET /users returned status %d and %d users, want 200 and 1", listResponse.Code, len(listed))
	}

	update := httptest.NewRequest(http.MethodPut, "/users/"+created.ID.String(), strings.NewReader(
		`{"name":"Ada Byron","email":"ada@example.com"}`,
	))
	updateResponse := httptest.NewRecorder()
	handler.ServeHTTP(updateResponse, update)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PUT /users/1 status = %d, want %d", updateResponse.Code, http.StatusOK)
	}

	remove := httptest.NewRequest(http.MethodDelete, "/users/"+created.ID.String(), nil)
	removeResponse := httptest.NewRecorder()
	handler.ServeHTTP(removeResponse, remove)
	if removeResponse.Code != http.StatusNoContent {
		t.Fatalf("DELETE /users/1 status = %d, want %d", removeResponse.Code, http.StatusNoContent)
	}

	get := httptest.NewRequest(http.MethodGet, "/users/"+created.ID.String(), nil)
	getResponse := httptest.NewRecorder()
	handler.ServeHTTP(getResponse, get)
	if getResponse.Code != http.StatusNotFound {
		t.Fatalf("GET /users/1 after delete status = %d, want %d", getResponse.Code, http.StatusNotFound)
	}
}

func TestCreateRejectsMissingFieldsAndDuplicateEmail(t *testing.T) {
	repository := newMemoryRepository()
	handler := NewHandler(NewService(repository))

	for _, body := range []string{
		`{"email":"ada@example.com"}`,
		`{"name":"Ada","email":"ada@example.com","unexpected":true}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("POST /users with %s status = %d, want %d", body, response.Code, http.StatusBadRequest)
		}
	}

	for i := 0; i < 2; i++ {
		request := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(
			`{"name":"Ada","email":"ada@example.com"}`,
		))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		want := http.StatusCreated
		if i == 1 {
			want = http.StatusConflict
		}
		if response.Code != want {
			t.Errorf("POST /users attempt %d status = %d, want %d", i+1, response.Code, want)
		}
	}
}

var _ Repository = (*memoryRepository)(nil)
