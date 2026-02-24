package handlers

import (
	"awesomeProject/internal/domain"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type SaveRequest struct {
	OriginalURL string `json:"original_url"`
	Alias       string `json:"alias"`
}

type SaveResponse struct {
	Alias string `json:"short_url"`
	Error string `json:"error,omitempty"`
}

type RedirectRequest struct {
	Alias string `json:"alias"`
}

type URLService interface {
	SaveUrl(ctx context.Context, originalURL string, alias string) error
	Redirect(ctx context.Context, alias string) (string, error)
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

	var req SaveRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	res := SaveResponse{}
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

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	alias := chi.URLParam(r, "alias")
	if alias == "" {
		h.logger.Info("alias is empty")
		http.Error(w, "alias required", http.StatusBadRequest)
		return
	}

	originalURL, err := h.service.Redirect(r.Context(), alias)
	if err != nil {
		h.logger.Error("failed to get url", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if originalURL == "" {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}
