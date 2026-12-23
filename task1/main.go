package main

import "fmt"

const MinYear, MaxYear = 1900, 2100

func IsLeap(y int) bool {
	return y%4 == 0 && y%100 != 0 || y%400 == 0
}

func DaysInMonth(y, m int) (int, error) {
	if y < MinYear || y > MaxYear {
		return 0, fmt.Errorf("year %d out of range %d-%d", y, MinYear, MaxYear)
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
	}
	return 0, fmt.Errorf("invalid date %d-%02d", y, m)
}

func check(y, m, d int) error {
	days, err := DaysInMonth(y, m)
	if y >= MinYear && y <= MaxYear && (d < 1 || d > days) {
		return fmt.Errorf("invalid date %d-%02d-%02d", y, m, d)
	}
	return err
}

func DayOfYear(y, m, d int) (int, error) {
	if err := check(y, m, d); err != nil {
		return 0, err
	}
	for i := 1; i < m; i++ {
		days, _ := DaysInMonth(y, i)
		d += days
	}
	return d, nil
}

func AddDays(y, m, d, n int) (int, int, int, error) {
	if err := check(y, m, d); err != nil {
		return 0, 0, 0, err
	}
	if n < 0 {
		return 0, 0, 0, fmt.Errorf("n must not be negative")
	}
	for i := 0; i < n && y <= MaxYear; i++ {
		d++
		if check(y, m, d) != nil {
			d, m = 1, m+1 // next month
		}
		if m > 12 {
			m, y = 1, y+1 // next year
		}
	}
	return y, m, d, check(y, m, d)
}

func Weekday(y, m, d int) (string, error) {
	days, err := DayOfYear(y, m, d)
	if err != nil {
		return "", err
	}
	for i := MinYear; i < y; i++ {
		days += 365
		if IsLeap(i) {
			days++
		}
	}
	names := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	return names[days%7], nil // 1 Jan 1900 is day 1, Monday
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
	if day, err := DayOfYear(y, m, d); err != nil {
		fmt.Printf("DayOfYear(%d-%02d-%02d): %v\n", y, m, d, err)
	} else {
		fmt.Printf("DayOfYear(%d-%02d-%02d) = %d\n", y, m, d, day)
	}
}

func showAddDays(y, m, d, n int) {
	if y2, m2, d2, err := AddDays(y, m, d, n); err != nil {
		fmt.Printf("AddDays(%d-%02d-%02d, %d): %v\n", y, m, d, n, err)
	} else {
		fmt.Printf("AddDays(%d-%02d-%02d, %d) = %d-%02d-%02d\n", y, m, d, n, y2, m2, d2)
	}
}

func showWeekday(y, m, d int) {
	if name, err := Weekday(y, m, d); err != nil {
		fmt.Printf("Weekday(%d-%02d-%02d): %v\n", y, m, d, err)
	} else {
		fmt.Printf("Weekday(%d-%02d-%02d) = %s\n", y, m, d, name)
	}
}
