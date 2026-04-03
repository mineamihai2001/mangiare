package repo

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/food/model"
	mongolib "github.com/mineamihai2001/mangiare/lib/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const ingredientCollection = "ingredients"

type IngredientRepository struct {
	collection *mongo.Collection
}

func NewIngredientRepository(client *mongo.Client) *IngredientRepository {
	db := mongolib.Database(client)
	return &IngredientRepository{
		collection: db.Collection(ingredientCollection),
	}
}

func (r *IngredientRepository) Create(ctx context.Context, ingredient *model.Ingredient) error {
	res, err := r.collection.InsertOne(ctx, ingredient)
	if err != nil {
		return err
	}

	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		ingredient.ID = id
	}

	return nil
}

func (r *IngredientRepository) GetByID(ctx context.Context, id bson.ObjectID) (*model.Ingredient, error) {
	var ingredient model.Ingredient

	if err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&ingredient); err != nil {
		return nil, err
	}

	return &ingredient, nil
}

func (r *IngredientRepository) List(ctx context.Context, page int64, pageSize int64) ([]model.Ingredient, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	skip := (page - 1) * pageSize
	findOptions := options.Find().SetSkip(skip).SetLimit(pageSize)

	cursor, err := r.collection.Find(ctx, bson.M{}, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var ingredients []model.Ingredient
	if err := cursor.All(ctx, &ingredients); err != nil {
		return nil, err
	}

	return ingredients, nil
}

func (r *IngredientRepository) Update(ctx context.Context, id bson.ObjectID, ingredient *model.Ingredient) error {
	ingredient.ID = id
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": id}, ingredient)
	return err
}

func (r *IngredientRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

