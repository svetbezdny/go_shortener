package handler

import (
	"net/http"
	"shortener/internal/config"
	"shortener/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	cfg     *config.Config
	service service.Service
}

type Request struct {
	URL string `json:"url" binding:"required"`
}

func NewHandler(cfg *config.Config, service service.Service) *Handler {
	return &Handler{
		cfg:     cfg,
		service: service,
	}
}

func (h *Handler) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func (h *Handler) ShortURL(c *gin.Context) {
	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if len(req.URL) >= 2048 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "URL too long",
		})
		return
	}

	slug, err := h.service.Create(req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": slug,
	})
}

func (h *Handler) RedirectToUrl(c *gin.Context) {
	slug := c.Param("slug")
	url, err := h.service.Get(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Page not found",
		})
		return
	}
	c.Redirect(http.StatusFound, url)
}
