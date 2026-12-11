package infra

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/kindlewit/go-festility/src/constants"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoCursor re-implements CursorResult
type MongoCursor struct {
	cursor *mongo.Cursor
}

func (c *MongoCursor) Close(ctx context.Context) error {
	return c.cursor.Close(ctx)
}

func (c *MongoCursor) Next(ctx context.Context) bool {
	return c.cursor.Next(ctx)
}

func (c *MongoCursor) Decode(v interface{}) error {
	return c.cursor.Decode(v)
}

func (c *MongoCursor) Err() error {
	return c.cursor.Err()
}

// Flavor agnostic database
type MongoDatabase struct {
	Instance *mongo.Client
}

func (md MongoDatabase) Connect() *mongo.Client {
	if md.Instance == nil {
		var MONGO_URI = os.Getenv("MONGO_URI")

		// Create context
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Create the connection
		client, err := mongo.Connect(ctx, options.Client().ApplyURI(MONGO_URI))
		if err != nil {
			panic(err)
			// TODO: handle this situation
		}

		md.Instance = client
	}
	return md.Instance
}

func (md MongoDatabase) Disconnect(ctx context.Context) error {
	if md.Instance != nil {
		return md.Instance.Disconnect(ctx)
	}
	return nil
}

type MongoRepository[T any] struct {
	db        *MongoDatabase
	tableName string
}

func (repo MongoRepository[T]) Insert(data interface{}) (*InsertResult, error) {
	client := repo.db.Connect()
	collection := client.Database(constants.DatabaseName).Collection(repo.tableName)

	// Create context
	ctx, cancel := context.WithTimeout(context.Background(), constants.QueryTimeout)
	defer cancel()

	result, err := collection.InsertOne(ctx, data)
	defer repo.db.Disconnect(ctx)

	if err != nil {
		return nil, err
	}
	return &InsertResult{
		ID: result.InsertedID,
	}, nil
}

func (repo MongoRepository[T]) InsertMany(data []interface{}) (*InsertResult, error) {
	client := repo.db.Connect()
	collection := client.Database(constants.DatabaseName).Collection(repo.tableName)

	// Create context
	ctx, cancel := context.WithTimeout(context.Background(), constants.QueryTimeout)
	defer cancel()

	result, err := collection.InsertMany(ctx, data)
	defer repo.db.Disconnect(ctx)

	if err != nil {
		return nil, err
	}
	return &InsertResult{
		IDs: result.InsertedIDs,
	}, nil
}

func (repo MongoRepository[T]) Count(query Query) (int64, error) {
	client := repo.db.Connect()
	filter := bson.M(query)
	collection := client.Database(constants.DatabaseName).Collection(repo.tableName)

	// Create context
	ctx, cancel := context.WithTimeout(context.Background(), constants.QueryTimeout)
	defer cancel()
	defer repo.db.Disconnect(ctx)

	return collection.CountDocuments(ctx, filter)
}

// Retrieves one record from a table matching the query.
func (repo MongoRepository[T]) Retrieve(query Query) (*T, error) {
	var result T
	client := repo.db.Connect()
	filter := bson.M(query)
	collection := client.Database(constants.DatabaseName).Collection(repo.tableName)

	// Create context
	ctx, cancel := context.WithTimeout(context.Background(), constants.QueryTimeout)
	defer cancel()

	err := collection.FindOne(ctx, filter).Decode(&result)
	defer repo.db.Disconnect(ctx)

	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Retrieves multiple records from a table matching the query.
func (repo MongoRepository[T]) RetrieveMany(query Query, opts interface{}) (CursorResult, error) {
	findOpts, ok := opts.(*options.FindOptions)
	if !ok {
		return nil, fmt.Errorf("invalid find options")
	}
	// TODO: optimize search using options parameter
	client := repo.db.Connect()
	filter := bson.M(query)
	collection := client.Database(constants.DatabaseName).Collection(repo.tableName)

	// Create context
	ctx, cancel := context.WithTimeout(context.Background(), constants.QueryTimeout)
	defer cancel()

	cursor, err := collection.Find(ctx, filter, findOpts)
	defer repo.db.Disconnect(ctx)

	if err != nil {
		return nil, err
	}
	return &MongoCursor{cursor: cursor}, nil
}

// Replaces one record in a table.
func (repo MongoRepository[T]) Replace(query Query, replacement interface{}) (*UpdateResult, error) {
	client := repo.db.Connect()
	filter := bson.M(query)
	collection := client.Database(constants.DatabaseName).Collection(repo.tableName)

	// Create context
	ctx, cancel := context.WithTimeout(context.Background(), constants.QueryTimeout)
	defer cancel()

	result, err := collection.ReplaceOne(ctx, filter, replacement)
	defer repo.db.Disconnect(ctx)

	if err != nil {
		return nil, err
	}
	return &UpdateResult{
		MatchedCount:  result.MatchedCount,
		ModifiedCount: result.ModifiedCount,
		UpsertedCount: result.UpsertedCount,
		UpsertedID:    result.UpsertedID,
	}, nil
}

// Removes one record from a table.
func (repo MongoRepository[T]) DeleteOne(query Query) (*DeleteResult, error) {
	client := repo.db.Connect()
	filter := bson.M(query)
	collection := client.Database(constants.DatabaseName).Collection(repo.tableName)

	// Create context
	ctx, cancel := context.WithTimeout(context.Background(), constants.QueryTimeout)
	defer cancel()

	result, err := collection.DeleteOne(ctx, filter)
	defer repo.db.Disconnect(ctx)

	if err != nil {
		return nil, err
	}
	return &DeleteResult{
		DeletedCount: result.DeletedCount,
	}, err
}

// Creates indices for the collection.
func (repo MongoRepository[T]) CreateIndices(indices []IndexKeyMap) error {
	client := repo.db.Connect()
	collection := client.Database(constants.DatabaseName).Collection(repo.tableName)
	context := context.Background()

	for _, indexKeyMap := range indices {
		indexOpts, ok := indexKeyMap.Options.(*options.IndexOptions)
		if !ok {
			return constants.ErrMongo
		}

		_, err := collection.Indexes().CreateOne(
			context,
			mongo.IndexModel{
				Keys:    indexKeyMap.Keys,
				Options: indexOpts,
			},
		)

		if err != nil {
			return constants.MigrationError([]string{
				repo.tableName,
				fmt.Sprint(indexKeyMap.Keys),
			})
		}
	}

	return nil
}

func MongoRepositoryFactory[T any](tableName string) *MongoRepository[T] {
	return &MongoRepository[T]{
		db:        &MongoDatabase{},
		tableName: tableName,
	}
}
