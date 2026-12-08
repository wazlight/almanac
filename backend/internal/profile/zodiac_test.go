package profile

import (
	"testing"
	"time"
)

func TestValidateBirthDate(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

	validCases := []string{"1998-05-14", "2000-02-29", "1900-01-01", "2026-12-08"}
	for _, raw := range validCases {
		if _, err := ValidateBirthDate(raw, now); err != nil {
			t.Fatalf("expected valid date %s, got err: %v", raw, err)
		}
	}

	invalidCases := []string{
		"",
		"1998/05/14",
		"1999-02-29", // not leap year
		"2026-02-30", // impossible calendar day
		"2026-12-09", // future
		"2030-01-01", // future
		"1895-01-01", // before 1900
	}
	for _, raw := range invalidCases {
		if _, err := ValidateBirthDate(raw, now); err == nil {
			t.Fatalf("expected error for invalid date %q, got nil", raw)
		}
	}
}

func TestCalculateAgeAndLeapYear(t *testing.T) {
	dob := time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC)

	beforeBirthday := time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC)
	if got := CalculateAge(dob, beforeBirthday); got != 25 {
		t.Fatalf("expected age 25 before Feb 29, got %d", got)
	}

	afterBirthday := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	if got := CalculateAge(dob, afterBirthday); got != 26 {
		t.Fatalf("expected age 26 on Mar 1, got %d", got)
	}
}

func TestCalculateZodiacAllSigns(t *testing.T) {
	cases := []struct {
		date string
		slug string
	}{
		{"1995-01-19", "capricorn"},
		{"1995-01-20", "aquarius"},
		{"1995-02-19", "pisces"},
		{"1995-03-21", "aries"},
		{"1995-04-20", "taurus"},
		{"1995-05-21", "gemini"},
		{"1995-06-21", "cancer"},
		{"1995-07-23", "leo"},
		{"1995-08-23", "virgo"},
		{"1995-09-23", "libra"},
		{"1995-10-23", "scorpio"},
		{"1995-11-22", "sagittarius"},
		{"1995-12-22", "capricorn"},
	}

	for _, tc := range cases {
		d, _ := time.Parse("2006-01-02", tc.date)
		z := CalculateZodiac(d)
		if z.Slug != tc.slug {
			t.Fatalf("date %s: expected %s, got %s", tc.date, tc.slug, z.Slug)
		}
	}
}
