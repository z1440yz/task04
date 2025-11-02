package handlers

import (
	"gocode/task04/handlers/dto"
	"gocode/task04/models"
	"gocode/task04/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateComment(c *gin.Context) {
	var req dto.CreateComment

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求的数据格式错误，请检查内容"})
		return
	}

	userID, exist := c.Get("userID")
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	commentService := services.NewCommentService(db)

	_, err := commentService.CreateComment(req.Content, userID.(uint), req.PostID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var result models.Comment
	if err := db.Preload("User").
		Preload("Post").
		Preload("Post.User").
		First(&result).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建成功，但无法加载详情"})
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func GetCommentByPostID(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	postID := c.Param("id")

	var comments []models.Comment
	if err := db.Preload("User").
		Where("post_id = ?", postID).
		Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取评论失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": comments})
}
