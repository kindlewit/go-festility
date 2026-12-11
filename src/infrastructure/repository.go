package infra

import "context"

type IDatabase interface {
	Connect()
	Disconnect()
	Insert()
	Retrieve(tableName string, query map[string]interface{}) (interface{}, error)
	Count()
}

type InsertResult struct {
	ID  interface{}
	IDs []interface{}
}

type UpdateResult struct {
	MatchedCount  int64
	ModifiedCount int64
	UpsertedCount int64
	UpsertedID    interface{}
}

type DeleteResult struct {
	DeletedCount int64
}

type CursorResult interface {
	Close(ctx context.Context) error
	Next(ctx context.Context) bool
	Decode(v interface{}) error
	Err() error
}

type Query map[string]any
type IndexKeyMap struct {
	Keys    interface{}
	Options interface{}
}

type IRepository[T any] interface {
	Insert(data interface{}) (*InsertResult, error)
	InsertMany(data []interface{}) (*InsertResult, error)
	Count(query Query) (int64, error)
	Retrieve(query Query) (*T, error)
	RetrieveMany(query Query, opts interface{}) (CursorResult, error)
	Replace(query Query, replacement interface{}) (*UpdateResult, error)
	DeleteOne(query Query) (*DeleteResult, error)
	CreateIndices(indices []IndexKeyMap) error
}
