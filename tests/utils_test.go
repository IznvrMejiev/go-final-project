package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Вспомогательная структура для тестов
type task struct {
	date    string
	title   string
	comment string
	repeat  string
}

//  Вспомогательные функции API запросов

// requestJSON делает HTTP-запрос и возвращает сырые байты ответа.
// reqBody принимает любой тип (any), позволяя передавать map[string]any или struct.

// postJSON делает запрос и десериализует ответ в map[string]any.
// reqBody принимает любой тип (any).

//  Вспомогательные функции БД и тестов

func addTask(t *testing.T, task task) string {
	ret, err := postJSON("api/task", map[string]any{
		"date":    task.date,
		"title":   task.title,
		"comment": task.comment,
		"repeat":  task.repeat,
	}, http.MethodPost)
	assert.NoError(t, err)

	id, ok := ret["id"]
	assert.True(t, ok, "Ответ на добавление задачи не содержит ID")

	return fmt.Sprint(id)
}

// notFoundTask проверяет, что задача с данным ID не найдена (возвращает 404).
func notFoundTask(t *testing.T, id string) {
	body, err := requestJSON("api/task?id="+id, nil, http.MethodGet)
	assert.NoError(t, err)

	var m map[string]any
	// Здесь мы ожидаем ошибку JSON (например, {"error": "..."})
	err = json.Unmarshal(body, &m)
	assert.NoError(t, err)

	e, ok := m["error"]
	assert.True(t, ok, "Ожидалась ошибка 'задача не найдена', но ответ был успешным")
	assert.Contains(t, fmt.Sprint(e), "не найдена", "Ожидалась ошибка 404, но получена другая")
}
