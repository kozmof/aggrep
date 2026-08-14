# aggrett

aggrett is a small Go library for calculating running totals from tagged,
time-stamped value changes. It can group changes into time buckets and show how
each tag contributed to a bucket.

It has no dependencies. Functions never mutate their input slices, and sequence
edits return new slices. Concurrent calls are safe as long as callers do not
mutate shared inputs during a call. APIs that take a callback, such as
`CreateCycles`, are only as safe as the callback you pass.

aggrett requires Go 1.22 or newer. Supported Go releases are checked in CI.

## Install

```sh
go get github.com/kozmof/aggrett
```

## Concepts

- `SeqFactor` — one change. A `Value` is added (`FactorPlus`) to or subtracted
  (`FactorMinus`) from a running total at a given `Time`. A `Tag` groups related
  changes, and an `ID` identifies each change.
- `AccumCore` / `Accum` — an accumulated store value at a point in time. `Accum`
  also includes the tags and each tag's net change in `Breakdown`.
- `TimeGrouping` — a `Step` and an `IntervalType` from seconds to years, used to
  collapse factors into buckets. Result times are the start of each bucket.

## Quick start

This example builds a short sequence, prints the running total at each timestamp,
then groups the same data by month.

```go
package main

import (
	"fmt"
	"time"

	"github.com/kozmof/aggrett"
)

func main() {
	t := func(s string) time.Time {
		ts, _ := time.Parse(time.RFC3339, s)
		return ts
	}

	seq := []aggrett.SeqFactor{
		{ID: "1", Tag: "salary", Time: t("2026-01-01T09:00:00Z"), Value: 3000, Factor: aggrett.FactorPlus},
		{ID: "2", Tag: "rent", Time: t("2026-01-03T09:00:00Z"), Value: 1200, Factor: aggrett.FactorMinus},
		{ID: "3", Tag: "salary", Time: t("2026-02-01T09:00:00Z"), Value: 3000, Factor: aggrett.FactorPlus},
	}

	// Running total at each exact timestamp.
	acc, _ := aggrett.AccumulateSequence(seq, 0)
	for _, a := range acc {
		fmt.Printf("%s -> %.0f\n", a.GetTime().Format("2006-01-02"), a.GetStore())
	}

	// Monthly buckets with a per-tag breakdown.
	byMonth, _ := aggrett.AggregateByInterval(seq, 0, nil, 1, aggrett.IntervalMonths)
	for _, a := range byMonth {
		fmt.Printf("%s total=%.0f tags=%v\n",
			a.GetTime().Format("2006-01"), a.GetStore(), a.Tags)
	}
}
```

## API overview

### Running totals

- `AccumulateSequence`, `AccumulateSequenceByInterval`, `AccumulateSequenceByGrouping`
- `Aggregate`, `AggregateByInterval`, `AggregateByGrouping` — running totals with a per-bucket tag breakdown
- `AccumulateByTag`, `AccumulateByTagByInterval`

### Sequence editing

- `InsertFactor`, `RemoveFactor`, `UpdateFactor`, `MergeSequences`, `FindByID`.
  `InsertFactor` and `MergeSequences` return an error rather than produce a
  sequence with duplicate IDs.
- `ValidateSequence` — checks externally sourced data for valid factors, finite
  values, non-empty IDs, and duplicate IDs
- `BuildIndex` / `BuildIndexStrict` / `Index.Lookup` — O(1) lookup by ID.
  Rebuild the index after any change to the sequence.

### Tags

- `FilterByTag`, `ExcludeByTag`, `ExtractTags`, `GroupByTag`, `RenameTag`

### Time

- `GenerateTimeSeries`, `GenerateTimeSeriesWithLimit`, `CreateCycles`,
  `CreateCyclesWithLimit`, `SliceByTimeRange`, `AddInterval`.
  `CreateCycles` returns an error if its ID generator repeats an ID.

## Notes

- Interval overflow — for `IntervalMonths` and `IntervalYears`, a step that lands
  on a day the target month does not have is clamped to that month's last day, and
  the clamped day anchors later steps. See the `AddInterval` doc comment for the
  exact rule.
- Bucket alignment — day and week buckets are anchored at 1970-01-01 and follow
  the calendar date in each event's location, so they stay correct across DST
  transitions and for pre-1970 dates. Second, minute, and hour buckets restart at
  each minute, hour, and day, and month buckets restart at each year. A step that
  does not divide its parent unit evenly (e.g. 7 hours, 5 months) yields a shorter
  final bucket before each restart.
- Floating point — values are `float64` and use ordinary floating-point
  arithmetic. For exact monetary totals, use integer minor units such as cents.
- Generated series limits — allocation-based APIs cap generated points at
  `MaxGeneratedTimeSeriesPoints` by default. Use the `WithLimit` variants to set
  a smaller per-call cap.
- External data — if data comes from storage, APIs, or user input, run
  `ValidateSequence` before indexing or relying on unique IDs.

## License

See [LICENSE](LICENSE).
