package aggrett

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestInsertFactor(t *testing.T) {
	mockGenID := func() func() string {
		counter := 0
		return func() string {
			counter++
			return fmt.Sprintf("fac-%d", counter)
		}
	}()

	t.Run("appends a new factor to the sequence", func(t *testing.T) {
		seq := []SeqFactor{makeSeqFactor(t, "a", "rent", "2024-01-01", 100, "")}
		result, err := InsertFactor(seq, "food", mustParseDate(t, "2024-02-01"), 50, FactorMinus, mockGenID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result) != 2 {
			t.Fatalf("got %d items want 2", len(result))
		}
		if result[1].Tag != "food" || result[1].Value != 50 || result[1].Factor != FactorMinus {
			t.Fatalf("unexpected inserted factor %#v", result[1])
		}
		if !strings.HasPrefix(result[1].ID, "fac-") {
			t.Fatalf("unexpected id %q", result[1].ID)
		}
	})

	t.Run("does not mutate original array", func(t *testing.T) {
		seq := []SeqFactor{makeSeqFactor(t, "a", "rent", "2024-01-01", 100, "")}
		_, _ = InsertFactor(seq, "food", mustParseDate(t, "2024-02-01"), 50, FactorPlus, mockGenID)
		if len(seq) != 1 {
			t.Fatalf("input sequence mutated")
		}
	})

	t.Run("works on an empty sequence", func(t *testing.T) {
		result, err := InsertFactor(nil, "salary", mustParseDate(t, "2024-03-01"), 3000, FactorPlus, mockGenID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result) != 1 || result[0].Tag != "salary" {
			t.Fatalf("unexpected result %#v", result)
		}
	})

	t.Run("returns error for invalid factor", func(t *testing.T) {
		_, err := InsertFactor(nil, "salary", mustParseDate(t, "2024-03-01"), 3000, Factor("bad"), mockGenID)
		if err == nil {
			t.Fatalf("expected error for invalid factor")
		}
	})

	t.Run("returns error for non-finite value", func(t *testing.T) {
		_, err := InsertFactor(nil, "salary", mustParseDate(t, "2024-03-01"), math.NaN(), FactorPlus, mockGenID)
		if err == nil {
			t.Fatalf("expected error for non-finite value")
		}
	})

	t.Run("returns error when genID produces a duplicate ID", func(t *testing.T) {
		seq := []SeqFactor{makeSeqFactor(t, "dup-id", "rent", "2024-01-01", 100, "")}
		alwaysDup := func() string { return "dup-id" }
		_, err := InsertFactor(seq, "food", mustParseDate(t, "2024-02-01"), 50, FactorPlus, alwaysDup)
		if err == nil {
			t.Fatalf("expected error for duplicate ID")
		}
	})

	t.Run("returns error for nil genID", func(t *testing.T) {
		_, err := InsertFactor(nil, "food", mustParseDate(t, "2024-02-01"), 50, FactorPlus, nil)
		if err == nil {
			t.Fatalf("expected error for nil genID")
		}
	})

	t.Run("returns error when genID produces an empty ID", func(t *testing.T) {
		_, err := InsertFactor(nil, "food", mustParseDate(t, "2024-02-01"), 50, FactorPlus, func() string { return "" })
		if err == nil {
			t.Fatalf("expected error for empty generated ID")
		}
	})
}

