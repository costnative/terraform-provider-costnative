package costnative

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net/http"
	"slices"
	"strings"
	"time"
)

// CostnativeError is an error answer of the Costnative API, returned once a call's retries are spent, or a
// success this client cannot read, such as a page a proxy answers in place of the API.
// Read it with errors.As, or test for the common ones with IsNotFound and its siblings. A timeout or a
// lost connection is no CostnativeError: test that with errors.As and net.Error.
type CostnativeError struct {
	// Status is the HTTP status.
	Status int
	// Code is the machine-readable kind of error, such as "not_found" or "validation_failed". Empty when
	// something in front of the API answered instead of it, as a proxy's 502 does.
	Code string
	// Detail says what went wrong.
	Detail string
	// FieldErrors are the parts of the request the API refused.
	FieldErrors []FieldError
	// TraceID and RequestID name this request to support.
	TraceID   string
	RequestID string
	// IsRetryable is true when repeating the same request later can succeed.
	IsRetryable bool
	// RetryAfter is how long the API asked to wait before trying again, from the Retry-After or
	// RateLimit-Reset of a 429; zero when the response was no 429 or named no wait.
	RetryAfter time.Duration

	title string
	// problem is false for an answer that is not the API's own problem details.
	problem bool
	// cause is why a success could not be read; nil for an answer that is an error.
	cause error
}

// Unwrap returns why a success could not be read, and nil for any other error.
func (e *CostnativeError) Unwrap() error { return e.cause }

// FieldError is one entry of an error's FieldErrors.
type FieldError struct {
	// Field is the field, parameter or header of the request that was refused, such as
	// "items[1].model". Empty when it is no single one.
	Field string `json:"field,omitempty"`
	// Reason says why, for a person to read.
	Reason string `json:"reason"`
	// Code is a more exact code for this refusal, such as CodeGCPAccessPending. Empty when it has none.
	Code string `json:"code,omitempty"`
	// Params are the values of this refusal by name, such as "capability" for the capability a token lacks
	// or "max" for the most a budget allows. The Code says which there are; nil when there are none.
	Params map[string]string `json:"params,omitempty"`
}

// Message is the most specific description the response carried: the detail, then each field
// error the detail does not already state. A refused command's detail is only "One or more
// validation errors occurred", so the fields are what says what to change. A single refusal's
// detail is its one entry's reason, so the field is put in front of it; a missing capability's
// names its entry, which has no field, in another case.
func (e *CostnativeError) Message() string {
	if said := e.said(); said != "" {
		return said
	}
	return http.StatusText(e.Status)
}

func (e *CostnativeError) said() string {
	parts := make([]string, 0, 1+len(e.FieldErrors))
	if e.Detail != "" {
		parts = append(parts, e.Detail)
	}
	detail := strings.ToLower(e.Detail)
	var refused []string
	for _, fe := range e.FieldErrors {
		reason := strings.ToLower(fe.Reason)
		if reason != "" && reason == detail && fe.Field != "" {
			refused = append(refused, fe.Field)
			continue
		}
		if strings.Contains(detail, reason) {
			continue
		}
		if fe.Field == "" {
			parts = append(parts, fe.Reason)
		} else {
			parts = append(parts, fe.Field+": "+fe.Reason)
		}
	}
	if len(refused) > 0 {
		parts[0] = strings.Join(refused, ", ") + ": " + e.Detail
	}
	if len(parts) > 0 {
		return strings.Join(parts, "; ")
	}
	return e.title
}

// Error is one line in the words of all three clients: the status, the code, what went wrong, and the id to
// quote to support.
func (e *CostnativeError) Error() string {
	msg := strings.TrimSpace(fmt.Sprintf("costnative: %d %s", e.Status, e.Code))
	if said := e.said(); said != "" {
		msg += ": " + said
	}
	if e.Status == http.StatusTooManyRequests && e.RetryAfter > 0 {
		msg += fmt.Sprintf("; retry in %.0fs", math.Ceil(e.RetryAfter.Seconds()))
	}
	if e.RequestID != "" {
		msg += " (request " + e.RequestID + ")"
	} else if e.TraceID != "" {
		msg += " (trace " + e.TraceID + ")"
	}
	return msg
}

