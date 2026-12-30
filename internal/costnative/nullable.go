package costnative

import (
	"bytes"
	"encoding/json"
	"reflect"
)

// Nullable is a field of an update that can be left as it is, emptied or set. Its zero value leaves
// the field out of the request, so the object keeps what it has. [Null] empties the field, and
// [Value] sets it.
type Nullable[T any] struct {
	value T
	state nullableState
}

type nullableState uint8

const (
	nullableAbsent nullableState = iota
	nullableNull
	nullableValue
)

// Value sets a field to v. A nil slice or map is sent as an empty one, never as null.
func Value[T any](v T) Nullable[T] {
	return Nullable[T]{value: v, state: nullableValue}
}

// Null empties a field.
func Null[T any]() Nullable[T] {
	return Nullable[T]{state: nullableNull}
}

// Get returns the value, and false when the field is left out or null.
func (n Nullable[T]) Get() (T, bool) {
	return n.value, n.state == nullableValue
}

// IsNull reports whether the field is emptied.
func (n Nullable[T]) IsNull() bool { return n.state == nullableNull }

// IsZero reports whether the field is left out, which is what omitzero asks.
func (n Nullable[T]) IsZero() bool { return n.state == nullableAbsent }

var jsonNull = []byte("null")

// MarshalJSON writes the value, or null.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if n.state != nullableValue {
		return jsonNull, nil
	}
	raw, err := json.Marshal(n.value)
	if err != nil || !bytes.Equal(raw, jsonNull) {
		return raw, err
	}
	switch reflect.TypeFor[T]().Kind() {
	case reflect.Slice:
		return []byte("[]"), nil
	case reflect.Map:
		return []byte("{}"), nil
	default:
		return raw, nil
	}
}

// UnmarshalJSON reads a value or null.
func (n *Nullable[T]) UnmarshalJSON(raw []byte) error {
	if bytes.Equal(bytes.TrimSpace(raw), jsonNull) {
		*n = Null[T]()
		return nil
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*n = Value(v)
	return nil
}

// Ptr returns a pointer to v, for a field that can be left out of a request.
func Ptr[T any](v T) *T { return &v }
