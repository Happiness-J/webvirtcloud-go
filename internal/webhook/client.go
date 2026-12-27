package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/store"
)

const (
	maxDeliveryAttempts = 3
)

// Event is the stable operations payload sent to an external receiver.
type Event struct {
	Action   string         `json:"action"`
	Actor    string         `json:"actor,omitempty"`
	HostID   string         `json:"host_id,omitempty"`
	VM       string         `json:"vm,omitempty"`
	JobID    string         `json:"job_id,omitempty"`
	Detail   map[string]any `json:"detail,omitempty"`
	Occurred time.Time      `json:"occurred"`
}

// Recorder persists delivery attempts. A nil recorder keeps the previous
// log-only behavior so tests and unconfigured stores still post events.
type Recorder interface {
	InsertWebhookDelivery(ctx context.Context, item store.WebhookDelivery) error
	UpdateWebhookDelivery(ctx context.Context, item store.WebhookDelivery) error
	ClaimDueWebhookDeliveries(ctx context.Context, now time.Time, limit int) ([]store.WebhookDelivery, error)
}

// Client posts operational events. A nil or unconfigured client is a no-op.
type Client struct {
	url      string
	token    string
	secret   string
	client   *http.Client
	log      *slog.Logger
	now      func() time.Time
	records  Recorder
	mu       sync.Mutex
	payloads map[string][]byte
	pending  map[string]store.WebhookDelivery
	signed   map[string]time.Time
}

func New(url, token string, timeout time.Duration, log *slog.Logger) *Client {
	return NewWithSecret(url, token, "", timeout, log)
}

func NewWithSecret(url, token, secret string, timeout time.Duration, log *slog.Logger) *Client {
	return NewWithStore(url, token, secret, timeout, log, nil)
}

func NewWithStore(url, token, secret string, timeout time.Duration, log *slog.Logger, records Recorder) *Client {
	if strings.TrimSpace(url) == "" {
		return nil
	}
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	if log == nil {
		log = slog.Default()
	}
	return &Client{
		url: url, token: token, secret: secret,
		client: &http.Client{Timeout: timeout}, log: log, now: time.Now,
		records: records, payloads: map[string][]byte{}, pending: map[string]store.WebhookDelivery{}, signed: map[string]time.Time{},
	}
}

// Send delivers one event without blocking the caller. Delivery failures are
// logged because the panel action itself has already been accepted.
func (c *Client) Enabled() bool { return c != nil && c.url != "" }

func (c *Client) Signed() bool { return c != nil && c.secret != "" }

func (c *Client) Send(event Event) {
	if c == nil || c.url == "" {
		return
	}
	if event.Occurred.IsZero() {
		event.Occurred = c.now().UTC()
	}
	go c.deliver(event)
}

// Run resumes deliveries that were still pending when the process stopped.
// A pending row whose body is no longer in memory is abandoned: the body is
// never stored, so it cannot be posted again after a restart.
func (c *Client) Run(ctx context.Context) {
	if c == nil || c.records == nil {
		return
	}
	c.recover(ctx)
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.pump(ctx)
		}
	}
}

func (c *Client) pump(ctx context.Context) {
	if c.records == nil {
		return
	}
	c.recover(ctx)
	for _, item := range c.dueInMemory() {
		c.retryOne(ctx, item)
	}
}

func (c *Client) dueInMemory() []store.WebhookDelivery {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.pending) == 0 {
		return nil
	}
	now := c.now()
	var due []store.WebhookDelivery
	for id, item := range c.pending {
		if item.NextAttemptAt.After(now) {
			continue
		}
		item.ID = id
		due = append(due, item)
		delete(c.pending, id)
	}
	return due
}

func (c *Client) deliver(event Event) {
	body, err := json.Marshal(event)
	if err != nil {
		c.log.Warn("encode webhook", "action", event.Action, "error", err)
		return
	}
	recordID := ""
	if c.records != nil {
		recordID = id.New("whd")
		c.remember(recordID, body)
		c.mu.Lock()
		c.signed[recordID] = event.Occurred
		c.mu.Unlock()
	}
	// Record the row only after this attempt returns. A pending row inserted
	// before the POST lets Run claim it immediately, skip it because the body
	// is still in memory, and leave it due forever.
	c.attempt(recordID, event.Action, body, event.Occurred)
}

func (c *Client) attempt(recordID, action string, body []byte, signedAt time.Time) {
	attempts := 1
	status, err := c.postOnce(body, signedAt)
	if recordID != "" && c.records != nil {
		sum := sha256.Sum256(body)
		if insertErr := c.records.InsertWebhookDelivery(context.Background(), store.WebhookDelivery{
			ID: recordID, Action: action, TargetHost: targetHost(c.url),
			PayloadSHA256: hex.EncodeToString(sum[:]), Status: "pending", OccurredAt: signedAt,
		}); insertErr != nil {
			c.log.Warn("record webhook", "action", action, "error", insertErr)
			c.forget(recordID)
			recordID = ""
		}
	}
	if err == nil && status >= 200 && status < 300 {
		c.finish(recordID, body, "delivered", status, "", attempts)
		return
	}
	class := classify(status, err)
	if !retryable(status, err) || attempts >= maxDeliveryAttempts || c.records == nil || recordID == "" {
		c.finish(recordID, body, terminalStatus(status, err, attempts), status, class, attempts)
		c.logOutcome(action, status, err)
		return
	}
	c.schedule(recordID, action, attempts, status, class, retryDelay(attempts))
	c.logOutcome(action, status, err)
}

