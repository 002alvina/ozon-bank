package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"alvina-test-ozon/internal/service/shortener"
	"alvina-test-ozon/internal/storage"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *shortener.Service
	baseURL string
}

type CreateLinkRequest struct {
	URL string `json:"url" example:"https://example.com/some-path"`
}

type CreateLinkResponse struct {
	Code     string `json:"code" example:"aB3dE5fG7_"`
	ShortURL string `json:"short_url" example:"http://localhost:8080/api/v1/links/aB3dE5fG7_"`
}

type GetLinkResponse struct {
	URL string `json:"url" example:"https://example.com/some-path"`
}

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func NewHandler(service *shortener.Service, baseURL string) *Handler {
	return &Handler{
		service: service,
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

// CreateShortLink godoc
// @Summary Создает короткую ссылку
// @Description Сохраняет оригинальный URL в хранилище и возвращает коротку ссылку
// @Tags links
// @Accept json
// @Produce json
// @Param request body CreateLinkRequest true "Original URL"
// @Success 201 {object} CreateLinkResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/links [post]
func (h *Handler) CreateShortLink(w http.ResponseWriter, r *http.Request) {
	var request CreateLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "Неправильное тело запроса")
		return
	}

	if strings.TrimSpace(request.URL) == "" {
		writeError(w, http.StatusBadRequest, "Требуется URL")
		return
	}

	shortCode, err := h.service.CreateShort(r.Context(), request.URL)
	if err != nil {
		switch {
		case errors.Is(err, shortener.ErrInvalidURL):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, shortener.ErrGenerationAttemptsExceeded):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "Ошибка в создании ")
		}
		return
	}

	response := CreateLinkResponse{
		Code:     shortCode,
		ShortURL: fmt.Sprintf("%s/api/v1/links/%s", h.baseURL, shortCode),
	}

	writeJSON(w, http.StatusCreated, response)
}

// GetOriginalLink godoc
// @Summary Получает оригинальную ссылку по коду
// @Tags links
// @Accept json
// @Produce json
// @Param code path string true "Short code"
// @Success 200 {object} GetLinkResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/links/{code} [get]
func (h *Handler) GetOriginalLink(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "code")
	originalURL, err := h.service.Resolve(r.Context(), shortCode)
	if err != nil {
		switch {
		case errors.Is(err, shortener.ErrInvalidShortCode):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, storage.ErrNotFound):
			writeError(w, http.StatusNotFound, "Хеш не найден")
		default:
			writeError(w, http.StatusInternalServerError, "Ошибка в получении хеша")
		}
		return
	}

	writeJSON(w, http.StatusOK, GetLinkResponse{URL: originalURL})
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, ErrorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, "Не удалось кодировать запрос", http.StatusInternalServerError)
	}
}
