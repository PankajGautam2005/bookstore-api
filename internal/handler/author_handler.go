package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"bookstore-api/internal/model"
	"bookstore-api/internal/service"
)

type AuthorHandler struct {
	svc *service.AuthorService
}

func NewAuthorHandler(svc *service.AuthorService) *AuthorHandler {
	return &AuthorHandler{svc: svc}
}

// RegisterRoutes mounts /api/v1/authors (with the timer middleware).
func (h *AuthorHandler) RegisterRoutes(r *gin.Engine) {
	authors := r.Group("/api/v1/authors", RequestTimer())
	authors.GET("", h.list)
	authors.GET("/:id", h.get)
	authors.POST("", h.create)
	authors.PUT("/:id", h.update)
	authors.DELETE("/:id", h.delete)
}

func (h *AuthorHandler) list(c *gin.Context) {
	authors, err := h.svc.List(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, authors)
}

func (h *AuthorHandler) get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	author, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, author)
}

func (h *AuthorHandler) create(c *gin.Context) {
	var in model.Author
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	author, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, author)
}

func (h *AuthorHandler) update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in model.Author
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	author, err := h.svc.Update(c.Request.Context(), id, in)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, author)
}

func (h *AuthorHandler) delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
