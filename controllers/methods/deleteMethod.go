package methods

import (
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

func DeleteCommentMethod(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		commentId := c.PostForm("id")

		_, err := db.Query("DELETE FROM comments WHERE id = $1;", commentId)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func DeletePostMethod(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		postId := c.PostForm("id")

		_, err := db.Exec("DELETE FROM posts WHERE id = $1", postId)
		if err != nil {
			fmt.Println(err)
			c.Status(http.StatusInternalServerError)
			return
		}

		c.Status(http.StatusOK)
	}
}
