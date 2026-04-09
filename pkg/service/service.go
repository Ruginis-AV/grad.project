package service

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

func AfterDate(date, now time.Time) bool {
	return date.After(now)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat is nil")
	}

	date, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", err
	}

	rep := strings.Split(repeat, " ")

	switch rep[0] {
	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if AfterDate(date, now) {
				break
			}
		}
	case "d":
		if len(rep) < 2 {
			return "", errors.New("ivalid format from d interval")
		}

		interval, err := strconv.Atoi(rep[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", errors.New("invalid format interval")
		}
		for {
			date = date.AddDate(0, 0, interval)
			if date.After(now) {
				break
			}
		}
	case "m":
		return "", errors.New("invalid repeat 'month'")
	case "w":
		return "", errors.New("invalid repeat 'week")
	default:
		return "", errors.New("unsupported repeat format")
	}

	fdate := date.Format("20060102")

	return fdate, nil
}
