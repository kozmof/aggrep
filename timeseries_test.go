package aggrett

import (
	"fmt"
	"math"
	"testing"
	"time"
)

func TestAddInterval(t *testing.T) {
	t.Run("adds seconds", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-01T10:00:00")
		result := mustAddInterval(t, date, 30, IntervalSeconds)
		mustTimeEqual(t, result, mustParseDate(t, "2024-01-01T10:00:30"))
	})

	t.Run("adds minutes", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-01T10:00:00")
		result := mustAddInterval(t, date, 15, IntervalMinutes)
		mustTimeEqual(t, result, mustParseDate(t, "2024-01-01T10:15:00"))
	})

	t.Run("adds hours", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-01T10:00:00")
		result := mustAddInterval(t, date, 3, IntervalHours)
		mustTimeEqual(t, result, mustParseDate(t, "2024-01-01T13:00:00"))
	})

	t.Run("adds days", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-01")
		result := mustAddInterval(t, date, 5, IntervalDays)
		mustTimeEqual(t, result, mustParseDate(t, "2024-01-06"))
	})

	t.Run("adds weeks", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-01")
		result := mustAddInterval(t, date, 2, IntervalWeeks)
		mustTimeEqual(t, result, mustParseDate(t, "2024-01-15"))
	})

	t.Run("adds months", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-15")
		result := mustAddInterval(t, date, 1, IntervalMonths)
		mustTimeEqual(t, result, mustParseDate(t, "2024-02-15"))
	})

	t.Run("handles month overflow", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-31")
		result := mustAddInterval(t, date, 1, IntervalMonths)
		mustTimeEqual(t, result, mustParseDate(t, "2024-02-29"))
	})

	t.Run("adds years", func(t *testing.T) {
		date := mustParseDate(t, "2024-06-01")
		result := mustAddInterval(t, date, 1, IntervalYears)
		mustTimeEqual(t, result, mustParseDate(t, "2025-06-01"))
	})

	t.Run("handles leap year", func(t *testing.T) {
		date := mustParseDate(t, "2024-02-29")
		result := mustAddInterval(t, date, 1, IntervalYears)
		mustTimeEqual(t, result, mustParseDate(t, "2025-02-28"))
	})

	t.Run("does not mutate original date", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-01")
		_ = mustAddInterval(t, date, 5, IntervalDays)
		mustTimeEqual(t, date, mustParseDate(t, "2024-01-01"))
	})

	t.Run("returns error for unknown interval type", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-01")
		if _, err := AddInterval(date, 1, IntervalType("fortnights")); err == nil {
			t.Fatal("expected error for unknown interval type, got nil")
		}
	})

	t.Run("returns error when duration step overflows", func(t *testing.T) {
		limit := maxInt64/int64(time.Second) + 1
		if int64(maxIntValue()) < limit {
			t.Skip("int size cannot represent overflowing second step")
		}
		date := mustParseDate(t, "2024-01-01")
		if _, err := AddInterval(date, int(limit), IntervalSeconds); err == nil {
			t.Fatal("expected error for overflowing duration step, got nil")
		}
	})

	t.Run("returns error when week step overflows day count", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-01")
		if _, err := AddInterval(date, maxIntValue()/7+1, IntervalWeeks); err == nil {
			t.Fatal("expected error for overflowing week step, got nil")
		}
	})
}

