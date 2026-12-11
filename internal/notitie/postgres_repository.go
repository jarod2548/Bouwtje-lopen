package notitie

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalidNotitie  = errors.New("notitie must not be nil")
	ErrInvalidTitel    = errors.New("titel must not be empty")
	ErrInvalidTekst    = errors.New("tekst must not be empty")
	ErrNotitieNotFound = errors.New("notitie not found")
	ErrInvalidWoningID = errors.New("woningid must be a valid UUID")
	ErrWoningNotFound  = errors.New("woning not found")
)

type Repository interface {
	Create(ctx context.Context, n *Notitie) error
	List(ctx context.Context) ([]Notitie, error)
	ListByWoningID(ctx context.Context, woningID uuid.UUID) ([]Notitie, error)
	Get(ctx context.Context, id uuid.UUID) (*Notitie, error)
	Update(ctx context.Context, n *Notitie) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, n *Notitie) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if n == nil {
		return ErrInvalidNotitie
	}
	if n.WoningID == uuid.Nil {
		return ErrInvalidWoningID
	}
	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}
	dbo := notitieDBOFromModel(n)
	if err := r.db.WithContext(ctx).Omit(clause.Associations).Create(&dbo).Error; err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			return ErrWoningNotFound
		}
		return err
	}
	n.ID = dbo.ID
	return nil
}

func (r *PostgresRepository) List(ctx context.Context) ([]Notitie, error) {
	var dbos []NotitieDBO
	if err := r.db.WithContext(ctx).Order("id").Find(&dbos).Error; err != nil {
		return nil, err
	}
	notities := make([]Notitie, 0, len(dbos))
	for _, dbo := range dbos {
		notities = append(notities, dbo.ToModel())
	}
	return notities, nil
}

func (r *PostgresRepository) ListByWoningID(ctx context.Context, woningID uuid.UUID) ([]Notitie, error) {
	var dbos []NotitieDBO
	if err := r.db.WithContext(ctx).Where("woning_id = ?", woningID).Order("id").Find(&dbos).Error; err != nil {
		return nil, err
	}
	notities := make([]Notitie, 0, len(dbos))
	for _, dbo := range dbos {
		notities = append(notities, dbo.ToModel())
	}
	return notities, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*Notitie, error) {
	var dbo NotitieDBO
	err := r.db.WithContext(ctx).First(&dbo, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotitieNotFound
	}
	if err != nil {
		return nil, err
	}
	n := dbo.ToModel()
	return &n, nil
}

func (r *PostgresRepository) Update(ctx context.Context, n *Notitie) error {
	if n == nil {
		return ErrInvalidNotitie
	}
	if n.WoningID == uuid.Nil {
		return ErrInvalidWoningID
	}
	result := r.db.WithContext(ctx).Model(&NotitieDBO{}).Where("id = ?", n.ID).Updates(
		map[string]interface{}{"woning_id": n.WoningID, "titel": n.Titel, "tekst": n.Tekst},
	)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrForeignKeyViolated) {
			return ErrWoningNotFound
		}
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotitieNotFound
	}
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&NotitieDBO{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotitieNotFound
	}
	return nil
}

var _ Repository = (*PostgresRepository)(nil)
