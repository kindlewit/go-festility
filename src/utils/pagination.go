package utils

import (
	"github.com/kindlewit/go-festility/src/constants"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// optionals: [limit, skip]
func BuildPaginationOptions(optionals ...int64) *options.FindOptions {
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

func GetPaginationOptionsFromPage(page int, size int) (int64, int64) {
	return int64(size), int64((page * size) - size)
}
