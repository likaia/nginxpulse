package timeutil

import (
	"testing"
	"time"
)

func TestCustomDateRange(t *testing.T) {
	const span = "2023-12-31..2024-02-29"
	start, end, err := TimePeriod(span)
	if err != nil || !start.Equal(time.Date(2023, 12, 31, 0, 0, 0, 0, time.Local)) ||
		!end.Equal(time.Date(2024, 3, 1, 0, 0, 0, 0, time.Local)) {
		t.Fatalf("expected both boundary dates in full, got [%v, %v), %v", start, end, err)
	}
	points, labels := TimePointsAndLabels(span, "daily")
	if len(points) != 61 || len(labels) != 61 || !points[0].Equal(start) ||
		!points[60].Equal(end.AddDate(0, 0, -1)) || labels[0] != "2023-12-31" || labels[60] != "2024-02-29" {
		t.Fatalf("unexpected daily series: %d points, labels %v", len(points), labels)
	}
	points, labels = TimePointsAndLabels("2024-02-29..2024-03-01", "hourly")
	if len(points) != 48 || len(labels) != 48 || labels[0] == labels[1] ||
		points[47].Format("2006-01-02 15:04") != "2024-03-01 23:00" {
		t.Fatalf("unexpected hourly series: %d points, labels %v", len(points), labels)
	}
}

func TestCustomDateRangeValidation(t *testing.T) {
	for _, span := range []string{
		"2024-02-30..2024-03-01", "2024-03-01..2024-02-29", "2024-02-29..", "..2024-02-29",
		"2024-01-01..2024-02-01..2024-03-01", "2024-01-01..9999-12-31",
	} {
		if _, _, err := TimePeriod(span); err == nil {
			t.Errorf("accepted invalid range %q", span)
		}
	}
}

func TestSingleDateAndPresets(t *testing.T) {
	for span, days := range map[string]int{
		"today": 1, "yesterday": 1, "last7days": 7, "last30days": 30,
		"2024-02-29": 1, "2024-02-29..2024-02-29": 1,
	} {
		start, end, err := TimePeriod(span)
		if err != nil || !end.Equal(start.AddDate(0, 0, days)) {
			t.Errorf("%s: expected %d full days, got [%v, %v), %v", span, days, start, end, err)
		}
		points, labels := TimePointsAndLabels(span, "hourly")
		if len(points) != days*24 || len(labels) != len(points) || !points[0].Equal(start) {
			t.Errorf("%s: unexpected hourly series length %d", span, len(points))
		}
	}
}

func TestCalendarPresets(t *testing.T) {
	start, end, err := TimePeriod("week")
	if err != nil || start.Weekday() != time.Monday || !start.AddDate(0, 0, 7).Equal(end) {
		t.Fatalf("unexpected week: [%v, %v), %v", start, end, err)
	}
	start, end, err = TimePeriod("month")
	if err != nil || start.Day() != 1 || !start.AddDate(0, 1, 0).Equal(end) {
		t.Fatalf("unexpected month: [%v, %v), %v", start, end, err)
	}
	points, _ := TimePointsAndLabels("month", "daily")
	if len(points) != end.AddDate(0, 0, -1).Day() {
		t.Fatalf("unexpected monthly series length: %d", len(points))
	}
}
