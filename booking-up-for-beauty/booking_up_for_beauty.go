package booking

import (
	"fmt"
	"time"
)

// Schedule returns a time.Time from a string containing a date.
func Schedule(date string) time.Time {
	const layout = "1/2/2006 15:04:05"
	t, err := time.Parse(layout, date)
	if err != nil {
		panic(err) // or handle error appropriately
	}

	return t
}

// HasPassed returns whether a date has passed.
func HasPassed(date string) bool {
	targetTime, err := time.Parse("January 2, 2006 15:04:05", date) // time.Time
	currentTime := time.Now()

	fmt.Println("Time: ", targetTime)

	if err != nil {
		fmt.Println("Errors : ", err)
	}

	if currentTime.After(targetTime) {
		return true
	} else {
		return false
	}
}

// IsAfternoonAppointment returns whether a time is in the afternoon.
func IsAfternoonAppointment(date string) bool {
	const layout = "Monday, January 2, 2006 15:04:05"
	t, err := time.Parse(layout, date)

	if err != nil {
		panic(err)
	}

	hour := t.Hour()

	if hour >= 12 && hour < 18 {
		return true
	} else {
		return false
	}
}

// Description returns a formatted string of the appointment time.
func Description(date string) string {
	const layout = "1/2/2006 15:04:05"

	t, err := time.Parse(layout, date)

	if err != nil {
		panic(err)
	}

	weekday := t.Weekday()
	day := t.Day()
	month := t.Month()
	year := t.Year()
	hour := t.Hour()
	minute := t.Minute()

	return fmt.Sprintf("You have an appointment on %s, %s %d, %d, at %02d:%02d.", weekday, month, day, year, hour, minute)
}

// AnniversaryDate returns a Time with this year's anniversary.
func AnniversaryDate() time.Time {

	t := time.Date(2025, 9, 15, 0, 0, 0, 0, time.UTC)

	return t
}
