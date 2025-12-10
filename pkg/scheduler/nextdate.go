package scheduler

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// dateOnly — обрезает время, оставляет только дату, используя Location.
func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// NextDate — общая функция, вызываемая из API.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	// 1. Нормализация now к полуночи
	now = dateOnly(now)

	// 2. Преобразование dstart (строка) в time.Time
	// Используем Location от now для единообразия
	date, err := time.ParseInLocation("20060102", dstart, now.Location())
	if err != nil {
		return "", fmt.Errorf("invalid dstart format: %w", err)
	}
	date = dateOnly(date) // Нормализация date к полуночи

	// 3. Разбиваем repeat
	parts := strings.Fields(strings.TrimSpace(repeat))
	if len(parts) == 0 {
		return "", errors.New("empty repeat rule")
	}

	// 4. Диспетчер
	switch parts[0] {
	case "d":
		return nextByDays(now, date, parts)
	case "w":
		return nextByWeeks(now, date, parts)
	case "m":
		return nextByMonths(now, date, parts)
	case "y":
		return nextByYears(now, date, parts)
	default:
		return "", fmt.Errorf("unknown repeat type: %s", parts[0])
	}
}

// nextByDays — правило "d N", повтор каждые N дней
func nextByDays(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", errors.New("missing interval for d")
	}

	n, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || n < 1 || n > 400 {
		return "", errors.New("d interval must be a valid number in 1..400")
	}

	// Поведение: для правил повторения мы возвращаем следующую дату в последовательности
	// dstart, dstart+n, dstart+2n, ... которая строго > now.
	// Если dstart >= now, первая следующая — dstart + n.
	if !date.Before(now) { // date >= now
		date = date.AddDate(0, 0, n)
		return date.Format("20060102"), nil
	}

	// Если дата в прошлом, вычисляем минимальное число интервалов, чтобы получить дату > now
	diffDays := int(now.Sub(date).Hours() / 24)
	intervalsPassed := diffDays / n
	date = date.AddDate(0, 0, intervalsPassed*n)
	if !date.After(now) { // если date <= now
		date = date.AddDate(0, 0, n)
	}

	return date.Format("20060102"), nil
}

// nextByWeeks — правило "w mon tue fri..."
func nextByWeeks(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", errors.New("missing weekdays for w")
	}

	weekdays := map[string]time.Weekday{
		"mon": time.Monday, "tue": time.Tuesday, "wed": time.Wednesday,
		"thu": time.Thursday, "fri": time.Friday, "sat": time.Saturday,
		"sun": time.Sunday,
	}

	var allowed []time.Weekday
	for _, p := range parts[1:] {
		d, ok := weekdays[strings.ToLower(p)]
		if !ok {
			return "", fmt.Errorf("invalid weekday: %s", p)
		}
		allowed = append(allowed, d)
	}

	if len(allowed) == 0 {
		return "", errors.New("no weekdays provided")
	}

	startSearch := date
	if date.Before(now) {
		// Начинаем поиск с сегодняшнего дня, чтобы не пропустить возможный сегодняшний день
		startSearch = now
	}

	cur := startSearch
	// Увеличиваем лимит итераций, чтобы избежать случайного превышения
	const maxIter = 10
	iter := 0

	// Ищем следующий подходящий день, который >= now
	for iter < maxIter {
		// Проверяем, подходит ли текущий день
		for _, w := range allowed {
			// Важно: проверяем только дни >= now
			if cur.Weekday() == w && !cur.Before(now) {
				return cur.Format("20060102"), nil
			}
		}

		// Переход к следующему дню
		cur = cur.AddDate(0, 0, 1)
		iter++
	}

	return "", errors.New("could not find next date within max iterations in w rule")
}

// nextByMonths — правило "m DD"
func nextByMonths(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", errors.New("missing day for m")
	}

	day, err := strconv.Atoi(parts[1])
	if err != nil || day < 1 || day > 31 {
		return "", errors.New("invalid day for m (must be 1..31)")
	}

	// Определяем начальный год и месяц для поиска, чтобы избежать "застрявания" в прошлом
	year := now.Year()
	month := now.Month()

	// Если задача в будущем и ее день совпадает, возвращаем ее.
	if !date.Before(now) && date.Day() == day {
		return date.Format("20060102"), nil
	}

	// Если задача в прошлом, но ее месяц и день совпадает с текущим или следующим
	// месяцем, начинаем с текущего.

	for i := 0; i < 2000; i++ {
		d := time.Date(year, month, day, 0, 0, 0, 0, date.Location()) // Используем Location задачи

		// Валидация: Если день изменился (напр., 31 февраля), пропускаем
		if d.Day() != day {
			// Переход к следующему месяцу
			month++
			if month > 12 {
				month = 1
				year++
			}
			continue
		}

		// Если d >= now, возвращаем
		if !d.Before(now) {
			return d.Format("20060102"), nil
		}

		// Переход к следующему месяцу
		month++
		if month > 12 {
			month = 1
			year++
		}
	}

	return "", errors.New("iteration limit exceeded in m rule")
}

// nextByYears — правило "y MMDD"
func nextByYears(now, date time.Time, parts []string) (string, error) {
	// Если параметр отсутствует (только "y"), используем месяц/день из dstart
	var mmdd string
	if len(parts) < 2 {
		mmdd = fmt.Sprintf("%02d%02d", int(date.Month()), date.Day())
	} else {
		mmdd = parts[1]
	}

	if len(mmdd) != 4 {
		return "", errors.New("y rule expects 4 digits MMDD")
	}

	monthStr := mmdd[:2]
	dayStr := mmdd[2:]

	month, errM := strconv.Atoi(monthStr)
	day, errD := strconv.Atoi(dayStr)

	if errM != nil || errD != nil || month < 1 || month > 12 || day < 1 || day > 31 {
		return "", errors.New("invalid MMDD for y")
	}

	// Формируем кандидата. Правило: вернуть первую дату из последовательности
	// dstart+1year, dstart+2year, ... которая строго > now.
	candidate := time.Date(date.Year(), time.Month(month), day, 0, 0, 0, 0, date.Location())

	// Если candidate (дата в году date.Year) корректна и >= date, начинаем с неё,
	// но для повторения всегда берем следующий год относительно dstart,
	// если dstart >= now — хотим следующую после dstart.
	if !candidate.Before(date) && !date.After(now) {
		// date <= now: будем искать начиная с now
	}

	// Если dstart >= now, начнём с года date.Year()+1
	if !date.Before(now) {
		candidate = candidate.AddDate(1, 0, 0)
	}

	year := candidate.Year()
	for i := 0; i < 2000; i++ {
		d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, date.Location())
		// При создании даты time.Date может нормализовать (например, 29 февраля -> 1 марта).
		// Мы принимаем такое нормализованное значение как корректное соответствие правилу.
		if d.After(now) {
			return d.Format("20060102"), nil
		}
		year++
	}

	return "", errors.New("iteration limit exceeded in y rule")
}
