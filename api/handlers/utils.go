package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func respondError(c *gin.Context, code int, msg string) {
	c.JSON(code, gin.H{"error": msg})
}

func respondSuccess(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}