func TestGenerateTimeSeries(t *testing.T) {
	t.Run("generates daily series", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		result := mustGenerateTimeSeries(t, start, end, 1, IntervalDays)

		if len(result) != 3 {
			t.Fatalf("got %d items want 3", len(result))
		}
		mustTimeEqual(t, result[0], mustParseDate(t, "2024-01-01"))
		mustTimeEqual(t, result[1], mustParseDate(t, "2024-01-02"))
		mustTimeEqual(t, result[2], mustParseDate(t, "2024-01-03"))
	})

	t.Run("generates with step greater than 1", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-10")
		result := mustGenerateTimeSeries(t, start, end, 3, IntervalDays)

		if len(result) != 4 {
			t.Fatalf("got %d items want 4", len(result))
		}
		mustTimeEqual(t, result[0], mustParseDate(t, "2024-01-01"))
		mustTimeEqual(t, result[1], mustParseDate(t, "2024-01-04"))
		mustTimeEqual(t, result[2], mustParseDate(t, "2024-01-07"))
		mustTimeEqual(t, result[3], mustParseDate(t, "2024-01-10"))
	})

	t.Run("returns single item when start equals end", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-01")
		result := mustGenerateTimeSeries(t, date, date, 1, IntervalDays)

		if len(result) != 1 {
			t.Fatalf("got %d items want 1", len(result))
		}
		mustTimeEqual(t, result[0], date)
	})

	t.Run("returns empty when start greater than end", func(t *testing.T) {
		result := mustGenerateTimeSeries(t, mustParseDate(t, "2024-02-01"), mustParseDate(t, "2024-01-01"), 1, IntervalDays)
		if len(result) != 0 {
			t.Fatalf("got %d items want 0", len(result))
		}
	})

	t.Run("returns error for non-positive step", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		for _, step := range []int{0, -1} {
			if _, err := GenerateTimeSeries(start, end, step, IntervalDays); err == nil {
				t.Fatalf("expected error for step %d, got nil", step)
			}
		}
	})

	t.Run("returns error for unknown interval type", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		if _, err := GenerateTimeSeries(start, end, 1, IntervalType("fortnights")); err == nil {
			t.Fatal("expected error for unknown interval type, got nil")
		}
	})

	t.Run("returns error when maxPoints is not positive", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		if _, err := GenerateTimeSeriesWithLimit(start, end, 1, IntervalDays, 0); err == nil {
			t.Fatal("expected error for maxPoints=0, got nil")
		}
	})

	t.Run("returns error when series exceeds maxPoints", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		if _, err := GenerateTimeSeriesWithLimit(start, end, 1, IntervalDays, 2); err == nil {
			t.Fatal("expected error for series above maxPoints, got nil")
		}
	})
}

func TestSliceByTimeRange(t *testing.T) {
	seq := []SeqFactor{
		{ID: "a", Tag: "rent", Time: mustParseDate(t, "2024-01-01"), Value: 100, Factor: FactorPlus},
		{ID: "b", Tag: "food", Time: mustParseDate(t, "2024-02-01"), Value: 50, Factor: FactorPlus},
		{ID: "c", Tag: "rent", Time: mustParseDate(t, "2024-03-01"), Value: 100, Factor: FactorPlus},
		{ID: "d", Tag: "food", Time: mustParseDate(t, "2024-04-01"), Value: 50, Factor: FactorPlus},
	}

	t.Run("returns factors within the time range inclusive", func(t *testing.T) {
		result := SliceByTimeRange(seq, mustParseDate(t, "2024-02-01"), mustParseDate(t, "2024-03-01"))
		if len(result) != 2 || result[0].ID != "b" || result[1].ID != "c" {
			t.Fatalf("unexpected result %#v", result)
		}
	})

	t.Run("includes factors exactly at boundaries", func(t *testing.T) {
		result := SliceByTimeRange(seq, mustParseDate(t, "2024-01-01"), mustParseDate(t, "2024-04-01"))
		if len(result) != 4 {
			t.Fatalf("got %d items want 4", len(result))
		}
	})

	t.Run("returns empty when no factors in range", func(t *testing.T) {
		result := SliceByTimeRange(seq, mustParseDate(t, "2025-01-01"), mustParseDate(t, "2025-12-31"))
		if len(result) != 0 {
			t.Fatalf("got %d items want 0", len(result))
		}
	})

	t.Run("does not mutate original array", func(t *testing.T) {
		_ = SliceByTimeRange(seq, mustParseDate(t, "2024-02-01"), mustParseDate(t, "2024-03-01"))
		if len(seq) != 4 {
			t.Fatalf("input sequence mutated")
		}
	})

	t.Run("works on empty sequence", func(t *testing.T) {
		result := SliceByTimeRange(nil, mustParseDate(t, "2024-01-01"), mustParseDate(t, "2024-12-31"))
		if len(result) != 0 {
			t.Fatalf("got %d items want 0", len(result))
		}
	})
}

