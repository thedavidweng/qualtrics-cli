package qualtrics

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/thedavidweng/qualtrics-cli/internal/errors"
	"github.com/thedavidweng/qualtrics-cli/internal/version"
)

const (
	maxRetries       = 3
	maxRetryWait     = 10 * time.Second
	maxResponseBody  = 10 << 20
	maxPooledBodyBuf = 256 << 10
)

type Client struct {
	BaseURL   string
	Token     string
	UserAgent string
	HTTP      *http.Client

	baseURL  string
	basePath string
}

func NewClient(baseURL, token string, timeout time.Duration) *Client {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 8,
	}
	trimmed := strings.TrimRight(baseURL, "/")
	return &Client{
		BaseURL:   trimmed,
		Token:     token,
		UserAgent: "qualtrics-cli/" + version.GetVersion(),
		HTTP: &http.Client{
			Transport: transport,
			Timeout:   timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		baseURL:  trimmed,
		basePath: parseBasePath(trimmed),
	}
}

func parseBasePath(rawurl string) string {
	u, err := url.Parse(rawurl)
	if err != nil {
		return ""
	}
	return u.EscapedPath()
}

func (c *Client) escapedBasePath() string {
	if c.baseURL == c.BaseURL {
		return c.basePath
	}
	return parseBasePath(c.BaseURL)
}

type apiErrorPayload struct {
	Meta struct {
		HTTPStatus string `json:"httpStatus"`
		RequestID  string `json:"requestId"`
		Error      struct {
			ErrorCode    string `json:"errorCode"`
			ErrorMessage string `json:"errorMessage"`
			RetryAfter   string `json:"retryAfter"`
		} `json:"error"`
		Notice string `json:"notice"`
	} `json:"meta"`
}

func (c *Client) Do(ctx context.Context, method, path string, body, result any) error {
	var payload []byte
	if body != nil {
		if raw, ok := body.(json.RawMessage); ok {
			switch {
			case raw == nil:
				payload = []byte("null")
			case !json.Valid(raw):
				return errors.New(errors.InternalError, "failed to encode request body", errors.CatInternal, false, fmt.Errorf("invalid JSON raw message"))
			default:
				payload = raw
			}
		} else {
			var err error
			payload, err = json.Marshal(body)
			if err != nil {
				return errors.New(errors.InternalError, "failed to encode request body", errors.CatInternal, false, err)
			}
		}
	}

	attempts := maxRetries + 1
	if method == http.MethodPost {
		attempts = 1
	}

	return c.doWithRetry(ctx, attempts, func() (*http.Request, error) {
		return c.newRequest(ctx, method, path, payload)
	}, func(resp *http.Response) error {
		return decodeSuccess(resp, result)
	})
}

func (c *Client) get(ctx context.Context, path string, result any) error {
	return c.Do(ctx, http.MethodGet, path, nil, result)
}

func (c *Client) post(ctx context.Context, path string, body, result any) error {
	return c.Do(ctx, http.MethodPost, path, body, result)
}

func (c *Client) put(ctx context.Context, path string, body any) error {
	return c.Do(ctx, http.MethodPut, path, body, nil)
}

func (c *Client) delete(ctx context.Context, path string) error {
	return c.Do(ctx, http.MethodDelete, path, nil, nil)
}

// doWithRetry runs the shared retry/backoff/Retry-After loop used by both
// JSON API calls and streaming downloads. build creates a fresh request per
// attempt; onSuccess consumes the response body of a 2xx response.
func (c *Client) doWithRetry(ctx context.Context, attempts int, build func() (*http.Request, error), onSuccess func(*http.Response) error) error {
	var lastErr error
	sleptRetryAfter := false
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			if !sleptRetryAfter {
				if err := sleepCtx(ctx, backoff(attempt, nil)); err != nil {
					return err
				}
			}
			sleptRetryAfter = false
		}

		req, err := build()
		if err != nil {
			return err
		}

		resp, err := c.HTTP.Do(req)
		if err != nil {
			lastErr = errors.New(errors.NetworkUnreachable, "request to Qualtrics failed", errors.CatNetwork, true, err)
			continue
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			err := onSuccess(resp)
			_ = resp.Body.Close()
			if err == nil {
				return nil
			}
			if qerr, ok := err.(*errors.Error); ok && qerr.Retryable {
				lastErr = qerr
				continue
			}
			return err
		}

		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = errors.New(errors.NetworkUnreachable, "failed to read response", errors.CatNetwork, true, readErr)
			continue
		}

		apiErr, retryAfter := mapStatus(resp.StatusCode, raw)
		if !apiErr.Retryable {
			return apiErr
		}
		lastErr = apiErr
		if retryAfter == 0 {
			retryAfter = parseRetryAfterValue(resp.Header.Get("Retry-After"))
		}
		if retryAfter > 0 {
			if err := sleepCtx(ctx, retryAfter); err != nil {
				return err
			}
			sleptRetryAfter = true
		}
	}
	return lastErr
}

