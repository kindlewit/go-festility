package movie

import (
	"fmt"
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
		Poster:        fmt.Sprintf("%s/%s", POSTER_URL, strings.TrimPrefix(record.Poster, "/")),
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
