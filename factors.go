package aggrett

import (
	"fmt"
	"time"
)

// InsertFactor appends a new factor without mutating the original slice.
// Returns an error if factor is invalid, genID is nil, or genID produces an ID
// that already exists in the sequence.
func InsertFactor(
	sequence []SeqFactor,
	tag string,
	timeValue time.Time,
	value float64,
	factor Factor,
	genID func() string,
) ([]SeqFactor, error) {
	if !factor.IsValid() {
		return nil, fmt.Errorf("invalid factor %q", factor)
	}
	if !isFiniteFloat64(value) {
		return nil, fmt.Errorf("value must be finite: %v", value)
	}
	if genID == nil {
		return nil, fmt.Errorf("genID must not be nil")
	}
	newID := genID()
	if newID == "" {
		return nil, fmt.Errorf("genID must not produce an empty ID")
	}
	for _, f := range sequence {
		if f.ID == newID {
			return nil, fmt.Errorf("duplicate ID %q: ensure genID produces unique values", newID)
		}
	}
	return append(append([]SeqFactor{}, sequence...), SeqFactor{
		ID: newID, Tag: tag, Time: timeValue, Value: value, Factor: factor,
	}), nil
}

// RemoveFactor removes factors by IDs.
func RemoveFactor(sequence []SeqFactor, ids []string) []SeqFactor {
	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}

	result := make([]SeqFactor, 0, len(sequence))
	for _, f := range sequence {
		if _, remove := idSet[f.ID]; !remove {
			result = append(result, f)
		}
	}
	return result
}

// SeqFactorUpdate models partial updates for UpdateFactor.
type SeqFactorUpdate struct {
	Tag    *string
	Time   *time.Time
	Value  *float64
	Factor *Factor
}

// UpdateFactor updates one factor by ID and returns a new slice.
func UpdateFactor(sequence []SeqFactor, id string, fields SeqFactorUpdate) ([]SeqFactor, error) {
	if fields.Factor != nil && !fields.Factor.IsValid() {
		return nil, fmt.Errorf("invalid factor %q", *fields.Factor)
	}
	if fields.Value != nil && !isFiniteFloat64(*fields.Value) {
		return nil, fmt.Errorf("value must be finite: %v", *fields.Value)
	}
	result := make([]SeqFactor, 0, len(sequence))
	for _, f := range sequence {
		if f.ID != id {
			result = append(result, f)
			continue
		}

		updated := f
		if fields.Tag != nil {
			updated.Tag = *fields.Tag
		}
		if fields.Time != nil {
			updated.Time = *fields.Time
		}
		if fields.Value != nil {
			updated.Value = *fields.Value
		}
		if fields.Factor != nil {
			updated.Factor = *fields.Factor
		}
		result = append(result, updated)
	}
	return result, nil
}

// FindByID returns the first factor with the given ID and true, or a zero value and false.
// For large sequences with frequent lookups, consider building an Index for O(1) access.
func FindByID(sequence []SeqFactor, id string) (SeqFactor, bool) {
	for _, f := range sequence {
		if f.ID == id {
			return f, true
		}
	}
	return SeqFactor{}, false
}

// MergeSequences concatenates two sequences. It returns an error if the merged
// result would contain duplicate IDs, which RemoveFactor, UpdateFactor,
// FindByID, and Index.Lookup rely on.
func MergeSequences(a, b []SeqFactor) ([]SeqFactor, error) {
	result := make([]SeqFactor, 0, len(a)+len(b))
	seen := make(map[string]struct{}, len(a)+len(b))
	for _, seq := range [][]SeqFactor{a, b} {
		for _, f := range seq {
			if err := validateSeqFactor(f); err != nil {
				return nil, fmt.Errorf("invalid factor %q: %w", f.ID, err)
			}
			if _, dup := seen[f.ID]; dup {
				return nil, fmt.Errorf("duplicate ID %q: merged sequence IDs must be unique", f.ID)
			}
			seen[f.ID] = struct{}{}
			result = append(result, f)
		}
	}
	return result, nil
}
