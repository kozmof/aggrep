package aggrett

import (
	"strings"
	"testing"
	"time"
)

func mustParseDate(t *testing.T, s string) time.Time {
	t.Helper()

	layout := "2006-01-02"
	if strings.Contains(s, "T") {
		layout = "2006-01-02T15:04:05"
	}

	value, err := time.Parse(layout, s)
	if err != nil {
		t.Fatalf("failed to parse %q: %v", s, err)
	}
	return value
}

func mustTimeEqual(t *testing.T, got, want time.Time) {
	t.Helper()
	if !got.Equal(want) {
		t.Fatalf("time mismatch: got=%s want=%s", got.Format(time.RFC3339Nano), want.Format(time.RFC3339Nano))
	}
}

func strPtr(v string) *string { return &v }

func floatPtr(v float64) *float64 { return &v }

func factorPtr(v Factor) *Factor { return &v }

func mustAddInterval(t *testing.T, date time.Time, step int, intervalType IntervalType) time.Time {
	t.Helper()
	result, err := AddInterval(date, step, intervalType)
	if err != nil {
		t.Fatalf("AddInterval failed: %v", err)
	}
	return result
}

func mustGenerateTimeSeries(t *testing.T, start, end time.Time, step int, intervalType IntervalType) []time.Time {
	t.Helper()
	result, err := GenerateTimeSeries(start, end, step, intervalType)
	if err != nil {
		t.Fatalf("GenerateTimeSeries failed: %v", err)
	}
	return result
}

func mustCreateCycles(
	t *testing.T,
	start, end time.Time,
	step int,
	intervalType IntervalType,
	factor Factor,
	value float64,
	tag string,
	genID func() string,
) []SeqFactor {
	t.Helper()
	result, err := CreateCycles(start, end, step, intervalType, factor, value, tag, genID)
	if err != nil {
		t.Fatalf("CreateCycles failed: %v", err)
	}
	return result
}

func makeSeqFactor(t *testing.T, id, tag, timeValue string, value float64, factor Factor) SeqFactor {
	t.Helper()
	if factor == "" {
		factor = FactorPlus
	}
	return SeqFactor{ID: id, Tag: tag, Time: mustParseDate(t, timeValue), Value: value, Factor: factor}
}