func (c *Client) newRequest(ctx context.Context, method, path string, payload []byte) (*http.Request, error) {
	requestURL := c.BaseURL + path
	var reader io.Reader
	if payload != nil {
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, requestURL, reader)
	if err != nil {
		return nil, errors.New(errors.InternalError, "failed to build request", errors.CatInternal, false, err)
	}
	c.setAuthHeaders(req)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

func (c *Client) setAuthHeaders(req *http.Request) {
	req.Header.Set("X-API-TOKEN", c.Token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
}

// decodeSuccess reads the response body once (capped at exactly
// maxResponseBody bytes), locates the envelope's result value with a
// zero-copy structural scan, and unmarshals that subslice directly into the
// caller's target — no intermediate full-envelope or result copies.
var bodyBufPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func getBodyBuf() *bytes.Buffer {
	if b, ok := bodyBufPool.Get().(*bytes.Buffer); ok {
		return b
	}
	return &bytes.Buffer{}
}

func decodeSuccess(resp *http.Response, result any) error {
	if result == nil {
		n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, maxResponseBody+1))
		if err != nil {
			return errors.New(errors.NetworkUnreachable, "failed to read response", errors.CatNetwork, true, err)
		}
		if n > maxResponseBody {
			return errors.New(errors.APISchemaChanged, "Qualtrics response exceeded the 10 MiB cap", errors.CatAPI, false, nil)
		}
		return nil
	}
	buf := getBodyBuf()
	buf.Reset()
	defer func() {
		if buf.Cap() <= maxPooledBodyBuf {
			bodyBufPool.Put(buf)
		}
	}()
	if resp.ContentLength > 0 && resp.ContentLength <= maxResponseBody {
		buf.Grow(int(resp.ContentLength) + 1)
	}
	if _, err := io.Copy(buf, io.LimitReader(resp.Body, maxResponseBody+1)); err != nil {
		return errors.New(errors.NetworkUnreachable, "failed to read response", errors.CatNetwork, true, err)
	}
	raw := buf.Bytes()
	if len(raw) > maxResponseBody {
		return errors.New(errors.APISchemaChanged, "Qualtrics response exceeded the 10 MiB cap", errors.CatAPI, false, nil)
	}
	if len(raw) == 0 {
		return nil
	}
	start, end, found, err := scanResultSpan(raw)
	if err != nil {
		return errors.New(errors.APISchemaChanged, "failed to parse Qualtrics response", errors.CatAPI, false, err)
	}
	if !found {
		return nil
	}
	if err := json.Unmarshal(raw[start:end], result); err != nil {
		return errors.New(errors.APISchemaChanged, "failed to parse Qualtrics result payload", errors.CatAPI, false, err)
	}
	return nil
}

func isJSONSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func skipWS(b []byte, i int) int {
	for i < len(b) && isJSONSpace(b[i]) {
		i++
	}
	return i
}

// scanStringEnd returns the index just past a JSON string starting at b[i]
// (which must be the opening quote), honoring escapes.
func scanStringEnd(b []byte, i int) (int, error) {
	j := i + 1
	for j <= len(b) {
		k := bytes.IndexByte(b[j:], '"')
		if k < 0 {
			break
		}
		p := j + k
		backslashes := 0
		for p-1-backslashes > i && b[p-1-backslashes] == '\\' {
			backslashes++
		}
		if backslashes%2 == 0 {
			return p + 1, nil
		}
		j = p + 1
	}
	return 0, fmt.Errorf("unterminated string")
}

// scanValueEnd returns the index just past the JSON value starting at b[i].
func scanValueEnd(b []byte, i int) (int, error) {
	if i >= len(b) {
		return 0, fmt.Errorf("missing value")
	}
	switch b[i] {
	case '"':
		return scanStringEnd(b, i)
	case '{', '[':
		closeByte := byte('}')
		if b[i] == '[' {
			closeByte = ']'
		}
		depth := 0
		for i < len(b) {
			switch b[i] {
			case '"':
				end, err := scanStringEnd(b, i)
				if err != nil {
					return 0, err
				}
				i = end
				continue
			case '{', '[':
				depth++
			case '}', ']':
				depth--
				if depth == 0 {
					if b[i] != closeByte {
						return 0, fmt.Errorf("mismatched closing %q", b[i])
					}
					return i + 1, nil
				}
			}
			i++
		}
		return 0, fmt.Errorf("unterminated composite value")
	default:
		for i < len(b) {
			c := b[i]
			if isJSONSpace(c) || c == ',' || c == '}' || c == ']' {
				return i, nil
			}
			i++
		}
		return i, nil
	}
}

