package tests

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"go-final-project/pkg/db"

	"github.com/stretchr/testify/assert"
)

func TestDone(t *testing.T) {
	dbConn := openDB(t)
	defer dbConn.Close()

	t.Run("Одноразовая задача - удаление", func(t *testing.T) {
		id := addTask(t, task{
			date:   time.Now().Format(db.DateFormat), // Используем константу db.DateFormat
			title:  "Свести баланс (одноразовая)",
			repeat: "",
		})
		idInt, _ := strconv.ParseInt(id, 10, 64)

		ret, err := postJSON("api/task/done?id="+id, nil, http.MethodPost)
		assert.NoError(t, err)
		assert.Empty(t, ret, "Ответ должен быть пустым JSON {}")

		// Проверяем, что задача удалена
		var taskFromDB db.Task
		err = dbConn.Get(&taskFromDB, `SELECT id FROM scheduler WHERE id=?`, idInt)
		assert.True(t, errors.Is(err, sql.ErrNoRows), "Одноразовая задача должна быть удалена, ожидался sql.ErrNoRows")
		notFoundTask(t, id)
	})

	t.Run("Периодическая задача - обновление даты (d 3)", func(t *testing.T) {
		idRepeat := addTask(t, task{
			title:  "Проверить работу /api/task/done",
			repeat: "d 3",
		})
		idRepeatInt, _ := strconv.ParseInt(idRepeat, 10, 64)

		// 1. Получаем начальную дату из БД
		var initialTask db.Task
		err := dbConn.Get(&initialTask, `SELECT id, date FROM scheduler WHERE id=?`, idRepeatInt)
		assert.NoError(t, err)

		// Преобразуем начальную дату в time.Time для расчетов
		currentDate, err := time.Parse(db.DateFormat, initialTask.Date) // Используем db.DateFormat
		assert.NoError(t, err)

		// Прогоняем 3 выполнения
		for i := 0; i < 3; i++ {
			// Выполняем задачу (POST /api/task/done)
			ret, err := postJSON("api/task/done?id="+idRepeat, nil, http.MethodPost)
			assert.NoError(t, err)
			assert.Empty(t, ret)

			currentDate = currentDate.AddDate(0, 0, 3)
			expectedDateStr := currentDate.Format(db.DateFormat)

			// Проверяем, что в БД записалась ожидаемая дата
			var updatedTask db.Task
			err = dbConn.Get(&updatedTask, `SELECT id, date FROM scheduler WHERE id=?`, idRepeatInt)
			assert.NoError(t, err)

			assert.Equal(t, expectedDateStr, updatedTask.Date,
				"После итерации %d дата должна быть %s, получено %s",
				i+1, expectedDateStr, updatedTask.Date)
		}
	})
}

func TestDelTask(t *testing.T) {
	dbConn := openDB(t)
	defer dbConn.Close()

	// 1. Успешное удаление
	t.Run("Успешное удаление существующей задачи", func(t *testing.T) {
		id := addTask(t, task{
			title:  "Временная задача для удаления",
			repeat: "d 3",
		})

		ret, err := postJSON("api/task?id="+id, nil, http.MethodDelete)
		assert.NoError(t, err)
		assert.Empty(t, ret, "Ответ при успешном удалении должен быть пустым JSON {}")

		notFoundTask(t, id)
	})

	// 2. Невалидные запросы (где ret был подчеркнут красным)
	t.Run("Невалидные запросы DELETE", func(t *testing.T) {
		var m map[string]any

		// Нет ID
		m, err := postJSON("api/task", nil, http.MethodDelete)
		assert.NoError(t, err)
		assert.NotEmpty(t, m, "Ожидалась ошибка, но ответ пустой")
		assert.Contains(t, fmt.Sprint(m["error"]), "Не указан идентификатор")

		// Неверный ID
		m, err = postJSON("api/task?id=wjhgese", nil, http.MethodDelete)
		assert.NoError(t, err)
		assert.NotEmpty(t, m)
		assert.Contains(t, fmt.Sprint(m["error"]), "Неверный формат идентификатора")

		// Несуществующий ID
		m, err = postJSON("api/task?id=99999999", nil, http.MethodDelete)
		assert.NoError(t, err)
		assert.Contains(t, fmt.Sprint(m["error"]), "не найдена", "Ожидалась ошибка 404")
	})
}
