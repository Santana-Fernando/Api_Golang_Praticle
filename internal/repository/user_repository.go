package repository

import (
	"Api_Golang_Praticle/internal/domain"
	"gorm.io/gorm"
)

type UserRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
    return &UserRepository{db: db}
}

func (r *UserRepository) GetAll() []domain.User {
    var users []domain.User
    r.db.Find(&users)
    return users
}

func (r *UserRepository) Create(user *domain.User) error {
    return r.db.Create(user).Error
}

func (r *UserRepository) Update(user *domain.User) error {
    return r.db.Save(user).Error
}

func (r *UserRepository) Delete(id uint) error {
    result := r.db.Delete(&domain.User{}, id)

    if result.RowsAffected == 0 {
        return gorm.ErrRecordNotFound
    }

    return result.Error
}