package handlers

import (
	"api/repositories"
	"api/services"
	"github.com/gin-gonic/gin"
)

type Router struct {
	crudHandler     *crudHandler
	healthHandler   *healthHandler
	settingsHandler *settingsHandler
}

func NewRouter(postService services.PostsService, magicNumbersRepo repositories.MagicNumbersRepository) *Router {
	return &Router{
		crudHandler:     newCrudHandler(postService),
		healthHandler:   newHealthHandler(),
		settingsHandler: newSettingsHandler(magicNumbersRepo),
	}
}

func (r *Router) RegisterRoutes(engine *gin.Engine) {
	postsGroup := engine.Group("/posts")
	r.crudHandler.RegisterRoutes(postsGroup)

	settingsGroup := engine.Group("/settings")
	r.settingsHandler.RegisterRoutes(settingsGroup)

	r.healthHandler.RegisterRoutes(engine)
}
