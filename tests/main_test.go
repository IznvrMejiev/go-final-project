package tests

import (
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"go-final-project/pkg/db"
	"go-final-project/pkg/server"
)

// Здесь нет локального объявления Port, он берется из settings.go
const testDBPath = "test_scheduler.db"

func TestMain(m *testing.M) {

	// 1. Формируем адрес сервера, используя переменную Port
	serverAddress := fmt.Sprintf(":%d", Port) // <-- ИСПОЛЬЗУЕТСЯ 7542

	// 2. Устанавливаем переменную окружения, чтобы helper openDB подключался к той же БД
	if err := os.Setenv("TODO_DBFILE", testDBPath); err != nil {
		log.Fatalf("Не удалось установить переменную окружения TODO_DBFILE: %v", err)
	}

	// 3. Инициализация тестовой БД
	if err := db.Init(testDBPath); err != nil {
		log.Fatalf("Ошибка инициализации тестовой БД: %v", err)
	}

	// 3. Создание и запуск тестового сервера
	srv := server.NewServer(serverAddress)
	go func() {
		if err := srv.Start(); err != nil {
			log.Printf("Сервер завершил работу: %v", err)
		}
	}()

	// Дадим серверу немного времени на запуск, чтобы избежать ошибок подключения
	time.Sleep(100 * time.Millisecond)

	// 4. Запуск всех тестов
	exitCode := m.Run()

	// 5. Очистка
	// В Go 1.16+ TestMain не гарантирует остановку всех горутин,
	// поэтому используем контекст, если srv.Close() недоступен

	if err := db.Close(); err != nil {
		log.Printf("Ошибка при закрытии тестовой БД: %v", err)
	}
	if err := os.Remove(testDBPath); err != nil {
		log.Printf("Ошибка при удалении тестовой БД: %v", err)
	}

	os.Exit(exitCode)
}
