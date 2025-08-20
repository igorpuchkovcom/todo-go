package db

import (
	"context"
	"log"
	"os"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"todo-go/internal/models"
)

// Config bundles the information required to connect to a MongoDB instance.
//
// The URI is the full connection string for the database. DatabaseName
// identifies which logical database to use within the cluster. When running
// against AWS DocumentDB this URI should include the correct credentials and
// host. Both values are typically provided via environment variables at
// deployment time.
type Config struct {
	URI          string
	DatabaseName string
}

// NewConfig constructs a Config from environment variables. It will fall back
// to sensible defaults if the expected variables are not present. The
// DocumentDBHost environment variable is used to construct a MongoDB URI.
//
// If DocumentDBHost is empty NewConfig will return a configuration with an
// empty URI, which will cause downstream connection attempts to fail with
// a clear error message.
func NewConfig() Config {
	host := os.Getenv("DocumentDBHost")
	uri := host
	// Prepend protocol if necessary. DocumentDB hosts are often provided
	// without the mongodb:// prefix. Without this prefix the MongoDB driver
	// will fail to parse the URI.
	if uri != "" && !strings.HasPrefix(uri, "mongodb://") {
		uri = "mongodb://" + uri
	}
	dbName := os.Getenv("DatabaseName")
	if dbName == "" {
		dbName = "todo"
	}
	return Config{URI: uri, DatabaseName: dbName}
}

// getClient establishes a new connection to the MongoDB cluster. It is
// intentionally unexported – callers should use the higher level helpers
// provided in this package. Each helper opens a new connection and closes it
// afterwards to mirror the behaviour of the TypeScript implementation and to
// avoid leaking resources in a serverless environment.
func getClient(ctx context.Context, cfg Config) (*mongo.Client, error) {
	clientOpts := options.Client().ApplyURI(cfg.URI)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, err
	}
	return client, nil
}

// InsertTask adds a new task to the database. It accepts a pointer to a Task
// so that the caller can populate the ID field with the generated
// identifier. The function returns the hexadecimal representation of the
// inserted ObjectID as well as any error encountered. On error the task
// remains unchanged.
func InsertTask(ctx context.Context, cfg Config, task *models.Task) (string, error) {
	client, err := getClient(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer func(client *mongo.Client, ctx context.Context) {
		err := client.Disconnect(ctx)
		if err != nil {
			log.Printf("disconnect error: %v", err)
		}
	}(client, ctx)
	coll := client.Database(cfg.DatabaseName).Collection("tasks")
	// create a map explicitly rather than relying on struct tags so that the
	// `_id` field is not set – MongoDB will create it for us.
	doc := bson.M{
		"title":       task.Title,
		"description": task.Description,
	}
	result, err := coll.InsertOne(ctx, doc)
	if err != nil {
		return "", err
	}
	oid, ok := result.InsertedID.(primitive.ObjectID)
	if !ok {
		// Should not happen but handle gracefully.
		return "", nil
	}
	return oid.Hex(), nil
}

// GetAllTasks fetches every task from the database. It returns a slice of
// Task values. If a document cannot be decoded into a Task it is skipped –
// this mirrors the permissive behaviour of the original repository where
// malformed documents simply do not appear in the response. Errors from
// MongoDB are returned to the caller.
func GetAllTasks(ctx context.Context, cfg Config) ([]models.Task, error) {
	client, err := getClient(ctx, cfg)
	if err != nil {
		return nil, err
	}
	defer func(client *mongo.Client, ctx context.Context) {
		err := client.Disconnect(ctx)
		if err != nil {
			log.Printf("disconnect error: %v", err)
		}
	}(client, ctx)
	coll := client.Database(cfg.DatabaseName).Collection("tasks")
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer func(cursor *mongo.Cursor, ctx context.Context) {
		err := cursor.Close(ctx)
		if err != nil {
			log.Printf("close error: %v", err)
		}
	}(cursor, ctx)
	var tasks []models.Task
	for cursor.Next(ctx) {
		var m bson.M
		if err := cursor.Decode(&m); err != nil {
			// Skip documents that fail to decode.
			continue
		}
		task := models.Task{}
		// Extract the ObjectID. If conversion fails the ID will remain
		// blank and the client will see an empty string for id.
		if idVal, ok := m["_id"]; ok {
			switch v := idVal.(type) {
			case primitive.ObjectID:
				task.ID = v.Hex()
			case string:
				task.ID = v
			}
		}
		if title, ok := m["title"].(string); ok {
			task.Title = title
		}
		if desc, ok := m["description"].(string); ok {
			task.Description = desc
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

// DeleteTask removes a task by its identifier. The id parameter must be
// supplied in hexadecimal form. Attempting to delete a task with an invalid
// ObjectID will result in an error being returned.
func DeleteTask(ctx context.Context, cfg Config, id string) error {
	client, err := getClient(ctx, cfg)
	if err != nil {
		return err
	}
	defer func(client *mongo.Client, ctx context.Context) {
		err := client.Disconnect(ctx)
		if err != nil {
			log.Printf("close error: %v", err)
		}
	}(client, ctx)
	coll := client.Database(cfg.DatabaseName).Collection("tasks")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	_, err = coll.DeleteOne(ctx, bson.M{"_id": oid})
	return err
}

// UpdateTask applies new values for the title and description fields of an
// existing task. The id parameter must be a valid hexadecimal ObjectID. If no
// document matches the supplied id the operation completes successfully and
// returns nil – this matches the idempotent behaviour of MongoDB's update
// operations. Errors are returned if there are issues connecting to the
// database or decoding the id.
func UpdateTask(ctx context.Context, cfg Config, id string, title string, description string) error {
	client, err := getClient(ctx, cfg)
	if err != nil {
		return err
	}
	defer func(client *mongo.Client, ctx context.Context) {
		err := client.Disconnect(ctx)
		if err != nil {
			log.Printf("close error: %v", err)
		}
	}(client, ctx)
	coll := client.Database(cfg.DatabaseName).Collection("tasks")
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	update := bson.M{"$set": bson.M{
		"title":       title,
		"description": description,
	}}
	_, err = coll.UpdateOne(ctx, bson.M{"_id": oid}, update)
	return err
}
