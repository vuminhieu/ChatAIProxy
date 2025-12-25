package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ModelsHandler struct{}

func NewModelsHandler() *ModelsHandler {
	return &ModelsHandler{}
}

type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	OwnedBy string `json:"owned_by"`
}

// List GET /v1/models - returns available Gemini models
func (h *ModelsHandler) List(c *gin.Context) {
	models := []Model{
		{ID: "gemini-2.0-flash", Object: "model", OwnedBy: "google"},
		{ID: "gemini-2.0-flash-thinking", Object: "model", OwnedBy: "google"},
		{ID: "gemini-1.5-pro", Object: "model", OwnedBy: "google"},
		{ID: "gemini-1.5-flash", Object: "model", OwnedBy: "google"},
	}

	c.JSON(http.StatusOK, gin.H{
		"object": "list",
		"data":   models,
	})
}
