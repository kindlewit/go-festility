package cinema

import (
	"strings"

	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type IService interface {
	CreateCinema(Cinema) (bool, error)
	GetCinema(string) (Cinema, error)
	CreateCinemaScreens([]Screen) (bool, error)
	GetCinemaScreens(string) ([]Screen, error)
}

type CinemaScreenService struct {
	cinemas infra.IRepository[Cinema]
	screens infra.IRepository[Screen]
}

// Creates new cinema record.
func (service CinemaScreenService) CreateCinema(data Cinema) (bool, error) {
	// Ensure no other record has the same ID or Name (duplicate)
	query := infra.Query{
		"$or": []infra.Query{
			{"id": data.Id},
			{"name": data.Name},
		},
	}

	if !(isUniqueCinema(query)) {
		return false, constants.ErrDuplicateRecord // Record already present
	}

	success, err := service.cinemas.Insert(data)
	return success.ID != nil, constants.DetermineInternalErrMsg(err)
}

// Fetches the cinema record by id.
func (service CinemaScreenService) GetCinema(cinemaId string) (doc Cinema, err error) {
	query := infra.Query{"id": cinemaId}

	data, err := service.cinemas.Retrieve(query)
	if err != nil {
		return doc, constants.DetermineInternalErrMsg(err)
	}

	return *data, constants.DetermineInternalErrMsg(err)
}

// Fetches multiple cinema records.
func (service CinemaScreenService) GetCinemasByIds(cinemaIds []string) (docs []Cinema, err error) {
	// TODO: include limit to reduce DB querying
	query := infra.Query{"id": infra.Query{"$in": cinemaIds}}
	opts := options.Find() // TODO: optimize search using options

	cursor, err := service.cinemas.RetrieveMany(query, opts)
	if err != nil {
		return docs, constants.DetermineInternalErrMsg(err)
	}

	docs, err = iterateCinemas(cursor)
	return docs, constants.DetermineInternalErrMsg(err)
}

// Creates multiple new screen records.
func (service CinemaScreenService) CreateCinemaScreens(screens []Screen) (success bool, err error) {

	if !(verifyScreensAreAtSameCinema(screens)) {
		return false, constants.ErrIncorrectInput
	}

	data := make([]interface{}, len(screens))
	for i, s := range screens {
		s.Id = strings.TrimSpace(s.Id)
		s.Name = strings.TrimSpace(s.Name)
		s.CinemaId = strings.TrimSpace(s.CinemaId)
		data[i] = s
	}

	result, err := service.screens.InsertMany(data)

	if err != nil {
		return false, constants.DetermineInternalErrMsg(err)
	}

	return result.IDs != nil, nil
}

// Fetches screens for a cinema by cinema id.
func (service CinemaScreenService) GetCinemaScreens(cinemaId string) (docs []Screen, err error) {
	query := infra.Query{"cinema_id": cinemaId}
	opts := options.Find() // TODO: optimize search using options

	cursor, err := service.screens.RetrieveMany(query, opts)
	if err != nil {
		return docs, constants.DetermineInternalErrMsg(err)
	}

	docs, err = iterateScreens(cursor)
	return docs, constants.DetermineInternalErrMsg(err)
}

// Fetches one screen record by screen id.
func (service CinemaScreenService) GetScreen(screenId string) (doc Screen, err error) {
	query := infra.Query{"id": screenId}
	data, err := service.screens.Retrieve(query)
	if err != nil {
		return doc, constants.DetermineInternalErrMsg(err)
	}

	return *data, constants.DetermineInternalErrMsg(err)
}

// Fetches multiple screen records.
func (service CinemaScreenService) GetScreensInBulk(screenList []string) (docs []Screen, err error) {
	query := infra.Query{"id": infra.Query{"$in": screenList}}
	opts := options.Find() // TODO: optimize search using options

	cursor, err := service.screens.RetrieveMany(query, opts)
	if err != nil {
		return docs, constants.DetermineInternalErrMsg(err)
	}

	docs, err = iterateScreens(cursor)
	return docs, constants.DetermineInternalErrMsg(err)
}

// Replaces a cinema record by id.
func (service CinemaScreenService) ReplaceCinema(cinemaId string, replacement Cinema) (success bool, err error) {
	if replacement.Id != cinemaId {
		// Trying to update screen ID
		return false, constants.ErrCriticalVal
	}

	query := infra.Query{"id": cinemaId}
	result, err := service.cinemas.Replace(query, replacement)
	if err != nil {
		return false, constants.DetermineInternalErrMsg(err)
	}

	return result.ModifiedCount > 0, constants.DetermineInternalErrMsg(err)
}

// Replaces a screen record by id.
func (service CinemaScreenService) ReplaceScreen(screenId string, replacement Screen) (success bool, err error) {
	if replacement.Id != screenId {
		// Trying to update screen ID
		return false, constants.ErrCriticalVal
	}

	query := infra.Query{"id": screenId}
	result, err := service.screens.Replace(query, replacement)
	if err != nil {
		return false, constants.DetermineInternalErrMsg(err)
	}

	return result.ModifiedCount > 0, constants.DetermineInternalErrMsg(err)
}

// Deletes the cinema record by id.
func (service CinemaScreenService) DeleteCinema(cinemaId string) (bool, error) {
	query := infra.Query{"id": cinemaId}
	success, err := service.cinemas.DeleteOne(query)
	return success.DeletedCount > 0, constants.DetermineInternalErrMsg(err)
}
