package costnative

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// WebhookTolerance is how far a delivery's webhook-timestamp may be from now, either way, before
// VerifyWebhook refuses it as a replay: the five minutes the Standard Webhooks libraries hold to.
const WebhookTolerance = 5 * time.Minute

// The headers a webhook delivery carries, as Standard Webhooks names them.
const (
	WebhookIDHeader        = "webhook-id"
	WebhookTimestampHeader = "webhook-timestamp"
	WebhookSignatureHeader = "webhook-signature"
)

const (
	webhookSecretPrefix = "whsec_"
	webhookSignatureV1  = "v1,"
)

// How many bytes the key in a webhook secret holds.
const (
	webhookKeyMinBytes = 24
	webhookKeyMaxBytes = 64
)

// paddedBase64 is the form the Standard Webhooks libraries take a secret in after its prefix:
// standard base64 with its padding.
var paddedBase64 = regexp.MustCompile(`^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$`)

// WebhookVerificationError says why VerifyWebhook refused a delivery. Code is one of the
// WebhookError* constants.
type WebhookVerificationError struct {
	Code    string
	Message string
}

func (e *WebhookVerificationError) Error() string { return "costnative webhook: " + e.Message }

// Why VerifyWebhook refuses a delivery.
const (
	// WebhookErrorInvalidSecret: the secret is not whsec_ followed by padded base64 of 24 to 64 bytes.
	WebhookErrorInvalidSecret = "invalid_secret"
	// WebhookErrorMissingSignature: the request carries no webhook-signature.
	WebhookErrorMissingSignature = "missing_signature"
	// WebhookErrorMissingHeader: webhook-signature came without webhook-id or webhook-timestamp.
	WebhookErrorMissingHeader = "missing_header"
	// WebhookErrorInvalidTimestamp: webhook-timestamp is not whole Unix seconds.
	WebhookErrorInvalidTimestamp = "invalid_timestamp"
	// WebhookErrorTimestampOutOfTolerance: webhook-timestamp is more than WebhookTolerance from now.
	WebhookErrorTimestampOutOfTolerance = "timestamp_out_of_tolerance"
	// WebhookErrorSignatureMismatch: no signature matches the secret, or the body was changed.
	WebhookErrorSignatureMismatch = "signature_mismatch"
	// WebhookErrorInvalidBody: the signature matched, but the body is not a JSON object.
	WebhookErrorInvalidBody = "invalid_body"
)

// WebhookEvent is the body of a webhook delivery. Data holds the event's own fields, which depend
// on Type; decode it into the shape the webhooks page documents for that type.
type WebhookEvent struct {
	Type                  string    `json:"type"`
	SchemaVersion         int       `json:"schemaVersion"`
	Subject               string    `json:"subject"`
	Content               string    `json:"content"`
	HTMLContent           string    `json:"htmlContent"`
	Timestamp             time.Time `json:"timestamp"`
	NotificationChannelID string    `json:"notificationChannelId"`
	DeliveryID            *string   `json:"deliveryId"`
	// EventID names the stored event, which every delivery of it carries; nil for a test send and
	// for a scheduled report, which is no event.
	EventID    *string   `json:"eventId"`
	OccurredAt time.Time `json:"occurredAt"`
	// IsTest is true for a test send, which no event caused, such as a channel test.
	IsTest bool            `json:"isTest"`
	Data   json.RawMessage `json:"data"`
	Links  WebhookLinks    `json:"links"`
}

// WebhookLinks says where a delivery's event opens: Console is its page in the Costnative
// console, and API the Public API route that reads its object, nil where no route does.
type WebhookLinks struct {
	Console string  `json:"console"`
	API     *string `json:"api"`
}

// VerifyWebhook checks that a webhook delivery came from Costnative and returns its body. Pass
// the request body exactly as received, before any JSON decoding, the request's headers, and the
// webhook's signing secret as Costnative showed it, whsec_ followed by base64. It checks every
// signature webhook-signature carries, so a delivery signed during a secret rotation verifies with
// either secret, and refuses one whose webhook-timestamp is more than WebhookTolerance from now.
func VerifyWebhook(body []byte, header http.Header, secret string) (*WebhookEvent, error) {
	return VerifyWebhookAt(body, header, secret, time.Now())
}

// VerifyWebhookAt is VerifyWebhook as of now, for a receiver with its own clock.
func VerifyWebhookAt(body []byte, header http.Header, secret string, now time.Time) (*WebhookEvent, error) {
	if err := verifyWebhookSignature(body, header, secret, now); err != nil {
		return nil, err
	}
	var event WebhookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, &WebhookVerificationError{WebhookErrorInvalidBody, fmt.Sprintf("the body is not a webhook event: %v", err)}
	}
	return &event, nil
}

func verifyWebhookSignature(body []byte, header http.Header, secret string, now time.Time) error {
	key, err := webhookSigningKey(secret)
	if err != nil {
		return err
	}
	signatures := header.Get(WebhookSignatureHeader)
	if signatures == "" {
		return &WebhookVerificationError{WebhookErrorMissingSignature, "the request carries no webhook-signature"}
	}

	id, timestamp := header.Get(WebhookIDHeader), header.Get(WebhookTimestampHeader)
	if id == "" || timestamp == "" {
		return &WebhookVerificationError{WebhookErrorMissingHeader, "webhook-signature came without webhook-id or webhook-timestamp"}
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return &WebhookVerificationError{WebhookErrorInvalidTimestamp, "webhook-timestamp is not whole Unix seconds"}
	}
	if offset := now.Sub(time.Unix(seconds, 0)); offset > WebhookTolerance || offset < -WebhookTolerance {
		return &WebhookVerificationError{WebhookErrorTimestampOutOfTolerance, "webhook-timestamp is too far from now"}
	}

	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "."))
	mac.Write(body)
	expected := mac.Sum(nil)
	for entry := range strings.FieldsSeq(signatures) {
		encoded, ok := strings.CutPrefix(entry, webhookSignatureV1)
		if !ok {
			continue
		}
		actual, err := base64.StdEncoding.DecodeString(encoded)
		if err == nil && subtle.ConstantTimeCompare(actual, expected) == 1 {
			return nil
		}
	}
	return &WebhookVerificationError{WebhookErrorSignatureMismatch, "no signature matches the secret"}
}

// webhookSigningKey returns the bytes a webhook secret stands for. Any other text is refused rather
// than used as a key, because a mistyped secret would otherwise read as a wrong signature.
func webhookSigningKey(secret string) ([]byte, error) {
	encoded, ok := strings.CutPrefix(secret, webhookSecretPrefix)
	if ok && paddedBase64.MatchString(encoded) {
		key, err := base64.StdEncoding.DecodeString(encoded)
		if err == nil && len(key) >= webhookKeyMinBytes && len(key) <= webhookKeyMaxBytes {
			return key, nil
		}
	}
	return nil, &WebhookVerificationError{WebhookErrorInvalidSecret, "not a webhook secret: it is whsec_ followed by base64, as Costnative shows it"}
}
