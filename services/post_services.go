package services

import (
	"gocode/task04/models"

	"gorm.io/gorm"
)

type PostService struct {
	DB *gorm.DB
}

func NewPostService(db *gorm.DB) *PostService {
	return &PostService{
		DB: db,
	}
}

func (s *PostService) CreatePost(title string, content string, userID uint) (*models.Post, error) {
	post := &models.Post{
		Title:   title,
		Content: content,
		UserID:  userID,
	}

	if err := s.DB.Create(post).Error; err != nil {
		return nil, err
	}

	return post, nil
}
