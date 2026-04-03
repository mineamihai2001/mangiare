package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Dish struct {
	ID           bson.ObjectID   `bson:"_id,omitempty" json:"id"`
	Name         string          `bson:"name" json:"name"`
	Ingredients  []bson.ObjectID `bson:"ingredients" json:"ingredients"`
	PrepTimeMin  int             `bson:"prep_time_min" json:"prepTimeMin"`
	CookTimeMin  int             `bson:"cook_time_min" json:"cookTimeMin"`
	Rating       float64         `bson:"rating" json:"rating"`
	Instructions []string        `bson:"instructions" json:"instructions"`
}
