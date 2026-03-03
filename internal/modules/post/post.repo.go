package post

import (
	"go-gin-server/internal/models"

	"gorm.io/gorm"
)

type PostRepo struct {
	db *gorm.DB
}

func NewPostRepo(db *gorm.DB) *PostRepo {
	return &PostRepo{db: db}
}

func (r *PostRepo) Create(post *models.Post) error {
	return r.db.Create(post).Error
}

func (r *PostRepo) FindByEmail(email string) (*models.Post, error) {
	var post models.Post

	err := r.db.Where("email = ?", email).First(&post).Error

	return &post, err
}
