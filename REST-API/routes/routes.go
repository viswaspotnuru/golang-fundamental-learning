package routes

import "github.com/gin-gonic/gin"

func RegisterRoutes(server *gin.Engine) {
	// Registering the routes for events
	server.GET("/events", getEvents)    // Get all events
	server.POST("/events", createEvent) // Create a new event
	server.GET("/event/:id", getEvent)  // Get a specific event by ID
}
