package schedule

import (
	"errors"
	"testing"

	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
	"github.com/kindlewit/go-festility/src/infrastructure/testutil"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func slotCursor(values ...Slot) *testutil.FakeCursor {
	items := make([]interface{}, len(values))
	for i, value := range values {
		items[i] = value
	}
	return &testutil.FakeCursor{Values: items, Index: -1}
}

func TestCreateScheduleAggregate(t *testing.T) {
	t.Run("returns a count failure before writing", func(t *testing.T) {
		schedules := &testutil.FakeRepository[Schedule]{CountErr: errors.New("count failed")}
		slots := &testutil.FakeRepository[Slot]{}
		id, err := (ScheduleSlotService{schedules: schedules, slots: slots}).CreateScheduleAggregate("fest", nil)
		assert.Empty(t, id)
		assert.ErrorIs(t, err, constants.ErrMongo)
		assert.Empty(t, schedules.InsertCalls)
		assert.Empty(t, slots.InsertManyCalls)
	})
	t.Run("returns an insertion failure", func(t *testing.T) {
		schedules := &testutil.FakeRepository[Schedule]{InsertErr: errors.New("insert failed")}
		slots := &testutil.FakeRepository[Slot]{}
		id, err := (ScheduleSlotService{schedules: schedules, slots: slots}).CreateScheduleAggregate("fest", []Slot{{Id: "one"}})
		assert.Empty(t, id)
		assert.ErrorIs(t, err, constants.ErrMongo)
		assert.Empty(t, slots.InsertManyCalls)
	})
	t.Run("returns a bulk insertion failure", func(t *testing.T) {
		schedules := &testutil.FakeRepository[Schedule]{InsertResult: &infra.InsertResult{ID: "saved"}}
		slots := &testutil.FakeRepository[Slot]{InsertManyErr: errors.New("insert failed")}
		id, err := (ScheduleSlotService{schedules: schedules, slots: slots}).CreateScheduleAggregate("fest", []Slot{{Id: "one"}})
		assert.Empty(t, id)
		assert.ErrorIs(t, err, constants.ErrMongo)
	})
	t.Run("creates the schedule and attaches its ID to slots", func(t *testing.T) {
		schedules := &testutil.FakeRepository[Schedule]{InsertResult: &infra.InsertResult{ID: "saved"}}
		slots := &testutil.FakeRepository[Slot]{InsertManyResult: &infra.InsertResult{IDs: []interface{}{"one", "two"}}}
		id, err := (ScheduleSlotService{schedules: schedules, slots: slots}).CreateScheduleAggregate("fest", []Slot{{Id: "one"}, {Id: "two"}})
		assert.NoError(t, err)
		assert.NotEmpty(t, id)
		assert.Equal(t, []infra.Query{{"id": id}}, schedules.CountQueries)
		assert.Equal(t, []interface{}{Schedule{Id: id, Fest: "fest"}}, schedules.InsertCalls)
		assert.Equal(t, [][]interface{}{{Slot{Id: "one", ScheduleId: id}, Slot{Id: "two", ScheduleId: id}}}, slots.InsertManyCalls)
	})
}

func TestGetScheduleAggregate(t *testing.T) {
	t.Run("reports a missing schedule without dereferencing it", func(t *testing.T) {
		actual, err := (ScheduleSlotService{schedules: &testutil.FakeRepository[Schedule]{}}).GetScheduleAggregate("fest", "missing")
		assert.Equal(t, ScheduleWithSlotsApiDto{}, actual)
		assert.ErrorIs(t, err, constants.ErrNoSuchRecord)
	})
	t.Run("maps schedule lookup failure", func(t *testing.T) {
		schedules := &testutil.FakeRepository[Schedule]{RetrieveErr: errors.New("mongo: no documents in result")}
		_, err := (ScheduleSlotService{schedules: schedules}).GetScheduleAggregate("fest", "schedule")
		assert.ErrorIs(t, err, constants.ErrNoSuchRecord)
		assert.Equal(t, []infra.Query{{"id": "schedule", "fest_id": "fest"}}, schedules.RetrieveQueries)
	})
	t.Run("maps slot lookup failure", func(t *testing.T) {
		schedule := Schedule{Id: "schedule", Fest: "fest"}
		slots := &testutil.FakeRepository[Slot]{RetrieveManyErr: errors.New("lookup failed")}
		_, err := (ScheduleSlotService{schedules: &testutil.FakeRepository[Schedule]{RetrieveResult: &schedule}, slots: slots}).GetScheduleAggregate("fest", "schedule")
		assert.ErrorIs(t, err, constants.ErrMongo)
	})
	t.Run("does not count slots after a cursor failure", func(t *testing.T) {
		schedule := Schedule{Id: "schedule"}
		cursor := slotCursor(Slot{Id: "one"})
		cursor.CursorErr = errors.New("cursor failed")
		slots := &testutil.FakeRepository[Slot]{RetrieveManyResult: cursor}
		_, err := (ScheduleSlotService{schedules: &testutil.FakeRepository[Schedule]{RetrieveResult: &schedule}, slots: slots}).GetScheduleAggregate("fest", "schedule")
		assert.ErrorIs(t, err, constants.ErrMongo)
		assert.Empty(t, slots.CountQueries)
		assert.Equal(t, 1, cursor.CloseCalls)
	})
	t.Run("maps slot count failure", func(t *testing.T) {
		schedule := Schedule{Id: "schedule"}
		slots := &testutil.FakeRepository[Slot]{RetrieveManyResult: slotCursor(), CountErr: errors.New("count failed")}
		_, err := (ScheduleSlotService{schedules: &testutil.FakeRepository[Schedule]{RetrieveResult: &schedule}, slots: slots}).GetScheduleAggregate("fest", "schedule")
		assert.ErrorIs(t, err, constants.ErrMongo)
	})
	t.Run("returns schedule, slots, count, and pagination", func(t *testing.T) {
		schedule := Schedule{Id: "schedule", Fest: "fest", Custom: true}
		cursor := slotCursor(Slot{Id: "one", ScreenId: "screen"})
		slots := &testutil.FakeRepository[Slot]{RetrieveManyResult: cursor, CountResult: 7}
		actual, err := (ScheduleSlotService{schedules: &testutil.FakeRepository[Schedule]{RetrieveResult: &schedule}, slots: slots}).GetScheduleAggregate("fest", "schedule", 2, 4)
		assert.NoError(t, err)
		assert.Equal(t, ScheduleWithSlotsApiDto{Id: "schedule", Fest: "fest", Custom: true, Slots: []Slot{{Id: "one", ScreenId: "screen"}}, TotalNumOfSlots: 7}, actual)
		assert.Equal(t, []infra.Query{{"schedule_id": "schedule"}}, slots.RetrieveManyQueries)
		assert.Equal(t, slots.RetrieveManyQueries, slots.CountQueries)
		opts := slots.RetrieveManyOpts[0].(*options.FindOptions)
		assert.Equal(t, int64(2), *opts.Limit)
		assert.Equal(t, int64(4), *opts.Skip)
		assert.Equal(t, 1, cursor.CloseCalls)
	})
}

func TestGetDefaultSchedule(t *testing.T) {
	t.Run("reports missing default schedule", func(t *testing.T) {
		schedules := &testutil.FakeRepository[Schedule]{}
		actual, err := (ScheduleSlotService{schedules: schedules}).GetDefaultSchedule("fest", 10, 20)
		assert.Nil(t, actual)
		assert.ErrorIs(t, err, constants.ErrNoDefaultSchedule)
		assert.Equal(t, []infra.Query{{"fest_id": "fest", "custom": false}}, schedules.RetrieveQueries)
	})
	t.Run("maps schedule lookup errors", func(t *testing.T) {
		schedules := &testutil.FakeRepository[Schedule]{RetrieveErr: errors.New("lookup failed")}
		_, err := (ScheduleSlotService{schedules: schedules}).GetDefaultSchedule("fest", 10, 20)
		assert.ErrorIs(t, err, constants.ErrMongo)
	})
	t.Run("selects slots within the requested time range", func(t *testing.T) {
		schedule := Schedule{Id: "default"}
		cursor := slotCursor(Slot{Id: "one", Start: 10})
		slots := &testutil.FakeRepository[Slot]{RetrieveManyResult: cursor}
		actual, err := (ScheduleSlotService{schedules: &testutil.FakeRepository[Schedule]{RetrieveResult: &schedule}, slots: slots}).GetDefaultSchedule("fest", 10, 20)
		assert.NoError(t, err)
		assert.Equal(t, []Slot{{Id: "one", Start: 10}}, actual)
		assert.Equal(t, []infra.Query{{"schedule_id": "default", "start_time": infra.Query{"$gte": 10, "$lt": 20}}}, slots.RetrieveManyQueries)
		assert.Equal(t, 1, cursor.CloseCalls)
	})
}

func TestGetScheduleSlots(t *testing.T) {
	t.Run("maps repository errors", func(t *testing.T) {
		slots := &testutil.FakeRepository[Slot]{RetrieveManyErr: errors.New("lookup failed")}
		actual, err := (ScheduleSlotService{slots: slots}).GetScheduleSlots("schedule")
		assert.Nil(t, actual)
		assert.ErrorIs(t, err, constants.ErrMongo)
	})
	t.Run("returns decoded slots", func(t *testing.T) {
		cursor := slotCursor(Slot{Id: "one"}, Slot{Id: "two"})
		slots := &testutil.FakeRepository[Slot]{RetrieveManyResult: cursor}
		actual, err := (ScheduleSlotService{slots: slots}).GetScheduleSlots("schedule")
		assert.NoError(t, err)
		assert.Equal(t, []Slot{{Id: "one"}, {Id: "two"}}, actual)
		assert.Equal(t, []infra.Query{{"schedule_id": "schedule"}}, slots.RetrieveManyQueries)
		assert.Equal(t, 1, cursor.CloseCalls)
	})
}

func TestGetScheduleScreenList(t *testing.T) {
	t.Run("maps repository errors", func(t *testing.T) {
		slots := &testutil.FakeRepository[Slot]{RetrieveManyErr: errors.New("lookup failed")}
		actual, err := (ScheduleSlotService{slots: slots}).GetScheduleScreenList("schedule")
		assert.Nil(t, actual)
		assert.ErrorIs(t, err, constants.ErrMongo)
	})
	t.Run("returns nonempty screen IDs", func(t *testing.T) {
		cursor := slotCursor(Slot{ScreenId: "a"}, Slot{}, Slot{ScreenId: "b"})
		slots := &testutil.FakeRepository[Slot]{RetrieveManyResult: cursor}
		actual, err := (ScheduleSlotService{slots: slots}).GetScheduleScreenList("schedule")
		assert.NoError(t, err)
		assert.Equal(t, []string{"a", "b"}, actual)
		assert.Equal(t, []infra.Query{{"schedule_id": "schedule"}}, slots.RetrieveManyQueries)
		assert.Equal(t, 1, cursor.CloseCalls)
	})
}
