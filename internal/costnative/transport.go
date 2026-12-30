package costnative

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// operation is what the document says about one operation, besides its arguments.
type operation struct {
	name, method, path string
	// ifMatch and idempotencyKey are the headers it declares.
	ifMatch, idempotencyKey bool
	// defaultWorkspace takes the client's workspace when the call names none, and needsWorkspace
	// refuses a call that then still has none.
	defaultWorkspace, needsWorkspace bool
	// largestPage is the most items a page of it holds; zero when the document does not say.
	largestPage int
}

// call is the arguments of one operation.
type call struct {
	ids   []string
	query url.Values
	// body is sent as JSON, and raw as it is, under contentType.
	body        any
	raw         []byte
	contentType string
}

// send runs an operation and decodes its answer.
func send[T any](ctx context.Context, c *Client, op operation, args call, opts []RequestOption) (*T, error) {
	var answer T
	if err := c.run(ctx, op, args, opts, &answer); err != nil {
		return nil, err
	}
	return &answer, nil
}

// exec runs an operation that answers nothing.
func exec(ctx context.Context, c *Client, op operation, args call, opts []RequestOption) error {
	return c.run(ctx, op, args, opts, nil)
}

func (c *Client) run(ctx context.Context, op operation, args call, opts []RequestOption, answer any) error {
	var options requestOptions
	for _, opt := range opts {
		opt(&options)
	}
	if options.response != nil {
		*options.response = ResponseInfo{}
	}
	req, err := c.newRequest(ctx, op, args, options)
	if err != nil {
		return err
	}
	return c.do(req, answer, options.response)
}

