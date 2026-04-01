// Package timeutil 提供时间处理常用技巧。
// 包含：时间格式化、时区转换、时间段计算、cron表达式等。
// 推荐第三方库：github.com/jinzhu/now (时间边界计算)
package timeutil

import (
	"fmt"
	"time"
)

// 常用时间格式常量 —— Go 使用参考时间 2006-01-02 15:04:05
const (
	LayoutDate     = "2006-01-02"
	LayoutDateTime = "2006-01-02 15:04:05"
	LayoutRFC3339  = time.RFC3339
	LayoutCNDate   = "2006年01月02日"
)

// Now 获取当前时间（方便测试时mock）
var Now = time.Now

// StartOfDay 返回某天的零点时间
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// EndOfDay 返回某天的最后一刻 (23:59:59.999999999)
func EndOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 23, 59, 59, int(time.Second-time.Nanosecond), t.Location())
}

// StartOfWeek 返回周一零点 (ISO week)
func StartOfWeek(t time.Time) time.Time {
	weekday := t.Weekday()
	if weekday == time.Sunday {
		weekday = 7
	}
	days := int(weekday - time.Monday)
	return StartOfDay(t.AddDate(0, 0, -days))
}

// StartOfMonth 返回月初零点
func StartOfMonth(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
}

// EndOfMonth 返回月末最后一刻
func EndOfMonth(t time.Time) time.Time {
	return StartOfMonth(t).AddDate(0, 1, 0).Add(-time.Nanosecond)
}

// IsLeapYear 判断闰年
func IsLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// DaysBetween 计算两个日期之间的天数（取绝对值）
func DaysBetween(a, b time.Time) int {
	a = StartOfDay(a)
	b = StartOfDay(b)
	if a.After(b) {
		a, b = b, a
	}
	return int(b.Sub(a).Hours() / 24)
}

// Age 根据生日计算年龄
func Age(birthday time.Time) int {
	now := Now()
	age := now.Year() - birthday.Year()
	if now.YearDay() < birthday.YearDay() {
		age--
	}
	return age
}

// FormatDuration 格式化持续时间为可读字符串
// 2h30m → "2小时30分钟"
func FormatDuration(d time.Duration) string {
	if d < 0 {
		d = -d
	}
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%d小时%d分钟", hours, minutes)
	}
	if minutes > 0 {
		return fmt.Sprintf("%d分钟%d秒", minutes, seconds)
	}
	return fmt.Sprintf("%d秒", seconds)
}

// TimeAgo 返回"多久以前"的中文描述
func TimeAgo(t time.Time) string {
	d := Now().Sub(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d分钟前", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d小时前", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%d天前", int(d.Hours()/24))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%d个月前", int(d.Hours()/(24*30)))
	default:
		return fmt.Sprintf("%d年前", int(d.Hours()/(24*365)))
	}
}

// ParseDuration 安全解析持续时间，支持中文格式
// "2小时30分钟" → 2h30m
func ParseDuration(s string) (time.Duration, error) {
	// 先尝试标准库解析
	d, err := time.ParseDuration(s)
	if err == nil {
		return d, nil
	}

	// 简易中文格式解析
	var total time.Duration
	var num int
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			num = num*10 + int(r-'0')
		case r == '时' || r == 'h':
			total += time.Duration(num) * time.Hour
			num = 0
		case r == '分' || r == 'm':
			total += time.Duration(num) * time.Minute
			num = 0
		case r == '秒' || r == 's':
			total += time.Duration(num) * time.Second
			num = 0
		case r == '天' || r == 'd':
			total += time.Duration(num) * 24 * time.Hour
			num = 0
		}
	}
	if total == 0 {
		return 0, fmt.Errorf("cannot parse duration: %s", s)
	}
	return total, nil
}

// IsWeekend 判断是否周末
func IsWeekend(t time.Time) bool {
	day := t.Weekday()
	return day == time.Saturday || day == time.Sunday
}

// NextWorkday 返回下一个工作日
func NextWorkday(t time.Time) time.Time {
	next := t.AddDate(0, 0, 1)
	for IsWeekend(next) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// BatchParse 批量解析不同格式的时间字符串
func BatchParse(layouts []string, s string) (time.Time, error) {
	for _, layout := range layouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse time: %s", s)
}
