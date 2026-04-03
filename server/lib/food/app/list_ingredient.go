package app

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/food/model"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
)

func ListIngredient(ctx context.Context, repository *repo.IngredientRepository, page int64, pageSize int64) ([]model.Ingredient, error) {
	return repository.List(ctx, page, pageSize)
}

