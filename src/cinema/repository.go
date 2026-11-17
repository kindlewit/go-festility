package cinema

import (
	"context"
	"fmt"

	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
)

var cinemaRepo = infra.MongoRepositoryFactory[Cinema](constants.TableCinema)
var screenRepo = infra.MongoRepositoryFactory[Screen](constants.TableScreen)

// Checks if a record already exists in db.
func isUniqueCinema(query infra.Query) bool {
	count, err := cinemaRepo.Count(query)
	if err != nil {
		fmt.Println(err)
		return false
	}
	return count < 1 // No docs matching the given query
}

func iterateCinemas(cursor infra.CursorResult) (docs []Cinema, err error) {
	// Create temp context for cursor close
	ctx, cancel := context.WithTimeout(context.Background(), constants.CursorTimeout)
	defer cancel()
	defer cursor.Close(ctx)

	for cursor.Next(ctx) { // Iterate cursor
		var d Cinema

		err = cursor.Decode(&d) // Decode cursor data into model
		if err != nil {
			fmt.Println(err.Error())
			return docs, constants.ErrDataParse
		}

		docs = append(docs, d) // Push data record into array
	}
	if err = cursor.Err(); err != nil {
		fmt.Println(err.Error())
	}

	return docs, err
}

func iterateScreens(cursor infra.CursorResult) (docs []Screen, err error) {
	// Create temp context for cursor close
	ctx, cancel := context.WithTimeout(context.Background(), constants.CursorTimeout)
	defer cancel()
	defer cursor.Close(ctx)

	for cursor.Next(ctx) { // Iterate cursor
		var d Screen

		err = cursor.Decode(&d) // Decode cursor data into screen model
		if err != nil {
			fmt.Println(err.Error())
			return docs, constants.ErrDataParse
		}
		docs = append(docs, d) // Push data record into array
	}
	if err = cursor.Err(); err != nil {
		fmt.Println(err.Error())
	}
	return docs, err
}

func verifyScreensAreAtSameCinema(screens []Screen) bool {
	var cinemaId = ""
	if screens == nil || len(screens) == 0 {
		return false
	}
	for _, s := range screens {
		if s.CinemaId == "" {
			return false
		}
		if cinemaId != "" && s.CinemaId != cinemaId {
			return false
		}

		cinemaId = s.CinemaId
	}

	return true
}