func parseError(resp *http.Response, now time.Time) error {
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		// An answer that breaks off is still the API's: its status says more than a lost connection would.
		body = nil
	}

	var problem struct {
		Title       string       `json:"title"`
		Detail      string       `json:"detail"`
		Code        string       `json:"code"`
		IsRetryable bool         `json:"isRetryable"`
		TraceID     string       `json:"traceId"`
		Errors      []FieldError `json:"errors"`
	}
	apiErr := &CostnativeError{
		Status:    resp.StatusCode,
		RequestID: resp.Header.Get(requestIDHeader),
		problem:   isProblem(resp.Header.Get("Content-Type")),
	}
	// Another JSON body is a proxy's, whose code would pass for the API's.
	if !apiErr.problem || json.Unmarshal(body, &problem) != nil {
		apiErr.Detail = strings.TrimSpace(string(body))
	} else {
		apiErr.title, apiErr.Detail, apiErr.Code = problem.Title, problem.Detail, problem.Code
		apiErr.TraceID, apiErr.FieldErrors = problem.TraceID, problem.Errors
		apiErr.IsRetryable = problem.IsRetryable
	}
	if resp.StatusCode < 400 {
		apiErr.Detail = redirected(resp)
	}
	if edgeNotFound(resp) {
		apiErr.IsRetryable = true
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		apiErr.RetryAfter, _ = retryAfter(resp.Header, now)
	}
	return apiErr
}

// redirected says where a redirect points, by its scheme and host alone, since the rest of an address can
// hold a secret.
func redirected(resp *http.Response) string {
	here := resp.Request.URL
	to, err := resp.Location()
	if err != nil || to.Host == "" || (to.Scheme == here.Scheme && to.Host == here.Host) {
		return "the server redirects, which this client does not follow"
	}
	return fmt.Sprintf("the server redirects to %s://%s; set it as the base URL", to.Scheme, to.Host)
}

const problemMediaType = "application/problem+json"

func isProblem(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == problemMediaType
}

// edgeNotFound reports a 404 that is not the API's problem details: the reverse proxy in front of
// the API answering for a backend it has no route to yet, as Traefik does with a plain-text
// "404 page not found" while a container is recreated. It says nothing about the object.
func edgeNotFound(resp *http.Response) bool {
	return resp.StatusCode == http.StatusNotFound && !isProblem(resp.Header.Get("Content-Type"))
}

// CodeGCPAccessPending is the error code for a GCP connection whose billing export dataset is not
// shared with the organization's service account yet, or whose grant has not propagated.
const CodeGCPAccessPending = "gcp_access_pending"

// CodeAWSAccessPending is the error code for an AWS connection whose role does not trust
// Costnative's principal with the organization's external ID yet, or has not propagated.
const CodeAWSAccessPending = "aws_access_pending"

// CodeAzureAccessPending is the error code for an Azure connection whose app registration, federated
// credential or role assignment is missing or has not taken effect yet, which can take ten minutes.
const CodeAzureAccessPending = "azure_access_pending"

// apiError is the CostnativeError in err, or nil.
func apiError(err error) *CostnativeError {
	var apiErr *CostnativeError
	if errors.As(err, &apiErr) {
		return apiErr
	}
	return nil
}

func hasStatus(err error, status int) bool {
	apiErr := apiError(err)
	return apiErr != nil && apiErr.Status == status
}

// HasCode returns true if err is an API error carrying code on one of its FieldErrors.
func HasCode(err error, code string) bool {
	apiErr := apiError(err)
	return apiErr != nil && slices.ContainsFunc(apiErr.FieldErrors, func(fe FieldError) bool { return fe.Code == code })
}

