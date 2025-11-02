package services

import (
	"gocode/task04/models"

	"gorm.io/gorm"
)

type CommentService struct {
	DB *gorm.DB
}

func NewCommentService(db *gorm.DB) *CommentService {
	return &CommentService{
		DB: db,
	}
}

func (c *CommentService) CreateComment(content string, userID uint, postID uint) (*models.Comment, error) {
	comment := &models.Comment{
		Content: content,
		UserID:  userID,
		PostID:  postID,
	}

	if err := c.DB.Create(comment).Error; err != nil {
		return nil, err
	}

	return comment, nil
}
