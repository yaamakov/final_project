package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"
const MaxDayInterval = 400

// NextDate вычисляет следующую дату для задачи на основе правила повторения
// now — текущее время, от которого рассчитывается следующая дата
// dstart — начальная дата в формате YYYYMMDD
// repeat — правило повторения (например, "d 7", "y", "w 1,3,5", "m 15")
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("параметр повторения не может быть пустым")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("неверный формат даты: %w", err)
	}

	parts := strings.Fields(repeat)
	if len(parts) < 1 {
		return "", errors.New("неверный формат повторения")
	}

	afterNow := func(date, now time.Time) bool {
		return date.After(now)
	}

	switch parts[0] {
	case "d": // Daily
		if len(parts) < 2 {
			return "", errors.New("ежедневное повторение требует указания интервала")
		}

		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("неверный интервал: %w", err)
		}

		if interval <= 0 || interval > MaxDayInterval {
			return "", fmt.Errorf("интервал должен быть от 1 до %d", MaxDayInterval)
		}

		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}

	case "y": // Yearly
		for {
			nextYear := date.AddDate(1, 0, 0)
			if date.Month() == time.February && date.Day() == 29 {
				if nextYear.Day() != 29 {
					nextYear = time.Date(nextYear.Year(), time.March, 1, 0, 0, 0, 0, nextYear.Location())
				}
			}
			date = nextYear
			if afterNow(date, now) {
				break
			}
		}

	case "w": // Weekly
		if len(parts) < 2 {
			return "", errors.New("еженедельное повторение требует указания дней недели")
		}

		daysStr := strings.Split(parts[1], ",")
		days := make([]int, 0, len(daysStr))
		for _, dayStr := range daysStr {
			day, err := strconv.Atoi(dayStr)
			if err != nil {
				return "", fmt.Errorf("неверный день недели: %w", err)
			}
			if day < 1 || day > 7 {
				return "", errors.New("день недели должен быть от 1 до 7")
			}
			days = append(days, day)
		}

		allowedDays := make(map[int]bool)
		for _, day := range days {
			allowedDays[day] = true
		}

		candidateDate := now.AddDate(0, 0, 1)

		for i := 0; i < 400; i++ {
			weekday := int(candidateDate.Weekday())
			if weekday == 0 {
				weekday = 7
			}

			if allowedDays[weekday] {
				return candidateDate.Format(DateFormat), nil
			}
			candidateDate = candidateDate.AddDate(0, 0, 1)
		}

		return "", errors.New("не удалось найти подходящую дату в течение 400 дней")

	case "m": // Monthly
		if len(parts) < 2 {
			return "", errors.New("ежемесячное повторение требует указания дней месяца")
		}

		daysStr := strings.Split(parts[1], ",")
		days := make([]int, 0, len(daysStr))
		for _, dayStr := range daysStr {
			day, err := strconv.Atoi(dayStr)
			if err != nil {
				return "", fmt.Errorf("неверный день месяца: %w", err)
			}
			if (day < 1 || day > 31) && day != -1 && day != -2 {
				return "", errors.New("день месяца должен быть от 1 до 31, или -1, или -2")
			}
			days = append(days, day)
		}

		months := make([]int, 0)
		if len(parts) > 2 {
			monthsStr := strings.Split(parts[2], ",")
			for _, monthStr := range monthsStr {
				month, err := strconv.Atoi(monthStr)
				if err != nil {
					return "", fmt.Errorf("неверный месяц: %w", err)
				}
				if month < 1 || month > 12 {
					return "", errors.New("месяц должен быть от 1 до 12")
				}
				months = append(months, month)
			}
		}

		allowedDays := make(map[int]bool)
		for _, day := range days {
			allowedDays[day] = true
		}

		allowedMonths := make(map[int]bool)
		if len(months) > 0 {
			for _, month := range months {
				allowedMonths[month] = true
			}
		} else {
			for month := 1; month <= 12; month++ {
				allowedMonths[month] = true
			}
		}

		candidateDate := date
		var nextDate *time.Time

		for i := 0; i < 400; i++ {
			month := int(candidateDate.Month())
			lastDay := time.Date(candidateDate.Year(), candidateDate.Month()+1, 0, 0, 0, 0, 0, candidateDate.Location()).Day()

			if allowedMonths[month] {
				for _, allowedDay := range days {
					var targetDay int
					if allowedDay > 0 {
						targetDay = allowedDay
						if targetDay > lastDay {
							continue
						}
					} else if allowedDay == -1 {
						targetDay = lastDay
					} else if allowedDay == -2 {
						targetDay = lastDay - 1
						if targetDay < 1 {
							continue
						}
					}

					targetDate := time.Date(candidateDate.Year(), candidateDate.Month(), targetDay, 0, 0, 0, 0, candidateDate.Location())
					if afterNow(targetDate, now) {
						if nextDate == nil || targetDate.Before(*nextDate) {
							nextDate = &targetDate
						}
					}
				}
			}

			candidateDate = candidateDate.AddDate(0, 1, 0)
			candidateDate = time.Date(candidateDate.Year(), candidateDate.Month(), 1, 0, 0, 0, 0, candidateDate.Location())
		}

		if nextDate != nil {
			return nextDate.Format(DateFormat), nil
		}

		return "", errors.New("не удалось найти подходящую дату в течение 400 дней")

	default:
		return "", errors.New("неподдерживаемый формат повторения")
	}

	return date.Format(DateFormat), nil
}

// NextDateHandler обработчик вычисления следующей даты
func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeatStr := r.FormValue("repeat")

	if dateStr == "" {
		http.Error(w, "параметр даты обязателен", http.StatusBadRequest)
		return
	}

	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, "неверный формат параметра now", http.StatusBadRequest)
			return
		}
	}

	nextDate, err := NextDate(now, dateStr, repeatStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	_, err = w.Write([]byte(nextDate))
	if err != nil {
		http.Error(w, "внутренняя ошибка сервера: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
