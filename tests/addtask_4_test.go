package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func requestJSON(apipath string, values map[string]any, method string) ([]byte, error) {
	var (
		data []byte
		err  error
	)

	if len(values) > 0 {
		data, err = json.Marshal(values)
		if err != nil {
			return nil, err
		}
	}
	var resp *http.Response

	req, err := http.NewRequest(method, getURL(apipath), bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	if len(Token) > 0 {
		jar, err := cookiejar.New(nil)
		if err != nil {
			return nil, err
		}
		jar.SetCookies(req.URL, []*http.Cookie{
			{
				Name:  "token",
				Value: Token,
			},
		})
		client.Jar = jar
	}

	resp, err = client.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.Body != nil {
		defer resp.Body.Close()
	}
	return io.ReadAll(resp.Body)
}

func postJSON(apipath string, values map[string]any, method string) (map[string]any, error) {
	var (
		m   map[string]any
		err error
	)

	body, err := requestJSON(apipath, values, method)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(body, &m)
	return m, err
}

func TestAddTask(t *testing.T) {
	db := openDB(t)
	defer db.Close()

	tbl := []task{
		{date: "20240129", title: "", comment: "", repeat: ""},
		{date: "20240192", title: "Qwerty", comment: "", repeat: ""},
		{date: "28.01.2024", title: "Заголовок", comment: "", repeat: ""},
		{date: "20240112", title: "Заголовок", comment: "", repeat: "w"},
		{date: "20240212", title: "Заголовок", comment: "", repeat: "ooops"},
	}
	for _, v := range tbl {
		m, err := postJSON("api/task", map[string]any{
			"date":    v.date,
			"title":   v.title,
			"comment": v.comment,
			"repeat":  v.repeat,
		}, http.MethodPost)
		assert.NoError(t, err)

		e, ok := m["error"]
		assert.False(t, !ok || len(fmt.Sprint(e)) == 0,
			"Ожидается ошибка для задачи %v", v)
	}

	now := time.Now()

	check := func() {
		for _, v := range tbl {
			today := v.date == "today"
			if today {
				v.date = now.Format(`20060102`)
			}
			m, err := postJSON("api/task", map[string]any{
				"date":    v.date,
				"title":   v.title,
				"comment": v.comment,
				"repeat":  v.repeat,
			}, http.MethodPost)
			assert.NoError(t, err)

			e, ok := m["error"]
			if ok && len(fmt.Sprint(e)) > 0 {
				t.Errorf("Неожиданная ошибка %v для задачи %v", e, v)
				continue
			}
			var task Task
			var mid any
			mid, ok = m["id"]
			if !ok {
				t.Errorf("Не возвращён id для задачи %v", v)
				continue
			}
			id := fmt.Sprint(mid)

			err = db.Get(&task, `SELECT * FROM scheduler WHERE id=?`, id)
			assert.NoError(t, err)
			assert.Equal(t, id, strconv.FormatInt(task.ID, 10))

			assert.Equal(t, v.title, task.Title)
			assert.Equal(t, v.comment, task.Comment)
			assert.Equal(t, v.repeat, task.Repeat)
			if task.Date < now.Format(`20060102`) {
				t.Errorf("Дата не может быть меньше сегодняшней %v", v)
				continue
			}
			if today && task.Date != now.Format(`20060102`) {
				t.Errorf("Дата должна быть сегодняшняя %v", v)
			}
		}
	}

	tbl = []task{
		{date: "", title: "Заголовок", comment: "", repeat: ""},
		{date: "20231220", title: "Сделать что-нибудь", comment: "Хорошо отдохнуть", repeat: ""},
		{date: "20240108", title: "Уроки", comment: "", repeat: "d 10"},
		{date: "20240102", title: "Отдых в Сочи", comment: "На лыжах", repeat: "y 0102"},
		{date: "today", title: "Фитнес", comment: "", repeat: "d 1"},
		{date: "today", title: "Шмитнес", comment: "", repeat: ""},
	}
	check()
	if FullNextDate {
		tbl = []task{
			{date: "20240129", title: "Сходить в магазин", comment: "", repeat: "w 1,3,5"},
		}
		check()
	}
}
