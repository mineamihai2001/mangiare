package app

import (
	"context"
	"fmt"

	"github.com/mineamihai2001/mangiare/lib/agent/service"
	"github.com/mineamihai2001/mangiare/lib/food/repo"
)

func GetRandomDishFromMyIngredients(ctx context.Context, ingredientsRepository *repo.IngredientRepository) (string, error) {
	ingredients, err := ingredientsRepository.List(ctx, 1, 100)
	if err != nil {
		return "", err
	}
	prompt := fmt.Sprintf("Get a random dish from the following ingredients: %s", ingredients)
	response, err := service.GenerateText(ctx, prompt)
	if err != nil {
		return "", err
	}
	
	return response, nil
}