// newRequest builds the request, and refuses a call that would reach another route, that lacks what
// the operation needs, or whose option the operation would silently ignore.
func (c *Client) newRequest(ctx context.Context, op operation, args call, options requestOptions) (*http.Request, error) {
	path, err := op.route(args.ids)
	if err != nil {
		return nil, err
	}
	query := args.query
	if op.defaultWorkspace && query.Get(workspaceParameter) == "" {
		if c.workspaceID != "" {
			query.Set(workspaceParameter, c.workspaceID)
		} else if op.needsWorkspace {
			return nil, errNoWorkspace
		}
	}
	target := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		target += "?" + encoded
	}

	payload, contentType := args.raw, args.contentType
	if args.body != nil {
		if payload, err = json.Marshal(args.body); err != nil {
			return nil, fmt.Errorf("costnative: encoding the body of %s: %w", op.name, err)
		}
		contentType = "application/json"
	}
	// A nil body stays nil, not an empty reader: the API reads a Content-Type as the promise of a body
	// and answers an empty one with 400.
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	if options.timeout != nil {
		if err := checkTimeout(*options.timeout); err != nil {
			return nil, err
		}
		ctx = context.WithValue(ctx, callTimeout{}, *options.timeout)
	}
	req, err := http.NewRequestWithContext(ctx, op.method, target, body)
	if err != nil {
		return nil, fmt.Errorf("costnative: building the request of %s: %w", op.name, err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.agent != "" {
		req.Header.Set(AgentHeader, c.agent)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	if options.ifMatch != nil {
		if !op.ifMatch {
			return nil, fmt.Errorf("costnative: %s takes no IfMatch, so it would apply whatever the version", op.name)
		}
		if *options.ifMatch == "" {
			return nil, fmt.Errorf("costnative: the IfMatch of %s is empty: an object read from a list carries no ETag, "+
				"so read it by its ID, or leave IfMatch out to write whatever the version", op.name)
		}
		req.Header.Set("If-Match", *options.ifMatch)
	}
	switch {
	case op.idempotencyKey && options.idempotencyKey != "":
		req.Header.Set(idempotencyKeyHeader, options.idempotencyKey)
	case op.idempotencyKey:
		req.Header.Set(idempotencyKeyHeader, newIdempotencyKey())
	case options.idempotencyKey != "":
		return nil, fmt.Errorf("costnative: %s takes no IdempotencyKey, so a second call would run again", op.name)
	}
	return req, nil
}

// route puts the ids into the operation's path.
func (op operation) route(ids []string) (string, error) {
	var path strings.Builder
	rest := op.path
	for _, id := range ids {
		before, after, _ := strings.Cut(rest, "{")
		name, after, _ := strings.Cut(after, "}")
		switch id {
		case "":
			// The path without the ID is another route: GET /v1/budgets/ lists.
			return "", fmt.Errorf("costnative: %s needs a %s", op.name, name)
		case ".", "..":
			// The server, and most HTTP stacks, remove such a segment before routing, so a request for
			// /v1/teams/t/members/.. would reach DELETE /v1/teams/t and delete the team. Escaping cannot
			// hold it, because an encoded dot is decoded before dot segments are removed.
			return "", fmt.Errorf("costnative: refusing %s: a %s of . or .. would send the request to another route", op.name, name)
		}
		path.WriteString(before)
		path.WriteString(url.PathEscape(id))
		rest = after
	}
	path.WriteString(rest)
	return path.String(), nil
}

// do executes the request and decodes the response, keeping a versioned resource's ETag.
func (c *Client) do(req *http.Request, answer any, info *ResponseInfo) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("costnative: executing request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if info != nil {
		*info = ResponseInfo{
			Status:     resp.StatusCode,
			RequestID:  resp.Header.Get(requestIDHeader),
			ETag:       resp.Header.Get("ETag"),
			IsReplayed: resp.Header.Get(replayedHeader) == "true",
		}
	}
	if resp.StatusCode >= 300 {
		return parseError(resp, time.Now())
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		// A net.Error, as an attempt that got no answer at all is.
		return fmt.Errorf("costnative: executing request: %w", &url.Error{Op: "Read", URL: req.URL.String(), Err: err})
	}
	// An operation that answers nothing answers 204, and no other does. Any other success is not the
	// API's: a proxy's page would pass for a deletion that never ran.
	nothing := resp.StatusCode == http.StatusNoContent
	if answer == nil && nothing {
		return nil
	}
	if answer == nil || nothing {
		err = errors.New("the API answers this operation otherwise")
	} else {
		err = json.Unmarshal(body, answer)
	}
	if err != nil {
		return &CostnativeError{
			Status:    resp.StatusCode,
			Detail:    "the answer is not one this client can read",
			RequestID: resp.Header.Get(requestIDHeader),
			cause:     err,
		}
	}
	if resource, ok := answer.(versioned); ok {
		resource.setETag(resp.Header.Get("ETag"))
	}
	return nil
}

const (
	workspaceParameter = "workspaceId"
	requestIDHeader    = "X-Request-Id"
)

// The setters of the generated Params leave a zero value out of the query.

func setText[T ~string](q url.Values, name string, value T) {
	if value != "" {
		q.Set(name, string(value))
	}
}

func setTexts[T ~string](q url.Values, name string, values []T) {
	for _, value := range values {
		q.Add(name, string(value))
	}
}

func setCount(q url.Values, name string, value int) {
	if value > 0 {
		q.Set(name, strconv.Itoa(value))
	}
}

func setValue[T bool | int | int64 | float64 | time.Time](q url.Values, name string, value *T) {
	if value == nil {
		return
	}
	switch v := any(*value).(type) {
	case time.Time:
		q.Set(name, v.Format(time.RFC3339Nano))
	case float64:
		q.Set(name, strconv.FormatFloat(v, 'f', -1, 64))
	default:
		q.Set(name, fmt.Sprint(v))
	}
}

// retryTransport resends a request the API turned away for now: any method on a 429, because the
// API's rate limiter answers before a request reaches an endpoint, for as long as the waits stay
// within maxRetryAfter in all; and the unconditional idempotent requests, creates under an
// Idempotency-Key among them, on a 5xx, a 404 from the proxy rather than the API, or a transport
// error, up to maxRetries times. Each attempt runs under its own timeout, and one that ran out of it is
// resent once, and only for a create.
type retryTransport struct {
	base       http.RoundTripper
	maxRetries int
	baseDelay  time.Duration
	maxDelay   time.Duration
	// maxRetryAfter is the longest a call waits out rate limits in all, and the longest wait a
	// server error asks for that is waited out: zero is defaultMaxRetryAfter, and waitOutNone none.
	maxRetryAfter  time.Duration
	attemptTimeout time.Duration
	now            func() time.Time
	sleep          func(context.Context, time.Duration) error
}

// callTimeout is the context key of the [Timeout] of one call, in place of the transport's attemptTimeout.
type callTimeout struct{}

// defaultMaxRetryAfter is the longest a call waits out rate limits in all: one per-minute window, the
// longest a per-minute refusal takes to clear. A single longer Retry-After means the token's hourly
// quota is spent, and the 429 is returned at once rather than held for most of an hour.
const defaultMaxRetryAfter = 60 * time.Second

// retryNone is the maxRetries that sends every request once.
const retryNone = -1

// waitOutNone is the maxRetryAfter that returns every rate limit and every wait the API asks for at
// once: a Retry-After of 0 is still above it.
const waitOutNone = -time.Nanosecond

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	maxRetries := t.maxRetries
	if maxRetries == 0 {
		maxRetries = 3
	}
	baseDelay := t.baseDelay
	if baseDelay == 0 {
		baseDelay = time.Second
	}
	maxDelay := t.maxDelay
	if maxDelay == 0 {
		maxDelay = 30 * time.Second
	}
	maxRetryAfter := t.maxRetryAfter
	if maxRetryAfter == 0 {
		maxRetryAfter = defaultMaxRetryAfter
	}
	sleep := t.sleep
	if sleep == nil {
		sleep = sleepContext
	}

	var bodyBytes []byte
	if req.Body != nil {
		var err error
		bodyBytes, err = io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("reading request body: %w", err)
		}
	}

	// A 429 is resent while the waits it asks for stay within maxRetryAfter in all, whatever their
	// count: under contention the API's limiter frees one slot at a time and answers each refusal with
	// about a second, so a count would give up while the budget refills. Each wait counts at least a
	// second, which ends a 429 that asks for none, as an intermediary's Retry-After: 0 does, after 61
	// attempts. Server and connection errors keep their count of maxRetries.
	var retries int
	// backoffs counts the waits the API did not ask for: the backoff's exponent, so a server error
	// after rate limits backs off from its first step.
	var backoffs int
	var rateLimited time.Duration
	var ranOut bool
	for {
		resp, err := t.attempt(req, bodyBytes)
		limited := err == nil && resp.StatusCode == http.StatusTooManyRequests
		if err != nil {
			var timedOut *attemptTimeoutError
			if retries >= maxRetries || !retryable(req) {
				return nil, err
			}
			if errors.As(err, &timedOut) {
				// Three more tries would make the caller wait four times the limit. A create is worth one:
				// the first may have made an object nobody then knows, and the same key answers with it.
				if ranOut || req.Method != http.MethodPost {
					return nil, err
				}
				ranOut = true
			}
		} else if !shouldRetry(req, resp) || (!limited && retries >= maxRetries) {
			return resp, nil
		}

		delay, asked := t.calculateDelay(backoffs, baseDelay, maxDelay, resp)
		if !asked {
			backoffs++
		}
		if limited {
			counted := max(delay, time.Second)
			// Subtracted, not added: rateLimited never exceeds maxRetryAfter, but a sum with a huge
			// Retry-After wraps negative and would pass.
			if counted > maxRetryAfter-rateLimited {
				return resp, nil
			}
			rateLimited += counted
		} else {
			retries++
			if asked && delay > maxRetryAfter {
				return resp, nil
			}
		}
		if resp != nil {
			_ = resp.Body.Close()
		}
		if err := sleep(req.Context(), delay); err != nil {
			return nil, err
		}
	}
}

