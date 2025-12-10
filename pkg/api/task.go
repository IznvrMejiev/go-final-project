package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-final-project/pkg/db"
	"go-final-project/pkg/scheduler"
)

// Константы ошибок, которые будут возвращены пользователю.
const (
	errTitleMissing       = "Не указан заголовок задачи"
	errDateFormat         = "Дата представлена в формате, отличном от " + db.DateFormat
	errIDMissingOrInvalid = "Не указан или неверен идентификатор задачи"
)

// TasksResp — структура для форматирования ответа JSON для списка задач.
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// TaskHandler - диспетчер для маршрута /api/task/.
func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		// Если путь заканчивается на /done — это отметка выполненной задачи
		if strings.HasSuffix(r.URL.Path, "/done") {
			handleDoneTask(w, r)
			return
		}
		addTaskHandler(w, r)
	case http.MethodGet:
		handleGetTask(w, r)
	case http.MethodPut:
		handlePutTask(w, r)
	case http.MethodDelete: // <--- ДОБАВЛЕНИЕ МЕТОДА DELETE (ШАГ 7)
		handleDeleteTask(w, r)
	default:
		errorResponse(w, "Метод не разрешен", http.StatusMethodNotAllowed)
	}
}

// handleGetTask обрабатывает GET-запросы на получение задачи по ID.
func handleGetTask(w http.ResponseWriter, r *http.Request) {

	idStr := r.URL.Query().Get("id")

	if idStr == "" {
		path := strings.TrimPrefix(r.URL.Path, "/api/task/")
		if _, err := strconv.ParseInt(path, 10, 64); err == nil {
			idStr = path
		}
	}

	if idStr == "" {
		errorResponse(w, "Не указан идентификатор", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		errorResponse(w, errIDMissingOrInvalid, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			errorResponse(w, "Задача не найдена", http.StatusNotFound)
			return
		}
		log.Printf("Error getting task %d: %v", id, err)
		errorResponse(w, "Внутренняя ошибка сервера: "+err.Error(), http.StatusInternalServerError)
		return
	}
	writeJson(w, http.StatusOK, task)
}

// addTaskHandler обрабатывает POST-запросы на создание задачи.
func addTaskHandler(w http.ResponseWriter, r *http.Request) {

	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		errorResponse(w, "Ошибка десериализации JSON", http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		errorResponse(w, errTitleMissing, http.StatusBadRequest)
		return
	}

	now := time.Now()
	if err := checkDateAndRepeat(&task, now); err != nil {
		errorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		errorResponse(w, "Внутренняя ошибка сервера при сохранении задачи", http.StatusInternalServerError)
		return
	}

	response := map[string]string{"id": strconv.FormatInt(id, 10)}
	writeJson(w, http.StatusOK, response)
}

// handlePutTask обрабатывает PUT-запросы на обновление задачи.
func handlePutTask(w http.ResponseWriter, r *http.Request) {

	// Парсим JSON как map для гибкой обработки id
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		errorResponse(w, "Ошибка десериализации JSON", http.StatusBadRequest)
		return
	}

	// Парсинг ID (может быть строкой или числом)
	idVal, ok := payload["id"]
	if !ok {
		errorResponse(w, errIDMissingOrInvalid, http.StatusBadRequest)
		return
	}

	var id int64
	switch v := idVal.(type) {
	case float64:
		id = int64(v)
	case string:
		if v == "" {
			errorResponse(w, errIDMissingOrInvalid, http.StatusBadRequest)
			return
		}
		parsed, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil {
			errorResponse(w, errIDMissingOrInvalid, http.StatusBadRequest)
			return
		}
		id = parsed
	default:
		errorResponse(w, errIDMissingOrInvalid, http.StatusBadRequest)
		return
	}

	if id == 0 {
		errorResponse(w, errIDMissingOrInvalid, http.StatusBadRequest)
		return
	}

	// Составляем структуру задачи
	var task db.Task
	task.ID = id
	if v, ok := payload["date"]; ok {
		task.Date = fmt.Sprint(v)
	}
	if v, ok := payload["title"]; ok {
		task.Title = fmt.Sprint(v)
	}
	if v, ok := payload["comment"]; ok {
		task.Comment = fmt.Sprint(v)
	}
	if v, ok := payload["repeat"]; ok {
		task.Repeat = fmt.Sprint(v)
	}

	if task.Title == "" {
		errorResponse(w, errTitleMissing, http.StatusBadRequest)
		return
	}

	now := time.Now()
	if err := checkDateAndRepeat(&task, now); err != nil {
		errorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("handlePutTask: updating task ID=%d Date=%s Title=%s Comment=%s Repeat=%s", task.ID, task.Date, task.Title, task.Comment, task.Repeat)
	err := db.UpdateTask(&task)
	if err == nil {
		log.Printf("handlePutTask: update succeeded for ID=%d", task.ID)
	} else {
		log.Printf("handlePutTask: update error for ID=%d: %v", task.ID, err)
	}
	if err != nil {
		// Проверяем, если db.UpdateTask вернул sql.ErrNoRows (лучше, чем strings.Contains)
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "не найдена для обновления") {
			errorResponse(w, "Задача не найдена", http.StatusNotFound)
			return
		}
		errorResponse(w, "Внутренняя ошибка сервера при обновлении задачи: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, map[string]interface{}{})
}

// handleDeleteTask обрабатывает DELETE-запросы на удаление задачи: /api/task?id=<id>
func handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	// 1. Извлечение ID из параметра запроса
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		errorResponse(w, "Не указан идентификатор", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id == 0 {
		errorResponse(w, "Неверный формат идентификатора", http.StatusBadRequest)
		return
	}

	// 2. Удаление задачи в БД
	if err := db.DeleteTask(id); err != nil {
		// db.DeleteTask был настроен на возврат sql.ErrNoRows при отсутствии строк
		if errors.Is(err, sql.ErrNoRows) {
			errorResponse(w, "Задача не найдена", http.StatusNotFound)
			return
		}
		log.Printf("Error deleting task %d: %v", id, err)
		errorResponse(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	// 3. Успешный ответ: {}
	writeJson(w, http.StatusOK, map[string]interface{}{})
}

// handleDoneTask обрабатывает POST-запросы для отметки задачи выполненной: /api/task/done?id=<id>
// handleDoneTask обрабатывает POST-запросы для отметки задачи выполненной: /api/task/done?id=<id>
func handleDoneTask(w http.ResponseWriter, r *http.Request) {
	// 1. Извлечение ID и проверка
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		errorResponse(w, "Не указан идентификатор", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id == 0 {
		errorResponse(w, "Неверный формат идентификатора", http.StatusBadRequest)
		return
	}

	// 2. Получение задачи
	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			errorResponse(w, "Задача не найдена", http.StatusNotFound)
			return
		}
		log.Printf("Error getting task %d: %v", id, err)
		errorResponse(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	// 3. Проверка правила повторения
	if task.Repeat == "" {
		// Одноразовая задача: удаляем
		if err := db.DeleteTask(id); err != nil {
			log.Printf("Error deleting one-time task %d: %v", id, err)
			errorResponse(w, "Внутренняя ошибка сервера при удалении", http.StatusInternalServerError)
			return
		}
	} else {
		// Периодическая задача: рассчитываем следующую дату
		// Для корректной работы при последовательных отметках "выполнено"
		// используем в качестве "now" дату, хранящуюся в задаче (dstart).
		// Это позволит последовательно сдвигать дату относительно предыдущей.
		now, perr := time.Parse(db.DateFormat, task.Date)
		if perr != nil {
			// На всякий случай — fallback на текущее время
			log.Printf("Error parsing task date %s: %v", task.Date, perr)
			now = time.Now()
		}
		nextDate, err := scheduler.NextDate(now, task.Date, task.Repeat)

		isNextDateError := false
		if err != nil {
			isNextDateError = true
		}
		// Также считаем ошибкой, если NextDate вернула пустую строку,
		// это означает, что повторение завершено.
		if nextDate == "" {
			isNextDateError = true
		}

		if isNextDateError {
			// Если ошибка парсинга правила ИЛИ повторение завершено, удаляем
			if err := db.DeleteTask(id); err != nil {
				log.Printf("Не удалось удалить задачу %d после ошибки планировщика: %v", id, err)
				errorResponse(w, "Не удалось удалить задачу после ошибки планировщика", http.StatusInternalServerError)
				return
			}
			// После удаления возвращаем успешный ответ (по спецификации)
		} else {
			// Обновляем дату в БД
			if err := db.UpdateDate(nextDate, id); err != nil {
				log.Printf("Error updating date for task %d: %v", id, err)
				errorResponse(w, "Внутренняя ошибка сервера при обновлении", http.StatusInternalServerError)
				return
			}
		}
	}

	// 4. Успешный ответ: {}
	writeJson(w, http.StatusOK, map[string]interface{}{})
}

// checkDateAndRepeat проверяет и корректирует дату задачи в соответствии с правилами.
func checkDateAndRepeat(task *db.Task, now time.Time) error {

	todayFmt := now.Format(db.DateFormat)

	if task.Date == "" {
		task.Date = todayFmt
		return nil
	}

	t, err := time.Parse(db.DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf(errDateFormat)
	}

	if scheduler.AfterNow(now, t) {
		if task.Repeat == "" {
			task.Date = todayFmt
			return nil
		}

		next, err := scheduler.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}

		task.Date = next
	} else if task.Repeat != "" {
		_, err := scheduler.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	return nil
}

// TasksListHandler — обработчик для маршрута GET /api/tasks
func TasksListHandler(w http.ResponseWriter, r *http.Request) {
	// ... (Ваша текущая логика TasksListHandler) ...
	if r.Method != http.MethodGet {
		errorResponse(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	tasks, err := db.Tasks(50)
	if err != nil {
		errorResponse(w, "Внутренняя ошибка сервера при получении списка задач: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, TasksResp{
		Tasks: tasks,
	})
}
