package main

import (
	"go-final-project/pkg/db"
	"go-final-project/pkg/server" // Используем наш пакет server
	"log"
)

// Определите адрес сервера. Порт 8080 используется часто.
const serverAddress = ":7540"

func main() {
	// 1. Инициализация БД
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatalf("failed to init db: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("failed to close db: %v", err)
		}
	}()

	// 2. Создание и запуск сервера
	// Создаем новый экземпляр Server (NewServer должен быть в pkg/server/server.go)
	srv := server.NewServer(serverAddress)

	// Запускаем сервер через метод Start()
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