func TestCreateCycles(t *testing.T) {
	mockGenID := func() func() string {
		counter := 0
		return func() string {
			counter++
			return fmt.Sprintf("id-%d", counter)
		}
	}()

	t.Run("creates daily cycles", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		result := mustCreateCycles(t, start, end, 1, IntervalDays, FactorPlus, 100, "daily", mockGenID)

		if len(result) != 3 {
			t.Fatalf("got %d items want 3", len(result))
		}
		mustTimeEqual(t, result[0].Time, mustParseDate(t, "2024-01-01"))
		mustTimeEqual(t, result[1].Time, mustParseDate(t, "2024-01-02"))
		mustTimeEqual(t, result[2].Time, mustParseDate(t, "2024-01-03"))
		for _, item := range result {
			if item.Factor != FactorPlus || item.Value != 100 || item.Tag != "daily" {
				t.Fatalf("unexpected cycle item %#v", item)
			}
		}
	})

	t.Run("creates weekly cycles", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-22")
		result := mustCreateCycles(t, start, end, 1, IntervalWeeks, FactorMinus, 50, "weekly", mockGenID)

		if len(result) != 4 {
			t.Fatalf("got %d items want 4", len(result))
		}
		mustTimeEqual(t, result[0].Time, mustParseDate(t, "2024-01-01"))
		mustTimeEqual(t, result[1].Time, mustParseDate(t, "2024-01-08"))
		mustTimeEqual(t, result[2].Time, mustParseDate(t, "2024-01-15"))
		mustTimeEqual(t, result[3].Time, mustParseDate(t, "2024-01-22"))
	})

	t.Run("creates monthly cycles", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-15")
		end := mustParseDate(t, "2024-04-15")
		result := mustCreateCycles(t, start, end, 1, IntervalMonths, FactorPlus, 200, "monthly", mockGenID)

		if len(result) != 4 {
			t.Fatalf("got %d items want 4", len(result))
		}
		mustTimeEqual(t, result[0].Time, mustParseDate(t, "2024-01-15"))
		mustTimeEqual(t, result[1].Time, mustParseDate(t, "2024-02-15"))
		mustTimeEqual(t, result[2].Time, mustParseDate(t, "2024-03-15"))
		mustTimeEqual(t, result[3].Time, mustParseDate(t, "2024-04-15"))
	})

	t.Run("creates yearly cycles", func(t *testing.T) {
		start := mustParseDate(t, "2020-06-01")
		end := mustParseDate(t, "2023-06-01")
		result := mustCreateCycles(t, start, end, 1, IntervalYears, FactorPlus, 1000, "yearly", mockGenID)

		if len(result) != 4 {
			t.Fatalf("got %d items want 4", len(result))
		}
		mustTimeEqual(t, result[0].Time, mustParseDate(t, "2020-06-01"))
		mustTimeEqual(t, result[1].Time, mustParseDate(t, "2021-06-01"))
		mustTimeEqual(t, result[2].Time, mustParseDate(t, "2022-06-01"))
		mustTimeEqual(t, result[3].Time, mustParseDate(t, "2023-06-01"))
	})

	t.Run("creates hourly cycles", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01T10:00:00")
		end := mustParseDate(t, "2024-01-01T13:00:00")
		result := mustCreateCycles(t, start, end, 1, IntervalHours, FactorMinus, 25, "hourly", mockGenID)

		if len(result) != 4 {
			t.Fatalf("got %d items want 4", len(result))
		}
		mustTimeEqual(t, result[0].Time, mustParseDate(t, "2024-01-01T10:00:00"))
		mustTimeEqual(t, result[1].Time, mustParseDate(t, "2024-01-01T11:00:00"))
		mustTimeEqual(t, result[2].Time, mustParseDate(t, "2024-01-01T12:00:00"))
		mustTimeEqual(t, result[3].Time, mustParseDate(t, "2024-01-01T13:00:00"))
	})

	t.Run("creates minute cycles", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01T10:00:00")
		end := mustParseDate(t, "2024-01-01T10:03:00")
		result := mustCreateCycles(t, start, end, 1, IntervalMinutes, FactorPlus, 5, "minute", mockGenID)

		if len(result) != 4 {
			t.Fatalf("got %d items want 4", len(result))
		}
		mustTimeEqual(t, result[0].Time, mustParseDate(t, "2024-01-01T10:00:00"))
		mustTimeEqual(t, result[1].Time, mustParseDate(t, "2024-01-01T10:01:00"))
		mustTimeEqual(t, result[2].Time, mustParseDate(t, "2024-01-01T10:02:00"))
		mustTimeEqual(t, result[3].Time, mustParseDate(t, "2024-01-01T10:03:00"))
	})

	t.Run("creates second cycles", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01T10:00:00")
		end := mustParseDate(t, "2024-01-01T10:00:02")
		result := mustCreateCycles(t, start, end, 1, IntervalSeconds, FactorPlus, 1, "second", mockGenID)

		if len(result) != 3 {
			t.Fatalf("got %d items want 3", len(result))
		}
		mustTimeEqual(t, result[0].Time, mustParseDate(t, "2024-01-01T10:00:00"))
		mustTimeEqual(t, result[1].Time, mustParseDate(t, "2024-01-01T10:00:01"))
		mustTimeEqual(t, result[2].Time, mustParseDate(t, "2024-01-01T10:00:02"))
	})

	t.Run("handles step greater than 1", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-10")
		result := mustCreateCycles(t, start, end, 3, IntervalDays, FactorPlus, 10, "every3days", mockGenID)

		if len(result) != 4 {
			t.Fatalf("got %d items want 4", len(result))
		}
		mustTimeEqual(t, result[0].Time, mustParseDate(t, "2024-01-01"))
		mustTimeEqual(t, result[1].Time, mustParseDate(t, "2024-01-04"))
		mustTimeEqual(t, result[2].Time, mustParseDate(t, "2024-01-07"))
		mustTimeEqual(t, result[3].Time, mustParseDate(t, "2024-01-10"))
	})

	t.Run("returns single item when start equals end", func(t *testing.T) {
		date := mustParseDate(t, "2024-01-01")
		result := mustCreateCycles(t, date, date, 1, IntervalDays, FactorPlus, 50, "single", mockGenID)

		if len(result) != 1 {
			t.Fatalf("got %d items want 1", len(result))
		}
		mustTimeEqual(t, result[0].Time, date)
	})

	t.Run("generates unique ids for each item", func(t *testing.T) {
		idCounter := 0
		uniqueGenID := func() string {
			idCounter++
			return fmt.Sprintf("unique-%d", idCounter)
		}

		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		result := mustCreateCycles(t, start, end, 1, IntervalDays, FactorPlus, 10, "test", uniqueGenID)

		seen := map[string]struct{}{}
		for _, item := range result {
			seen[item.ID] = struct{}{}
		}
		if len(seen) != len(result) {
			t.Fatalf("expected unique IDs, got %#v", result)
		}
	})

	t.Run("returns error when genID produces duplicate IDs", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		alwaysDup := func() string { return "dup-id" }

		if _, err := CreateCycles(start, end, 1, IntervalDays, FactorPlus, 10, "test", alwaysDup); err == nil {
			t.Fatalf("expected error for duplicate generated IDs")
		}
	})

	t.Run("returns error for nil genID", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")

		if _, err := CreateCycles(start, end, 1, IntervalDays, FactorPlus, 10, "test", nil); err == nil {
			t.Fatalf("expected error for nil genID")
		}
	})

	t.Run("handles month overflow correctly", func(t *testing.T) {
		idCounter := 0
		genID := func() string {
			idCounter++
			return fmt.Sprintf("id-%d", idCounter)
		}

		start := mustParseDate(t, "2024-01-31")
		end := mustParseDate(t, "2024-04-30")
		result := mustCreateCycles(t, start, end, 1, IntervalMonths, FactorPlus, 100, "monthly", genID)

		if len(result) != 4 {
			t.Fatalf("got %d items want 4", len(result))
		}
		mustTimeEqual(t, result[0].Time, mustParseDate(t, "2024-01-31"))
		mustTimeEqual(t, result[1].Time, mustParseDate(t, "2024-02-29"))
		mustTimeEqual(t, result[2].Time, mustParseDate(t, "2024-03-29"))
		mustTimeEqual(t, result[3].Time, mustParseDate(t, "2024-04-29"))
	})

	t.Run("handles leap year edge case", func(t *testing.T) {
		idCounter := 0
		genID := func() string {
			idCounter++
			return fmt.Sprintf("id-%d", idCounter)
		}

		start := mustParseDate(t, "2024-02-29")
		end := mustParseDate(t, "2026-02-28")
		result := mustCreateCycles(t, start, end, 1, IntervalYears, FactorPlus, 100, "yearly", genID)

		if len(result) != 3 {
			t.Fatalf("got %d items want 3", len(result))
		}
		mustTimeEqual(t, result[0].Time, mustParseDate(t, "2024-02-29"))
		mustTimeEqual(t, result[1].Time, mustParseDate(t, "2025-02-28"))
		mustTimeEqual(t, result[2].Time, mustParseDate(t, "2026-02-28"))
	})

	t.Run("returns error for non-positive step", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		for _, step := range []int{0, -1} {
			if _, err := CreateCycles(start, end, step, IntervalDays, FactorPlus, 10, "test", mockGenID); err == nil {
				t.Fatalf("expected error for step %d, got nil", step)
			}
		}
	})

	t.Run("returns error for invalid factor", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		if _, err := CreateCycles(start, end, 1, IntervalDays, Factor("multiply"), 10, "test", mockGenID); err == nil {
			t.Fatal("expected error for invalid factor, got nil")
		}
	})

	t.Run("returns error for non-finite value", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		if _, err := CreateCycles(start, end, 1, IntervalDays, FactorPlus, math.Inf(1), "test", mockGenID); err == nil {
			t.Fatal("expected error for non-finite value, got nil")
		}
	})

	t.Run("returns error when genID produces an empty ID", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		if _, err := CreateCycles(start, end, 1, IntervalDays, FactorPlus, 10, "test", func() string { return "" }); err == nil {
			t.Fatal("expected error for empty generated ID, got nil")
		}
	})

	t.Run("returns error when cycles exceed maxPoints", func(t *testing.T) {
		start := mustParseDate(t, "2024-01-01")
		end := mustParseDate(t, "2024-01-03")
		idCounter := 0
		genID := func() string {
			idCounter++
			return fmt.Sprintf("id-%d", idCounter)
		}
		if _, err := CreateCyclesWithLimit(start, end, 1, IntervalDays, FactorPlus, 10, "test", genID, 2); err == nil {
			t.Fatal("expected error for cycles above maxPoints, got nil")
		}
	})
}

