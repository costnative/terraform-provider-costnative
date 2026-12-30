// Package costnative is the Go client for the Costnative Public API. It has a typed method for every
// operation, iterates over every page, retries what is safe to send again, keeps money as exact
// decimals and verifies webhooks. Make a client with [New] and an API token.
package costnative

import (
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://api.costnative.com"
	DefaultTimeout = 30 * time.Second
)

// DefaultUserAgent is what every request names itself, after what WithUserAgent puts before it:
// costnative-go and the module version the build recorded, or costnative-go alone when it recorded none.
var DefaultUserAgent = userAgent(debug.ReadBuildInfo())

const modulePath = "github.com/costnative/costnative-go"

// userAgent finds this module among the build's modules. A program depending on a release lists it
// with that version; a build inside the module itself, or of a copy of this package under another
// module path, carries no version for it.
func userAgent(info *debug.BuildInfo, ok bool) string {
	if ok {
		for _, module := range append([]*debug.Module{&info.Main}, info.Deps...) {
			if module.Path == modulePath && strings.HasPrefix(module.Version, "v") {
				return "costnative-go/" + strings.TrimPrefix(module.Version, "v")
			}
		}
	}
	return "costnative-go"
}

// Client calls the Costnative API. Make one with [New]. It is safe for concurrent use.
type Client struct {
	httpClient *http.Client
	// callerHTTPClient and timeout hold WithHTTPClient and WithTimeout until New builds httpClient,
	// so the two apply in either order and the caller's client is never changed.
	callerHTTPClient *http.Client
	timeout          *time.Duration
	maxRetries       *int
	maxRateLimitWait *time.Duration
	baseURL          string
	token            string
	workspaceID      string
	userAgent        string
	// agent is the AgentHeader value every request carries; empty for a client that is no agent's.
	agent string
}

// AgentHeader marks a request an AI agent's tool sends, as name/version. The API refuses a marked
// write while the organization does not let AI agents create and change objects (Me.IsAgentWriteAllowed).
const AgentHeader = "Agent-Client"

// New makes a client that signs in with token, an API token of Costnative, without the white space around
// it. It refuses a token that is empty or holds a character no token has, and a base URL the token must not
// travel to, before anything is sent. The client follows no redirect, because the token would travel along: an
// answer that is one is a [CostnativeError].
func New(token string, opts ...Option) (*Client, error) {
	token, err := checkToken(token)
	if err != nil {
		return nil, err
	}
	c := &Client{
		baseURL:   DefaultBaseURL,
		token:     token,
		userAgent: DefaultUserAgent,
	}
	for _, opt := range opts {
		opt(c)
	}
	if err := checkBaseURL(c.baseURL); err != nil {
		return nil, err
	}

	// A copy, because the middleware below would otherwise retry every request the caller sends
	// through its own client, to any host.
	hc := &http.Client{}
	timeout := DefaultTimeout
	if c.callerHTTPClient != nil {
		copied := *c.callerHTTPClient
		hc = &copied
		// Zero is a client nobody gave a timeout, a proxy's transport for one, and no wish to wait without end.
		if hc.Timeout != 0 {
			timeout = hc.Timeout
		}
	}
	if c.timeout != nil {
		timeout = *c.timeout
	}
	if err := checkTimeout(timeout); err != nil {
		return nil, err
	}
	// The timeout bounds each attempt in the retry transport; on the http.Client it would bound
	// the whole retry loop, backoff included.
	hc.Timeout = 0
	// net/http follows a redirect with the token on it wherever the host name is the same, to plain http too,
	// and turns a create into a read of the target, whose answer would pass for the object created.
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	base := hc.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	retries := &retryTransport{base: base, attemptTimeout: timeout}
	if c.maxRateLimitWait != nil {
		retries.maxRetryAfter = *c.maxRateLimitWait
		if retries.maxRetryAfter <= 0 {
			retries.maxRetryAfter = waitOutNone
		}
	}
	if c.maxRetries != nil {
		retries.maxRetries = *c.maxRetries
		if retries.maxRetries <= 0 {
			retries.maxRetries = retryNone
			retries.maxRetryAfter = waitOutNone
		}
	}
	hc.Transport = retries
	c.httpClient = hc
	return c, nil
}

// checkToken is token without the white space around it, as a file or a secret written with echo ends in a
// line break. Its error never quotes the token, because the error reaches a log.
func checkToken(token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", errors.New("costnative: an API token is needed; create one in Costnative and pass it to New")
	}
	if strings.ContainsFunc(token, func(r rune) bool { return r < '!' || r > '~' }) {
		return "", errors.New("costnative: the API token holds a character no token has; copy it again")
	}
	return token, nil
}

func checkTimeout(timeout time.Duration) error {
	if timeout < 0 {
		return fmt.Errorf("costnative: a timeout of %s is negative: give the time an attempt may take, or 0 for no limit", timeout)
	}
	return nil
}

// WithWorkspaceID returns a copy of the client whose default workspace is workspaceID.
func (c *Client) WithWorkspaceID(workspaceID string) *Client {
	clone := *c
	clone.workspaceID = workspaceID
	return &clone
}

// WithAgent returns a copy of the client whose every request names the AI agent it comes from, as a client
// made with [WithAgent] does. The client it was made from keeps its own.
func (c *Client) WithAgent(agent string) *Client {
	clone := *c
	clone.agent = agent
	return &clone
}

// BaseURL returns the base URL of the client
func (c *Client) BaseURL() string {
	return c.baseURL
}

var errNoWorkspace = errors.New("costnative: this operation is workspace-scoped: pass a workspace ID or set WithWorkspaceID")

// ResolveWorkspace returns the workspace a workspace-scoped operation given workspaceID targets:
// workspaceID itself, or the client's default when it is empty. Empty when neither is set.
func (c *Client) ResolveWorkspace(workspaceID string) string {
	return c.workspace(workspaceID)
}

// workspace resolves the workspace an operation targets: an explicit ID wins over the default.
func (c *Client) workspace(workspaceID string) string {
	if workspaceID != "" {
		return workspaceID
	}
	return c.workspaceID
}

func (c *Client) requireWorkspace(workspaceID string) (string, error) {
	if id := c.workspace(workspaceID); id != "" {
		return id, nil
	}
	return "", errNoWorkspace
}
