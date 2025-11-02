package routes

import (
	"gocode/task04/handlers"
	"gocode/task04/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	//公共路由
	public := r.Group("/api")
	{
		public.POST("register", handlers.RegisterHandler)
		public.POST("login", handlers.LoginHandler)
		public.GET("posts", middleware.GetPosts)
		public.GET("posts/:id", middleware.GetPostByID)
		public.GET("posts/:id/comments", handlers.GetCommentByPostID)
	}

	private := r.Group("/api")
	private.Use(middleware.AuthMiddleware())
	{
		private.POST("posts", middleware.CreatePost)
		private.PUT("posts/:id", middleware.UpdatePost)
		private.DELETE("posts/:id", middleware.DeletePost)
		private.POST("comments", handlers.CreateComment)
	}
}
