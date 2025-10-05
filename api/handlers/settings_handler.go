package handlers

import (
	"api/models"
	"api/repositories"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
)

type settingsHandler struct {
	magicNumbersRepo repositories.MagicNumbersRepository
}

func newSettingsHandler(repo repositories.MagicNumbersRepository) *settingsHandler {
	return &settingsHandler{
		magicNumbersRepo: repo,
	}
}

func (h *settingsHandler) RegisterRoutes(engine *gin.RouterGroup) {
	engine.GET("magic-numbers", h.handleMagicNumbers)
	engine.PUT("magic-numbers", h.handleUpdateMagicNumbers)
}

func (h *settingsHandler) handleMagicNumbers(c *gin.Context) {
	data, err := h.magicNumbersRepo.GetAll()
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, data)
}

func (h *settingsHandler) handleUpdateMagicNumbers(c *gin.Context) {
	var request []models.MagicNumber
	if err := c.ShouldBindJSON(&request); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	for _, m := range request {
		err := h.magicNumbersRepo.Update(&m)
		if err != nil {
			log.Printf("Error updating magic number: %v", err)
			respondError(c, http.StatusInternalServerError, err.Error())
			return
		}
	}

	respondSuccess(c, "ok")
}
