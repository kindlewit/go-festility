package schedule

import (
	"context"
	"fmt"

	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var scheduleRepo = infra.MongoRepositoryFactory[Schedule](constants.TableSchedule)
var slotRepo = infra.MongoRepositoryFactory[Slot](constants.TableSlot)

func iterateSlots(cursor infra.CursorResult) (docs []Slot, err error) {
	// Create temp context for cursor close
	ctx, cancel := context.WithTimeout(context.Background(), constants.CursorTimeout)
	defer cancel()
	defer cursor.Close(ctx)

	for cursor.Next(ctx) { // Iterate cursor
		var d Slot

		err = cursor.Decode(&d) // Decode cursor data into model
		if err != nil {
			fmt.Println(err.Error())
			return docs, constants.ErrDataParse
		}

		// 	// A hashmap to eliminate fetching same movie details multiple times
		// 	movieHashMap := make(map[int]models.TMDBmovie)

		// TODO: Add data if type = movie.
		// if d.Type == constants.SlotTypeMovie && d.MovieId != 0 {
		// if movieData, isPresent := movieHashMap[d.MovieId]; isPresent {

		// 				// The movie details is already present in the hashmap,
		// 				// so we use the same data, instead of calling the external API
		// 				d = utils.BindMovieToSlot(d, movieData)

		// 			} else {

		// 				// The data is not present in the hashmap, so we call the external API
		// 				movieData, err := GetMovie(fmt.Sprintf("%d", d.MovieId)) // Service calls external API
		// 				if err != nil {
		// 					return records, err // Error already determined in movie service
		// 				}

		// 				d = utils.BindMovieToSlot(d, movieData)
		// 				movieHashMap[d.MovieId] = movieData

		// 			}

		// 	movieData, err := GetMovie(fmt.Sprintf("%d", d.MovieId))
		// 	if err != nil {
		// 		return docs, err // Error already determined in movie service
		// 	}
		// 	d = utils.BindMovieToSlot(d, movieData)

		// 	for k := range movieHashMap {
		// 		delete(movieHashMap, k) // Force clear the hashmap
		// 	}
		// }

		docs = append(docs, d) // Push data record into array
	}
	if err = cursor.Err(); err != nil {
		fmt.Println(err.Error())
	}
	return docs, err
}

func isUniqueScheduleId(id string) bool {
	query := infra.Query{"id": id}

	count, err := scheduleRepo.Count(query)
	if err != nil {
		fmt.Println(err)
		return false
	}
	return count < 1
}

// Omission options (keys to include/omit)
func generateOmissionOptions(isExtended bool) *options.FindOptions {
	var projection interface{} = infra.Query{
		"directors":      0,
		"original_title": 0,
		"genres":         0,
		"languages":      0,
		"countries":      0,
	}

	if isExtended {
		projection = infra.Query{
			"duration":       0,
			"start":          0,
			"title":          0,
			"synopsis":       0,
			"directors":      0,
			"original_title": 0,
			"year":           0,
			"genres":         0,
			"languages":      0,
			"countries":      0,
		}
	}

	return options.Find().SetProjection(projection)
}

func extractScreenIds(cursor infra.CursorResult) (docs []string, err error) {
	// Create temp context for cursor close
	ctx, cancel := context.WithTimeout(context.Background(), constants.CursorTimeout)
	defer cancel()
	defer cursor.Close(ctx)

	for cursor.Next(ctx) { // Iterate cursor
		var d Slot

		err = cursor.Decode(&d) // Decode cursor data into model
		if err != nil {
			fmt.Println(err.Error())
			return docs, constants.ErrDataParse
		}
		if d.ScreenId != "" {
			docs = append(docs, d.ScreenId)
		} // Do not break if slots are missing screen ID (might interview/other)
	}
	if err = cursor.Err(); err != nil {
		fmt.Println(err.Error())
	}
	return docs, err
}
