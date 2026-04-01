package timeutil

import (
	"testing"
	"time"
)

func TestStartOfDay(t *testing.T) {
	input := time.Date(2024, 6, 15, 14, 30, 45, 0, time.UTC)
	got := StartOfDay(input)
	want := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("StartOfDay() = %v, want %v", got, want)
	}
}

func TestEndOfDay(t *testing.T) {
	input := time.Date(2024, 6, 15, 10, 0, 0, 0, time.UTC)
	got := EndOfDay(input)
	want := time.Date(2024, 6, 15, 23, 59, 59, int(time.Second-time.Nanosecond), time.UTC)
	if !got.Equal(want) {
		t.Errorf("EndOfDay() = %v, want %v", got, want)
	}
}

func TestDaysBetween(t *testing.T) {
	a := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	b := time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC)
	if got := DaysBetween(a, b); got != 9 {
		t.Errorf("DaysBetween() = %d, want 9", got)
	}
	// 对称性
	if got := DaysBetween(b, a); got != 9 {
		t.Errorf("DaysBetween() = %d, want 9", got)
	}
}

func TestIsLeapYear(t *testing.T) {
	tests := []struct {
		year int
		want bool
	}{
		{2024, true},
		{2023, false},
		{2000, true},
		{1900, false},
	}
	for _, tt := range tests {
		if got := IsLeapYear(tt.year); got != tt.want {
			t.Errorf("IsLeapYear(%d) = %v, want %v", tt.year, got, tt.want)
		}
	}
}

func TestStartOfMonth(t *testing.T) {
	input := time.Date(2024, 6, 15, 10, 0, 0, 0, time.UTC)
	got := StartOfMonth(input)
	want := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("StartOfMonth() = %v, want %v", got, want)
	}
}

func TestIsWeekend(t *testing.T) {
	// 2024-06-15 is Saturday
	saturday := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)
	if !IsWeekend(saturday) {
		t.Error("Saturday should be weekend")
	}
	// 2024-06-17 is Monday
	monday := time.Date(2024, 6, 17, 0, 0, 0, 0, time.UTC)
	if IsWeekend(monday) {
		t.Error("Monday should not be weekend")
	}
}

func TestNextWorkday(t *testing.T) {
	// 2024-06-14 is Friday, next workday should be Monday 2024-06-17
	friday := time.Date(2024, 6, 14, 0, 0, 0, 0, time.UTC)
	got := NextWorkday(friday)
	want := time.Date(2024, 6, 17, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("NextWorkday(Friday) = %v, want %v", got, want)
	}
}
