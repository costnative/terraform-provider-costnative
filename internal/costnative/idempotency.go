package costnative

import (
	"crypto/rand"
	"encoding/hex"
)

// idempotencyKeyHeader names the key a create carries, so the API answers a retry of it with the
// first response instead of creating a second object.
const idempotencyKeyHeader = "Idempotency-Key"

// replayedHeader marks an answer the API replayed for a create it had already run under the same
// Idempotency-Key.
const replayedHeader = "Idempotent-Replayed"

// IdempotencyKey sends a create under key, so that running it again with the same key and the same
// request is answered with the first response instead of creating a second object. Without it, and
// with an empty key, each call makes a key of its own, which only its own retries share. An operation
// that takes no key is refused before it is sent, because it would run twice.
func IdempotencyKey(key string) RequestOption {
	return func(o *requestOptions) { o.idempotencyKey = key }
}

func newIdempotencyKey() string {
	b := make([]byte, 16)
	// crypto/rand.Read never returns an error since Go 1.24; it crashes the program instead.
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// IsIdempotencyKeyReused returns true if err is the API refusing a create whose Idempotency-Key
// was already used with another request.
func IsIdempotencyKeyReused(err error) bool {
	apiErr := apiError(err)
	return apiErr != nil && apiErr.Code == "idempotency_key_reused"
}
