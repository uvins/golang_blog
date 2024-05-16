package methods

import (
	"NeuroToxic/models"
	"database/sql"
	"errors"
	"fmt"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"net/http"
)

func SignUpMethod(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("SignUpMethod")

		name := c.PostForm("name")
		username := c.PostForm("username")
		password := c.PostForm("password")

		fmt.Println(name, username, password)

		_, err := db.Exec("INSERT INTO users (name, username, password) VALUES ($1, $2, $3)", name, username, password)
		if err != nil {
			c.JSON(200, gin.H{
				"message": err.Error(),
			})
		}

		c.JSON(200, gin.H{
			"message": "User created successfully",
		})
	}
}

func SignInMethod(db *sql.DB, secretKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("SignInMethod")

		username := c.Query("username")
		password := c.Query("password")

		// Проверка наличия пользователя в базе данных
		row := db.QueryRow("SELECT id, username, password FROM users WHERE username = $1 AND password = $2", username, password)

		var foundUser models.User
		err := row.Scan(&foundUser.ID, &foundUser.Username, &foundUser.Password)

		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Sql no rows"})
			}
			return
		}

		// Создание токена JWT
		tokenJwt := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"id":       foundUser.ID,
			"username": foundUser.Username,
		})

		token, err := tokenJwt.SignedString([]byte(secretKey))

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "tokenJwt.SignedString error"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"token": token})
	}
}
