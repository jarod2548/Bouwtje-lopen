package woning

import (
	"context"
	"strings"

	"github.com/google/uuid"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Create(ctx context.Context, w *Woning) (*Woning, error) {
	w, err := s.validate(w)
	if err != nil {
		return nil, err
	}
	if err := s.repository.Create(ctx, w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) List(ctx context.Context) ([]Woning, error) {
	return s.repository.List(ctx)
}

func (s *Service) ListByProjectID(ctx context.Context, projectID uuid.UUID) ([]Woning, error) {
	if projectID == uuid.Nil {
		return nil, ErrInvalidProjectID
	}
	return s.repository.ListByProjectID(ctx, projectID)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (*Woning, error) {
	if id == uuid.Nil {
		return nil, ErrWoningNotFound
	}
	return s.repository.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, w *Woning) (*Woning, error) {
	w, err := s.validate(w)
	if err != nil {
		return nil, err
	}
	w.ID = id
	if id == uuid.Nil {
		return nil, ErrWoningNotFound
	}
	if err := s.repository.Update(ctx, w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return ErrWoningNotFound
	}
	return s.repository.Delete(ctx, id)
}

func (s *Service) validate(w *Woning) (*Woning, error) {
	if w == nil {
		return nil, ErrInvalidWoning
	}
	if w.ProjectID == uuid.Nil {
		return nil, ErrInvalidProjectID
	}
	w.Naam = strings.TrimSpace(w.Naam)
	w.Adres = strings.TrimSpace(w.Adres)
	if w.Naam == "" {
		return nil, ErrInvalidWoningNaam
	}
	if w.Adres == "" {
		return nil, ErrInvalidWoningAdres
	}
	if w.Type == "" {
		return nil, ErrInvalidWoningType
	}
	return w, nil
}
