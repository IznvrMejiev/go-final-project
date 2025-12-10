package server

import (
	"context"
	"log"
	"net/http"
	"time"

	"go-final-project/pkg/api" // Убедитесь, что api импортирован
)

// Server представляет HTTP-сервер.
type Server struct {
	Address string
	srv     *http.Server
}

// NewServer создает новый экземпляр Server.
func NewServer(address string) *Server {
	return &Server{
		Address: address,
	}
}

// Start запускает HTTP-сервер.
func (s *Server) Start() error {
	log.Printf("Starting server on %s", s.Address)

	// 💡 ИСПРАВЛЕНИЕ: Вызываем api.RegisterRoutes() без аргументов
	// и используем возвращаемое значение как Handler.
	handler := api.RegisterRoutes()

	s.srv = &http.Server{
		Addr:    s.Address,
		Handler: handler,
		// Опциональные тайм-ауты (могут отличаться в вашем оригинальном коде)
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// Запуск сервера (блокирующая операция)
	if err := s.srv.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Shutdown gracefully завершает работу сервера.
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Server shutting down...")
	if s.srv == nil {
		return nil
	}
	return s.srv.Shutdown(ctx)
}
