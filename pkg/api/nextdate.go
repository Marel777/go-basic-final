package api

// Получение следующей даты в зависимости от шаблона повторения
// NextDate(now time.Time, dStart string, repeat string): Получение следующей даты
// afterNow(dateAfter, dateBefore time.Time): Сравнивает две даты
// yearProc(now, dt time.Time, pattern []string): Обработчик по шаблону "y"
// dayProc(now, dt time.Time, pattern []string): Обработчик по шаблону "d"
// weekProc(now, dt time.Time, pattern []string): Обработка по шаблону "w"
// monthProc(now, dt time.Time, pattern []string): Обработчик по шаблону "m"
// getWeekDay(weekday string): Формируем слайс с днями недели для обработки по шаблону "w"
// getMonthDay(monthday string): Формируем слайс с днями месяца для шаблона "m"
// getMonth(mon string): Формируем слайс с месяцами для шаблона "m"
// getLastDay(dt time.Time, days []int): Получаем последний день месяца.
// getLast2Day(dt time.Time, days []int): Получаем пред последний день месяца.
// nextDateHandler(w http.ResponseWriter, r *http.Request): Handler для /api/nextdate

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	dateMask       = "20060102" // Маска даты
	maxDayInterval = 400        // Максимальное количество дней в указанном интервале
	minWeekDay     = 1          // Минимальный день недели
	maxWeekDay     = 7          // Максимальный день недели
	minMonthDay    = -2         // Минимальный день в шаблоне месяца
	maxMonthDay    = 31         // Максимальный день в шаблоне месяца
	minMonth       = 1          // Минимальный месяц
	maxMonth       = 12         // Максимальный месяц
)

// Получение следующей даты
// По каждому типу шаблона: y,d,w,m - сделана отдельная функция
func NextDate(now time.Time, dStart string, repeat string) (string, error) {
	// Пустой шаблон повторения
	if len(strings.Trim(repeat, " ")) == 0 {
		return "", errors.New("empty repeat pattern")
	}
	// Пустая дата старта
	if len(strings.Trim(dStart, " ")) == 0 {
		return "", errors.New("empty start date")
	}
	// Получаем дату старта
	startDate, err := time.Parse(dateMask, strings.Trim(dStart, " "))
	if err != nil {
		return "", fmt.Errorf("couldn`t parse start date: %w", err)
	}
	// Массив данных из шаблона
	data := strings.Split(strings.Trim(repeat, " "), " ")
	switch data[0] {
	case "y": // Обработчик по году
		return yearProc(now, startDate, data)
	case "d": // Обработчик по дням
		return dayProc(now, startDate, data)
	case "w": // Обработчик по дням недели
		return weekProc(now, startDate, data)
	case "m": // Обработчик по месяцам
		return monthProc(now, startDate, data)
	default:
		return "", fmt.Errorf("invalid repeat pattern format %s", repeat)
	}
}

// Если dateAfter больше dateBefore возвращаем true
func afterNow(dateAfter, dateBefore time.Time) bool {
	// Отрезали время
	dateBefore, _ = time.Parse("2006-01-02", dateBefore.Format(time.DateOnly))
	dateAfter, _ = time.Parse("2006-01-02", dateAfter.Format(time.DateOnly))
	return dateAfter.After(dateBefore)
}

// Обработчик по году. Шаблон "y"
func yearProc(now, dt time.Time, pattern []string) (string, error) {
	if len(pattern) > 1 {
		return "", errors.New("extra data in year repeat pattern")
	}
	for {
		dt = dt.AddDate(1, 0, 0)
		if afterNow(dt, now) {
			break
		}
	}
	return dt.Format(dateMask), nil
}

// Обработчик по дням. Шаблон "d"
func dayProc(now, dt time.Time, pattern []string) (string, error) {
	// Слишком много значений в шаблоне
	if len(pattern) > 2 {
		return "", errors.New("extra data in day repeat pattern")
	}
	// Не указан интервал дат
	if len(pattern) == 1 {
		return "", errors.New("interval is not specified")
	}
	// Не смогли преобразовать интервал к числу
	interval, err := strconv.Atoi(pattern[1])
	if err != nil {
		return "", fmt.Errorf("interval conversion error: %w", err)
	}
	// Интервал превышает максимально допустимый
	if interval > maxDayInterval {
		return "", fmt.Errorf("maximum interval has been exceeded (%d)", maxDayInterval)
	}
	// Интервал превышает минимально допустимый
	if interval < 1 {
		return "", fmt.Errorf("interval in days must be positive")
	}
	// Расчёт следующей даты
	for {
		dt = dt.AddDate(0, 0, interval)
		if afterNow(dt, now) {
			break
		}
	}
	return dt.Format(dateMask), nil
}

// Обработка по дням недели. Шаблон "w"
func weekProc(now, dt time.Time, pattern []string) (string, error) {
	if len(pattern) > 2 {
		return "", errors.New("extra data in week repeat pattern")
	}
	if len(pattern) == 1 {
		return "", errors.New("interval is not specified")
	}
	// Получаем слайс week с днями недели из шаблона
	week, err := getWeekDay(pattern[1])
	if err != nil {
		return "", fmt.Errorf("bad week pattern: %w", err)
	}
	// Расчёт следующей даты. Сверяем что день недели есть в слайсе с днями недели
	for {
		dt = dt.AddDate(0, 0, 1)
		if afterNow(dt, now) && slices.Contains(week, int(dt.Weekday())) {
			break
		}
	}
	return dt.Format(dateMask), nil
}

