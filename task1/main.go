package main

import (
	"errors"
	"fmt"
)

const MinYear, MaxYear = 1900, 2100

func IsLeap(y int) bool {
	return y%4 == 0 && y%100 != 0 || y%400 == 0
}

func DaysInMonth(y, m int) (int, error) {
	if err := checkYear(y); err != nil {
		return 0, err
	}
	switch m {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31, nil
	case 4, 6, 9, 11:
		return 30, nil
	case 2:
		if IsLeap(y) {
			return 29, nil
		}
		return 28, nil
	default:
		return 0, fmt.Errorf("invalid date %04d-%02d", y, m)
	}
}

func DayOfYear(y, m, d int) (int, error) {
	if err := checkDate(y, m, d); err != nil {
		return 0, err
	}
	total := d
	for month := 1; month < m; month++ {
		days, err := DaysInMonth(y, month)
		if err != nil {
			return 0, err
		}
		total += days
	}
	return total, nil
}

func AddDays(y, m, d, n int) (int, int, int, error) {
	if err := checkDate(y, m, d); err != nil {
		return 0, 0, 0, err
	}
	if n < 0 {
		return 0, 0, 0, errors.New("n must not be negative")
	}
	for {
		days, err := DaysInMonth(y, m)
		if err != nil {
			return 0, 0, 0, err // past 2100
		}
		left := days - d
		if n <= left {
			return y, m, d + n, nil
		}
		// next month
		n -= left + 1
		d = 1
		m++
		if m > 12 {
			m = 1
			y++
		}
	}
}

func Weekday(y, m, d int) (string, error) {
	day, err := DayOfYear(y, m, d)
	if err != nil {
		return "", err
	}
	// 1 Jan 1900 was Monday
	passed := day - 1
	for year := MinYear; year < y; year++ {
		passed += 365
		if IsLeap(year) {
			passed++
		}
	}
	names := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	return names[passed%7], nil
}

func checkYear(y int) error {
	if y < MinYear || y > MaxYear {
		return fmt.Errorf("year %d out of range %d-%d", y, MinYear, MaxYear)
	}
	return nil
}

func checkDate(y, m, d int) error {
	if err := checkYear(y); err != nil {
		return err
	}
	days, err := DaysInMonth(y, m)
	if err != nil || d < 1 || d > days {
		return fmt.Errorf("invalid date %s", formatDate(y, m, d))
	}
	return nil
}

func formatDate(y, m, d int) string {
	return fmt.Sprintf("%04d-%02d-%02d", y, m, d)
}

func main() {
	showDayOfYear(2026, 9, 1)
	showDayOfYear(2024, 12, 31)
	showDayOfYear(2026, 2, 29)

	showAddDays(2026, 12, 25, 10)
	showAddDays(2024, 2, 28, 1)
	showAddDays(2026, 1, 31, 365)
	showAddDays(2026, 1, 1, -1)

	showWeekday(2000, 1, 1)
	showWeekday(2026, 9, 1)
	showWeekday(2026, 12, 13)
	showWeekday(1899, 12, 31)
}

func showDayOfYear(y, m, d int) {
	day, err := DayOfYear(y, m, d)
	if err != nil {
		fmt.Printf("DayOfYear(%s): %v\n", formatDate(y, m, d), err)
		return
	}
	fmt.Printf("DayOfYear(%s) = %d\n", formatDate(y, m, d), day)
}

func showAddDays(y, m, d, n int) {
	ry, rm, rd, err := AddDays(y, m, d, n)
	if err != nil {
		fmt.Printf("AddDays(%s, %d): %v\n", formatDate(y, m, d), n, err)
		return
	}
	fmt.Printf("AddDays(%s, %d) = %s\n", formatDate(y, m, d), n, formatDate(ry, rm, rd))
}

func showWeekday(y, m, d int) {
	name, err := Weekday(y, m, d)
	if err != nil {
		fmt.Printf("Weekday(%s): %v\n", formatDate(y, m, d), err)
		return
	}
	fmt.Printf("Weekday(%s) = %s\n", formatDate(y, m, d), name)
}
