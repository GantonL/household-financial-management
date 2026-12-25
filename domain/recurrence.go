package domain

import "time"

type Frequency string

const (
	Weekly  Frequency = "weekly"
	Monthly Frequency = "monthly"
	Yearly  Frequency = "yearly"
)

// Occurrences lists dates from start through until (and end, if set), every n periods.
// Monthly and yearly dates keep start's day, clamped in shorter months.
func Occurrences(f Frequency, every int, start, end, until string) []string {
	first, err := time.Parse(DateLayout, start)
	if err != nil || every < 1 {
		return nil
	}
	if end != "" && end < until {
		until = end
	}
	var out []string
	for i := 0; ; i += every {
		var d string
		switch f {
		case Weekly:
			d = first.AddDate(0, 0, 7*i).Format(DateLayout)
		case Monthly:
			d = DayOfMonth(AddMonths(MonthOf(start), i), first.Day())
		case Yearly:
			d = DayOfMonth(AddMonths(MonthOf(start), 12*i), first.Day())
		default:
			return nil
		}
		if d > until || len(d) != len(DateLayout) {
			return out
		}
		out = append(out, d)
	}
}
