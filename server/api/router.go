package api

import (
	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/mangiare/api/middleware"
	"github.com/mineamihai2001/mangiare/lib/agent"
	"github.com/mineamihai2001/mangiare/lib/food"
	"github.com/mineamihai2001/mangiare/lib/health"
)

func CreateRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.Use(middleware.LogRequest)

	health.RegisterRoutes(r)
	if err := food.RegisterRoutes(r); err != nil {
		panic(err)
	}
	if err := agent.RegisterRoutes(r); err != nil {
		panic(err)
	}

	return r
}
