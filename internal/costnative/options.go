package costnative

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Option configures the Client
type Option func(*Client)

// WithWorkspaceID sets the workspace a create, a list or a report is for when the call names none. A call
// about one object never uses it, because the object's ID names its workspace.
func WithWorkspaceID(id string) Option {
	return func(c *Client) {
		c.workspaceID = id
	}
}

// WithBaseURL points the client at another host than api.costnative.com, for a test or a gateway. It
// must use https, since the API token travels with every request; plain http is accepted only for
// localhost, 127.0.0.1 and ::1, and New refuses any other. Trailing slashes are dropped, because every
// request path starts with one.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// checkBaseURL is the rule the Terraform provider and the MCP server apply to the same setting.
func checkBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("costnative: base URL %q is not a URL: %w", raw, err)
	}
	if u.Host == "" {
		return fmt.Errorf("costnative: base URL %q has no host; write it as https://<host>", raw)
	}
	switch {
	case u.Scheme == "https":
		return nil
	case u.Scheme == "http" && slices.Contains([]string{"localhost", "127.0.0.1", "::1"}, u.Hostname()):
		return nil
	}
	return fmt.Errorf("costnative: base URL %q must use https, because the API token travels with every request; plain http is allowed only for localhost, 127.0.0.1 and ::1", raw)
}

// WithHTTPClient bases the client on a copy of hc: its transport, its cookie jar and its timeout, which
// bounds each attempt and is [DefaultTimeout] where hc has none. Its redirect policy is not used, because the
// client follows no redirect. hc itself is left unchanged.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.callerHTTPClient = hc
	}
}

// WithUserAgent names your program in the User-Agent header, such as my-app/1.4.0, before the client's
// own name and version.
func WithUserAgent(product string) Option {
	return func(c *Client) {
		c.userAgent = strings.TrimSpace(product + " " + DefaultUserAgent)
	}
}

// WithMaxRetries sets how often a request is sent again after a server error or a lost connection, three
// times by default. Zero or less turns every retry off, the waits for a rate limit included. Only a
// request that can safely run twice is sent again: a read, a create under its Idempotency-Key, and an
// update or a delete without IfMatch.
func WithMaxRetries(n int) Option {
	return func(c *Client) {
		c.maxRetries = &n
	}
}

// WithMaxRateLimitWait sets the longest the client waits out rate limits in all on one call, each wait
// counted as at least a second: a 429 is resent for as long as the waits it asks for, in Retry-After
// or RateLimit-Reset, stay within it, and once the next would pass it the call fails at once with the
// API's answer, whose RetryAfter says how long. A server error asking for a single wait longer than it
// fails at once too. By default the client waits out up to 60 seconds. Zero or less waits out no rate
// limit, for a caller answering someone who can be told when to come back instead. Server and
// connection errors without a wait keep their retries.
func WithMaxRateLimitWait(d time.Duration) Option {
	return func(c *Client) {
		c.maxRateLimitWait = &d
	}
}

// WithTimeout sets how long each attempt of a call may take, 30 seconds by default and in place of the
// timeout of a WithHTTPClient client. 0 sets no limit, and New refuses a negative one. [Timeout] sets it for
// one call. A create that gets no answer in time is sent once more under its Idempotency-Key, which
// answers what the first attempt created; any other call fails.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.timeout = &d
	}
}

// RequestOption adjusts one call: [IfMatch], [IdempotencyKey], [Timeout] and [ResponseInto].
type RequestOption func(*requestOptions)

type requestOptions struct {
	ifMatch        *string
	idempotencyKey string
	timeout        *time.Duration
	response       *ResponseInfo
}

// Timeout sets how long each attempt of this call may take, in place of the client's [WithTimeout]: longer for
// an operation that is slow by nature. 0 sets no limit, and a negative one is refused before anything is sent.
func Timeout(d time.Duration) RequestOption {
	return func(o *requestOptions) { o.timeout = &d }
}

// ResponseInfo is what a response says beside its body.
type ResponseInfo struct {
	// Status tells two successes of one operation apart, such as a 201 that created from a 200
	// that replaced.
	Status int
	// RequestID is the X-Request-Id to quote to support.
	RequestID string
	// ETag is the version of the object the call read or wrote, for IfMatch.
	ETag string
	// IsReplayed is true when the answer is the first response to an earlier attempt under the same
	// Idempotency-Key: this call created nothing more.
	IsReplayed bool
}

// ResponseInto fills info with what the response says beside its body, an error's too. It stays zero
// when no response arrives.
func ResponseInto(info *ResponseInfo) RequestOption {
	return func(o *requestOptions) { o.response = info }
}

// WithAgent names the AI agent the client's requests come from, by its name and version, such as
// my-agent/1.0. It is sent as given in [AgentHeader], by which an organization's setting for AI agents
// applies to what the agent writes.
func WithAgent(agent string) Option {
	return func(c *Client) { c.agent = agent }
}
