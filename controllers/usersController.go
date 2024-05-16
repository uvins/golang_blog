package controllers

import (
	"NeuroToxic/controllers/methods"
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
)

const secretKey = "qvfdjIqnfdvKKKKlsdfsnld"

func SignUpHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("SignUpHandler")

		methods.SignUpMethod(db)(c)
	}
}

func SignInHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println("SignInHandler")

		methods.SignInMethod(db, secretKey)(c)
	}
}
