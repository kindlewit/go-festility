package festival

// FakeFestivalService is specific to festival HTTP handler tests.
type FakeFestivalService struct {
	CreateResult bool
	CreateErr    error
	GetResult    Fest
	GetErr       error
	ManyResult   []Fest
	ManyErr      error

	CreateCalls []Fest
	GetCalls    []string
	ManyCalls   [][]int64
}

func (f *FakeFestivalService) CreateFestival(data Fest) (bool, error) {
	f.CreateCalls = append(f.CreateCalls, data)
	return f.CreateResult, f.CreateErr
}

func (f *FakeFestivalService) GetFestival(id string) (Fest, error) {
	f.GetCalls = append(f.GetCalls, id)
	return f.GetResult, f.GetErr
}

func (f *FakeFestivalService) GetManyFestivals(optionals ...int64) ([]Fest, error) {
	f.ManyCalls = append(f.ManyCalls, optionals)
	return f.ManyResult, f.ManyErr
}

var _ IService = (*FakeFestivalService)(nil)
