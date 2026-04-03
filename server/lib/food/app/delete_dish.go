package app

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/food/repo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func DeleteDish(ctx context.Context, repository *repo.DishRepository, id bson.ObjectID) error {
	return repository.Delete(ctx, id)
}