func TestBucketStartDaysEpochAligned(t *testing.T) {
	t.Run("step=3: Jan-31 and Feb-1 land in same bucket", func(t *testing.T) {
		g := TimeGrouping{Step: 3, IntervalType: IntervalDays}
		jan31, _ := bucketStart(mustParseDate(t, "2024-01-31"), g)
		feb01, _ := bucketStart(mustParseDate(t, "2024-02-01"), g)
		if !jan31.Equal(feb01) {
			t.Fatalf("expected same bucket: jan31=%s feb01=%s", jan31, feb01)
		}
	})

	t.Run("step=3: Jan-28 and Jan-31 land in different buckets", func(t *testing.T) {
		g := TimeGrouping{Step: 3, IntervalType: IntervalDays}
		jan28, _ := bucketStart(mustParseDate(t, "2024-01-28"), g)
		jan31, _ := bucketStart(mustParseDate(t, "2024-01-31"), g)
		if jan28.Equal(jan31) {
			t.Fatalf("expected different buckets: both got %s", jan28)
		}
	})

	t.Run("step=1: every day is its own bucket", func(t *testing.T) {
		g := TimeGrouping{Step: 1, IntervalType: IntervalDays}
		d1, _ := bucketStart(mustParseDate(t, "2024-01-31"), g)
		d2, _ := bucketStart(mustParseDate(t, "2024-02-01"), g)
		mustTimeEqual(t, d1, mustParseDate(t, "2024-01-31"))
		mustTimeEqual(t, d2, mustParseDate(t, "2024-02-01"))
	})
}

