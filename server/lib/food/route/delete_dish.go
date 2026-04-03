package route

import (
	"net/http"

	"github.com/mineamihai2001/mangiare/lib/food/app"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/gin-gonic/gin"
)

func RegisterDeleteDishRoute(r gin.IRoutes, repository *repo.DishRepository) {
	r.DELETE("/dishes/:id", func(c *gin.Context) {
		id, err := bson.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		if err := app.DeleteDish(c.Request.Context(), repository, id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.Status(http.StatusNoContent)
	})
}