func (c *Client) recover(ctx context.Context) {
	if c.records == nil {
		return
	}
	due, err := c.records.ClaimDueWebhookDeliveries(ctx, c.now(), 20)
	if err != nil {
		c.log.Warn("claim webhook retries", "error", err)
		return
	}
	for _, item := range due {
		// A body still in memory is owned by the in-process retry queue.
		// After a restart the body is gone, so the pending row is abandoned
		// instead of being posted without its original payload.
		if _, ok := c.payload(item.ID); ok {
			continue
		}
		c.abandon(item, "abandoned")
	}
}

func (c *Client) retryOne(ctx context.Context, item store.WebhookDelivery) {
	if ctx.Err() != nil {
		return
	}
	body, ok := c.payload(item.ID)
	if !ok {
		c.abandon(item, "abandoned")
		return
	}
	status, postErr := c.postOnce(body, c.signedAt(item.ID))
	attempts := item.Attempts + 1
	if postErr == nil && status >= 200 && status < 300 {
		c.finish(item.ID, body, "delivered", status, "", attempts)
		return
	}
	class := classify(status, postErr)
	if !retryable(status, postErr) || attempts >= maxDeliveryAttempts {
		c.finish(item.ID, body, terminalStatus(status, postErr, attempts), status, class, attempts)
		c.logOutcome(item.Action, status, postErr)
		return
	}
	c.schedule(item.ID, item.Action, attempts, status, class, retryDelay(attempts))
	c.logOutcome(item.Action, status, postErr)
}

func (c *Client) schedule(id, action string, attempts, status int, class string, delay time.Duration) {
	if id == "" {
		return
	}
	next := c.now().Add(delay)
	item := store.WebhookDelivery{
		ID: id, Action: action, Status: "pending", StatusCode: status, ErrorClass: class,
		Attempts: attempts, NextAttemptAt: next,
	}
	c.mu.Lock()
	c.pending[id] = item
	c.mu.Unlock()
	if c.records == nil {
		return
	}
	if err := c.records.UpdateWebhookDelivery(context.Background(), item); err != nil {
		c.log.Warn("schedule webhook retry", "error", err)
	}
}

func (c *Client) finish(id string, body []byte, status string, code int, class string, attempts int) {
	if body != nil {
		c.forget(id)
	}
	if id != "" {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}
	if c.records == nil || id == "" {
		return
	}
	if err := c.records.UpdateWebhookDelivery(context.Background(), store.WebhookDelivery{
		ID: id, Status: status, StatusCode: code, ErrorClass: class,
		Attempts: attempts, NextAttemptAt: c.now(),
	}); err != nil {
		c.log.Warn("update webhook delivery", "status", status, "error", err)
	}
}

func (c *Client) abandon(item store.WebhookDelivery, class string) {
	c.log.Warn("webhook abandoned", "action", item.Action, "attempts", item.Attempts, "reason", class)
	if err := c.records.UpdateWebhookDelivery(context.Background(), store.WebhookDelivery{
		ID: item.ID, Status: "abandoned", StatusCode: item.StatusCode, ErrorClass: class,
		Attempts: item.Attempts, NextAttemptAt: c.now(),
	}); err != nil {
		c.log.Warn("abandon webhook delivery", "error", err)
	}
}

func (c *Client) logOutcome(action string, status int, err error) {
	if err != nil {
		// Transport errors include the request URL. A receiver that puts a
		// token in the query string must not have that value written to logs.
		c.log.Warn("send webhook", "action", action, "error", classify(status, err))
		return
	}
	c.log.Warn("webhook rejected", "action", action, "status", status)
}

func (c *Client) postOnce(body []byte, signedAt time.Time) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.client.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "webvirtcloud-go")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.secret != "" {
		// Each attempt gets a fresh timestamp so a delayed retry still signs
		// the body the receiver sees now.
		if signedAt.IsZero() {
			signedAt = c.now()
		}
		timestamp := strconv.FormatInt(signedAt.Unix(), 10)
		mac := hmac.New(sha256.New, []byte(c.secret))
		_, _ = mac.Write([]byte(timestamp))
		_, _ = mac.Write([]byte("."))
		_, _ = mac.Write(body)
		req.Header.Set("X-WVC-Timestamp", timestamp)
		req.Header.Set("X-WVC-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
	res, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	return res.StatusCode, nil
}

func (c *Client) remember(id string, body []byte) {
	if id == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.payloads[id] = append([]byte(nil), body...)
}

func (c *Client) payload(id string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	body, ok := c.payloads[id]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), body...), true
}

func (c *Client) signedAt(id string) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	signedAt := c.signed[id]
	if signedAt.IsZero() {
		return c.now()
	}
	return signedAt
}

func (c *Client) forget(id string) {
	if id == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.payloads, id)
	delete(c.signed, id)
}

func terminalStatus(status int, err error, attempts int) string {
	// A retryable response, including 429, stays pending until the attempt
	// budget is spent. OpenAPI calls that exhausted delivery failed. rejected
	// is only a client response that was never eligible for another try.
	if retryable(status, err) || attempts > 1 {
		return "failed"
	}
	if err == nil && status >= 400 && status < 500 {
		return "rejected"
	}
	return "failed"
}

func retryDelay(attempt int) time.Duration {
	if attempt <= 1 {
		return time.Second
	}
	return 5 * time.Second
}

func retryable(status int, err error) bool {
	if err != nil {
		return true
	}
	return status >= 500 || status == http.StatusTooManyRequests
}

func classify(status int, err error) string {
	if err == nil {
		if status >= 500 {
			return "http_5xx"
		}
		if status >= 400 {
			return "http_4xx"
		}
		if status >= 200 && status < 300 {
			return ""
		}
		return "http_status"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "timeout"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	return "network"
}

func targetHost(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return parsed.Hostname()
}
