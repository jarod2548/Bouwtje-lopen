package user

import "github.com/google/uuid"

type UserDTO struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
}

func (dto UserDTO) ToModel() *User {
	return &User{
		ID:    dto.ID,
		Name:  dto.Name,
		Email: dto.Email,
	}
}

func userDTOFromModel(u User) UserDTO {
	return UserDTO{
		ID:    u.ID,
		Name:  u.Name,
		Email: u.Email,
	}
}
