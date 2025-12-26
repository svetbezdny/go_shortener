package routes

import (
	"path/filepath"
	"shortener/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(h *handler.Handler) *gin.Engine {
	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.LoadHTMLGlob(filepath.Join("web", "templates", "*.html"))
	router.Static("/static", filepath.Join("web", "static"))

	router.GET("/", h.Index)

	router.POST("/short_url", h.ShortURL)
	router.GET("/:slug", h.RedirectToUrl)

	return router
}
