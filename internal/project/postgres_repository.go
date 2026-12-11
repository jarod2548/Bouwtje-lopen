package project

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInvalidProject     = errors.New("project must not be nil")
	ErrInvalidProjectName = errors.New("project name must not be empty")
	ErrProjectNotFound    = errors.New("project not found")
)

type Repository interface {
	Create(ctx context.Context, p *Project) error
	List(ctx context.Context) ([]Project, error)
	Get(ctx context.Context, id uuid.UUID) (*Project, error)
	Update(ctx context.Context, p *Project) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, p *Project) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if p == nil {
		return ErrInvalidProject
	}
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	dbo := projectDBOFromModel(p)
	if err := r.db.WithContext(ctx).Create(&dbo).Error; err != nil {
		return err
	}
	p.ID = dbo.ID
	return nil
}

func (r *PostgresRepository) List(ctx context.Context) ([]Project, error) {
	var dbos []ProjectDBO
	if err := r.db.WithContext(ctx).Order("id").Find(&dbos).Error; err != nil {
		return nil, err
	}
	projects := make([]Project, 0, len(dbos))
	for _, dbo := range dbos {
		projects = append(projects, dbo.ToModel())
	}
	return projects, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*Project, error) {
	var dbo ProjectDBO
	err := r.db.WithContext(ctx).First(&dbo, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProjectNotFound
	}
	if err != nil {
		return nil, err
	}
	p := dbo.ToModel()
	return &p, nil
}

func (r *PostgresRepository) Update(ctx context.Context, p *Project) error {
	if p == nil {
		return ErrInvalidProject
	}
	result := r.db.WithContext(ctx).Model(&ProjectDBO{}).Where("id = ?", p.ID).Updates(
		map[string]interface{}{"name": p.Name},
	)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrProjectNotFound
	}
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&ProjectDBO{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrProjectNotFound
	}
	return nil
}

var _ Repository = (*PostgresRepository)(nil)