func TestRemoveFactor(t *testing.T) {
	seq := []SeqFactor{
		makeSeqFactor(t, "a", "rent", "2024-01-01", 100, ""),
		makeSeqFactor(t, "b", "food", "2024-01-15", 50, ""),
		makeSeqFactor(t, "c", "rent", "2024-02-01", 100, ""),
	}

	t.Run("removes a single factor by ID", func(t *testing.T) {
		result := RemoveFactor(seq, []string{"b"})
		if len(result) != 2 || result[0].ID != "a" || result[1].ID != "c" {
			t.Fatalf("unexpected result %#v", result)
		}
	})

	t.Run("removes multiple factors by ID", func(t *testing.T) {
		result := RemoveFactor(seq, []string{"a", "c"})
		if len(result) != 1 || result[0].ID != "b" {
			t.Fatalf("unexpected result %#v", result)
		}
	})

	t.Run("returns unchanged copy when ID not found", func(t *testing.T) {
		result := RemoveFactor(seq, []string{"nonexistent"})
		if len(result) != 3 {
			t.Fatalf("got %d items want 3", len(result))
		}
		if &result[0] == &seq[0] {
			t.Fatalf("expected a copy, got same backing elements")
		}
	})

	t.Run("does not mutate original array", func(t *testing.T) {
		_ = RemoveFactor(seq, []string{"a"})
		if len(seq) != 3 {
			t.Fatalf("input sequence mutated")
		}
	})

	t.Run("works on an empty sequence", func(t *testing.T) {
		result := RemoveFactor(nil, []string{"a"})
		if len(result) != 0 {
			t.Fatalf("got %d items want 0", len(result))
		}
	})
}

func TestUpdateFactor(t *testing.T) {
	seq := []SeqFactor{
		makeSeqFactor(t, "a", "rent", "2024-01-01", 100, FactorMinus),
		makeSeqFactor(t, "b", "food", "2024-01-15", 50, FactorMinus),
	}

	t.Run("updates a single field", func(t *testing.T) {
		result, err := UpdateFactor(seq, "a", SeqFactorUpdate{Value: floatPtr(200)})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result[0].Value != 200 || result[0].Tag != "rent" || result[0].Factor != FactorMinus {
			t.Fatalf("unexpected result %#v", result[0])
		}
	})

	t.Run("updates multiple fields", func(t *testing.T) {
		newTime := mustParseDate(t, "2024-03-01")
		result, err := UpdateFactor(seq, "b", SeqFactorUpdate{Tag: strPtr("dining"), Time: &newTime, Factor: factorPtr(FactorPlus), Value: floatPtr(75)})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result[1].Tag != "dining" || result[1].Factor != FactorPlus || result[1].Value != 75 {
			t.Fatalf("unexpected result %#v", result[1])
		}
		mustTimeEqual(t, result[1].Time, newTime)
	})

	t.Run("returns unchanged copy when ID not found", func(t *testing.T) {
		result, err := UpdateFactor(seq, "nonexistent", SeqFactorUpdate{Value: floatPtr(999)})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result) != 2 || result[0].Value != 100 || result[1].Value != 50 {
			t.Fatalf("unexpected result %#v", result)
		}
		if &result[0] == &seq[0] {
			t.Fatalf("expected a copy, got same backing elements")
		}
	})

	t.Run("does not mutate the original array", func(t *testing.T) {
		_, _ = UpdateFactor(seq, "a", SeqFactorUpdate{Value: floatPtr(999)})
		if seq[0].Value != 100 {
			t.Fatalf("input sequence mutated")
		}
	})

	t.Run("returns error for invalid factor", func(t *testing.T) {
		bad := Factor("bad")
		_, err := UpdateFactor(seq, "a", SeqFactorUpdate{Factor: &bad})
		if err == nil {
			t.Fatalf("expected error for invalid factor")
		}
	})

	t.Run("returns error for non-finite value", func(t *testing.T) {
		_, err := UpdateFactor(seq, "a", SeqFactorUpdate{Value: floatPtr(math.Inf(1))})
		if err == nil {
			t.Fatalf("expected error for non-finite value")
		}
	})
}

