// Package httplog shows the calls to the Costnative API in Terraform's own log, for TF_LOG=DEBUG.
package httplog

import (
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// traceHeader is the answer's header with the id support finds a request by, which an error calls its trace.
const traceHeader = "X-Request-Id"

// NewClient makes the HTTP client the API client sends with. It sets no timeout, so the API client's own stays.
func NewClient() *http.Client {
	return &http.Client{Transport: transport{next: http.DefaultTransport}}
}

// transport logs every attempt it sends. It sits below the API client's retries, so a call that is sent again
// has a line for each attempt.
//
// It never logs a header, a query or a body: they carry the token, a customer's filters and credentials.
type transport struct{ next http.RoundTripper }

func (t transport) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := t.next.RoundTrip(req)
	fields := map[string]any{
		"method":      req.Method,
		"path":        req.URL.Path,
		"duration_ms": time.Since(start).Milliseconds(),
	}
	if err != nil {
		fields["error"] = err.Error()
		tflog.Debug(req.Context(), "Costnative API did not answer", fields)
		return nil, err
	}
	fields["status"] = resp.StatusCode
	if trace := resp.Header.Get(traceHeader); trace != "" {
		fields["trace_id"] = trace
	}
	tflog.Debug(req.Context(), "Costnative API answered", fields)
	return resp, nil
}
