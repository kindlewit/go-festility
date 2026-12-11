package movie

type fakeMovieRequester struct {
	data  []byte
	err   error
	calls []requestCall
}

type requestCall struct {
	url    string
	method string
}

func (f *fakeMovieRequester) Request(url, method string) ([]byte, error) {
	f.calls = append(f.calls, requestCall{url, method})
	return f.data, f.err
}

var _ IHttpMovieGateway = (*fakeMovieRequester)(nil)

type FakeMovieService struct {
	movie         Movie
	movieErr      error
	directors     []string
	directorErr   error
	movieCalls    []string
	directorCalls []string
}

func (f *FakeMovieService) GetMovie(id string) (Movie, error) {
	f.movieCalls = append(f.movieCalls, id)
	return f.movie, f.movieErr
}

func (f *FakeMovieService) GetDirector(id string) ([]string, error) {
	f.directorCalls = append(f.directorCalls, id)
	return f.directors, f.directorErr
}

func (f *FakeMovieService) SearchMovie(string) (Movie, error) { return Movie{}, nil }

var _ IService = (*FakeMovieService)(nil)
