package nextdate

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const dataConst = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	data, err := time.Parse(dataConst, dstart)
	if err != nil {
		return "", fmt.Errorf("date parsing error")
	}
	if repeat == "" {
		return "", fmt.Errorf("the repetition line is empty")
	}
	parts := strings.Split(repeat, " ")
	if parts[0] == "y" {
		for {
			data = data.AddDate(1, 0, 0)
			if data.After(now) {
				break
			}
		}
	} else if parts[0] == "d" {
		if len(parts) < 2 {
			return "", fmt.Errorf("weekday not specified")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("incorrect interval format")
		}
		if interval > 400 {
			return "", fmt.Errorf("the maximum allowed interval has been exceeded 405,the interval you entered %d ", interval)
		}
		for {
			data = data.AddDate(0, 0, interval)
			if data.After(now) {
				break
			}
		}

	} else if parts[0] == "w" {
		if len(parts) < 2 {
			return "", fmt.Errorf("weekday not specified")
		}
		elements := strings.Split(parts[1], ",")
		var days []int

		for _, s := range elements {
			d, err := strconv.Atoi(s)
			if err != nil {
				return "", fmt.Errorf("invalid weekday")
			}
			if d == 0 {
				d = 7
			}
			days = append(days, d)
		}
		found := false
		for {
			data = data.AddDate(0, 0, 1)

			weekday := int(data.Weekday())
			if weekday == 0 {
				weekday = 7
			}

			for _, d := range days {
				if weekday == d {
					found = true
					break
				}
			}

			if found {
				break
			}
		}
	} else {
		return "", fmt.Errorf("invalid character")
	}
	return data.Format(dataConst), nil
}
