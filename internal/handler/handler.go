package handler

import (
	"encoding/json"
	"net/http"
)

type HandlerInterface interface {
	GenerateMultiplier() float64
}

type Handler struct {
	service HandlerInterface
}

func NewHandler(service HandlerInterface) *Handler {
	return &Handler{
		service: service,
	}
}

// MultiplierResponse структура для JSON ответа
type MultiplierResponse struct {
	Result float64 `json:"result"`
}

func (h Handler) GetMultiplierHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешён", http.StatusMethodNotAllowed)
		return
	}

	// Устанавливаем заголовок для JSON
	w.Header().Set("Content-Type", "application/json")

	// Рассчитываем мультипликатор
	multiplier := h.service.GenerateMultiplier()

	// Создаем ответ
	response := MultiplierResponse{
		Result: multiplier,
	}

	// Кодируем в JSON и отправляем
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Ошибка кодирования JSON", http.StatusInternalServerError)
		return
	}
}
