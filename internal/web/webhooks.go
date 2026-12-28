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
	status := r.URL.Query().Get("status")
	if !webhookStatusKnown(status) {
		status = ""
	}
	shown := filterWebhookDeliveries(items, status)
	s.render(w, r, "webhooks", pageData{Title: "Webhook", Nav: "webhooks", Data: map[string]any{
		"Deliveries": shown,
		"Counts":     webhookStatusCounts(items),
		"Status":     status,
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
		return "本进程待重试"
	case "delivered":
		return "已送达"
	case "rejected":
		return "已拒绝"
	case "failed":
		return "重试失败"
	case "abandoned":
		return "重启未补发"
	default:
		return status
	}
}

func webhookStatusNote(status string) string {
	switch status {
	case "pending":
		return "原文还在本进程内存，到点会再投；进程退出后不会补发。"
	case "abandoned":
		return "重启时原文已不在内存。原始载荷和密钥都不落盘，所以不会补发。请重新触发原事件。"
	case "failed":
		return "已投满次数仍未成功，不会再自动投递。"
	case "rejected":
		return "接收方返回 4xx，不会重试。"
	case "delivered":
		return "接收方已接受。"
	default:
		return ""
	}
}

func webhookStatusKnown(status string) bool {
	switch status {
	case "", "pending", "delivered", "rejected", "failed", "abandoned":
		return true
	default:
		return false
	}
}

func filterWebhookDeliveries(items []store.WebhookDelivery, status string) []store.WebhookDelivery {
	if status == "" {
		return items
	}
	out := make([]store.WebhookDelivery, 0, len(items))
	for _, item := range items {
		if item.Status == status {
			out = append(out, item)
		}
	}
	return out
}

type webhookStatusCount struct {
	Status string
	Label  string
	Count  int
}

func webhookStatusCounts(items []store.WebhookDelivery) []webhookStatusCount {
	order := []string{"pending", "delivered", "rejected", "failed", "abandoned"}
	counts := map[string]int{}
	for _, item := range items {
		counts[item.Status]++
	}
	out := make([]webhookStatusCount, 0, len(order))
	for _, status := range order {
		out = append(out, webhookStatusCount{Status: status, Label: webhookStatusName(status), Count: counts[status]})
	}
	return out
}
