package handlers

import (
	"api/models"
	"api/services"
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"log"
	"net/http"
	"strconv"
)

const (
	IdIncorrect = 0
)

type crudHandler struct {
	postService services.PostsService
}

func newCrudHandler(postService services.PostsService) *crudHandler {
	return &crudHandler{
		postService: postService,
	}
}

func (h *crudHandler) RegisterRoutes(r *gin.RouterGroup) {
	// crud
	r.GET("", h.getPosts)
	r.POST("", h.createPost)
	r.GET("/:id", h.getPost)
	r.PUT("/:id", h.updatePost)
	r.DELETE("/:id", h.deletePost)

	// search
	r.GET("/search", h.searchPosts)
}

func (h *crudHandler) getPosts(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid page param")
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid limit param")
		return
	}

	offset := (page - 1) * limit

	posts, hasMore, err := h.postService.GetPosts(offset, limit)
	data := gin.H{
		"posts":   posts,
		"hasMore": hasMore,
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("error getting posts: %v", err)
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, data)
}

func (h *crudHandler) createPost(c *gin.Context) {
	var postDTO models.PostDTO
	if err := c.ShouldBindJSON(&postDTO); err != nil {
		respondError(c, http.StatusBadRequest, "invalid post data")
		return
	}
	if postDTO.Title == nil || postDTO.Body == nil {
		respondError(c, http.StatusBadRequest, "invalid post data")
		return
	}

	post, err := h.postService.CreatePost(&postDTO)
	if err != nil {
		log.Printf("error creating post: %v", err)
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, *post)
}

func (h *crudHandler) getPost(c *gin.Context) {
	id := getId(c)
	if id == IdIncorrect {
		return
	}
	post, err := h.postService.GetPost(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "post not found")
			return
		}
		log.Printf("error getting post: %v", err)
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, *post)
}

func (h *crudHandler) updatePost(c *gin.Context) {
	id := getId(c)
	if id == IdIncorrect {
		return
	}

	var postDTO models.PostDTO
	if err := c.ShouldBindJSON(&postDTO); err != nil {
		respondError(c, http.StatusBadRequest, "invalid post data")
		return
	}
	if postDTO.Title == nil && postDTO.Body == nil {
		respondError(c, http.StatusBadRequest, "invalid post data")
		return
	}

	post, err := h.postService.UpdatePost(id, &postDTO)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "post not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "error updating post")
		return
	}
	respondSuccess(c, *post)
}

func (h *crudHandler) deletePost(c *gin.Context) {
	id := getId(c)
	if id == IdIncorrect {
		return
	}

	if err := h.postService.DeletePost(id); err != nil {
		log.Println(err)
		log.Println(errors.Is(err, gorm.ErrRecordNotFound))
		respondError(c, http.StatusInternalServerError, "error updating post")
		return
	}
	respondSuccess(c, gin.H{"deleted": true})
}

func (h *crudHandler) searchPosts(c *gin.Context) {
	query := c.Query("q")

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid page param")
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid limit param")
		return
	}
	offset := (page - 1) * limit

	typesStr := c.QueryArray("searchTypes") // []string
	searchTypes := make([]models.SearchType, 0, len(typesStr))
	for _, t := range typesStr {
		searchTypes = append(searchTypes, models.SearchType(t))
	}

	posts, hasMore, err := h.postService.SearchPosts(query, offset, limit, searchTypes)
	if err != nil {
		log.Printf("error searching posts: %v", err)
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	data := gin.H{
		"posts":   posts,
		"hasMore": hasMore,
	}
	respondSuccess(c, data)
}

func getId(c *gin.Context) uint {
	if c.Param("id") == "" {
		respondError(c, http.StatusBadRequest, "invalid id")
		return IdIncorrect
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid id")
		return IdIncorrect
	}
	return uint(id)
}
