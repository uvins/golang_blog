package routes

import (
	"NeuroToxic/controllers"
	"NeuroToxic/middlewares"
	"database/sql"
	"github.com/gin-gonic/gin"
)

const secretKey = "qvfdjIqnfdvKKKKlsdfsnld"

func SetupRoutes(r *gin.Engine, db *sql.DB) {
	r.POST("/api/posts/add", controllers.AddPostHandler(db))
	r.POST("/api/comments/add", controllers.AddCommentHandler(db))
	r.POST("/api/users/register", controllers.SignUpHandler(db))

	r.GET("/api/posts/list", middlewares.AuthMiddleware(secretKey), controllers.GetPostHandler(db))
	r.GET("/api/comments/list", controllers.GetCommentHandler(db))
	r.GET("/api/users/signin", controllers.SignInHandler(db))

	r.PUT("/api/comments/update", controllers.UpdateCommentHandler(db))
	r.PUT("/api/posts/update", controllers.UpdatePostHandler(db))

	r.DELETE("/api/comments/delete", controllers.DeleteCommentHandler(db))
	r.DELETE("/api/posts/delete", controllers.DeletePostHandler(db))
}
