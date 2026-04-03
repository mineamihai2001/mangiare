package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/mangiare/lib/food/app"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
)

func RegisterGetRandomDishFromIngredientsRoute(r gin.IRoutes, ingredientsRepository *repo.IngredientRepository) {
	r.GET("/ingredients/random_dish", func(c *gin.Context) {
		response, err := app.GetRandomDishFromMyIngredients(c.Request.Context(), ingredientsRepository)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"response": response})
	})
}