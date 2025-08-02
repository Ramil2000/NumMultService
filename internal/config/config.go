package config

import (
	"flag"
	"fmt"
)

type Config struct {
	RTPValue float64
	Port     string
}

func LoadConfig() (*Config, error) {
	var rtpValue float64
	var port string

	// Определяем флаги
	flag.Float64Var(&rtpValue, "rtp", 0.0, "Значение RTP (число)")
	flag.StringVar(&port, "port", "64333", "Порт сервера")

	// Парсим флаги
	flag.Parse()

	// Проверяем обязательный флаг RTP
	if rtpValue == 0.0 {
		return nil, fmt.Errorf("флаг -rtp обязателен")
	}

	// Выводим значение
	fmt.Printf("RTP значение: %.2f\n", rtpValue)
	fmt.Printf("Порт сервера: %s\n", port)

	return &Config{
		RTPValue: rtpValue,
		Port:     port,
	}, nil
}
