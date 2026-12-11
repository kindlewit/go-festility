package schedule

import (
	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
	"github.com/kindlewit/go-festility/src/utils"
)

type IService interface {
	CreateScheduleAggregate(festId string, slots []Slot) (scheduleId string, err error)
	GetScheduleAggregate(festId string, scheduleId string, optionals ...int64) (aggregate ScheduleWithSlotsApiDto, err error)
	GetDefaultSchedule(festId string, from int, to int) (slots []Slot, err error)
	GetScheduleSlots(scheduleId string, optionals ...int64) (docs []Slot, err error)
	GetScheduleScreenList(scheduleId string, optionals ...int64) (docs []string, err error)
}

type ScheduleSlotService struct {
	schedules infra.IRepository[Schedule]
	slots     infra.IRepository[Slot]
}

// Create a new schedule with its slots.
func (service ScheduleSlotService) CreateScheduleAggregate(festId string, slotData []Slot) (scheduleId string, err error) {
	// 1. Generate new schedule ID
	scheduleId = utils.GenerateRandomHash(constants.ScheduleIdHashLength) // Generate new schedule ID

	// 2. Ensure unique ID
	for {
		count, cntErr := service.schedules.Count(infra.Query{"id": scheduleId})
		if cntErr != nil {
			return "", constants.DetermineInternalErrMsg(cntErr)
		}
		if count == 0 {
			break
		}
		scheduleId = utils.GenerateRandomHash(constants.ScheduleIdHashLength)
	}

	if scheduleId == "" {
		return "", constants.ErrConversion
	}

	// 3. Store schedule
	schedule := Schedule{
		Id:     scheduleId,
		Fest:   festId,
		Custom: false, // by default
	}
	success, err := service.schedules.Insert(schedule)
	if err != nil {
		return "", constants.DetermineInternalErrMsg(err)
	}
	if success == nil || success.ID == nil {
		return "", constants.ErrMongo
	}

	// 4. Store slots
	slots := make([]interface{}, len(slotData))
	for i := 0; i < len(slotData); i++ {
		// TODO: check slot id
		slotData[i].ScheduleId = scheduleId
		slots[i] = slotData[i]
	}

	result, err := service.slots.InsertMany(slots)
	if err != nil {
		return "", constants.DetermineInternalErrMsg(err)
	}
	if result == nil || result.IDs == nil {
		return "", constants.ErrMongo
	}
	return scheduleId, constants.DetermineInternalErrMsg(err)
}

// Fetches schedule, with slots, by fest id & schedule id.
func (service ScheduleSlotService) GetScheduleAggregate(festId string, scheduleId string, optionals ...int64) (aggregate ScheduleWithSlotsApiDto, err error) {
	scheduleQuery := infra.Query{"id": scheduleId, "fest_id": festId}
	slotQuery := infra.Query{"schedule_id": scheduleId}
	opts := utils.BuildPaginationOptions(optionals...)

	scheduleData, err := service.schedules.Retrieve(scheduleQuery)
	if err != nil {
		return aggregate, constants.DetermineInternalErrMsg(err)
	}
	if scheduleData == nil {
		return aggregate, constants.ErrNoSuchRecord
	}

	cursor, err := service.slots.RetrieveMany(slotQuery, opts)
	if err != nil {
		return aggregate, constants.DetermineInternalErrMsg(err)
	}
	slotData, err := iterateSlots(cursor)
	if err != nil {
		return aggregate, constants.DetermineInternalErrMsg(err)
	}

	count, err := service.slots.Count(slotQuery)
	if err != nil {
		return aggregate, constants.DetermineInternalErrMsg(err)
	}

	aggregate = ScheduleWithSlotsApiDto{
		Id:              scheduleData.Id,
		Fest:            scheduleData.Fest,
		Custom:          scheduleData.Custom,
		Slots:           slotData,
		TotalNumOfSlots: count,
	}

	return aggregate, constants.DetermineInternalErrMsg(err)
}

// Fetches the default schedule for a fest by given date range.
// Note: from is inclusive, to is exclusive
func (service ScheduleSlotService) GetDefaultSchedule(festId string, from int, to int) (slots []Slot, err error) {
	// 1. Get default schedule ID for fest
	defScheduleQuery := infra.Query{"fest_id": festId, "custom": false} // Default schedule will have Custom=false

	defaultSchedule, err := service.schedules.Retrieve(defScheduleQuery)
	if err != nil {
		return slots, constants.DetermineInternalErrMsg(err)
	}
	if defaultSchedule == nil || defaultSchedule.Id == "" {
		return slots, constants.ErrNoDefaultSchedule
	}

	// 2. Fetch slots for the default schedule ID
	query := infra.Query{
		"schedule_id": defaultSchedule.Id,
		"start_time": infra.Query{ // Show start between given params
			"$gte": from,
			"$lt":  to,
		},
	}
	opts := generateOmissionOptions(false)

	cursor, err := service.slots.RetrieveMany(query, opts)
	if err != nil {
		return slots, constants.DetermineInternalErrMsg(err)
	}

	slots, err = iterateSlots(cursor)
	return slots, constants.DetermineInternalErrMsg(err)
}

// Fetches all slots for a given schedule id.
// optionals: [limit, skip]
func (service ScheduleSlotService) GetScheduleSlots(scheduleId string, optionals ...int64) (docs []Slot, err error) {
	query := infra.Query{"schedule_id": scheduleId}
	opts := utils.BuildPaginationOptions(optionals...)

	cursor, err := service.slots.RetrieveMany(query, opts)
	if err != nil {
		return docs, constants.DetermineInternalErrMsg(err)
	}

	docs, err = iterateSlots(cursor)
	return docs, constants.DetermineInternalErrMsg(err)
}

// Fetches screen ID list of slots for a given schedule id.
func (service ScheduleSlotService) GetScheduleScreenList(scheduleId string, optionals ...int64) (docs []string, err error) {
	query := infra.Query{"schedule_id": scheduleId}
	opts := generateOmissionOptions(true)

	cursor, err := service.slots.RetrieveMany(query, opts)
	if err != nil {
		return docs, constants.DetermineInternalErrMsg(err)
	}

	docs, err = extractScreenIds(cursor)
	return docs, constants.DetermineInternalErrMsg(err)
}
