package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// WebhookDelivery is one outbound operations notification. Payload is never
// stored; PayloadSHA256 is only a digest of the JSON body.
type WebhookDelivery struct {
	ID            string
	Action        string
	TargetHost    string
	PayloadSHA256 string
	Status        string
	StatusCode    int
	ErrorClass    string
	Attempts      int
	OccurredAt    time.Time
	NextAttemptAt time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

const webhookDeliveryColumns = `id, action, target_host, payload_sha256, status, status_code, error_class, attempts, occurred_at, next_attempt_at, created_at, updated_at`

func (s *Store) InsertWebhookDelivery(ctx context.Context, item WebhookDelivery) error {
	if item.Status == "" {
		item.Status = "pending"
	}
	if item.NextAttemptAt.IsZero() {
		item.NextAttemptAt = time.Now()
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO webhook_deliveries(
		id, action, target_host, payload_sha256, status, status_code, error_class, attempts, occurred_at, next_attempt_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		item.ID, item.Action, item.TargetHost, item.PayloadSHA256, item.Status, item.StatusCode, item.ErrorClass, item.Attempts, item.OccurredAt, item.NextAttemptAt)
	return err
}

func (s *Store) UpdateWebhookDelivery(ctx context.Context, item WebhookDelivery) error {
	tag, err := s.pool.Exec(ctx, `UPDATE webhook_deliveries
		SET status=$2, status_code=$3, error_class=$4, attempts=$5, next_attempt_at=$6, updated_at=now()
		WHERE id=$1`,
		item.ID, item.Status, item.StatusCode, item.ErrorClass, item.Attempts, item.NextAttemptAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("webhook delivery %s not found", item.ID)
	}
	return nil
}

func (s *Store) ListWebhookDeliveries(ctx context.Context, limit int) ([]WebhookDelivery, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `SELECT `+webhookDeliveryColumns+`
		FROM webhook_deliveries ORDER BY created_at DESC, id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanWebhookDeliveries(rows)
}

// ClaimDueWebhookDeliveries returns pending rows whose next attempt is due.
// The caller retries them; rows stay pending until the attempt is recorded.
func (s *Store) ClaimDueWebhookDeliveries(ctx context.Context, now time.Time, limit int) ([]WebhookDelivery, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `SELECT `+webhookDeliveryColumns+`
		FROM webhook_deliveries
		WHERE status='pending' AND next_attempt_at <= $1
		ORDER BY next_attempt_at, id
		LIMIT $2`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanWebhookDeliveries(rows)
}

func (s *Store) GetWebhookDelivery(ctx context.Context, id string) (WebhookDelivery, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+webhookDeliveryColumns+` FROM webhook_deliveries WHERE id=$1`, id)
	item, err := scanWebhookDelivery(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return WebhookDelivery{}, err
	}
	return item, err
}

func (s *Store) PurgeOldWebhookDeliveries(ctx context.Context, before time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM webhook_deliveries WHERE status <> 'pending' AND updated_at < $1`, before)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func scanWebhookDeliveries(rows pgx.Rows) ([]WebhookDelivery, error) {
	var items []WebhookDelivery
	for rows.Next() {
		item, err := scanWebhookDelivery(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanWebhookDelivery(row rowScanner) (WebhookDelivery, error) {
	var item WebhookDelivery
	err := row.Scan(&item.ID, &item.Action, &item.TargetHost, &item.PayloadSHA256, &item.Status, &item.StatusCode, &item.ErrorClass, &item.Attempts, &item.OccurredAt, &item.NextAttemptAt, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}
