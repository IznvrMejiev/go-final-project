package tests

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"go-final-project/pkg/db"

	"github.com/stretchr/testify/assert"
)

// func addTask(t *testing.T, task task) string { ... } - УДАЛЕНО (Теперь в utils_test.go)

// func notFoundTask(t *testing.T, id string) { ... } - УДАЛЕНО (Теперь в utils_test.go)

func getTasks(t *testing.T, search string) []map[string]interface{} {
	url := "api/tasks"
	if Search { // Предполагается, что переменная Search доступна
		url += "?search=" + search
	}
	// Предполагается, что requestJSON доступна
	body, err := requestJSON(url, nil, http.MethodGet)
	assert.NoError(t, err)

	var m map[string][]map[string]interface{}
	err = json.Unmarshal(body, &m)
	assert.NoError(t, err)

	// Теперь тип возвращаемого значения соответствует типу m["tasks"]
	return m["tasks"]
}

func TestTasks(t *testing.T) {
	// 1. Очистка
	err := db.ClearTable()
	assert.NoError(t, err, "Ошибка при очистке таблицы перед тестом")

	// Проверяем, что список задач пуст
	tasks := getTasks(t, "")
	assert.NotNil(t, tasks)
	assert.Empty(t, tasks)

	now := time.Now()

	// Первая группа задач (должна быть 3)
	addTask(t, task{ // task и addTask теперь приходят из utils_test.go
		date:    now.Format(`20060102`),
		title:   "Просмотр фильма",
		comment: "с попкорном",
		repeat:  "",
	})
	now = now.AddDate(0, 0, 1)
	date := now.Format(`20060102`)
	addTask(t, task{
		date:    date,
		title:   "Сходить в бассейн",
		comment: "",
		repeat:  "",
	})
	addTask(t, task{
		date:    date,
		title:   "Оплатить коммуналку",
		comment: "",
		repeat:  "d 30",
	})
	tasks = getTasks(t, "")
	assert.Equal(t, 3, len(tasks), "Ожидали 3 задачи, получили: %d. Вставка не работает!", len(tasks))

	// Вторая группа задач (должна быть 6)
	now = now.AddDate(0, 0, 2)
	date = now.Format(`20060102`)
	addTask(t, task{
		date:    date,
		title:   "Поплавать",
		comment: "Бассейн с тренером",
		repeat:  "d 7",
	})
	addTask(t, task{
		date:    date,
		title:   "Позвонить в УК",
		comment: "Разобраться с горячей водой",
		repeat:  "",
	})
	addTask(t, task{
		date:    date,
		title:   "Встретится с Васей",
		comment: "в 18:00",
		repeat:  "",
	})

	tasks = getTasks(t, "")
	assert.Equal(t, 6, len(tasks), "Ожидали 6 задач, получили: %d. Вставка не работает!", len(tasks))

	if !Search {
		return
	}
	tasks = getTasks(t, "УК")
	assert.Equal(t, 1, len(tasks))
	tasks = getTasks(t, now.Format(`02.01.2006`))
	assert.Equal(t, 3, len(tasks))
}
