package project

type CreateProjectDTO struct {
	Name string `json:"name"`
}

func (dto CreateProjectDTO) ToModel() *Project {
	return &Project{
		Name: dto.Name,
	}
}