func TestMergeSequences(t *testing.T) {
	t.Run("concatenates two sequences", func(t *testing.T) {
		a := []SeqFactor{makeSeqFactor(t, "a", "rent", "2024-01-01", 100, "")}
		b := []SeqFactor{makeSeqFactor(t, "b", "food", "2024-02-01", 50, "")}
		result, err := MergeSequences(a, b)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(result) != 2 || result[0].ID != "a" || result[1].ID != "b" {
			t.Fatalf("unexpected result %#v", result)
		}
	})

	t.Run("merging with empty array returns copy of the other", func(t *testing.T) {
		a := []SeqFactor{makeSeqFactor(t, "a", "rent", "2024-01-01", 100, "")}
		left, err := MergeSequences(a, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		right, err := MergeSequences(nil, a)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(left) != 1 || len(right) != 1 {
			t.Fatalf("unexpected merge length")
		}
	})

	t.Run("does not mutate the original arrays", func(t *testing.T) {
		a := []SeqFactor{makeSeqFactor(t, "a", "rent", "2024-01-01", 100, "")}
		b := []SeqFactor{makeSeqFactor(t, "b", "food", "2024-02-01", 50, "")}
		_, _ = MergeSequences(a, b)
		if len(a) != 1 || len(b) != 1 {
			t.Fatalf("input arrays mutated")
		}
	})

	t.Run("returns error when an ID exists in both sequences", func(t *testing.T) {
		a := []SeqFactor{makeSeqFactor(t, "dup", "rent", "2024-01-01", 100, "")}
		b := []SeqFactor{makeSeqFactor(t, "dup", "food", "2024-02-01", 50, "")}
		_, err := MergeSequences(a, b)
		if err == nil {
			t.Fatalf("expected error for duplicate ID across sequences")
		}
	})

	t.Run("returns error when the first sequence contains duplicate IDs", func(t *testing.T) {
		a := []SeqFactor{
			makeSeqFactor(t, "dup", "rent", "2024-01-01", 100, ""),
			makeSeqFactor(t, "dup", "food", "2024-02-01", 50, ""),
		}
		_, err := MergeSequences(a, nil)
		if err == nil {
			t.Fatalf("expected error for duplicate ID in first sequence")
		}
	})

	t.Run("returns error when the second sequence contains duplicate IDs", func(t *testing.T) {
		b := []SeqFactor{
			makeSeqFactor(t, "dup", "rent", "2024-01-01", 100, ""),
			makeSeqFactor(t, "dup", "food", "2024-02-01", 50, ""),
		}
		_, err := MergeSequences(nil, b)
		if err == nil {
			t.Fatalf("expected error for duplicate ID in second sequence")
		}
	})

	t.Run("returns error when either sequence contains invalid factors", func(t *testing.T) {
		a := []SeqFactor{{ID: "bad", Tag: "rent", Time: mustParseDate(t, "2024-01-01"), Value: 100, Factor: Factor("bad")}}
		_, err := MergeSequences(a, nil)
		if err == nil {
			t.Fatalf("expected error for invalid factor")
		}
	})
}

func TestFindByID(t *testing.T) {
	seq := []SeqFactor{
		makeSeqFactor(t, "a", "rent", "2024-01-01", 100, ""),
		makeSeqFactor(t, "b", "food", "2024-01-15", 50, FactorMinus),
	}

	t.Run("returns the factor and true when found", func(t *testing.T) {
		got, ok := FindByID(seq, "b")
		if !ok {
			t.Fatalf("expected to find ID %q", "b")
		}
		if got.Tag != "food" || got.Value != 50 || got.Factor != FactorMinus {
			t.Fatalf("unexpected result %#v", got)
		}
	})

	t.Run("returns zero value and false when not found", func(t *testing.T) {
		got, ok := FindByID(seq, "nonexistent")
		if ok {
			t.Fatalf("expected not found, got %#v", got)
		}
		if got != (SeqFactor{}) {
			t.Fatalf("expected zero value, got %#v", got)
		}
	})

	t.Run("returns false on an empty sequence", func(t *testing.T) {
		if _, ok := FindByID(nil, "a"); ok {
			t.Fatalf("expected not found on nil sequence")
		}
	})
}
