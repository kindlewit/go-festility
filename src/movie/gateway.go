package movie

import (
	"fmt"
	"io"
	"net/http"

	"github.com/kindlewit/go-festility/src/constants"
)

type IHttpMovieGateway interface {
	Request(url, method string) ([]byte, error)
}

type MovieGateway struct{}

// Perform a HTTP request call to client and parse incoming response body.
func (MovieGateway) Request(url, method string) (data []byte, err error) {
	request, err := http.NewRequest(method, url, nil)
	if err != nil {
		return data, constants.ErrApiFetch
	}
	success, err := bindAuthToRequest(request)
	if !success {
		return data, err
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return data, constants.ErrApiFetch
	}

	defer response.Body.Close()
	if response.StatusCode == 404 {
		return data, constants.ErrNoSuchRecord
	}
	if response.StatusCode != 200 {
		return data, constants.ErrApiFetch
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println(err.Error())
		return data, constants.ErrApiParse
	}

	return body, err
}
