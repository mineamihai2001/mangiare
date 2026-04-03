package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/mangiare/lib/agent/app"
)

type GenerateTextRequest struct {
	Prompt string `json:"prompt"`
}

type GenerateTextResponse struct {
	Text string `json:"text"`
}

func RegisterGenerateTextRoute(r gin.IRoutes) {
	r.POST("/generate-text", func(c *gin.Context) {
		var payload GenerateTextRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if payload.Prompt == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "prompt is required"})
			return
		}

		text, err := app.GenerateText(c.Request.Context(), payload.Prompt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, GenerateTextResponse{Text: text})
	})
}

