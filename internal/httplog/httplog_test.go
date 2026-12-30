package httplog_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/httplog"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"
)

// call sends one request that carries a secret in its header, query and body, and returns the one line it logs.
func call(t *testing.T, target string) (line map[string]any, log string, err error) {
	t.Helper()
	var out bytes.Buffer
	ctx := tflogtest.RootLogger(context.Background(), &out)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target+"/v1/budgets?filter=secret-filter", strings.NewReader("secret-body"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer secret-token")
	resp, err := httplog.NewClient().Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
	log = out.String()
	lines, decodeErr := tflogtest.MultilineJSONDecode(strings.NewReader(log))
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	if len(lines) != 1 {
		t.Fatalf("one call logged %d lines: %s", len(lines), log)
	}
	return lines[0], log, err
}

func TestClient_AnsweredCall_LogsItsStatusAndTraceAndNoSecret(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Request-Id", "trace-1")
		w.WriteHeader(http.StatusUnprocessableEntity)
	}))
	defer server.Close()

	line, log, err := call(t, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	for field, want := range map[string]any{
		"@message": "Costnative API answered", "method": http.MethodPost, "path": "/v1/budgets",
		"status": float64(http.StatusUnprocessableEntity), "trace_id": "trace-1",
	} {
		if line[field] != want {
			t.Errorf("%s is %v, want %v", field, line[field], want)
		}
	}
	if strings.Contains(log, "secret") {
		t.Errorf("the log carries the header, the query or the body: %s", log)
	}
}

func TestClient_AnswerWithoutATrace_LogsNone(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()

	line, _, err := call(t, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if trace, ok := line["trace_id"]; ok {
		t.Errorf("trace_id is %v for an answer that names none", trace)
	}
}

func TestClient_NoAnswer_LogsTheErrorAndReturnsIt(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	line, _, err := call(t, server.URL)
	if err == nil {
		t.Fatal("a call to a closed server succeeded")
	}
	if line["@message"] != "Costnative API did not answer" || line["error"] == nil {
		t.Errorf("the line does not state the failure: %v", line)
	}
	if _, ok := line["status"]; ok {
		t.Errorf("a call without an answer logs a status: %v", line)
	}
}
