package domain

import "go.mongodb.org/mongo-driver/v2/bson"

type Rocket struct {
	ID      bson.ObjectID `bson:"_id,omitempty"`
	Name    string        `bson:"name"`
	Type    string        `bson:"type"`
	Flights int           `bson:"flights"`
}
