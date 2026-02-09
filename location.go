package locationdetector

import (
	"fmt"
	"time"
)

// Place location
type location struct {

	// Country name and code
	CountryName string `json:"country_name"`
	CountryCode string `json:"country_code"`
	RegionName  string `json:"region_name"`

	// Main language
	LanguageCode string `json:"language_code"`

	// Timezone name like Europe/London etc
	TimezoneName string `json:"timezone_name"`

	// Timezone offset in minutes
	TimezoneOffset int64 `json:"timezone_offset"`

	// time.Location of timezone
	Timezone *time.Location `json:"-"`

	// DST params, optional
	DST *dst `json:"dst"`
}

// DST params of transition between summer and winter time
type dst struct {

	// Transition duration in hours
	DeltaHours int64 `json:"hours_delta"`

	// Summer time params
	SummerTime dstTime `json:"summer_time"`

	// Winter time params
	WinterTime dstTime `json:"winter_time"`
}

// DST time params
type dstTime struct {

	// Transition month
	Month time.Month `json:"month"`

	// Transition weekday
	Weekday time.Weekday `json:"weekday"`

	// Weekday position: first or last
	Position weekdayPosition `json:"type"`

	// Transition hour
	Hour int `json:"hour"`
}

// Weekday position type
type weekdayPosition = string

// Weekday positions variants
const (
	weekdayPositionFirst weekdayPosition = "first"
	weekdayPositionLast  weekdayPosition = "last"
)

// Initialize time.Location and DST transition
func (l *location) initTimezone() {
	if loc, err := time.LoadLocation(l.TimezoneName); err == nil {
		l.Timezone = loc
	}

	if l.DST != nil {
		now := time.Now()

		summerBoundDate := l.DST.SummerTime.getBoundDate(now)
		winterBoundDate := l.DST.WinterTime.getBoundDate(now)

		if now.After(winterBoundDate) && now.Before(summerBoundDate) {
			l.TimezoneOffset -= l.DST.DeltaHours * 60
		}
	}

	if l.Timezone == nil {
		l.Timezone = time.FixedZone(l.TimezoneName, int(l.TimezoneOffset)*60)
	}
}

// String returns location string representation
func (l location) String() string {
	return fmt.Sprintf(
		"Country name: %s\nCountry code: %s\nLanguage code: %s\nTimezone: %s\nOffset in minutes: %d",
		l.CountryName, l.CountryCode, l.LanguageCode, l.TimezoneName, l.TimezoneOffset,
	)
}

// Calculates boundary date for transition between summer and winter times
func (t dstTime) getBoundDate(now time.Time) (result time.Time) {
	start := time.Date(now.Year(), t.Month, 1, t.Hour, 0, 0, 0, now.Location())
	stop := start.AddDate(0, 1, 0)

	for start.Month() != stop.Month() {
		if start.Weekday() == t.Weekday {
			result = start

			if t.Position == weekdayPositionFirst {
				break
			}
		}

		start = start.AddDate(0, 0, 1)
	}

	return
}
