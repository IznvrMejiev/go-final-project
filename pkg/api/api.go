package api

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"go-final-project/pkg/db"
	"go-final-project/pkg/scheduler"
)

// Структура для стандартизированного ответа с ошибкой
type Error struct {
	Error string `json:"error"`
}

// errorResponse отправляет стандартизированный JSON-ответ с ошибкой
func errorResponse(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	// Используем структуру Error для форматирования JSON
	response := Error{Error: message}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error writing error response: %v", err)
	}
}

// writeJson отправляет успешный JSON-ответ
func writeJson(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error writing JSON response: %v", err)
		// Если не удалось записать успешный ответ, отправляем внутреннюю ошибку
		errorResponse(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
	}
}

// RegisterRoutes настраивает маршрутизатор (ServeMux)
// и возвращает его как http.Handler.
func RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	// 1. Маршруты для работы с ОДНОЙ задачей по ID, а также для POST (создание)
	// Signin должен быть доступен без авторизации
	mux.HandleFunc("/api/signin", SigninHandler)

	// Защищённые маршруты — оборачиваем через auth middleware
	mux.HandleFunc("/api/task", auth(TaskHandler))
	mux.HandleFunc("/api/task/", auth(TaskHandler))

	// 2. Маршрут для получения СПИСКА задач (GET)
	mux.HandleFunc("/api/tasks", auth(TasksListHandler))

	// Маршрут для вычисления следующей даты по правилу (used by tests)
	mux.HandleFunc("/api/nextdate", NextDateHandler)

	// 3. Обработка всех остальных запросов (включая корневой /)

	// Указываем папку, где лежат ваши статические файлы (например, web)
	webDir := "./web"
	if _, err := os.Stat(webDir); err != nil {
		// Попробуем альтернативный путь (например, при запуске тестов из каталога tests)
		if _, err2 := os.Stat("../web"); err2 == nil {
			webDir = "../web"
		}
	}
	fs := http.FileServer(http.Dir(webDir))

	// Регистрируем обработчик для корневого пути с защитой статических файлов.
	// Если задан TODO_PASSWORD — неаутентифицированные пользователи будут
	// перенаправлены на /login.html.
	mux.Handle("/", staticAuth(fs, webDir))

	return mux
}

// NextDateHandler возвращает следующую дату по правилу повторения в виде plain text.
// Параметры: now=YYYYMMDD, date=YYYYMMDD, repeat=<rule>
func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.URL.Query().Get("now")
	date := r.URL.Query().Get("date")
	repeat := r.URL.Query().Get("repeat")

	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(db.DateFormat, nowStr)
		if err != nil {
			// Возвращаем пустой ответ при некорректном параметре
			_, _ = w.Write([]byte(""))
			return
		}
	}

	next, err := scheduler.NextDate(now, date, repeat)
	if err != nil {
		// В тестах ожидается пустая строка при ошибке
		_, _ = w.Write([]byte(""))
		return
	}

	_, _ = w.Write([]byte(next))
}

// Init() может быть использована для любой инициализации API, если она потребуется.
func Init() {

}
