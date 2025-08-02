package service

import (
	"math/rand/v2"
)

// MessageService реализует ServiceInterface
type MessageService struct {
	rtpValue float64
}

// NewMessageService создает новый сервис
func NewMessageService(rtpValue float64) *MessageService {
	return &MessageService{
		rtpValue: rtpValue,
	}
}

// GetRTPValue возвращает значение RTP
func (s *MessageService) GetRTPValue() float64 {
	return s.rtpValue
}

// GenerateMultiplier генерирует случайный мультипликатор на основе RTP
func (s *MessageService) GenerateMultiplier() float64 {
    r := rand.Float64() // Случайное число от 0 до 1
    multiplier := s.GetRTPValue() / (1 - r)
    
    // Ограничение в диапазоне [1.0, 10000.0]
    if multiplier < 1.0 {
        return 1.0
    }
    if multiplier > 10000.0 {
        return 10000.0
    }
    return multiplier
}
