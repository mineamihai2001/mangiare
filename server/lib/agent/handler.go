package agent

import (
	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/mangiare/lib/agent/route"
)

func RegisterRoutes(r *gin.Engine) error {
	agentRoutes := r.Group("/agent")
	route.RegisterGenerateTextRoute(agentRoutes)
	return nil
}

