package controllers

import (
	"NeuroToxic/controllers/methods"
	"database/sql"
	"github.com/gin-gonic/gin"
)

func DeleteCommentHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		methods.DeleteCommentMethod(db)(c)
	}
}

func UpdateCommentHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		methods.UpdateCommentMethod(db)(c)
	}
}

func GetCommentHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		methods.GetCommentMethod(db)(c)
	}
}

func AddCommentHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		methods.AddCommentMethod(db)(c)
	}
}
