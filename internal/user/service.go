package user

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

func (s *Service) Create(ctx context.Context, u *User) (*User, error) {
	u, err := s.validate(u)
	if err != nil {
		return nil, err
	}
	if err := s.repository.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repository.List(ctx)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (*User, error) {
	if id == uuid.Nil {
		return nil, ErrUserNotFound
	}
	return s.repository.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, u *User) (*User, error) {
	u, err := s.validate(u)
	if err != nil {
		return nil, err
	}
	u.ID = id
	if id == uuid.Nil {
		return nil, ErrUserNotFound
	}
	if err := s.repository.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return ErrUserNotFound
	}
	return s.repository.Delete(ctx, id)
}

func (s *Service) validate(u *User) (*User, error) {
	if u == nil {
		return nil, ErrInvalidUser
	}
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.TrimSpace(u.Email)
	if u.Name == "" {
		return nil, ErrInvalidName
	}
	if u.Email == "" {
		return nil, ErrInvalidEmail
	}
	return u, nil
}
