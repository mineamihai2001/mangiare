package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes attaches health-check endpoints to the given router.
func RegisterRoutes(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

