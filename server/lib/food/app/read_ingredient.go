package app

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/food/model"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func ReadIngredient(ctx context.Context, repository *repo.IngredientRepository, id bson.ObjectID) (*model.Ingredient, error) {
	return repository.GetByID(ctx, id)
}

