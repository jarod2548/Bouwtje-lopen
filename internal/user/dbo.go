package user

import "github.com/google/uuid"

type UserDBO struct {
	ID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name  string    `gorm:"not null"`
	Email string    `gorm:"not null;uniqueIndex"`
}

func (UserDBO) TableName() string {
	return "users"
}

func (dbo UserDBO) ToModel() User {
	return User{
		ID:    dbo.ID,
		Name:  dbo.Name,
		Email: dbo.Email,
	}
}

func userDBOFromModel(u *User) UserDBO {
	return UserDBO{
		ID:    u.ID,
		Name:  u.Name,
		Email: u.Email,
	}
}