// Формируем слайс с днями недели. Вскр = 0
func getWeekDay(weekday string) ([]int, error) {
	weekStr := strings.Split(weekday, ",")
	week := make([]int, len(weekStr))
	var err error
	for i, val := range weekStr {
		week[i], err = strconv.Atoi(val)
		if err != nil { // Не смогли преобразовать день недели к числу
			return nil, fmt.Errorf("week day conversion error: %w", err)
		}
		if week[i] < minWeekDay || week[i] > maxWeekDay { // Не корректный день недели
			return nil, fmt.Errorf("ivalid week day found: %d", week[i])
		}
		if week[i] == 7 { // Воскресенье день 0
			week[i] = 0
		}
	}
	return week, nil
}

// Обработчик по месяцам
func monthProc(now, dt time.Time, pattern []string) (string, error) {
	ln := len(pattern)
	switch {
	case ln == 1:
		return "", errors.New("interval is not specified")
	case ln == 2: // Шаблон только по дням месяца
		days, err := getMonthDay(pattern[1])
		if err != nil {
			return "", fmt.Errorf("bad month pattern: %w", err)
		}
		// Расчёт следующей даты
		// Число месяца попадает в шаблон или последний/предпоследний день месяца
		var lastDay, last2Day int
		for {
			dt = dt.AddDate(0, 0, 1)
			lastDay = getLastDay(dt, days)
			last2Day = getLast2Day(dt, days)
			if afterNow(dt, now) && (slices.Contains(days, dt.Day()) || dt.Day() == lastDay || dt.Day() == last2Day) {
				break
			}
		}
		return dt.Format(dateMask), nil
	case ln == 3: // Шаблон по дням месяца и месяцам
		days, err := getMonthDay(pattern[1])
		if err != nil {
			return "", fmt.Errorf("bad month pattern: %w", err)
		}
		months, err := getMonth(pattern[2])
		if err != nil {
			return "", fmt.Errorf("bad month pattern: %w", err)
		}
		// Расчёт следующей даты
		// Число месяца и месяц попадает в шаблон + последний/предпоследний день месяца
		var lastDay, last2Day int
		for {
			dt = dt.AddDate(0, 0, 1)
			lastDay = getLastDay(dt, days)
			last2Day = getLast2Day(dt, days)
			if afterNow(dt, now) &&
				slices.Contains(months, int(dt.Month())) &&
				(slices.Contains(days, dt.Day()) || dt.Day() == lastDay || dt.Day() == last2Day) {
				break
			}
		}
		return dt.Format(dateMask), nil
	case ln > 3:
		return "", errors.New("extra data in month repeat pattern")
	default:
		return "", fmt.Errorf("bad month pattern")
	}
}

// Формируем слайс с днями месяца, указанными в шаблоне. В т.ч. -1, -2
func getMonthDay(monthday string) ([]int, error) {
	daysStr := strings.Split(monthday, ",")
	days := make([]int, len(daysStr))
	var err error
	for i, val := range daysStr {
		days[i], err = strconv.Atoi(val)
		if err != nil { // Не смогли преобразовать день месяца к числу
			return nil, fmt.Errorf("conversion error: %w", err)
		}
		if days[i] < minMonthDay || days[i] > maxMonthDay || days[i] == 0 { // Не корректный день недели
			return nil, fmt.Errorf("ivalid month day found: %d", days[i])
		}
	}
	return days, nil
}

// Формируем слайс с месяцами
func getMonth(mon string) ([]int, error) {
	monthsStr := strings.Split(mon, ",")
	months := make([]int, len(monthsStr))
	var err error
	for i, val := range monthsStr {
		months[i], err = strconv.Atoi(val)
		if err != nil { // Не смогли преобразовать месяц к числу
			return nil, fmt.Errorf("months conversion error: %w", err)
		}
		if months[i] < minMonth || months[i] > maxMonth { // Не корректный месяц
			return nil, fmt.Errorf("ivalid month found: %d", months[i])
		}
	}
	return months, nil
}

// Получаем последний день месяца. Если в шаблоне нет -1, возвращаем 0
func getLastDay(dt time.Time, days []int) int {
	if !slices.Contains(days, -1) {
		return 0
	}
	nextMonthFirstDay := time.Date(dt.Year(), dt.Month()+1, 1, 0, 0, 0, 0, dt.Location())
	lastDay := nextMonthFirstDay.AddDate(0, 0, -1)
	return lastDay.Day()
}

// Получаем пред последний день месяца. Если в шаблоне нет -2, возвращаем 0
func getLast2Day(dt time.Time, days []int) int {
	if !slices.Contains(days, -2) {
		return 0
	}
	nextMonthFirstDay := time.Date(dt.Year(), dt.Month()+1, 1, 0, 0, 0, 0, dt.Location())
	last2Day := nextMonthFirstDay.AddDate(0, 0, -2)
	return last2Day.Day()
}

// Handler для /api/nextdate
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	now := r.FormValue("now")
	dStart := r.FormValue("date")
	repeat := r.FormValue("repeat")
	if strings.Trim(now, " ") == "" { // Не определён параметр now
		now = time.Now().Format(dateMask)
	}
	dt, err := time.Parse(dateMask, now)
	if err != nil {
		errMessage := fmt.Sprintf("date now convert error %v:\n", err.Error())
		http.Error(w, errMessage, http.StatusInternalServerError)
		return
	}
	output, err := NextDate(dt, dStart, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(output))
}
