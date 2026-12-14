package main

import "fmt"

const MinYear, MaxYear = 1900, 2100

func IsLeap(y int) bool {
	return (y%4 == 0 && y%100 != 0) || (y%400 == 0)
}

func DaysInMonth(y, m int) (int, error) {
	if y < MinYear || y > MaxYear {
		return 0, fmt.Errorf("Year %d out of range 2100-1900", y)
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
		return 0, fmt.Errorf("Invalid month %d", m)
	}
}

func validateDate(y, m, d int) error{
	if y < MinYear || y > MaxYear{
		return fmt.Errorf("Year %d out of range 2100-1900", y)
	}
	maxDays, err := DaysInMonth(y, m)
	if err != nil || d < 1 || d > maxDays {
		return fmt.Errorf("Invalid date %d-%02d-%02d", y, m, d)
	}
	return nil
}

func DayOfYear(y, m, d int) (int, error) {
	if err := validateDate(y, m, d); err != nil {
		return 0, err
	}
	total := 0
	for month := 1; month < m; month++ {
		days, _ := DaysInMonth(y, month)
		total += days
	}
	total += d
	return total, nil
}

func AddDays(y, m, d, n int) (int, int, int, error) {

	if err := validateDate(y, m, d); err != nil{
		return 0, 0, 0, err
	}
	if n < 0 {
		return 0, 0, 0, fmt.Errorf("n must not be negative")
	}
	for i := 0; i < n; i++ {
		d++
		maxDays, _ := DaysInMonth(y, m)
		if d > maxDays {
			d = 1
			m++
			if m > 12 {
				m = 1
				y++
				if y > MaxYear {
					return 0, 0, 0, fmt.Errorf("Year %d out of range 2100-1900", y)
				}
			}
		}
	}
	return y, m, d, nil
}

func Weekday(y, m, d int) (string, error) {
	if err := validateDate(y, m, d); err != nil {
		return "", err
	}
	days := 0
	for year := MinYear; year < y; year++ {
		if IsLeap(year) {
			days += 366
		} else {
			days += 365
		}
	}
	doy, _ := DayOfYear(y, m, d)
	days += doy - 1

	weekdays := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	return weekdays[days % 7], nil
}

func printDayOfYear(y, m, d int) {
	res, err := DayOfYear(y, m, d)
	if err != nil {
		fmt.Printf("DayOfYear(%d-%02d-%02d): %v\n", y, m, d, err)
		return
	}
	fmt.Printf("DayOfYear(%d-%02d-%02d) = %d\n", y, m, d, res)
}

func printAddDays(y, m, d, n int) {
	ny, nm, nd, err := AddDays(y, m, d, n)
	if err != nil {
		fmt.Printf("AddDays(%d-%02d-%02d, %d): %v\n", y, m, d, n, err)
		return
	}
	fmt.Printf("AddDays(%d-%02d-%02d, %d) = %d-%02d-%02d\n", y, m, d, n, ny, nm, nd)
}

func printWeekday(y, m, d int) {
	res, err := Weekday(y, m, d)
	if err != nil {
		fmt.Printf("Weekday(%d-%02d-%02d): %v\n", y, m, d, err)
		return
	}
	fmt.Printf("Weekday(%d-%02d-%02d) = %s\n", y, m, d, res)
}

func main(){
	const MinYear, MaxYear = 1900, 2100

	printDayOfYear(2026,9, 1)
	printWeekday(2000, 1, 1)
	printAddDays(2026, 1, 1, -1)
	printAddDays(2026, 1, 31, 365)
}