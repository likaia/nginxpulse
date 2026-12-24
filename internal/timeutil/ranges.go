package timeutil

import (
	"fmt"
	"strings"
	"time"
)

// TimePeriod 返回本地时区的左闭右开区间，供 timestamp >= start AND timestamp < end 使用。
// 自定义范围 YYYY-MM-DD..YYYY-MM-DD 的首尾两个自然日都计入统计。
func TimePeriod(timeRange string) (time.Time, time.Time, error) {
	today := setTime(time.Now(), 0, 0, 0)
	if from, to, custom := strings.Cut(timeRange, ".."); custom {
		start, validStart := parseDateString(from)
		last, validEnd := parseDateString(to)
		if !validStart || !validEnd || start.Year() < 1970 || last.Before(start) || last.After(today) {
			return time.Time{}, time.Time{}, fmt.Errorf("timeRange 日期范围无效")
		}
		return start, last.AddDate(0, 0, 1), nil
	}
	if date, ok := parseDateString(timeRange); ok {
		return date, date.AddDate(0, 0, 1), nil
	}

	tomorrow := today.AddDate(0, 0, 1)
	switch timeRange {
	case "yesterday":
		return today.AddDate(0, 0, -1), today, nil
	case "week":
		monday := today.AddDate(0, 0, -(int(today.Weekday())+6)%7)
		return monday, monday.AddDate(0, 0, 7), nil
	case "last7days":
		return today.AddDate(0, 0, -6), tomorrow, nil
	case "month":
		first := today.AddDate(0, 0, 1-today.Day())
		return first, first.AddDate(0, 1, 0), nil
	case "last30days":
		return today.AddDate(0, 0, -29), tomorrow, nil
	default:
		return today, tomorrow, nil
	}
}

// TimePointsAndLabels 使用与汇总查询一致的日期边界生成趋势图。
func TimePointsAndLabels(timeRangeType, viewType string) ([]time.Time, []string) {
	startDay, endDay, err := TimePeriod(timeRangeType)
	if err != nil {
		return nil, nil
	}
	singleDay := startDay.AddDate(0, 0, 1).Equal(endDay)
	custom := strings.Contains(timeRangeType, "..")
	includeWeekday := viewType == "daily" && (timeRangeType == "last7days" || timeRangeType == "week")
	var timePoints []time.Time
	var labels []string
	for day := startDay; day.Before(endDay); day = day.AddDate(0, 0, 1) {
		dayLabel := FormatDateWithWeekday(day, includeWeekday)
		if custom {
			dayLabel = day.Format(time.DateOnly)
		}
		if viewType == "hourly" || (singleDay && !custom) {
			for hour := range 24 {
				label := dayLabel
				if singleDay {
					label = fmt.Sprintf("%d:00", hour)
				} else if custom {
					label = fmt.Sprintf("%s %02d:00", dayLabel, hour)
				}
				timePoints = append(timePoints, setTime(day, hour, 0, 0))
				labels = append(labels, label)
			}
		} else {
			timePoints = append(timePoints, day)
			labels = append(labels, dayLabel)
		}
	}
	return timePoints, labels
}

func parseDateString(value string) (time.Time, bool) {
	if len(value) != 10 {
		return time.Time{}, false
	}
	parsed, err := time.ParseInLocation(time.DateOnly, value, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}

// FormatDateWithWeekday 返回格式化的日期字符串，可选是否包含星期
// 格式：M.D 或 M.D 周X
func FormatDateWithWeekday(date time.Time, includeWeekday bool) string {
	monthDay := fmt.Sprintf("%d.%d", date.Month(), date.Day())

	if includeWeekday {
		dayNames := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
		return fmt.Sprintf("%s %s", monthDay, dayNames[date.Weekday()])
	}

	return monthDay
}

// setTime 设置指定时间的时、分、秒，保留原日期
func setTime(t time.Time, hour, min, sec int) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), hour, min, sec, 0, t.Location())
}
