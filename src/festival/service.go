package festival

import (
	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
	"github.com/kindlewit/go-festility/src/utils"
)

type IService interface {
	CreateFestival(data Fest) (bool, error)
	GetFestival(festID string) (Fest, error)
	GetManyFestivals(optionals ...int64) ([]Fest, error)
}

type FestivalService struct {
	repo infra.IRepository[Fest]
}

// Creates new festival record & returns inserted ID.
func (service FestivalService) CreateFestival(data Fest) (bool, error) {
	// Ensure no other record has the same ID (duplicate)
	query := infra.Query{"id": data.Id}
	count, err := service.repo.Count(query)
	if err != nil {
		return false, constants.DetermineInternalErrMsg(err)
	}

	if count > 0 {
		return false, constants.ErrDuplicateRecord // Record already present
	}

	result, err := service.repo.Insert(data)
	if err != nil {
		return false, constants.DetermineInternalErrMsg(err)
	}
	if result == nil {
		return false, constants.ErrMongo
	}

	return result.ID != nil, nil
}

// Fetches one festival record by fest id.
func (service FestivalService) GetFestival(festId string) (doc Fest, err error) {
	query := infra.Query{"id": festId}
	data, err := service.repo.Retrieve(query)
	if err != nil {
		return doc, constants.DetermineInternalErrMsg(err)
	}

	return *data, constants.DetermineInternalErrMsg(err)
}

// Fetches all festival records by query.
func (service FestivalService) GetManyFestivals(optionals ...int64) (docs []Fest, err error) {
	query := infra.Query{}
	opts := utils.BuildPaginationOptions(optionals...)

	cursor, err := service.repo.RetrieveMany(query, opts)
	if err != nil {
		return docs, constants.DetermineInternalErrMsg(err)
	}

	docs, err = iterateFestivals(cursor)
	return docs, constants.DetermineInternalErrMsg(err)
}
