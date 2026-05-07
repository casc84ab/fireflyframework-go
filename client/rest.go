package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/fireflyframework/fireflyframework-go/kernel"
)

// RESTBuilder fluently configures a [RESTClient].
type RESTBuilder struct {
	baseURL    string
	headers    http.Header
	timeout    time.Duration
	httpClient *http.Client
	retryMax   int
}

// NewREST returns a builder primed for the given baseURL.
func NewREST(baseURL string) *RESTBuilder {
	return &RESTBuilder{
		baseURL:  strings.TrimRight(baseURL, "/"),
		headers:  http.Header{},
		timeout:  10 * time.Second,
		retryMax: 3,
	}
}

// WithHeader sets a default request header.
func (b *RESTBuilder) WithHeader(k, v string) *RESTBuilder { b.headers.Set(k, v); return b }

// WithTimeout overrides the per-request timeout.
func (b *RESTBuilder) WithTimeout(d time.Duration) *RESTBuilder { b.timeout = d; return b }

// WithHTTPClient injects a custom *http.Client.
func (b *RESTBuilder) WithHTTPClient(c *http.Client) *RESTBuilder { b.httpClient = c; return b }

// WithRetries overrides the default retry attempt count (3).
func (b *RESTBuilder) WithRetries(n int) *RESTBuilder { b.retryMax = n; return b }

// Build finalises the client.
func (b *RESTBuilder) Build() *RESTClient {
	hc := b.httpClient
	if hc == nil {
		hc = &http.Client{Timeout: b.timeout}
	}
	return &RESTClient{base: b.baseURL, headers: b.headers, hc: hc, retryMax: b.retryMax}
}

// RESTClient is a JSON-over-HTTP client built by [RESTBuilder].
type RESTClient struct {
	base     string
	headers  http.Header
	hc       *http.Client
	retryMax int
}

// Do sends a request, JSON-encoding body and decoding into out.
// Non-2xx responses are returned as a *kernel.FireflyError carrying the
// response status and the application/problem+json body when present.
func (c *RESTClient) Do(ctx context.Context, method, path string, body, out any) error {
	url := c.base + path
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(buf)
	}

	var lastErr error
	for attempt := 0; attempt < c.retryMax; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, method, url, reader)
		if err != nil {
			return err
		}
		for k, vs := range c.headers {
			for _, v := range vs {
				req.Header.Add(k, v)
			}
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Accept", "application/json")
		if id, ok := kernel.CorrelationIDFrom(ctx); ok {
			req.Header.Set(kernel.HeaderCorrelationID, id)
		}

		resp, err := c.hc.Do(req)
		if err != nil {
			lastErr = err
			if !isRetryable(err) {
				return err
			}
			time.Sleep(backoff(attempt))
			continue
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if out != nil && len(raw) > 0 {
				return json.Unmarshal(raw, out)
			}
			return nil
		}
		// Decode RFC 7807 if available, otherwise wrap raw body.
		ferr := &kernel.FireflyError{Status: resp.StatusCode, Title: http.StatusText(resp.StatusCode), Detail: string(raw)}
		if strings.HasPrefix(resp.Header.Get("Content-Type"), kernel.ProblemContentType) {
			var pd kernel.ProblemDetail
			if json.Unmarshal(raw, &pd) == nil {
				ferr.Code = pd.Type
				ferr.Title = pd.Title
				ferr.Status = pd.Status
				ferr.Detail = pd.Detail
				ferr.Fields = pd.Extensions
			}
		}
		if isRetryableStatus(resp.StatusCode) && attempt < c.retryMax-1 {
			lastErr = ferr
			time.Sleep(backoff(attempt))
			continue
		}
		return ferr
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("client: exhausted %d attempts", c.retryMax)
	}
	return lastErr
}

func isRetryable(_ error) bool { return true } // network errors retry
func isRetryableStatus(code int) bool {
	return code == 429 || code >= 500
}
func backoff(attempt int) time.Duration {
	d := time.Duration(100<<attempt) * time.Millisecond
	if d > 2*time.Second {
		d = 2 * time.Second
	}
	return d
}
