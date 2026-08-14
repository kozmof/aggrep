package aggrett

import (
	"fmt"
	"sort"
	"time"
)

type timeGroup struct {
	Time    time.Time
	Factors []SeqFactor
}

type factorTimeGroup struct {
	Time   time.Time
	Factor SeqFactor
}

// Accumulate applies a factor to a previous value.
func Accumulate(factor Factor, prevValue, value float64) (float64, error) {
	if !isFiniteFloat64(prevValue) {
		return 0, fmt.Errorf("previous value must be finite: %v", prevValue)
	}
	if !isFiniteFloat64(value) {
		return 0, fmt.Errorf("value must be finite: %v", value)
	}
	var result float64
	switch factor {
	case FactorPlus:
		result = prevValue + value
	case FactorMinus:
		result = prevValue - value
	default:
		return 0, fmt.Errorf("unknown factor type: %q", factor)
	}
	if !isFiniteFloat64(result) {
		return 0, fmt.Errorf("accumulated value must be finite: %v", result)
	}
	return result, nil
}

// groupByTime copies sequence, sorts by output time, and groups either exact timestamps or interval buckets.
func groupByTime(sequence []SeqFactor, grouping *TimeGrouping) ([]timeGroup, error) {
	if len(sequence) == 0 {
		return nil, nil
	}

	grouped := make([]factorTimeGroup, 0, len(sequence))
	for _, f := range sequence {
		groupTime := f.Time
		if grouping != nil {
			var err error
			groupTime, err = bucketStart(f.Time, *grouping)
			if err != nil {
				return nil, err
			}
		}
		grouped = append(grouped, factorTimeGroup{Time: groupTime, Factor: f})
	}

	sort.SliceStable(grouped, func(i, j int) bool {
		if !grouped[i].Time.Equal(grouped[j].Time) {
			return grouped[i].Time.Before(grouped[j].Time)
		}
		return grouped[i].Factor.Time.Before(grouped[j].Factor.Time)
	})

	var groups []timeGroup
	var current timeGroup
	for _, item := range grouped {
		groupTime := item.Time
		f := item.Factor

		if len(current.Factors) == 0 {
			current = timeGroup{Time: groupTime, Factors: []SeqFactor{f}}
			continue
		}

		if current.Time.Equal(groupTime) {
			current.Factors = append(current.Factors, f)
			continue
		}

		groups = append(groups, current)
		current = timeGroup{Time: groupTime, Factors: []SeqFactor{f}}
	}
	// current always holds the last in-progress group; the loop never flushes it,
	// so it must be appended here. The empty-sequence guard above ensures current
	// is always populated when this line is reached.
	return append(groups, current), nil
}

// AccumulateSequence sorts by factor time and accumulates values into time buckets.
func AccumulateSequence(sequence []SeqFactor, baseValue float64) ([]AccumCore, error) {
	return accumulateSequence(sequence, baseValue, nil)
}

// AccumulateSequenceByInterval orders factors by interval bucket time and accumulates values into buckets.
// Result times are the start of each bucket.
func AccumulateSequenceByInterval(sequence []SeqFactor, baseValue float64, step int, intervalType IntervalType) ([]AccumCore, error) {
	return accumulateSequence(sequence, baseValue, &TimeGrouping{
		Step:         step,
		IntervalType: intervalType,
	})
}

// AccumulateSequenceByGrouping is like AccumulateSequenceByInterval but accepts a
// pre-built TimeGrouping, allowing callers to construct and validate it once and reuse.
func AccumulateSequenceByGrouping(sequence []SeqFactor, baseValue float64, grouping TimeGrouping) ([]AccumCore, error) {
	return accumulateSequence(sequence, baseValue, &grouping)
}

func accumulateSequence(sequence []SeqFactor, baseValue float64, grouping *TimeGrouping) ([]AccumCore, error) {
	if !isFiniteFloat64(baseValue) {
		return nil, fmt.Errorf("base value must be finite: %v", baseValue)
	}
	groups, err := groupByTime(sequence, grouping)
	if err != nil {
		return nil, err
	}
	if len(groups) == 0 {
		return []AccumCore{}, nil
	}

	result := make([]AccumCore, 0, len(groups))
	store := baseValue
	for _, group := range groups {
		ids := make([]string, 0, len(group.Factors))
		for _, f := range group.Factors {
			ids = append(ids, f.ID)
			store, err = Accumulate(f.Factor, store, f.Value)
			if err != nil {
				return nil, err
			}
		}
		result = append(result, AccumCore{IDs: ids, Time: group.Time, Store: store})
	}
	return result, nil
}
