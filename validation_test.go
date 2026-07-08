package aggrett

import (
	"math"
	"testing"
)

func TestValidateSequence(t *testing.T) {
	t.Run("accepts a valid sequence", func(t *testing.T) {
		seq := []SeqFactor{
			makeSeqFactor(t, "a", "rent", "2024-01-01", 100, FactorMinus),
			makeSeqFactor(t, "b", "salary", "2024-01-02", 500, FactorPlus),
		}
		if err := ValidateSequence(seq); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("returns error for empty ID", func(t *testing.T) {
		seq := []SeqFactor{makeSeqFactor(t, "", "rent", "2024-01-01", 100, FactorMinus)}
		if err := ValidateSequence(seq); err == nil {
			t.Fatalf("expected error for empty ID")
		}
	})

	t.Run("returns error for duplicate IDs", func(t *testing.T) {
		seq := []SeqFactor{
			makeSeqFactor(t, "dup", "rent", "2024-01-01", 100, FactorMinus),
			makeSeqFactor(t, "dup", "food", "2024-01-02", 50, FactorMinus),
		}
		if err := ValidateSequence(seq); err == nil {
			t.Fatalf("expected error for duplicate IDs")
		}
	})

	t.Run("returns error for invalid factor", func(t *testing.T) {
		seq := []SeqFactor{makeSeqFactor(t, "a", "rent", "2024-01-01", 100, Factor("bad"))}
		if err := ValidateSequence(seq); err == nil {
			t.Fatalf("expected error for invalid factor")
		}
	})

	t.Run("returns error for non-finite value", func(t *testing.T) {
		seq := []SeqFactor{makeSeqFactor(t, "a", "rent", "2024-01-01", math.Inf(-1), FactorMinus)}
		if err := ValidateSequence(seq); err == nil {
			t.Fatalf("expected error for non-finite value")
		}
	})
}
