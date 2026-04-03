package app

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/food/model"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func ReadDish(ctx context.Context, repository *repo.DishRepository, id bson.ObjectID) (*model.Dish, error) {
	return repository.GetByID(ctx, id)
}