// attempt sends one copy of req under the per-attempt timeout, which keeps running while the
// caller reads the response body and ends when the body is closed.
func (t *retryTransport) attempt(req *http.Request, body []byte) (*http.Response, error) {
	ctx, cancel := req.Context(), context.CancelFunc(func() {})
	timeout := t.attemptTimeout
	if own, ok := ctx.Value(callTimeout{}).(time.Duration); ok {
		timeout = own
	}
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, timeout)
	}
	r := req.Clone(ctx)
	if body != nil {
		r.Body = io.NopCloser(bytes.NewReader(body))
	}

	resp, err := t.base.RoundTrip(r)
	if err != nil {
		timedOut := ctx.Err() != nil && req.Context().Err() == nil
		cancel()
		if timedOut {
			return nil, &attemptTimeoutError{timeout: timeout, err: err}
		}
		return nil, err
	}
	resp.Body = &cancelOnClose{ReadCloser: resp.Body, cancel: cancel}
	return resp, nil
}

type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *cancelOnClose) Close() error {
	err := b.ReadCloser.Close()
	b.cancel()
	return err
}

// attemptTimeoutError is a net.Error, so callers can test it with Timeout() as they would the
// http.Client's own timeout.
type attemptTimeoutError struct {
	timeout time.Duration
	err     error
}

