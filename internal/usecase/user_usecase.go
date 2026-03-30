package usecase

import "Api_Golang_Praticle/internal/domain"

type UserRepository interface {
	GetAll() []domain.User
	Create(user *domain.User) error
}

type UserUseCase struct {
	repo UserRepository
}

func NewUserUseCase(r UserRepository) *UserUseCase {
	return &UserUseCase{repo: r}
}

func (u *UserUseCase) GetUsers() []domain.User {
	return u.repo.GetAll()
}

func (u *UserUseCase) CreateUser(user *domain.User) error {
	return u.repo.Create(user)
}