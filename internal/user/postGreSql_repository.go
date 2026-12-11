package user

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrEmailExists  = errors.New("email already exists")
	ErrInvalidUser  = errors.New("user must not be nil")
	ErrInvalidEmail = errors.New("email must not be empty")
	ErrInvalidName  = errors.New("name must not be empty")
	ErrUserNotFound = errors.New("user not found")
)

type Repository interface {
	Create(ctx context.Context, u *User) error
	List(ctx context.Context) ([]User, error)
	Get(ctx context.Context, id uuid.UUID) (*User, error)
	Update(ctx context.Context, u *User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(
	ctx context.Context,
	u *User,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if u == nil {
		return ErrInvalidUser
	}
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}

	u.Email = strings.TrimSpace(u.Email)
	if u.Email == "" {
		return ErrInvalidEmail
	}

	dbo := userDBOFromModel(u)
	err := r.db.WithContext(ctx).Create(&dbo).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrEmailExists
		}
		return err
	}
	u.ID = dbo.ID

	return nil
}

func (r *PostgresRepository) List(ctx context.Context) ([]User, error) {
	var dbos []UserDBO
	if err := r.db.WithContext(ctx).Order("id").Find(&dbos).Error; err != nil {
		return nil, err
	}
	users := make([]User, 0, len(dbos))
	for _, dbo := range dbos {
		users = append(users, dbo.ToModel())
	}
	return users, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*User, error) {
	var dbo UserDBO
	err := r.db.WithContext(ctx).First(&dbo, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	u := dbo.ToModel()
	return &u, nil
}

func (r *PostgresRepository) Update(ctx context.Context, u *User) error {
	if u == nil {
		return ErrInvalidUser
	}
	u.Email = strings.TrimSpace(u.Email)
	if u.Email == "" {
		return ErrInvalidEmail
	}

	result := r.db.WithContext(ctx).Model(&UserDBO{}).Where("id = ?", u.ID).Updates(
		map[string]interface{}{"name": u.Name, "email": u.Email},
	)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
			return ErrEmailExists
		}
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&UserDBO{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

// Compile-time check: ensure the implementation satisfies Repository.
var _ Repository = (*PostgresRepository)(nil)
