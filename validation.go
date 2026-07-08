package aggrett

import (
	"fmt"
	"math"
)

// ValidateSequence reports whether sequence is safe for operations that assume
// valid factors, finite values, and unique non-empty IDs.
func ValidateSequence(sequence []SeqFactor) error {
	seen := make(map[string]struct{}, len(sequence))
	for i, f := range sequence {
		if err := validateSeqFactor(f); err != nil {
			return fmt.Errorf("sequence[%d]: %w", i, err)
		}
		if _, dup := seen[f.ID]; dup {
			return fmt.Errorf("sequence[%d]: duplicate ID %q: sequence IDs must be unique", i, f.ID)
		}
		seen[f.ID] = struct{}{}
	}
	return nil
}

func validateSeqFactor(f SeqFactor) error {
	if f.ID == "" {
		return fmt.Errorf("ID must not be empty")
	}
	if !f.Factor.IsValid() {
		return fmt.Errorf("invalid factor %q", f.Factor)
	}
	if !isFiniteFloat64(f.Value) {
		return fmt.Errorf("value must be finite: %v", f.Value)
	}
	return nil
}

func isFiniteFloat64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
