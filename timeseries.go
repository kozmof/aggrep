package aggrett

import (
	"fmt"
	"time"
)

// IntervalType defines supported interval units.
type IntervalType string

const (
	IntervalSeconds IntervalType = "seconds"
	IntervalMinutes IntervalType = "minutes"
	IntervalHours   IntervalType = "hours"
	IntervalDays    IntervalType = "days"
	IntervalWeeks   IntervalType = "weeks"
	IntervalMonths  IntervalType = "months"
	IntervalYears   IntervalType = "years"
)

// String implements fmt.Stringer.
func (t IntervalType) String() string { return string(t) }

// IsValid reports whether t is a known IntervalType.
func (t IntervalType) IsValid() bool {
	switch t {
	case IntervalSeconds, IntervalMinutes, IntervalHours,
		IntervalDays, IntervalWeeks, IntervalMonths, IntervalYears:
		return true
	}
	return false
}

// TimeGrouping describes an interval step and unit for bucket-based operations.
// Result times are the start of each bucket.
type TimeGrouping struct {
	Step         int
	IntervalType IntervalType
}

func (g TimeGrouping) validate() error {
	if g.Step <= 0 {
		return fmt.Errorf("grouping step must be positive: %d", g.Step)
	}
	if !g.IntervalType.IsValid() {
		return fmt.Errorf("unknown interval type: %q", g.IntervalType)
	}
	return nil
}

// AddInterval adds step units of intervalType to date. It returns an error if
// intervalType is not a known IntervalType.
//
// For IntervalMonths and IntervalYears, overflow is clamped to the last day of the
// target month using JS-like semantics: if the source day does not exist in the
// target month, the result is the last valid day of that month. The clamped day
// becomes the anchor for subsequent steps, so monthly cycles starting on the 31st
// will drift permanently (e.g. Jan-31 → Feb-29 → Mar-29, not Mar-31).
func AddInterval(date time.Time, step int, intervalType IntervalType) (time.Time, error) {
	switch intervalType {
	case IntervalSeconds:
		return date.Add(time.Duration(step) * time.Second), nil
	case IntervalMinutes:
		return date.Add(time.Duration(step) * time.Minute), nil
	case IntervalHours:
		return date.Add(time.Duration(step) * time.Hour), nil
	case IntervalDays:
		return date.AddDate(0, 0, step), nil
	case IntervalWeeks:
		return date.AddDate(0, 0, step*7), nil
	case IntervalMonths:
		return addMonthsWithOverflowClamp(date, step), nil
	case IntervalYears:
		return addYearsWithOverflowClamp(date, step), nil
	default:
		return time.Time{}, fmt.Errorf("unknown interval type: %q", intervalType)
	}
}

// bucketStart returns the start of the bucket that date falls into for the given grouping.
//
// IntervalDays and IntervalWeeks use epoch-aligned buckets (anchored at 1970-01-01,
// a Thursday) so that bucket boundaries are consistent across month and year
// boundaries regardless of step size. Day counting is done on the calendar date in
// the event's location, so DST transitions (23- and 25-hour days) and pre-1970
// dates bucket correctly.
//
// The other units align within their parent unit: seconds/minutes/hours buckets
// restart at each minute/hour/day, and months restart at each year. A step that
// does not divide the parent evenly (e.g. 7 hours, 5 months) therefore yields a
// shorter final bucket before each restart.
func bucketStart(date time.Time, grouping TimeGrouping) (time.Time, error) {
	if err := grouping.validate(); err != nil {
		return time.Time{}, err
	}

	switch grouping.IntervalType {
	case IntervalSeconds:
		second := date.Second() - date.Second()%grouping.Step
		return time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), date.Minute(), second, 0, date.Location()), nil
	case IntervalMinutes:
		minute := date.Minute() - date.Minute()%grouping.Step
		return time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), minute, 0, 0, date.Location()), nil
	case IntervalHours:
		hour := date.Hour() - date.Hour()%grouping.Step
		return time.Date(date.Year(), date.Month(), date.Day(), hour, 0, 0, 0, date.Location()), nil
	case IntervalDays:
		bucketDay := floorDiv(daysSinceEpoch(date), grouping.Step) * grouping.Step
		return dateFromEpochDays(bucketDay, date.Location()), nil
	case IntervalWeeks:
		bucketWeek := floorDiv(floorDiv(daysSinceEpoch(date), 7), grouping.Step) * grouping.Step
		return dateFromEpochDays(bucketWeek*7, date.Location()), nil
	case IntervalMonths:
		month := ((int(date.Month()) - 1) / grouping.Step * grouping.Step) + 1
		return time.Date(date.Year(), time.Month(month), 1, 0, 0, 0, 0, date.Location()), nil
	case IntervalYears:
		year := ((date.Year() - 1) / grouping.Step * grouping.Step) + 1
		return time.Date(year, time.January, 1, 0, 0, 0, 0, date.Location()), nil
	default:
		return time.Time{}, fmt.Errorf("unknown interval type: %q", grouping.IntervalType)
	}
}

