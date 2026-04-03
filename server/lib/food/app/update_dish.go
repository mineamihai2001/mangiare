package app

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/food/model"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func UpdateDish(ctx context.Context, repository *repo.DishRepository, id bson.ObjectID, input *model.Dish) error {
	return repository.Update(ctx, id, input)
}

