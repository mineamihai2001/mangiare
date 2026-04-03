package route

import (
	"net/http"
	"strconv"

	"github.com/mineamihai2001/mangiare/lib/food/app"
	"github.com/mineamihai2001/mangiare/lib/food/repo"

	"github.com/gin-gonic/gin"
)

func RegisterListIngredientRoute(r gin.IRoutes, repository *repo.IngredientRepository) {
	r.GET("/ingredients", func(c *gin.Context) {
		page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
		if err != nil || page < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
			return
		}

		pageSize, err := strconv.ParseInt(c.DefaultQuery("pageSize", "10"), 10, 64)
		if err != nil || pageSize < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pageSize"})
			return
		}

		result, err := app.ListIngredient(c.Request.Context(), repository, page, pageSize)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data":     result,
			"page":     page,
			"pageSize": pageSize,
		})
	})
}
