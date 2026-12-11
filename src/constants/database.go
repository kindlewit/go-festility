package constants

import "time"

// DB table names
const (
	DatabaseName  = "festility"
	TableFestival = "festival"
	TableCinema   = "cinema"
	TableSchedule = "schedule"
	TableSlot     = "slot"
	TableScreen   = "screen"
)

// DB query constants
const (
	QueryTimeout  = 10 * time.Second
	CursorTimeout = 2 * time.Second
)
