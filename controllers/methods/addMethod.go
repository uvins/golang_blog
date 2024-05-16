package methods

import (
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
)

func AddPostMethod(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		title := c.PostForm("title")
		body := c.PostForm("body")
		previewText := c.PostForm("preview_text")

		// _, err := db.Exec("INSERT INTO posts (title, body, preview_text) VALUES ($1, $2, $3)", title, body, previewText)
		// if err != nil {
		// 	fmt.Println(err)
		// }
		c.JSON(http.StatusOK, gin.H{
			"title":        title,
			"body":         body,
			"preview_text": previewText,
		})
	}
}

func AddCommentMethod(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		comment := c.PostForm("comment")
		postId := c.PostForm("post_id")

		fmt.Println(comment)
		fmt.Println(postId)

		url := "http://127.0.0.1:8000/" + comment // Connecting to check comment-toxic service
		resp, err := http.Get(url)

		if err != nil {
			fmt.Println(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error fetching toxicity result"})
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error reading response body"})
			return
		}
		fmt.Println(string(body))

		var checkToxic int8

		// Check comment toxic or not
		if string(body) == "{\"result\":\"[1]\"}" {
			checkToxic = 1
		} else if string(body) == "{\"result\":\"[0]\"}" {
			checkToxic = 0

			_, err = db.Exec("INSERT INTO comments (text, post_id) values ($1, $2)", comment, postId)
			if err != nil {
				fmt.Println(err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "error inserting comment into database"})
				return
			}
		} else {
			fmt.Println("Error: unexpected result")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unexpected result from toxicity service"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": checkToxic,
		})
	}
}
