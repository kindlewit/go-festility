package movie

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/kindlewit/go-festility/src/constants"
)

// Additionally https://image.tmdb.org/t/p/original/
const POSTER_URL = "https://www.themoviedb.org/t/p/w600_and_h900_bestv2"

// Bind Authorization bearer token to request.
func bindAuthToRequest(request *http.Request) (bool, error) {
	ACCESS_TOKEN := os.Getenv("READ_ACCESS_TOKEN")
	if ACCESS_TOKEN == "" {
		return false, constants.ErrMissingApiKey
	}

	token := fmt.Sprintf("Bearer %s", ACCESS_TOKEN)
	request.Header.Add("Authorization", token)
	return true, nil
}

// Perform a HTTP request call to client and parse incoming response body.
func makeHttpRequest(url string, method string) (data []byte, err error) {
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

// Converts a client movie record into the Movie model.
func parseClientRecordToMovie(record ClientMovie) Movie {
	movie := Movie{
		Id:            record.Id,
		Title:         record.Title,
		OriginalTitle: record.OriginalTitle,
		Date:          record.Date,
		Synopsis:      record.Synopsis,
		Tagline:       record.Tagline,
		Duration:      record.Runtime,
		Imdb:          record.Imdb,
		Poster:        fmt.Sprintf("%s/%s", POSTER_URL, record.Poster),
	}

	// Include Genres
	for i := 0; i < len(record.Genres); i++ {
		movie.Genres = append(movie.Genres, record.Genres[i].Name)
	}

	// Include Languages
	for i := 0; i < len(record.Languages); i++ {
		lang := Language{
			Iso:  strings.ToUpper(record.Languages[i].Iso),
			Name: record.Languages[i].Name,
		}
		movie.Languages = append(movie.Languages, lang)
	}

	// Include Countries
	for i := 0; i < len(record.Countries); i++ {
		country := Country{
			Iso:  record.Countries[i].Iso,
			Name: record.Countries[i].Name,
		}
		movie.Countries = append(movie.Countries, country)
	}

	// Year from date
	if hasYear, _ := regexp.MatchString(`\d\d\d\d`, record.Date); hasYear {
		yearRegex := regexp.MustCompile(`\d\d\d\d`)
		movie.Year = yearRegex.FindString(record.Date)
	}

	return movie
}
