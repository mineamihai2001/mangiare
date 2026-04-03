package app

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/food/model"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
)

func CreateIngredient(ctx context.Context, repository *repo.IngredientRepository, input *model.Ingredient) error {
	return repository.Create(ctx, input)
}

