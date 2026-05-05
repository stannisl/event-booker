package http

import (
	"github.com/gin-gonic/gin"
)

func NewRouter(handler *Handler) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/", handler.UserPage)
	router.GET("/admin", handler.AdminPage)

	events := router.Group("/events")
	{
		events.POST("", handler.CreateEvent)
		events.GET("", handler.ListEvents)
		events.GET("/:id", handler.GetEvent)
		events.POST("/:id/book", handler.BookEvent)
		events.POST("/:id/confirm", handler.ConfirmBooking)
	}

	return router
}
