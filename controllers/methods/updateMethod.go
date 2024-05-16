package methods

import (
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
)

func UpdatePostMethod(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		postId := c.PostForm("id")
		newTitle := c.PostForm("title")
		newPreviewText := c.PostForm("preview_text")
		newBody := c.PostForm("body")

		fmt.Println(postId)

		_, err := db.Query(`
			UPDATE posts 
			SET 
				body = CASE 
							WHEN $1 <> '' THEN $1
							ELSE body
						END,
				preview_text = CASE 
									WHEN $2 <> '' THEN $2
									ELSE preview_text
								END,
				title = CASE 
							WHEN $3 <> '' THEN $3
							ELSE title
						END
			WHERE id = $4;
		`, newBody, newPreviewText, newTitle, postId)
		if err != nil {
			fmt.Println(err)
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Successfully updated post",
		})
	}
}

func UpdateCommentMethod(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		commentId := c.PostForm("id")
		newComment := c.PostForm("comment")

		url := "http://127.0.0.1:8000/" + newComment // Connecting to check comment-toxic service
		resp, err := http.Get(url)

		if err != nil {
			fmt.Println(err)
		}

		defer func(Body io.ReadCloser) {
			err := Body.Close()
			if err != nil {

			}
		}(resp.Body)

		body, err := io.ReadAll(resp.Body)
		fmt.Println(string(body))

		var checkToxic int8
		if string(body) == "{\"result\":\"[1]\"}" {
			checkToxic = 1
		} else if string(body) == "{\"result\":\"[0]\"}" {
			checkToxic = 0

			_, err = db.Query("UPDATE comments SET text = $1 WHERE id = $2;", newComment, commentId)
			if err != nil {
				return
			}
		} else {
			fmt.Println("Возникла ошибка при получении результата.")
		}

		c.JSON(http.StatusOK, gin.H{
			"message": checkToxic,
		})
	}
}
