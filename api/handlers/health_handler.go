package handlers

import (
	"github.com/gin-gonic/gin"
)

type healthHandler struct {
}

func newHealthHandler() *healthHandler {
	return &healthHandler{}
}

func (h *healthHandler) RegisterRoutes(engine *gin.Engine) {
	engine.GET("/ping", func(c *gin.Context) {
		respondSuccess(c, "pong")
	})
}
