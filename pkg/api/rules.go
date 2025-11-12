package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("не указано правило переноса даты")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", errors.New("неправильно указан формат даты")
	}

	rules := strings.Split(repeat, " ")
	typeOfRule := rules[0]

	switch typeOfRule {
	case "d":
		return dRule(now, date, rules)
	case "y":
		return yRule(now, date)
	default:
		return "", errors.New("указано некорректное правило")
	}
}

func dRule(now, date time.Time, rules []string) (string, error) {
	if len(rules) < 2 {
		return "", errors.New("не указан интервал в днях")
	}

	interval, err := strconv.Atoi(rules[1])
	if err != nil || interval <= 0 {
		return "", errors.New("неправильно указан формат правила")
	}

	if interval > 400 {
		return "", errors.New("количество дней больше 400 или меньше 1")
	}

	newDate := date

	for {
		newDate = newDate.AddDate(0, 0, interval)
		if afterNow(newDate, now) {
			return newDate.Format(DateFormat), nil
		}

	}
}

func yRule(now, date time.Time) (string, error) {
	if (date.Month() == time.February) && (date.Day() == 29) {
		date = time.Date(date.Year(), time.March, 1, 0, 0, 0, 0, date.Location())
	}

	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date.Format(DateFormat), nil
		}
	}
}
