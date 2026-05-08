package callbackscore

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	cbi "github.com/fireflyframework/fireflyframework-go/callbacks/interfaces"
)

// Config tunes [Dispatcher].
type Config struct {
	HTTPClient   *http.Client
	MaxAttempts  int
	InitialDelay time.Duration
	Now          func() time.Time
}

// Default returns a 3-attempt config with a 200 ms initial delay.
func Default() Config {
	return Config{HTTPClient: &http.Client{Timeout: 10 * time.Second}, MaxAttempts: 3, InitialDelay: 200 * time.Millisecond, Now: time.Now}
}

// Dispatcher is the canonical [cbi.Dispatcher] implementation.
type Dispatcher struct {
	store cbi.Store
	cfg   Config
}

// NewDispatcher returns a Dispatcher using store + cfg. Any field on
// cfg left zero is filled from [Default].
func NewDispatcher(store cbi.Store, cfg Config) *Dispatcher {
	def := Default()
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = def.HTTPClient
	}
	if cfg.MaxAttempts == 0 {
		cfg.MaxAttempts = def.MaxAttempts
	}
	if cfg.InitialDelay == 0 {
		cfg.InitialDelay = def.InitialDelay
	}
	if cfg.Now == nil {
		cfg.Now = def.Now
	}
	return &Dispatcher{store: store, cfg: cfg}
}

// Dispatch implements [cbi.Dispatcher]. The event is delivered to every
// active target whose EventTypes match (empty = match-all). Each
// delivery records an Attempt audit entry.
func (d *Dispatcher) Dispatch(ctx context.Context, ev cbi.CallbackEvent) error {
	targets, err := d.store.ListTargets(ctx)
	if err != nil {
		return err
	}
	for _, t := range targets {
		if !t.Active || !matchesType(t, ev.Type) {
			continue
		}
		if err := d.deliver(ctx, t, ev); err != nil {
			// Best-effort: record and continue with the next target.
			continue
		}
	}
	return nil
}

func matchesType(t cbi.Target, eventType string) bool {
	if len(t.EventTypes) == 0 {
		return true
	}
	for _, et := range t.EventTypes {
		if et == eventType {
			return true
		}
	}
	return false
}

func (d *Dispatcher) deliver(ctx context.Context, t cbi.Target, ev cbi.CallbackEvent) error {
	delay := d.cfg.InitialDelay
	for attempt := 1; attempt <= d.cfg.MaxAttempts; attempt++ {
		started := d.cfg.Now()
		status, body, err := d.send(ctx, t, ev)
		finished := d.cfg.Now()
		_ = d.store.RecordAttempt(ctx, cbi.Attempt{
			ID:         newID(),
			EventID:    ev.ID,
			TargetID:   t.ID,
			Status:     status,
			Body:       body,
			Error:      errString(err),
			Attempt:    attempt,
			StartedAt:  started,
			FinishedAt: finished,
		})
		if err == nil && status >= 200 && status < 300 {
			return nil
		}
		if attempt == d.cfg.MaxAttempts {
			return fmt.Errorf("callback delivery failed: status=%d err=%v", status, err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			delay *= 2
		}
	}
	return nil
}

func (d *Dispatcher) send(ctx context.Context, t cbi.Target, ev cbi.CallbackEvent) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.URL, bytes.NewReader(ev.Payload))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Firefly-Event", ev.Type)
	req.Header.Set("X-Firefly-Event-Id", ev.ID)
	req.Header.Set("X-Firefly-Timestamp", strconv.FormatInt(d.cfg.Now().Unix(), 10))
	if ev.CorrelationID != "" {
		req.Header.Set("X-Correlation-Id", ev.CorrelationID)
	}
	for k, v := range t.Headers {
		req.Header.Set(k, v)
	}
	if t.Secret != "" {
		req.Header.Set("X-Firefly-Signature", sign([]byte(t.Secret), ev.Payload))
	}

	resp, err := d.cfg.HTTPClient.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body), nil
}

func sign(secret, payload []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func newID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
