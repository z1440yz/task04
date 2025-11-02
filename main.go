package main

import (
	"github.com/gin-gonic/gin"
	"gocode/task04/logger"
	"gocode/task04/middleware"
	"gocode/task04/models"
	"gocode/task04/routes"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
	"time"
)

var DB *gorm.DB

func main() {
	var err error

	dsn := "root:123456@tcp(192.168.70.130:3306)/go_test?charset=utf8mb4&parseTime=True&loc=Local"

	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Error("连接mysql失败", map[string]interface{}{
			"error": err.Error(),
		})
		log.Fatal("连接数据库失败", err)
	}

	logger.Info("数据库连接成功", nil)

	DB = DB.Debug()

	err = DB.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{})
	if err != nil {
		logger.Error("数据库迁移失败", map[string]interface{}{
			"error": err.Error(),
		})
		log.Fatal("迁移数据失败", err)
	}

	logger.Info("数据库已自动创建或更新", nil)

	//password := "123456"
	//hashPassword, err := utils.HashPassword(password)
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//user := models.User{
	//	Username: "Alice",
	//	Password: hashPassword,
	//	Email:    "Alice@a.com",
	//}
	//
	//result := DB.Create(&user)
	//if result.Error != nil {
	//	log.Fatal("创建用户失败", result.Error)
	//}
	//
	//log.Println("创建用户成功")
	//
	//isMatch := utils.CheckPasswordHash("123456", user.Password)
	//if !isMatch {
	//	log.Println("密码错误")
	//} else {
	//	log.Println("密码正确")
	//}
	//
	//post := models.Post{
	//	Title:   "我的第一篇文章",
	//	Content: "Hello World!",
	//	UserID:  user.ID,
	//}
	//
	//result = DB.Create(&post)
	//if result.Error != nil {
	//	log.Fatal("发表博客失败", result.Error)
	//}
	//
	//log.Println("发表博客成功")
	//
	//comment := models.Comment{
	//	UserID:  user.ID,
	//	PostID:  post.ID,
	//	Content: "博客不错!",
	//}
	//
	//result = DB.Create(&comment)
	//if result.Error != nil {
	//	log.Fatal("评论失败", result.Error)
	//}
	//
	//fmt.Println("评论成功")

	//启动路由
	r := gin.Default()

	r.Use(middleware.ErrorHandler())

	r.Use(func(c *gin.Context) {
		c.Set("db", DB)
		c.Next()
	})

	routes.SetupRouter(r)

	logger.Info("服务器启动成功", map[string]interface{}{
		"port":    8080,
		"env":     "development",
		"startAt": time.Now().Format("2006-01-02 15:04:05"),
	})

	log.Println("服务器启动中，访问http://localhost:8080")

	//启动http服务
	// 启动 HTTP 服务
	if err := r.Run(":8080"); err != nil {
		logger.Error("服务器启动失败", map[string]interface{}{
			"error": err.Error(),
		})
		log.Fatal("服务器启动失败:", err)
	} //监听8080端口

}
