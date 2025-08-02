package server

import (
	"fmt"
	"net/http"
	"nummultservice/internal/handler"
	"nummultservice/internal/service"
)

type Server struct {
	port    string
	handler *handler.Handler
}

func NewServer(port string, messageService *service.MessageService) *Server {
	return &Server{
		port:    port,
		handler: handler.NewHandler(messageService),
	}
}

func (s *Server) Start() error {
	// Регистрируем обработчик
	http.HandleFunc("/get", s.handler.GetMultiplierHandler)

	// Запускаем сервер
	fmt.Printf("Сервер запущен на http://localhost:%s\n", s.port)
	return http.ListenAndServe(":"+s.port, nil)
}
