package schedule

type Language struct {
	Iso  string `json:"iso"`
	Name string `json:"name"`
}

type Country struct {
	Iso  string `json:"iso"`
	Name string `json:"name"`
}

type Slot struct {
	// Common for both
	Id         string `bson:"id" json:"id"`
	Type       string `bson:"slot_type" json:"slot_type" binding:"required"`
	ScheduleId string `bson:"schedule_id" json:"schedule_id"`
	ScreenId   string `bson:"screen_id" json:"screen_id" binding:"required"`
	Start      int    `bson:"start_time" json:"start_time"`
	Duration   int    `bson:"duration" json:"duration"`
	// Movie specific
	Title         string     `bson:"title" json:"title"`
	Synopsis      string     `bson:"synopsis" json:"synopsis"`
	Directors     []string   `bson:"directors" json:"directors,omitempty"`
	OriginalTitle string     `bson:"original_title" json:"original_title,omitempty"`
	Year          string     `bson:"year" json:"year,omitempty"`
	Genres        []string   `bson:"genres" json:"genres,omitempty"`
	Languages     []Language `bson:"languages" json:"languages,omitempty"`
	Countries     []Country  `bson:"countries" json:"countries,omitempty"`
	MovieId       int        `bson:"movie_id" json:"movie_id"`
}

type Schedule struct {
	Id     string `bson:"id" json:"id"`
	Fest   string `bson:"fest_id" json:"fest_id"`
	Custom bool   `bson:"custom" json:"custom"`
}

type CustomSchedule struct {
	Username string `bson:"username" json:"username"`
	Schedule
}

type ScheduleWithSlotsApiDto struct {
	Id              string `bson:"id" json:"id"`
	Fest            string `bson:"fest_id" json:"fest_id"`
	Custom          bool   `bson:"custom" json:"custom"`
	PrevPage        string `json:"prev_page"`
	NextPage        string `json:"next_page"`
	TotalNumOfSlots int64  `json:"total_number_of_slots"`
	Slots           []Slot `json:"slots"`
}
