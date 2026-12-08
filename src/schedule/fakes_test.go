package schedule

type createScheduleCall struct {
	festID string
	slots  []Slot
}

type getScheduleCall struct {
	festID     string
	scheduleID string
	optionals  []int64
}

type getDailyScheduleCall struct {
	festID string
	from   int
	to     int
}

// FakeScheduleService records handler calls and supplies configured responses.
type FakeScheduleService struct {
	CreateResult string
	CreateErr    error
	GetResult    ScheduleWithSlotsApiDto
	GetErr       error
	DailyResult  []Slot
	DailyErr     error
	CreateCalls  []createScheduleCall
	GetCalls     []getScheduleCall
	DailyCalls   []getDailyScheduleCall
}

func (f *FakeScheduleService) CreateScheduleAggregate(festID string, slots []Slot) (string, error) {
	f.CreateCalls = append(f.CreateCalls, createScheduleCall{festID, slots})
	return f.CreateResult, f.CreateErr
}

func (f *FakeScheduleService) GetScheduleAggregate(festID, scheduleID string, optionals ...int64) (ScheduleWithSlotsApiDto, error) {
	f.GetCalls = append(f.GetCalls, getScheduleCall{festID, scheduleID, optionals})
	return f.GetResult, f.GetErr
}

func (f *FakeScheduleService) GetDefaultSchedule(festID string, from, to int) ([]Slot, error) {
	f.DailyCalls = append(f.DailyCalls, getDailyScheduleCall{festID, from, to})
	return f.DailyResult, f.DailyErr
}

func (f *FakeScheduleService) GetScheduleSlots(string, ...int64) ([]Slot, error) {
	return nil, nil
}

func (f *FakeScheduleService) GetScheduleScreenList(string, ...int64) ([]string, error) {
	return nil, nil
}

var _ IService = (*FakeScheduleService)(nil)
