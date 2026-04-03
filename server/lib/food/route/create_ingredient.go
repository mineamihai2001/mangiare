package route

import (
	"net/http"

	"github.com/mineamihai2001/mangiare/lib/food/app"
	"github.com/mineamihai2001/mangiare/lib/food/model"
	"github.com/mineamihai2001/mangiare/lib/food/repo"

	"github.com/gin-gonic/gin"
)

func RegisterCreateIngredientRoute(r gin.IRoutes, repository *repo.IngredientRepository) {
	r.POST("/ingredients", func(c *gin.Context) {
		var payload model.Ingredient
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := app.CreateIngredient(c.Request.Context(), repository, &payload); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, payload)
	})
}
