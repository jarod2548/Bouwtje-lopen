package project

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

func (s *Service) Create(ctx context.Context, p *Project) (*Project, error) {
	p, err := s.validate(p)
	if err != nil {
		return nil, err
	}
	if err := s.repository.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) List(ctx context.Context) ([]Project, error) {
	return s.repository.List(ctx)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (*Project, error) {
	if id == uuid.Nil {
		return nil, ErrProjectNotFound
	}
	return s.repository.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, p *Project) (*Project, error) {
	p, err := s.validate(p)
	if err != nil {
		return nil, err
	}
	p.ID = id
	if id == uuid.Nil {
		return nil, ErrProjectNotFound
	}
	if err := s.repository.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return ErrProjectNotFound
	}
	return s.repository.Delete(ctx, id)
}

func (s *Service) validate(p *Project) (*Project, error) {
	if p == nil {
		return nil, ErrInvalidProject
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return nil, ErrInvalidProjectName
	}
	return p, nil
}