func (e *attemptTimeoutError) Error() string {
	return fmt.Sprintf("request timed out after %s: %v", e.timeout, e.err)
}

func (e *attemptTimeoutError) Unwrap() error   { return e.err }
func (e *attemptTimeoutError) Timeout() bool   { return true }
func (e *attemptTimeoutError) Temporary() bool { return true }

// retryable reports whether a request is safe to resend after a lost response or a 5xx: a POST
// triggers, so resending one the server may have run could run it twice unless it carries an
// Idempotency-Key, and a request with If-Match the server applied would be refused by its own now
// stale precondition. An unconditional DELETE is resent, and when the first attempt removed the
// object before its answer was lost, the resend's not-found is reported as the API answered it: a
// success made up here would also be reported for an id that never existed or that the token
// cannot see.
func retryable(req *http.Request) bool {
	if req.Header.Get("If-Match") != "" {
		return false
	}
	switch req.Method {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodDelete:
		// A PATCH here states the values its fields end up with, so a second one changes nothing more.
		return true
	case http.MethodPost:
		// A create under an Idempotency-Key runs once however often it is sent: a retry is
		// answered with the first response.
		return req.Header.Get(idempotencyKeyHeader) != ""
	}
	return false
}

// shouldRetry reports whether a response is worth another attempt. A 429 is, for every method,
// because the rate limiter refuses a request before any endpoint runs it. A 404 that is not the
// API's problem details is retried like a 5xx: the proxy had no route to the API yet, but an
// endpoint answering a bare 404 looks the same, so it does not prove a trigger never ran.
func shouldRetry(req *http.Request, resp *http.Response) bool {
	return resp.StatusCode == http.StatusTooManyRequests ||
		((resp.StatusCode >= 500 || edgeNotFound(resp)) && retryable(req))
}

// calculateDelay returns the wait before the next attempt and whether the API asked for it. A wait
// the API did not ask for is the backoff's step-th, doubled from baseDelay up to maxDelay, with jitter.
func (t *retryTransport) calculateDelay(step int, baseDelay, maxDelay time.Duration, resp *http.Response) (time.Duration, bool) {
	if resp != nil {
		if d, ok := retryAfter(resp.Header, t.clock()); ok {
			return d, true
		}
	}

	// Doubled step by step rather than shifted, which overflows time.Duration from about step 34.
	delay := baseDelay
	for i := 0; i < step && delay < maxDelay; i++ {
		delay *= 2
	}
	if delay > maxDelay {
		delay = maxDelay
	}

	// Add 0-25% jitter
	if delay > 0 {
		jitter := time.Duration(rand.Int63n(int64(delay / 4))) //nolint:gosec // backoff jitter needs no unpredictability
		delay += jitter
	}

	return delay, false
}

func (t *retryTransport) clock() time.Time {
	if t.now != nil {
		return t.now()
	}
	return time.Now()
}

// retryAfter reads a Retry-After header, given in seconds or as an HTTP date, or else the
// RateLimit-Reset seconds the API sends beside it on a 429.
func retryAfter(h http.Header, now time.Time) (time.Duration, bool) {
	ra := h.Get("Retry-After")
	if ra == "" {
		ra = h.Get("RateLimit-Reset")
	}
	if ra == "" {
		return 0, false
	}
	if secs, err := strconv.ParseInt(ra, 10, 64); err == nil {
		// Clamped before the multiplication, which wraps past about 292 years into any value, a
		// short wait included.
		return time.Duration(min(max(secs, 0), math.MaxInt64/int64(time.Second))) * time.Second, true
	}
	if at, err := http.ParseTime(ra); err == nil {
		return max(at.Sub(now), 0), true
	}
	return 0, false
}