// daysSinceEpoch returns the number of civil days between 1970-01-01 and date's
// calendar date in its location. The count is taken from the calendar date alone
// (re-anchored at midnight UTC), never from elapsed duration, so DST transitions
// and pre-epoch dates cannot skew it. Negative for dates before 1970-01-01.
func daysSinceEpoch(date time.Time) int {
	d := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	return int(d.Unix() / 86400)
}

// dateFromEpochDays returns midnight of the calendar date that is days civil days
// after 1970-01-01, in loc.
func dateFromEpochDays(days int, loc *time.Location) time.Time {
	d := time.Unix(int64(days)*86400, 0).UTC()
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
}

// floorDiv returns a/b rounded toward negative infinity. Go's / truncates toward
// zero, which would misalign epoch-relative buckets for pre-1970 dates.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func addMonthsWithOverflowClamp(date time.Time, step int) time.Time {
	originalDay := date.Day()
	candidate := date.AddDate(0, step, 0)
	if candidate.Day() != originalDay {
		return lastDayOfPreviousMonth(candidate)
	}
	return candidate
}

func addYearsWithOverflowClamp(date time.Time, step int) time.Time {
	originalMonth := date.Month()
	candidate := date.AddDate(step, 0, 0)
	if candidate.Month() != originalMonth {
		return lastDayOfPreviousMonth(candidate)
	}
	return candidate
}

// lastDayOfPreviousMonth returns the last day of the month preceding date.
// The time-of-day (hour, minute, second, nanosecond) is preserved from the input
// so that AddInterval results remain on the same wall-clock time within the prior month.
func lastDayOfPreviousMonth(date time.Time) time.Time {
	return time.Date(
		date.Year(),
		date.Month(),
		1,
		date.Hour(),
		date.Minute(),
		date.Second(),
		date.Nanosecond(),
		date.Location(),
	).AddDate(0, 0, -1)
}

// GenerateTimeSeries creates a series of times from start to end (inclusive) advancing
// by step intervalType units at each step. It returns an error if step is not
// positive or intervalType is unknown; a non-positive step would never advance
// past end and the series would grow without bound.
//
// The result slice cannot be pre-allocated: month and year intervals use overflow
// clamping, so consecutive steps may land on the same date, making the final count
// unknowable without iterating.
func GenerateTimeSeries(start, end time.Time, step int, intervalType IntervalType) ([]time.Time, error) {
	grouping := TimeGrouping{Step: step, IntervalType: intervalType}
	if err := grouping.validate(); err != nil {
		return nil, err
	}
	series := make([]time.Time, 0)
	current := start
	for !current.After(end) {
		series = append(series, current)
		next, err := AddInterval(current, step, intervalType)
		if err != nil {
			return nil, err
		}
		current = next
	}
	return series, nil
}

// SliceByTimeRange filters sequence by inclusive time bounds.
func SliceByTimeRange(sequence []SeqFactor, start, end time.Time) []SeqFactor {
	result := make([]SeqFactor, 0)
	for _, f := range sequence {
		if !f.Time.Before(start) && !f.Time.After(end) {
			result = append(result, f)
		}
	}
	return result
}

// CreateCycles creates repeated factors from start to end using a fixed interval.
// It returns an error if factor is invalid, genID is nil, genID produces a
// duplicate ID, step is not positive, or intervalType is unknown.
//
// For IntervalMonths and IntervalYears, overflow clamping applies: a cycle starting
// on the 31st will drift after the first short month (see AddInterval). This is
// intentional JS-like behaviour.
func CreateCycles(
	start, end time.Time,
	step int,
	intervalType IntervalType,
	factor Factor,
	value float64,
	tag string,
	genID func() string,
) ([]SeqFactor, error) {
	if !factor.IsValid() {
		return nil, fmt.Errorf("invalid factor %q", factor)
	}
	if genID == nil {
		return nil, fmt.Errorf("genID must not be nil")
	}
	times, err := GenerateTimeSeries(start, end, step, intervalType)
	if err != nil {
		return nil, err
	}
	sequence := make([]SeqFactor, 0, len(times))
	seenIDs := make(map[string]struct{}, len(times))
	for _, t := range times {
		id := genID()
		if _, dup := seenIDs[id]; dup {
			return nil, fmt.Errorf("duplicate ID %q: ensure genID produces unique values", id)
		}
		seenIDs[id] = struct{}{}
		sequence = append(sequence, SeqFactor{
			ID:     id,
			Tag:    tag,
			Value:  value,
			Factor: factor,
			Time:   t,
		})
	}
	return sequence, nil
}
