// Package testutil provides reusable fakes for tests that depend on the
// infrastructure interfaces. It is a regular package so tests in any domain
// can import it.
package testutil

import (
	"context"
	"fmt"
	"reflect"

	infra "github.com/kindlewit/go-festility/src/infrastructure"
)

// FakeRepository is a configurable in-memory IRepository implementation.
// It records inputs so service tests can assert repository interactions.
type FakeRepository[T any] struct {
	InsertResult       *infra.InsertResult
	InsertErr          error
	InsertManyResult   *infra.InsertResult
	InsertManyErr      error
	CountResult        int64
	CountErr           error
	RetrieveResult     *T
	RetrieveErr        error
	RetrieveManyResult infra.CursorResult
	RetrieveManyErr    error
	ReplaceResult      *infra.UpdateResult
	ReplaceErr         error
	DeleteResult       *infra.DeleteResult
	DeleteErr          error

	InsertCalls         []interface{}
	InsertManyCalls     [][]interface{}
	CountQueries        []infra.Query
	RetrieveQueries     []infra.Query
	RetrieveManyQueries []infra.Query
	RetrieveManyOpts    []interface{}
	ReplaceQueries      []infra.Query
	ReplaceValues       []interface{}
	DeleteQueries       []infra.Query
	IndexQueries        [][]infra.IndexKeyMap
}

func (f *FakeRepository[T]) Insert(data interface{}) (*infra.InsertResult, error) {
	f.InsertCalls = append(f.InsertCalls, data)
	return f.InsertResult, f.InsertErr
}

func (f *FakeRepository[T]) InsertMany(data []interface{}) (*infra.InsertResult, error) {
	f.InsertManyCalls = append(f.InsertManyCalls, data)
	return f.InsertManyResult, f.InsertManyErr
}

func (f *FakeRepository[T]) Count(query infra.Query) (int64, error) {
	f.CountQueries = append(f.CountQueries, query)
	return f.CountResult, f.CountErr
}

func (f *FakeRepository[T]) Retrieve(query infra.Query) (*T, error) {
	f.RetrieveQueries = append(f.RetrieveQueries, query)
	return f.RetrieveResult, f.RetrieveErr
}

func (f *FakeRepository[T]) RetrieveMany(query infra.Query, opts interface{}) (infra.CursorResult, error) {
	f.RetrieveManyQueries = append(f.RetrieveManyQueries, query)
	f.RetrieveManyOpts = append(f.RetrieveManyOpts, opts)
	return f.RetrieveManyResult, f.RetrieveManyErr
}

func (f *FakeRepository[T]) Replace(query infra.Query, replacement interface{}) (*infra.UpdateResult, error) {
	f.ReplaceQueries = append(f.ReplaceQueries, query)
	f.ReplaceValues = append(f.ReplaceValues, replacement)
	return f.ReplaceResult, f.ReplaceErr
}

func (f *FakeRepository[T]) DeleteOne(query infra.Query) (*infra.DeleteResult, error) {
	f.DeleteQueries = append(f.DeleteQueries, query)
	return f.DeleteResult, f.DeleteErr
}

func (f *FakeRepository[T]) CreateIndices(indices []infra.IndexKeyMap) error {
	f.IndexQueries = append(f.IndexQueries, indices)
	return nil
}

var _ infra.IRepository[any] = (*FakeRepository[any])(nil)

// FakeCursor supplies values to code that consumes an infrastructure cursor.
// Values must be assignable to the value pointed to by Decode's argument.
type FakeCursor struct {
	Values     []interface{}
	DecodeErr  error
	CursorErr  error
	Index      int
	CloseCalls int
}

func (f *FakeCursor) Close(context.Context) error {
	f.CloseCalls++
	return nil
}

func (f *FakeCursor) Next(context.Context) bool {
	f.Index++
	return f.Index < len(f.Values)
}

func (f *FakeCursor) Decode(target interface{}) error {
	if f.DecodeErr != nil {
		return f.DecodeErr
	}
	if f.Index < 0 || f.Index >= len(f.Values) {
		return fmt.Errorf("decode called without a current cursor value")
	}

	targetValue := reflect.ValueOf(target)
	if targetValue.Kind() != reflect.Ptr || targetValue.IsNil() {
		return fmt.Errorf("decode target must be a non-nil pointer")
	}
	sourceValue := reflect.ValueOf(f.Values[f.Index])
	if !sourceValue.Type().AssignableTo(targetValue.Elem().Type()) {
		return fmt.Errorf("cursor value type %s cannot decode into %s", sourceValue.Type(), targetValue.Elem().Type())
	}
	targetValue.Elem().Set(sourceValue)
	return nil
}

func (f *FakeCursor) Err() error { return f.CursorErr }

var _ infra.CursorResult = (*FakeCursor)(nil)

// FakeDatabase is a reusable IDatabase implementation for repository tests.
type FakeDatabase struct {
	RetrieveResult  interface{}
	RetrieveErr     error
	RetrieveCalls   []RetrieveCall
	ConnectCalls    int
	DisconnectCalls int
	InsertCalls     int
	CountCalls      int
}

type RetrieveCall struct {
	TableName string
	Query     map[string]interface{}
}

func (f *FakeDatabase) Connect()    { f.ConnectCalls++ }
func (f *FakeDatabase) Disconnect() { f.DisconnectCalls++ }
func (f *FakeDatabase) Insert()     { f.InsertCalls++ }
func (f *FakeDatabase) Count()      { f.CountCalls++ }

func (f *FakeDatabase) Retrieve(tableName string, query map[string]interface{}) (interface{}, error) {
	f.RetrieveCalls = append(f.RetrieveCalls, RetrieveCall{TableName: tableName, Query: query})
	return f.RetrieveResult, f.RetrieveErr
}

var _ infra.IDatabase = (*FakeDatabase)(nil)
