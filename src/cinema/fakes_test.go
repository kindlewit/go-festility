package cinema

// FakeCinemaService is specific to cinema HTTP handler tests.
type FakeCinemaService struct {
	CreateResult        bool
	CreateErr           error
	GetResult           Cinema
	GetErr              error
	CreateScreensResult bool
	CreateScreensErr    error
	GetScreensResult    []Screen
	GetScreensErr       error

	CreateCalls        []Cinema
	GetCalls           []string
	CreateScreensCalls [][]Screen
	GetScreensCalls    []string
}

func (f *FakeCinemaService) CreateCinema(cinema Cinema) (bool, error) {
	f.CreateCalls = append(f.CreateCalls, cinema)
	return f.CreateResult, f.CreateErr
}

func (f *FakeCinemaService) GetCinema(id string) (Cinema, error) {
	f.GetCalls = append(f.GetCalls, id)
	return f.GetResult, f.GetErr
}

func (f *FakeCinemaService) CreateCinemaScreens(screens []Screen) (bool, error) {
	f.CreateScreensCalls = append(f.CreateScreensCalls, screens)
	return f.CreateScreensResult, f.CreateScreensErr
}

func (f *FakeCinemaService) GetCinemaScreens(id string) ([]Screen, error) {
	f.GetScreensCalls = append(f.GetScreensCalls, id)
	return f.GetScreensResult, f.GetScreensErr
}

var _ IService = (*FakeCinemaService)(nil)
