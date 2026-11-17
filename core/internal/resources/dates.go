package resources

import "time"

var DateLayouts = []string{
	time.DateOnly,
	time.RFC3339,
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
}

const SortableDateLayout = "2006-01-02T15:04:05"

const (
	YearKeyFormat   = "%d"
	YearNameFormat  = "%d"
	MonthKeyFormat  = "%d/%02d"
	MonthNameFormat = "%d-%02d"
	DayKeyFormat    = "%d/%02d/%02d"
	DayNameFormat   = "%d-%02d-%02d"
)

const (
	MonthsKeyWord = "months"
	DaysKeyWord   = "days"
)