func TestBucketStartWeeksEpochAligned(t *testing.T) {
	t.Run("step=1: Dec-31 and Jan-1 within same 7-day window share a bucket", func(t *testing.T) {
		g := TimeGrouping{Step: 1, IntervalType: IntervalWeeks}
		dec31, _ := bucketStart(mustParseDate(t, "2024-12-31"), g)
		jan01, _ := bucketStart(mustParseDate(t, "2025-01-01"), g)
		if !dec31.Equal(jan01) {
			t.Fatalf("expected same bucket: dec31=%s jan01=%s", dec31, jan01)
		}
	})

	t.Run("step=2: dates 14+ days apart land in different buckets", func(t *testing.T) {
		g := TimeGrouping{Step: 2, IntervalType: IntervalWeeks}
		d1, _ := bucketStart(mustParseDate(t, "2024-12-20"), g)
		d2, _ := bucketStart(mustParseDate(t, "2025-01-03"), g)
		if d1.Equal(d2) {
			t.Fatalf("expected different buckets: both got %s", d1)
		}
	})
}

func TestBucketStartHours(t *testing.T) {
	t.Run("step=3: hours align within the day", func(t *testing.T) {
		g := TimeGrouping{Step: 3, IntervalType: IntervalHours}
		got, err := bucketStart(mustParseDate(t, "2024-06-15T14:30:45"), g)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		mustTimeEqual(t, got, mustParseDate(t, "2024-06-15T12:00:00"))
	})

	t.Run("step=7: buckets restart at each midnight", func(t *testing.T) {
		g := TimeGrouping{Step: 7, IntervalType: IntervalHours}
		got, err := bucketStart(mustParseDate(t, "2024-06-15T23:59:59"), g)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Buckets start at hours 0, 7, 14, 21; hour 23 falls in the shorter
		// final bucket that begins at 21:00.
		mustTimeEqual(t, got, mustParseDate(t, "2024-06-15T21:00:00"))
	})
}

