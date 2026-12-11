package movie

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/kindlewit/go-festility/src/constants"
)

const BASE_URL = "https://api.themoviedb.org/3"

type IService interface {
	GetMovie(string) (Movie, error)
	GetDirector(string) ([]string, error)
	SearchMovie(string) (Movie, error)
}

type MovieService struct {
	gateway IHttpMovieGateway
}

// Fetches movie details from TMDB API.
func (s MovieService) GetMovie(movieId string) (movie Movie, err error) {
	var clientMovie ClientMovie
	// {BASE_URL}/movie/{movieId}
	//
	// Read https://developers.themoviedb.org/3/movies/get-movie-details for details.
	url := fmt.Sprintf("%s/movie/%s", BASE_URL, movieId)

	bytes, err := s.gateway.Request(url, http.MethodGet)
	if err != nil {
		return movie, err
	}

	err = json.Unmarshal(bytes, &clientMovie)
	if err != nil {
		fmt.Println(err.Error())
		return movie, constants.ErrApiParse
	}

	movie = parseClientRecordToMovie(clientMovie)
	return movie, nil
}

// Fetches directors of a movie from TMDB API.
func (s MovieService) GetDirector(movieId string) (data []string, err error) {
	var creditsResp struct {
		Crew []Crew `json:"crew"`
	}

	// {BASE_URL}/movie/{movieId}/credits
	//
	// Read https://developers.themoviedb.org/3/movies/get-movie-credits
	url := fmt.Sprintf("%s/movie/%s/credits", BASE_URL, movieId)

	bytes, err := s.gateway.Request(url, http.MethodGet)
	if err != nil {
		return data, err
	}

	err = json.Unmarshal(bytes, &creditsResp)
	if err != nil {
		fmt.Println(err.Error())
		return data, constants.ErrApiParse
	}

	for i := 0; i < len(creditsResp.Crew); i++ {
		if creditsResp.Crew[i].Job == constants.JobTypeDirector {
			data = append(data, creditsResp.Crew[i].Name)
		}
	}

	return data, nil
}

// Searches for a movie in client (TMDB)
func (s MovieService) SearchMovie(term string) (movie Movie, err error) {
	var clientMovie ClientMovie
	// {BASE_URL}/search/movie?query={term}
	//
	// Read https://developer.themoviedb.org/reference/search-movie
	url := fmt.Sprintf("%s/search/movie?query=%s", BASE_URL, term)

	bytes, err := s.gateway.Request(url, http.MethodGet)
	if err != nil {
		return movie, err
	}

	err = json.Unmarshal(bytes, &clientMovie)
	if err != nil {
		fmt.Println(err.Error())
		return movie, constants.ErrApiParse
	}

	movie = parseClientRecordToMovie(clientMovie)
	return movie, nil
}
