package web

import (
	"net/http"

	"webvirtcloud-go/internal/store"
)

func (s *Server) webhookPage(w http.ResponseWriter, r *http.Request) {
	items, err := s.db.ListWebhookDeliveries(r.Context(), 50)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "webhooks", pageData{Title: "Webhook", Nav: "audit", Data: map[string]any{
		"Deliveries": items,
		"Enabled":    s.hooks != nil && s.hooks.Enabled(),
		"Signed":     s.hooks != nil && s.hooks.Signed(),
	}})
}

func (s *Server) webhookAPI(w http.ResponseWriter, r *http.Request) {
	items, err := s.db.ListWebhookDeliveries(r.Context(), 50)
	if err != nil {
		s.logRequestError(r, "list webhook deliveries", err)
		writeAPIError(w, r, http.StatusInternalServerError, "internal_error", "Could not list webhook deliveries")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deliveries": webhookViews(items)})
}

type webhookView struct {
	ID            string `json:"id"`
	Action        string `json:"action"`
	TargetHost    string `json:"target_host"`
	PayloadSHA256 string `json:"payload_sha256"`
	Status        string `json:"status"`
	StatusCode    int    `json:"status_code"`
	ErrorClass    string `json:"error_class"`
	Attempts      int    `json:"attempts"`
	OccurredAt    string `json:"occurred_at"`
	UpdatedAt     string `json:"updated_at"`
}

func webhookViews(items []store.WebhookDelivery) []webhookView {
	out := make([]webhookView, 0, len(items))
	for _, item := range items {
		out = append(out, webhookView{
			ID: item.ID, Action: item.Action, TargetHost: item.TargetHost, PayloadSHA256: item.PayloadSHA256,
			Status: item.Status, StatusCode: item.StatusCode, ErrorClass: item.ErrorClass, Attempts: item.Attempts,
			OccurredAt: item.OccurredAt.UTC().Format("2006-01-02T15:04:05Z"),
			UpdatedAt:  item.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}
	return out
}

func webhookStatusName(status string) string {
	switch status {
	case "pending":
		return "待重试"
	case "delivered":
		return "已送达"
	case "rejected":
		return "已拒绝"
	case "failed":
		return "已放弃"
	case "abandoned":
		return "重启放弃"
	default:
		return status
	}
}
