package repo

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/food/model"
	mongolib "github.com/mineamihai2001/mangiare/lib/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const dishCollection = "dishes"

type DishRepository struct {
	collection *mongo.Collection
}

func NewDishRepository(client *mongo.Client) *DishRepository {
	db := mongolib.Database(client)
	return &DishRepository{
		collection: db.Collection(dishCollection),
	}
}

func (r *DishRepository) Create(ctx context.Context, dish *model.Dish) error {
	res, err := r.collection.InsertOne(ctx, dish)
	if err != nil {
		return err
	}

	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		dish.ID = id
	}

	return nil
}

func (r *DishRepository) GetByID(ctx context.Context, id bson.ObjectID) (*model.Dish, error) {
	var dish model.Dish

	if err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&dish); err != nil {
		return nil, err
	}

	return &dish, nil
}

func (r *DishRepository) List(ctx context.Context, page int64, pageSize int64) ([]model.Dish, error) {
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

	var dishes []model.Dish
	if err := cursor.All(ctx, &dishes); err != nil {
		return nil, err
	}

	return dishes, nil
}

func (r *DishRepository) Update(ctx context.Context, id bson.ObjectID, dish *model.Dish) error {
	dish.ID = id
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": id}, dish)
	return err
}

func (r *DishRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

