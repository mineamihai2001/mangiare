package app

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/food/model"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
)

func ListDish(ctx context.Context, repository *repo.DishRepository, page int64, pageSize int64) ([]model.Dish, error) {
	return repository.List(ctx, page, pageSize)
}