// scanResultSpan scans the top-level object in raw and returns the byte
// span of the result member's value without copying it.
func scanResultSpan(raw []byte) (start, end int, found bool, err error) {
	i := skipWS(raw, 0)
	if i >= len(raw) || raw[i] != '{' {
		return 0, 0, false, fmt.Errorf("expected object envelope")
	}
	i++
	for {
		i = skipWS(raw, i)
		if i >= len(raw) {
			return 0, 0, false, fmt.Errorf("unterminated envelope")
		}
		if raw[i] == '}' {
			return 0, 0, false, nil
		}
		if raw[i] != '"' {
			return 0, 0, false, fmt.Errorf("expected object key")
		}
		keyEnd, err := scanStringEnd(raw, i)
		if err != nil {
			return 0, 0, false, err
		}
		key := raw[i+1 : keyEnd-1]
		i = skipWS(raw, keyEnd)
		if i >= len(raw) || raw[i] != ':' {
			return 0, 0, false, fmt.Errorf("expected colon")
		}
		i = skipWS(raw, i+1)
		valueEnd, err := scanValueEnd(raw, i)
		if err != nil {
			return 0, 0, false, err
		}
		if string(key) == "result" {
			return i, valueEnd, true, nil
		}
		i = skipWS(raw, valueEnd)
		if i >= len(raw) {
			return 0, 0, false, fmt.Errorf("unterminated envelope")
		}
		if raw[i] == '}' {
			return 0, 0, false, nil
		}
		if raw[i] != ',' {
			return 0, 0, false, fmt.Errorf("expected comma")
		}
		i++
	}
}

func mapStatus(status int, raw []byte) (*errors.Error, time.Duration) {
	var payload apiErrorPayload
	_ = json.Unmarshal(raw, &payload)

	code := payload.Meta.Error.ErrorCode
	message := payload.Meta.Error.ErrorMessage
	requestID := payload.Meta.RequestID
	if message == "" {
		message = fmt.Sprintf("unexpected HTTP %d from Qualtrics", status)
	}
	if requestID != "" {
		message = fmt.Sprintf("%s (requestId: %s)", message, requestID)
	}

	switch {
	case status == http.StatusUnauthorized && (code == "" || code == "DCD_7"):
		return errors.New(errors.AuthTokenInvalid, "Qualtrics did not recognize the API token; run `qualtrics auth set-token`", errors.CatAuth, false, nil), 0
	case status == http.StatusUnauthorized:
		return errors.New(errors.APIError, message, errors.CatAPI, false, nil), 0
	case status == http.StatusForbidden && code == "AuthZ_2.0":
		return errors.New(errors.APIAccessForbidden, "token is valid but this user/brand has no access to the API endpoint; enable the API feature and the user's API permission in Qualtrics", errors.CatAPI, false, nil), 0
	case status == http.StatusTooManyRequests:
		retryAfter := parseRetryAfterValue(payload.Meta.Error.RetryAfter)
		return errors.NewWithRetryAfter(errors.RateLimited, message, errors.CatNetwork, true, retryAfter, nil), retryAfter
	case status == http.StatusNotFound:
		return errors.New(errors.ResourceNotFound, message, errors.CatAPI, false, nil), 0
	case status == http.StatusBadRequest:
		return errors.New(errors.ValidationFailed, message, errors.CatValidation, false, nil), 0
	case status >= 500:
		return errors.New(errors.APIError, message, errors.CatAPI, true, nil), 0
	case status >= 300 && status < 400:
		return errors.New(errors.APIError, fmt.Sprintf("redirects are not followed (unexpected HTTP %d from Qualtrics)", status), errors.CatAPI, false, nil), 0
	default:
		return errors.New(errors.APIError, message, errors.CatAPI, false, nil), 0
	}
}

func parseRetryAfterValue(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
		d := min(time.Duration(secs)*time.Second, maxRetryWait)
		return d
	}
	if t, err := http.ParseTime(v); err == nil {
		d := min(time.Until(t), maxRetryWait)
		if d < 0 {
			return 0
		}
		return d
	}
	return 0
}

func backoff(attempt int, _ *http.Response) time.Duration {
	d := time.Duration(1<<uint(attempt)) * 500 * time.Millisecond
	jitter := time.Duration(rand.Int64N(int64(500 * time.Millisecond)))
	d += jitter
	if d > maxRetryWait {
		d = maxRetryWait
	}
	return d
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return errors.New(errors.NetworkTimeout, "context canceled while waiting to retry", errors.CatNetwork, false, ctx.Err())
	case <-t.C:
		return nil
	}
}
