package methods

import (
	"NeuroToxic/models"
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

func GetPostMethod(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, exists := c.Get("id")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user ID from context"})
			return
		}

		rows, err := db.Query("SELECT * FROM posts")

		if err != nil {
			fmt.Println(err)
			c.Status(http.StatusInternalServerError)
			return
		}
		defer func(rows *sql.Rows) {
			err := rows.Close()
			if err != nil {

			}
		}(rows)

		var posts []models.Post

		for rows.Next() {
			var id int
			var title string
			var previewText string
			var body string
			var likes int
			var dislikes int
			var createdAt string

			err = rows.Scan(&id, &title, &previewText, &body, &createdAt, &likes, &dislikes)

			if err != nil {
				fmt.Println(err)
				c.Status(http.StatusInternalServerError)
				return
			}
			post := models.Post{ID: id, Title: title, PreviewText: previewText, Body: body, Likes: likes, Dislikes: dislikes, CreatedAt: createdAt}
			posts = append(posts, post)
		}

		c.JSON(http.StatusOK, gin.H{"comments": posts})
	}
}

func GetCommentMethod(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query("SELECT * FROM comments")

		if err != nil {
			fmt.Println(err)
			c.Status(http.StatusInternalServerError)
			return
		}
		defer func(rows *sql.Rows) {
			err := rows.Close()
			if err != nil {

			}
		}(rows)

		var comments []models.Comment

		for rows.Next() {
			var id int
			var text string
			var postID int
			var createdAt string

			err = rows.Scan(&id, &postID, &text, &createdAt)

			fmt.Printf("id: %T, text: %T, postId: %T, createdAt: %T\n", id, text, postID, createdAt)

			if err != nil {
				fmt.Println(err)
				c.Status(http.StatusInternalServerError)
				return
			}
			comment := models.Comment{ID: id, Text: text, PostId: postID, CreatedAt: createdAt}
			comments = append(comments, comment)
		}

		c.JSON(http.StatusOK, gin.H{"comments": comments})
	}
}
