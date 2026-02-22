package handlers

import (
	"awesomeProject/internal/domain"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
)

type Request struct {
	OriginalURL string `json:"original_url"`
	Alias       string `json:"alias"`
}

type Response struct {
	Alias string `json:"short_url"`
	Error string `json:"error,omitempty"`
}

type URLService interface {
	SaveUrl(ctx context.Context, originalURL string, alias string) error
}

type Handler struct {
	service *domain.URLService
	logger  *slog.Logger
}

func NewHandler(service *domain.URLService, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) SaveUrl(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	res := Response{}
	if err := h.service.SaveURL(r.Context(), req.OriginalURL, req.Alias); err != nil {
		res.Error = "failed to save url"
		h.logger.Error(err.Error(), slog.String("url", req.OriginalURL), slog.String("alias", req.Alias))
	} else {
		//todo статусы
		res.Alias = req.Alias
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
