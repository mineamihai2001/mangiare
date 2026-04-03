package route

import (
	"net/http"

	"github.com/mineamihai2001/mangiare/lib/food/app"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/gin-gonic/gin"
)

func RegisterReadIngredientRoute(r gin.IRoutes, repository *repo.IngredientRepository) {
	r.GET("/ingredients/:id", func(c *gin.Context) {
		id, err := bson.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		result, err := app.ReadIngredient(c.Request.Context(), repository, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	})
}
