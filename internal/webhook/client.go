package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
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

// Client posts operational events. A nil or unconfigured client is a no-op.
type Client struct {
	url    string
	token  string
	secret string
	client *http.Client
	log    *slog.Logger
	now    func() time.Time
}

func New(url, token string, timeout time.Duration, log *slog.Logger) *Client {
	return NewWithSecret(url, token, "", timeout, log)
}

func NewWithSecret(url, token, secret string, timeout time.Duration, log *slog.Logger) *Client {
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

func (c *Client) deliver(event Event) {
	body, err := json.Marshal(event)
	if err != nil {
		c.log.Warn("encode webhook", "action", event.Action, "error", err)
		return
	}
	status, err := c.postOnce(body, event.Occurred)
	if err != nil {
		c.log.Warn("send webhook", "action", event.Action, "error", err)
		return
	}
	if status < 200 || status >= 300 {
		c.log.Warn("webhook rejected", "action", event.Action, "status", status)
	}
}

func (c *Client) postOnce(body []byte, occurred time.Time) (int, error) {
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
		timestamp := strconv.FormatInt(occurred.Unix(), 10)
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
