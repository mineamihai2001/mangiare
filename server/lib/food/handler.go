package food

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
	"github.com/mineamihai2001/mangiare/lib/food/route"
	mongolib "github.com/mineamihai2001/mangiare/lib/mongo"
)

// RegisterRoutes wires all food routes once.
func RegisterRoutes(r *gin.Engine) error {
	client, err := mongolib.Connect(context.Background())
	if err != nil {
		return err
	}

	ingredientRepo := repo.NewIngredientRepository(client)
	dishRepo := repo.NewDishRepository(client)
	foodRoutes := r.Group("/food")

	route.RegisterCreateIngredientRoute(foodRoutes, ingredientRepo)
	route.RegisterListIngredientRoute(foodRoutes, ingredientRepo)
	route.RegisterReadIngredientRoute(foodRoutes, ingredientRepo)
	route.RegisterUpdateIngredientRoute(foodRoutes, ingredientRepo)
	route.RegisterDeleteIngredientRoute(foodRoutes, ingredientRepo)

	route.RegisterCreateDishRoute(foodRoutes, dishRepo)
	route.RegisterListDishRoute(foodRoutes, dishRepo)
	route.RegisterReadDishRoute(foodRoutes, dishRepo)
	route.RegisterUpdateDishRoute(foodRoutes, dishRepo)
	route.RegisterDeleteDishRoute(foodRoutes, dishRepo)

	route.RegisterGetRandomDishFromIngredientsRoute(foodRoutes, ingredientRepo)

	return nil
}

