package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func NextDayHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")
	var nowTime time.Time
	var err error
	if nowStr == "" {
		nowTime = time.Now()
	} else {
		nowTime, err = time.Parse(layout, nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	res, err := NextDate(nowTime, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	w.Write([]byte(res))
}

func convertToInt(str []string) ([]int, error) {
	resList := make([]int, len(str))
	var err error
	for i, num := range str {
		resList[i], err = strconv.Atoi(num)
		if err != nil {
			return nil, err
		}
	}
	return resList, nil
}

func isInSlice(intList []int, val int) bool {
	for _, v := range intList {
		if val == v {
			return true
		}
	}
	return false
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	startTime, err := time.Parse(layout, dstart)
	if err != nil {
		return "", err
	}
	if repeat == "" {
		return "", fmt.Errorf("repeat is empty")
	}
	repeatList := strings.Split(repeat, " ")
	if repeatList[0] != "d" && repeatList[0] != "y" && repeatList[0] != "w" && repeatList[0] != "m" {
		return "", fmt.Errorf("invalid repeat rule")
	}

	conf := repeatList[0]
	switch conf {
	case "d":
		if len(repeatList) != 2 {
			return "", fmt.Errorf("missing interval for rule 'd'")
		}
		dayInt, err := strconv.Atoi(repeatList[1])
		if err != nil {
			return "", err
		}
		if dayInt > 400 {
			return "", fmt.Errorf("interval exceeds maximum value of 400")
		}
		for {
			startTime = startTime.AddDate(0, 0, dayInt)
			if startTime.After(now) {
				break
			}
		}
		return startTime.Format(layout), nil
	case "y":
		for {
			startTime = startTime.AddDate(1, 0, 0)
			if startTime.After(now) {
				break
			}
		}
		return startTime.Format(layout), nil
	case "w":
		if len(repeatList) != 2 {
			return "", fmt.Errorf("missing parameter for rule 'w'")
		}
		weeksStr := strings.Split(repeatList[1], ",")
		weekDays, err := convertToInt(weeksStr)
		if err != nil {
			return "", err
		}
		for _, day := range weekDays {
			if day < 1 || day > 7 {
				return "", fmt.Errorf("invalid weekday value, must be between 1 and 7")
			}
		}
		for {
			startTime = startTime.AddDate(0, 0, 1)
			currDay := startTime.Weekday()
			if currDay == 0 {
				currDay = 7
			}
			daysMatch := isInSlice(weekDays, int(currDay))
			if daysMatch && startTime.After(now) {
				return startTime.Format(layout), nil
			}
		}

	case "m":
		if len(repeatList) < 2 {
			return "", fmt.Errorf("missing parameter for rule 'm'")
		}
		daysStr := strings.Split(repeatList[1], ",")
		daysInt, err := convertToInt(daysStr)
		if err != nil {
			return "", err
		}
		for _, day := range daysInt {
			if day > 31 || day < -2 {
				return "", fmt.Errorf("invalid day value, must be between -2 and 31")
			}
		}
		var monthStr []string
		var monthInt []int
		if len(repeatList) == 3 {
			monthStr = strings.Split(repeatList[2], ",")
		}
		if len(monthStr) != 0 {
			monthInt, err = convertToInt(monthStr)
			if err != nil {
				return "", err
			}
			for _, month := range monthInt {
				if month > 12 {
					return "", fmt.Errorf("invalid month value, must be between 1 and 12")
				}
			}
		}

		for {
			startTime = startTime.AddDate(0, 0, 1)

			currDay := startTime.Day()
			currMonth := startTime.Month()

			lastDayMon := time.Date(startTime.Year(), startTime.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()

			dayMatch := false

			if (isInSlice(daysInt, -1) && currDay == lastDayMon) || (isInSlice(daysInt, -2) && currDay == lastDayMon-1) || (isInSlice(daysInt, currDay)) {
				dayMatch = true
			}
			monthMatch := false
			if len(monthInt) == 0 {
				monthMatch = true
			} else {
				monthMatch = isInSlice(monthInt, int(currMonth))
			}
			if dayMatch && monthMatch && startTime.After(now) {
				return startTime.Format(layout), nil
			}

		}
	}

	return "", fmt.Errorf("mismatch repeat rule")
}
