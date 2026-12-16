package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateLayout = "20060102"

func dayOnly(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func parseNumberList(value string) ([]int, error) {
	parts := strings.Split(value, ",")
	if len(parts) == 0 {
		return nil, errors.New("пустой список значений")
	}
	result := make([]int, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, errors.New("пустое значение в списке")
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("неверное число %q", part)
		}
		result = append(result, n)
	}
	return result, nil
}

// NextDate returns the first recurrence date strictly later than now.
func NextDate(now time.Time, dstart, repeat string) (string, error) {
	start, err := time.ParseInLocation(dateLayout, dstart, time.UTC)
	if err != nil {
		return "", fmt.Errorf("неверная дата задачи: %w", err)
	}
	if strings.TrimSpace(repeat) == "" {
		return "", errors.New("не указано правило повторения")
	}

	now = dayOnly(now)
	start = dayOnly(start)
	fields := strings.Fields(repeat)

	switch {
	case len(fields) == 1 && fields[0] == "y":
		next := start
		for {
			next = next.AddDate(1, 0, 0)
			if next.After(now) {
				return next.Format(dateLayout), nil
			}
		}

	case len(fields) == 2 && fields[0] == "d":
		days, parseErr := strconv.Atoi(fields[1])
		if parseErr != nil || days < 1 || days > 400 {
			return "", errors.New("интервал должен быть от 1 до 400 дней")
		}
		next := start
		for {
			next = next.AddDate(0, 0, days)
			if next.After(now) {
				return next.Format(dateLayout), nil
			}
		}

	case len(fields) == 2 && fields[0] == "w":
		days, parseErr := parseNumberList(fields[1])
		if parseErr != nil {
			return "", parseErr
		}
		allowed := [8]bool{}
		for _, day := range days {
			if day < 1 || day > 7 {
				return "", errors.New("день недели должен быть от 1 до 7")
			}
			allowed[day] = true
		}
		base := start
		if now.After(base) {
			base = now
		}
		for candidate, i := base.AddDate(0, 0, 1), 0; i < 7; candidate, i = candidate.AddDate(0, 0, 1), i+1 {
			weekday := int(candidate.Weekday())
			if weekday == 0 {
				weekday = 7
			}
			if allowed[weekday] {
				return candidate.Format(dateLayout), nil
			}
		}
		return "", errors.New("не удалось вычислить следующую дату")

	case len(fields) == 2 || len(fields) == 3:
		if fields[0] != "m" {
			return "", errors.New("неподдерживаемое правило повторения")
		}
		days, parseErr := parseNumberList(fields[1])
		if parseErr != nil {
			return "", parseErr
		}
		allowedDays := [32]bool{}
		lastDay := false
		penultimateDay := false
		for _, day := range days {
			switch {
			case day >= 1 && day <= 31:
				allowedDays[day] = true
			case day == -1:
				lastDay = true
			case day == -2:
				penultimateDay = true
			default:
				return "", fmt.Errorf("недопустимый день месяца: %d", day)
			}
		}

		allowedMonths := [13]bool{}
		for month := 1; month <= 12; month++ {
			allowedMonths[month] = true
		}
		if len(fields) == 3 {
			months, monthErr := parseNumberList(fields[2])
			if monthErr != nil {
				return "", monthErr
			}
			for i := range allowedMonths {
				allowedMonths[i] = false
			}
			for _, month := range months {
				if month < 1 || month > 12 {
					return "", fmt.Errorf("недопустимый месяц: %d", month)
				}
				allowedMonths[month] = true
			}
		}

		base := start
		if now.After(base) {
			base = now
		}
		for candidate, i := base.AddDate(0, 0, 1), 0; i < 146097; candidate, i = candidate.AddDate(0, 0, 1), i+1 {
			if !allowedMonths[int(candidate.Month())] {
				continue
			}
			monthEnd := time.Date(candidate.Year(), candidate.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
			day := candidate.Day()
			if allowedDays[day] || (lastDay && day == monthEnd) || (penultimateDay && day == monthEnd-1) {
				return candidate.Format(dateLayout), nil
			}
		}
		return "", errors.New("для указанного правила не существует подходящей даты")
	default:
		return "", errors.New("неверный формат правила повторения")
	}
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	now := time.Now()
	if value := r.URL.Query().Get("now"); value != "" {
		parsed, err := time.ParseInLocation(dateLayout, value, time.UTC)
		if err != nil {
			http.Error(w, "неверный параметр now", http.StatusBadRequest)
			return
		}
		now = parsed
	}

	next, err := NextDate(now, r.URL.Query().Get("date"), r.URL.Query().Get("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(next))
}
