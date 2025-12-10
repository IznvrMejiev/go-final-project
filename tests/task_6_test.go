package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"go-final-project/pkg/db"

	"github.com/stretchr/testify/assert"
)

// fulltask используется для объединения id и структуры task.
type fulltask struct {
	id string
	task
}

func TestTask(t *testing.T) {
	// openDB должна быть доступна из utils_test.go
	dbConn := openDB(t)
	defer dbConn.Close()

	now := time.Now()

	tsk := task{ // task берется из utils_test.go
		date:    now.Format(db.DateFormat),
		title:   "Созвон в 16:00",
		comment: "Обсуждение планов",
		repeat:  "d 5",
	}

	todo := addTask(t, tsk) // addTask берется из utils_test.go

	body, err := requestJSON("api/task", nil, http.MethodGet)
	assert.NoError(t, err)
	var mError map[string]string
	err = json.Unmarshal(body, &mError)
	assert.NoError(t, err)

	e, ok := mError["error"]
	assert.False(t, !ok || len(fmt.Sprint(e)) == 0,
		"Ожидается ошибка для вызова /api/task")

	// --- 2. Проверка GET с ID ---
	body, err = requestJSON("api/task?id="+todo, nil, http.MethodGet)
	assert.NoError(t, err)

	var m map[string]any
	err = json.Unmarshal(body, &m)
	assert.NoError(t, err)

	// ID из JSON всегда читается как float64, fmt.Sprint - корректный способ для сравнения со строкой.
	actualID := fmt.Sprint(m["id"])

	assert.Equal(t, todo, actualID)
	assert.Equal(t, tsk.date, m["date"])
	assert.Equal(t, tsk.title, m["title"])
	assert.Equal(t, tsk.comment, m["comment"])
	assert.Equal(t, tsk.repeat, m["repeat"])
}

func TestEditTask(t *testing.T) {
	dbConn := openDB(t)
	defer dbConn.Close()

	now := time.Now()

	tsk := task{
		date:    now.Format(db.DateFormat),
		title:   "Заказать пиццу",
		comment: "в 17:00",
		repeat:  "",
	}

	id := addTask(t, tsk)

	tbl := []fulltask{
		{"", task{date: "20240129", title: "Тест", comment: "", repeat: ""}},
		{"abc", task{date: "20240129", title: "Тест", comment: "", repeat: ""}},
		{"7645346343", task{date: "20240129", title: "Тест", comment: "", repeat: ""}},
		{id, task{date: "20240129", title: "", comment: "", repeat: ""}},
		{id, task{date: "20240192", title: "Qwerty", comment: "", repeat: ""}},      // Неверный формат даты
		{id, task{date: "28.01.2024", title: "Заголовок", comment: "", repeat: ""}}, // Неверный формат даты
		{id, task{date: "20240212", title: "Заголовок", comment: "", repeat: "ooops"}},
	}
	for _, v := range tbl {
		// postJSON должна быть доступна (в utils_test.go)
		m, err := postJSON("api/task", map[string]any{
			"id":      v.id,
			"date":    v.date,
			"title":   v.title,
			"comment": v.comment,
			"repeat":  v.repeat,
		}, http.MethodPut)
		assert.NoError(t, err)

		var errVal string
		e, ok := m["error"]
		if ok {
			errVal = fmt.Sprint(e)
		}
		assert.NotEqual(t, len(errVal), 0, "Ожидается ошибка для значения %v", v)
	}

	updateTask := func(newVals map[string]any) {
		mupd, err := postJSON("api/task", newVals, http.MethodPut)
		assert.NoError(t, err)

		e, ok := mupd["error"]
		assert.False(t, ok && fmt.Sprint(e) != "")

		var tskFromDB db.Task

		idInt, convErr := strconv.ParseInt(id, 10, 64)
		assert.NoError(t, convErr, "Ошибка преобразования ID в int64")

		// Используем dbConn (из openDB)
		err = dbConn.Get(&tskFromDB, `SELECT id, date, title, comment, "repeat" FROM scheduler WHERE id=?`, idInt)
		assert.NoError(t, err, "Задача не найдена в БД после обновления (db.Get)")

		assert.Equal(t, id, strconv.FormatInt(tskFromDB.ID, 10))
		assert.Equal(t, newVals["title"], tskFromDB.Title)

		expectedComment := ""
		if val, is := newVals["comment"]; is {
			expectedComment = fmt.Sprint(val)
		}
		expectedRepeat := ""
		if val, is := newVals["repeat"]; is {
			expectedRepeat = fmt.Sprint(val)
		}

		assert.Equal(t, expectedComment, tskFromDB.Comment)
		assert.Equal(t, expectedRepeat, tskFromDB.Repeat)

		nowFmt := time.Now().Format(db.DateFormat)
		if tskFromDB.Date < nowFmt {
			t.Errorf("Дата не может быть меньше сегодняшней: %s < %s", tskFromDB.Date, nowFmt)
		}
	}

	updateTask(map[string]any{
		"id":      id,
		"date":    now.Format(db.DateFormat),
		"title":   "Заказать галушки",
		"comment": "в 18:00",
		"repeat":  "d 7",
	})
}
