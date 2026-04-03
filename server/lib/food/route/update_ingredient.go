package route

import (
	"net/http"

	"github.com/mineamihai2001/mangiare/lib/food/app"
	"github.com/mineamihai2001/mangiare/lib/food/model"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/gin-gonic/gin"
)

func RegisterUpdateIngredientRoute(r gin.IRoutes, repository *repo.IngredientRepository) {
	r.PUT("/ingredients/:id", func(c *gin.Context) {
		id, err := bson.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		var payload model.Ingredient
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := app.UpdateIngredient(c.Request.Context(), repository, id, &payload); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, payload)
	})
}
