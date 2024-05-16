package controllers

import (
	"NeuroToxic/controllers/methods"
	"database/sql"
	"github.com/gin-gonic/gin"
)

func DeletePostHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		methods.DeletePostMethod(db)(c)
	}
}

func UpdatePostHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		methods.UpdatePostMethod(db)(c)
	}
}

func GetPostHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		methods.GetPostMethod(db)(c)
	}
}

func AddPostHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		methods.AddPostMethod(db)(c)
	}
}
