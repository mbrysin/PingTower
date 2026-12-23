package handler

import "github.com/gin-gonic/gin"

func (h *Handler) RegisterRoutes(
	r *gin.Engine,
	auth gin.HandlerFunc,
) {
	r.GET("/sites", h.List)
	r.GET("/sites/:id", h.Get)

	protected := r.Group("/sites")
	protected.Use(auth)
	protected.POST("", h.Create)
	protected.PATCH("/:id/name", h.UpdateName)
	protected.PATCH("/:id/enabled", h.SetEnabled)
	protected.DELETE("/:id", h.Delete)
}
