package scheduler

import (
	"time"
	// Другие импорты для NextDate
)

// AfterNow проверяет, прошла ли дата t (с точки зрения только дня) относительно now.
// Возвращает true, если t находится в прошлом.
func AfterNow(now time.Time, t time.Time) bool {
	// Обрезаем время до полуночи для точного сравнения только дат
	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	tDate := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)

	// Если tDate раньше nowDate, или они совпадают (но мы сравниваем старт задачи с 'now')
	return tDate.Before(nowDate)
}
