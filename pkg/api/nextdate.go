package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// dateFormat is the format used for dates in the API.
func afterNow(date, now time.Time) bool {
	date = time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		0, 0, 0, 0,
		date.Location(),
	)

	now = time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		0, 0, 0, 0,
		now.Location(),
	)

	return date.After(now)
}

// parseInts parses a comma-separated string of integers into a map[int]bool.
func parseInts(s string) (map[int]bool, error) {
	result := make(map[int]bool)

	items := strings.Split(s, ",")

	for _, item := range items {
		n, err := strconv.Atoi(item)
		if err != nil {
			return nil, err
		}

		result[n] = true
	}

	return result, nil
}

// nextDateHandler handles the /nextdate endpoint, which calculates the next date based on the provided parameters.
func nextDateHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, date, repeat)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err := w.Write([]byte(next)); err != nil {
		log.Printf("nextDateHandler: write response: %v", err)
	}
}

// NextDate calculates the next date based on the provided start date and repeat pattern.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	if repeat == "" {
		return "", errors.New("repeat is empty")
	}

	date, err := time.Parse(dateFormat, dstart)

	if err != nil {
		return "", err
	}

	parts := strings.Split(repeat, " ")

	switch parts[0] {

	case "y":

		for {
			date = date.AddDate(1, 0, 0)

			if afterNow(date, now) {
				return date.Format(dateFormat), nil
			}
		}

	case "d":

		if len(parts) != 2 {
			return "", errors.New("invalid repeat format")
		}

		interval, err := strconv.Atoi(parts[1])

		if err != nil {
			return "", errors.New("invalid day interval")
		}

		if interval < 1 || interval > 400 {
			return "", errors.New("day interval out of range")
		}

		for {

			date = date.AddDate(0, 0, interval)

			if afterNow(date, now) {
				return date.Format(dateFormat), nil
			}
		}
		//Starred task: implement weekly and monthly repetition
	case "w":

		if len(parts) != 2 {
			return "", errors.New("invalid repeat format")
		}

		days, err := parseInts(parts[1])

		if err != nil {
			return "", err
		}

		for d := range days {

			if d < 1 || d > 7 {
				return "", errors.New("invalid weekday")
			}

		}

		for {

			date = date.AddDate(0, 0, 1)

			weekday := int(date.Weekday())

			if weekday == 0 {
				weekday = 7
			}

			if days[weekday] && afterNow(date, now) {
				return date.Format(dateFormat), nil
			}

		}

	case "m":

		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("invalid month repeat")
		}

		days, err := parseInts(parts[1])
		if err != nil {
			return "", err
		}

		for d := range days {
			if d != -1 && d != -2 && (d < 1 || d > 31) {
				return "", errors.New("invalid day")
			}
		}

		months := make(map[int]bool)

		if len(parts) == 3 {

			months, err = parseInts(parts[2])

			if err != nil {
				return "", err
			}

			for m := range months {
				if m < 1 || m > 12 {
					return "", errors.New("invalid month")
				}
			}
		}

		for i := 0; i < 3700; i++ {

			date = date.AddDate(0, 0, 1)

			day := date.Day()

			firstDayNextMonth := time.Date(
				date.Year(),
				date.Month()+1,
				1,
				0, 0, 0, 0,
				date.Location(),
			)

			lastDay := firstDayNextMonth.AddDate(0, 0, -1).Day()

			okDay := false

			for d := range days {

				if d > 0 && day == d {
					okDay = true
				}

				if d == -1 && day == lastDay {
					okDay = true
				}

				if d == -2 && day == lastDay-1 {
					okDay = true
				}
			}

			okMonth := true

			if len(months) > 0 {
				okMonth = months[int(date.Month())]
			}

			if okDay && okMonth && afterNow(date, now) {
				return date.Format(dateFormat), nil
			}
		}

		return "", errors.New("cannot calculate next date")

	default:

		return "", errors.New("unsupported repeat format")

	}

}