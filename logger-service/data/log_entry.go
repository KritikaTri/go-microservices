package data

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type LogEntry struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Name      string             `bson:"name" json:"name"`
	Data      string             `bson:"data" json:"data"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

func (l *LogEntry) Insert(client *mongo.Client) error {
	collection := client.Database("logs").Collection("logs")

	res, err := collection.InsertOne(context.Background(), LogEntry{
		Name:      l.Name,
		Data:      l.Data,
		CreatedAt: time.Now(),
	})

	if err != nil {
		log.Println("Error inserting log:", err)
		return err
	}

	log.Println("Log inserted with ID:", res.InsertedID)
	return nil
}

func (l *LogEntry) All(client *mongo.Client) ([]*LogEntry, error) {
	collection := client.Database("logs").Collection("logs")

	opts := make([]*LogEntry, 0)

	cursor, err := collection.Find(context.Background(), bson.M{}, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}))
	if err != nil {
		log.Println("Error finding logs:", err)
		return opts, err
	}
	defer cursor.Close(context.Background())

	for cursor.Next(context.Background()) {
		var item LogEntry
		err := cursor.Decode(&item)
		if err != nil {
			log.Println("Error decoding log:", err)
			return opts, err
		} else {
			opts = append(opts, &item)
		}
	}

	return opts, cursor.Err()
}

func (l *LogEntry) GetOne(id string, client *mongo.Client) (*LogEntry, error) {
	collection := client.Database("logs").Collection("logs")

	docID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var item LogEntry
	err = collection.FindOne(context.Background(), bson.M{"_id": docID}).Decode(&item)
	if err != nil {
		log.Println("Error finding log:", err)
		return nil, err
	}

	return &item, nil
}
