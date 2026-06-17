package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/benderrr/digimart/internal/service"
)

type WebhookHandler struct {
	webhookService *service.WebhookService
	logger         *log.Logger
}

func NewWebhookHandler(webhookService *service.WebhookService, logger *log.Logger) *WebhookHandler {
	return &WebhookHandler{
		webhookService: webhookService,
		logger:         logger,
	}
}

func (h *WebhookHandler) HandleProcessPending(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		var err error
		limit, err = strconv.Atoi(limitStr)
		if err != nil {
			http.Error(w, "Invalid limit parameter", http.StatusBadRequest)
			return
		}
	}

	ctx := r.Context()
	err := h.webhookService.ProcessPending(ctx, limit)
	if err != nil {
		h.logger.Printf("Failed to process pending webhooks: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Pending webhooks processed",
	})
}

func (h *WebhookHandler) HandleProcessRetry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		var err error
		limit, err = strconv.Atoi(limitStr)
		if err != nil {
			http.Error(w, "Invalid limit parameter", http.StatusBadRequest)
			return
		}
	}

	ctx := r.Context()
	err := h.webhookService.ProcessRetry(ctx, limit)
	if err != nil {
		h.logger.Printf("Failed to process retry webhooks: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Retry webhooks processed",
	})
}