// codeNotFound is the API's code for an object that does not exist or is not visible to the token.
const codeNotFound = "not_found"

// IsNotFound returns true if err is the API's 404 problem details with the code not_found: the object
// does not exist or is not visible to the token. A 404 the API answers with another code is its own
// answer but says nothing about the object, and a 404 in another media type came from the proxy in
// front of the API, not from the API, and is retryable instead.
func IsNotFound(err error) bool {
	apiErr := apiError(err)
	return apiErr != nil && apiErr.Status == http.StatusNotFound && apiErr.problem && apiErr.Code == codeNotFound
}

// IsUnauthorized returns true if err is a 401: the API does not accept the token, because it is wrong,
// expired or revoked.
func IsUnauthorized(err error) bool {
	return hasStatus(err, http.StatusUnauthorized)
}

// IsForbidden returns true if err is a 403: the API knows the token and refuses it the request.
// IsMissingCapability, IsPlanUpgradeRequired and IsAgentWritesDisabled say which refusal it is.
func IsForbidden(err error) bool {
	return hasStatus(err, http.StatusForbidden)
}

// IsConflict returns true if err is a 409 Conflict error
func IsConflict(err error) bool {
	return hasStatus(err, http.StatusConflict)
}

// IsPreconditionFailed returns true if a write sent If-Match with an ETag the resource no longer
// has: someone changed it since it was read. Read it again before retrying.
func IsPreconditionFailed(err error) bool {
	return hasStatus(err, http.StatusPreconditionFailed)
}

// IsRateLimited returns true if err is a 429 Too Many Requests error
func IsRateLimited(err error) bool {
	return hasStatus(err, http.StatusTooManyRequests)
}

// CodePlanUpgradeRequired is the code of the 403 the API refuses a call with when the organization's
// plan does not include the feature it belongs to, such as change investigation.
const CodePlanUpgradeRequired = "plan_upgrade_required"

// IsPlanUpgradeRequired returns true if err is the API's 403 refusing a feature the organization's
// plan does not include: no retry or other argument changes it, only another plan.
func IsPlanUpgradeRequired(err error) bool {
	return hasStatus(err, http.StatusForbidden) && apiError(err).Code == CodePlanUpgradeRequired
}

// CodeMissingCapability is the code of the first error of a 403 that refuses an API token for a
// capability it lacks; MissingCapability returns that capability.
const CodeMissingCapability = "missing_capability"

// paramCapability is the entry of a FieldError's Params that names a capability.
const paramCapability = "capability"

// MissingCapability returns the capability a 403 says the API token lacks, and false for any other
// error: a token scoped elsewhere, a plan refusal or anything but a 403.
func MissingCapability(err error) (string, bool) {
	apiErr := apiError(err)
	if apiErr == nil || apiErr.Status != http.StatusForbidden || len(apiErr.FieldErrors) == 0 ||
		apiErr.FieldErrors[0].Code != CodeMissingCapability {
		return "", false
	}
	refused := apiErr.FieldErrors[0]
	if capability := refused.Params[paramCapability]; capability != "" {
		return capability, true
	}
	// An API older than the params names the capability in the reason, and nothing else there.
	return refused.Reason, true
}

// IsMissingCapability returns true if err is a 403 refusing the API token for a capability it
// lacks; MissingCapability names it.
func IsMissingCapability(err error) bool {
	_, ok := MissingCapability(err)
	return ok
}

// CodeAgentWritesDisabled is the code of the 403 the API refuses an AI agent's write with while the
// organization does not let AI agents create and change objects.
const CodeAgentWritesDisabled = "agent_writes_disabled"

// IsAgentWritesDisabled returns true if err is the API's 403 refusing a write that carried AgentHeader:
// an Owner of the organization has to let AI agents write.
func IsAgentWritesDisabled(err error) bool {
	return hasStatus(err, http.StatusForbidden) && apiError(err).Code == CodeAgentWritesDisabled
}
