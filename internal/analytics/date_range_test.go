package analytics

import (
	"testing"
	"time"
)

func TestCustomRangeComparison(t *testing.T) {
	start, end := previousTimeRange("2023-12-31..2024-02-29")
	if !start.Equal(time.Date(2023, 10, 31, 0, 0, 0, 0, time.Local)) ||
		!end.Equal(time.Date(2023, 12, 31, 0, 0, 0, 0, time.Local)) {
		t.Fatalf("expected preceding 61 calendar days, got [%v, %v)", start, end)
	}
}

func TestCustomRangeRequest(t *testing.T) {
	factory, id := securityTestFactory(t)
	for _, kind := range []string{"overall", "timeseries", "url", "location", "logs", "session"} {
		params := securityTestParams(id)
		params["timeRange"] = "2024-01-01..2024-03-01"
		params["viewType"] = "daily"
		query, err := factory.BuildQueryFromRequest(kind, params)
		if err != nil || query.ExtraParam["timeRange"] != params["timeRange"] {
			t.Errorf("%s: range was not passed through: %v", kind, err)
		}
		params["timeRange"] = "2024-03-01..2024-01-01"
		if _, err := factory.BuildQueryFromRequest(kind, params); err == nil {
			t.Errorf("%s: accepted reversed dates", kind)
		}
	}
}

func TestCustomRangeLogBoundaries(t *testing.T) {
	const span = "2024-01-01..2024-02-29"
	first := time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local).Unix()
	last := time.Date(2024, 2, 29, 23, 59, 59, 0, time.Local).Unix()
	conditions, args, err := buildLogsConditions(func(name string) string { return name }, logsQueryOptions{timeRange: span})
	if err != nil || len(conditions) != 1 || conditions[0] != "timestamp >= ? AND timestamp < ?" ||
		len(args) != 2 || args[0] != first || args[1] != last+1 {
		t.Fatalf("unexpected log bounds: %v %v %v", conditions, args, err)
	}
	start, end, err := resolveQueryRange(span, 0, 0)
	if err != nil || start != first || end != last {
		t.Fatalf("unexpected progress bounds: %d %d %v", start, end, err)
	}
}
