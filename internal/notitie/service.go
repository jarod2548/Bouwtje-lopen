package notitie

import (
	"Bouwtje-lopen/internal/cloudinary"
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Service struct {
	repository        Repository
	cloudinaryService *cloudinary.Service
}

func NewService(repository Repository, cloudinaryService *cloudinary.Service) *Service {
	return &Service{
		repository:        repository,
		cloudinaryService: cloudinaryService,
	}
}

func (s *Service) Create(ctx context.Context, n *CreateNotitieInput) (*Notitie, error) {

	notitie, err := s.validate(n.Notitie)
	if err != nil {
		return nil, err
	}
	if n.FotoBase64 != "" {
		imageBytes, err := base64.StdEncoding.DecodeString(n.FotoBase64)
		if err != nil {
			return nil, fmt.Errorf("invalid image: %w", err)
		}
		fotoUrl, err := s.cloudinaryService.UploadImage(ctx, imageBytes)
		if err != nil {
			return nil, err
		}
		notitie.FotoUrl = &fotoUrl
	}

	if err := s.repository.Create(ctx, n.Notitie); err != nil {
		return nil, err
	}
	return n.Notitie, nil
}

func (s *Service) List(ctx context.Context) ([]Notitie, error) {
	return s.repository.List(ctx)
}

func (s *Service) ListByWoningID(ctx context.Context, woningID uuid.UUID) ([]Notitie, error) {
	if woningID == uuid.Nil {
		return nil, ErrInvalidWoningID
	}
	return s.repository.ListByWoningID(ctx, woningID)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (*Notitie, error) {
	if id == uuid.Nil {
		return nil, ErrNotitieNotFound
	}
	return s.repository.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, n *Notitie) (*Notitie, error) {
	n, err := s.validate(n)
	if err != nil {
		return nil, err
	}
	n.ID = id
	if id == uuid.Nil {
		return nil, ErrNotitieNotFound
	}
	if err := s.repository.Update(ctx, n); err != nil {
		return nil, err
	}
	return n, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return ErrNotitieNotFound
	}
	return s.repository.Delete(ctx, id)
}

func (s *Service) validate(n *Notitie) (*Notitie, error) {
	if n == nil {
		return nil, ErrInvalidNotitie
	}
	if n.WoningID == uuid.Nil {
		return nil, ErrInvalidWoningID
	}
	n.Titel = strings.TrimSpace(n.Titel)
	n.Tekst = strings.TrimSpace(n.Tekst)
	if n.Titel == "" {
		return nil, ErrInvalidTitel
	}
	if n.Tekst == "" {
		return nil, ErrInvalidTekst
	}
	return n, nil
}