func TestBucketStartYears(t *testing.T) {
	t.Run("step=1: bucket is Jan 1 of the same year", func(t *testing.T) {
		g := TimeGrouping{Step: 1, IntervalType: IntervalYears}
		got, err := bucketStart(mustParseDate(t, "2024-06-15T14:30:45"), g)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		mustTimeEqual(t, got, mustParseDate(t, "2024-01-01"))
	})

	t.Run("step=5: buckets align from year 1", func(t *testing.T) {
		g := TimeGrouping{Step: 5, IntervalType: IntervalYears}
		got, err := bucketStart(mustParseDate(t, "2024-06-15"), g)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Buckets start at years 1, 6, ..., 2021, 2026; 2024 falls in 2021.
		mustTimeEqual(t, got, mustParseDate(t, "2021-01-01"))
	})
}

func TestBucketStartDST(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}
	g := TimeGrouping{Step: 1, IntervalType: IntervalDays}

	t.Run("day after spring forward buckets to its own midnight", func(t *testing.T) {
		// 2026-03-08 has only 23 hours in New York; duration-based day
		// counting would push 2026-03-09 00:30 into the 03-08 bucket.
		date := time.Date(2026, 3, 9, 0, 30, 0, 0, loc)
		got, err := bucketStart(date, g)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		mustTimeEqual(t, got, time.Date(2026, 3, 9, 0, 0, 0, 0, loc))
	})

	t.Run("day after fall back buckets to its own midnight", func(t *testing.T) {
		// 2026-11-01 has 25 hours in New York.
		date := time.Date(2026, 11, 2, 23, 30, 0, 0, loc)
		got, err := bucketStart(date, g)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		mustTimeEqual(t, got, time.Date(2026, 11, 2, 0, 0, 0, 0, loc))
	})
}

func TestBucketStartPreEpoch(t *testing.T) {
	t.Run("day buckets before 1970 align below the date", func(t *testing.T) {
		g := TimeGrouping{Step: 3, IntervalType: IntervalDays}
		date := mustParseDate(t, "1969-12-30T05:00:00")
		got, err := bucketStart(date, g)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// 1969-12-30 is day -2; the 3-day bucket floor is day -3.
		mustTimeEqual(t, got, mustParseDate(t, "1969-12-29"))
	})

	t.Run("week buckets before 1970 align below the date", func(t *testing.T) {
		g := TimeGrouping{Step: 1, IntervalType: IntervalWeeks}
		date := mustParseDate(t, "1969-12-28")
		got, err := bucketStart(date, g)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Weeks are anchored at 1970-01-01 (a Thursday); the prior week
		// starts 1969-12-25.
		mustTimeEqual(t, got, mustParseDate(t, "1969-12-25"))
	})

	t.Run("bucket start is never after the event", func(t *testing.T) {
		steps := []TimeGrouping{
			{Step: 1, IntervalType: IntervalDays},
			{Step: 3, IntervalType: IntervalDays},
			{Step: 1, IntervalType: IntervalWeeks},
			{Step: 2, IntervalType: IntervalWeeks},
		}
		dates := []string{"1969-12-30T05:00:00", "1969-07-20", "1900-01-01", "2024-02-29"}
		for _, g := range steps {
			for _, s := range dates {
				date := mustParseDate(t, s)
				got, err := bucketStart(date, g)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got.After(date) {
					t.Fatalf("bucket start %s is after event %s (grouping %+v)", got, date, g)
				}
			}
		}
	})
}
