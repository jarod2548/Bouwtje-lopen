package woning

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInvalidWoning      = errors.New("woning must not be nil")
	ErrInvalidWoningNaam  = errors.New("woning name must not be empty")
	ErrInvalidWoningAdres = errors.New("woning address must not be empty")
	ErrInvalidWoningType  = errors.New("woning type must not be empty")
	ErrInvalidProjectID   = errors.New("project ID must not be empty")
	ErrWoningNotFound     = errors.New("woning not found")
)

type Repository interface {
	Create(ctx context.Context, w *Woning) error
	List(ctx context.Context) ([]Woning, error)
	ListByProjectID(ctx context.Context, projectID uuid.UUID) ([]Woning, error)
	Get(ctx context.Context, id uuid.UUID) (*Woning, error)
	Update(ctx context.Context, w *Woning) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, w *Woning) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if w == nil {
		return ErrInvalidWoning
	}
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	dbo := WoningDBOFromModel(*w)
	if err := r.db.WithContext(ctx).Create(&dbo).Error; err != nil {
		return err
	}
	w.ID = dbo.ID
	return nil
}

func (r *PostgresRepository) List(ctx context.Context) ([]Woning, error) {
	var dbos []WoningDBO
	if err := r.db.WithContext(ctx).Order("id").Find(&dbos).Error; err != nil {
		return nil, err
	}
	woningen := make([]Woning, 0, len(dbos))
	for _, dbo := range dbos {
		woningen = append(woningen, dbo.ToModel())
	}
	return woningen, nil
}

func (r *PostgresRepository) ListByProjectID(ctx context.Context, projectID uuid.UUID) ([]Woning, error) {
	var dbos []WoningDBO
	if err := r.db.WithContext(ctx).Where("project_id = ?", projectID).Order("id").Find(&dbos).Error; err != nil {
		return nil, err
	}
	woningen := make([]Woning, 0, len(dbos))
	for _, dbo := range dbos {
		woningen = append(woningen, dbo.ToModel())
	}
	return woningen, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*Woning, error) {
	var dbo WoningDBO
	err := r.db.WithContext(ctx).First(&dbo, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrWoningNotFound
	}
	if err != nil {
		return nil, err
	}
	w := dbo.ToModel()
	return &w, nil
}

func (r *PostgresRepository) Update(ctx context.Context, w *Woning) error {
	if w == nil {
		return ErrInvalidWoning
	}
	result := r.db.WithContext(ctx).Model(&WoningDBO{}).Where("id = ?", w.ID).Updates(
		map[string]interface{}{"naam": w.Naam, "adres": w.Adres, "type": w.Type},
	)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrWoningNotFound
	}
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&WoningDBO{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrWoningNotFound
	}
	return nil
}

var _ Repository = (*PostgresRepository)(nil)
