package app

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/food/model"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
)

func CreateDish(ctx context.Context, repository *repo.DishRepository, input *model.Dish) error {
	return repository.Create(ctx, input)
}

