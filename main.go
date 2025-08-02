package main

import (
	"fmt"
	"log"
	"nummultservice/internal/config"
	"nummultservice/internal/server"
	"nummultservice/internal/service"
	"os"
)

func main() {
	// Загружаем конфигурацию (прасим с командной строки)
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Println("Ошибка загрузки конфигурации:", err)
		os.Exit(1)
	}

	// Создаем сервис с заданным при старте rtp значением
	messageService := service.NewMessageService(cfg.RTPValue)

	// Создаем и запускаем сервер
	srv := server.NewServer(cfg.Port, messageService)

	if err := srv.Start(); err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
