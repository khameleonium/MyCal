package calendar

import (
	"testing"
	"time"
)

func TestRepeatDatesStandard(t *testing.T) {
	start := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC) // Monday
	until := time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)

	// Daily
	daily, _ := RepeatDates(start, until, "d")
	if len(daily) != 14 {
		t.Fatalf("expected 14 daily occurrences, got %d", len(daily))
	}

	// Weekly
	weekly, _ := RepeatDates(start, until, "w")
	if len(weekly) != 2 {
		t.Fatalf("expected 2 weekly occurrences (Nov 9, Nov 16), got %d", len(weekly))
	}
	if weekly[0].Day() != 9 || weekly[1].Day() != 16 {
		t.Fatalf("unexpected weekly occurrences: %v, %v", weekly[0], weekly[1])
	}
}

func TestRepeatDatesWithSpecificDays(t *testing.T) {
	// Start on Monday 2026-11-02
	start := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	// Until Friday 2026-11-13 (2 weeks)
	until := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)

	// Repeat on Mon (1), Tue (2), Fri (5)
	days := []int{1, 2, 5}
	dates, truncated := RepeatDatesWithDays(start, until, "w", days)
	if truncated {
		t.Fatalf("expected truncated=false")
	}

	// Expected dates strictly after start (Nov 2):
	// Week 1: Tue Nov 3, Fri Nov 6
	// Week 2: Mon Nov 9, Tue Nov 10, Fri Nov 13
	// Total: 5 dates
	if len(dates) != 5 {
		t.Fatalf("expected 5 occurrences, got %d: %v", len(dates), dates)
	}

	expectedDays := []int{3, 6, 9, 10, 13}
	for i, d := range dates {
		if d.Day() != expectedDays[i] {
			t.Errorf("at index %d expected day %d, got %d (%s)", i, expectedDays[i], d.Day(), d.Weekday())
		}
	}
}

func TestWeekdayMatches(t *testing.T) {
	// Test Sunday as 0 and 7
	if !WeekdayMatches(time.Sunday, []int{0}) {
		t.Errorf("expected Sunday to match 0")
	}
	if !WeekdayMatches(time.Sunday, []int{7}) {
		t.Errorf("expected Sunday to match 7")
	}
	if !WeekdayMatches(time.Monday, []int{1, 3, 5}) {
		t.Errorf("expected Monday to match [1, 3, 5]")
	}
	if WeekdayMatches(time.Tuesday, []int{1, 3, 5}) {
		t.Errorf("expected Tuesday not to match [1, 3, 5]")
	}
}
