package festival

import (
	"context"
	"fmt"

	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var repo = infra.MongoRepositoryFactory[Fest](constants.TableFestival)

func buildPaginationOptions(optionals ...int64) *options.FindOptions {
	var limit int64 = int64(constants.SlotPageLimit)
	var skip int64 = int64(0)

	if len(optionals) == 1 {
		limit = optionals[0]
	} else if len(optionals) == 2 {
		limit = optionals[0]
		skip = optionals[1]
	}

	return options.Find().SetLimit(limit).SetSkip(skip)
}

func iterateFestivals(cursor infra.CursorResult) (docs []Fest, err error) {
	// Create temp context for cursor
	ctx, cancel := context.WithTimeout(context.Background(), constants.CursorTimeout)
	defer cancel()
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var d Fest

		err = cursor.Decode(&d)
		if err != nil {
			fmt.Println(err.Error())
			return docs, constants.ErrDataParse
		}

		docs = append(docs, d)
	}
	if err = cursor.Err(); err != nil {
		fmt.Println(err.Error())
	}

	return docs, err
}
