package settings

import (
	"fmt"
	"log/slog"
)

// hidden is the text that stands for a secret.
const hidden = "[hidden]"

// Secret is a setting that no log and no error may show. Only [Secret.Value]
// returns it.
type Secret[T comparable] struct{ value T }

// NewSecret returns value as a secret.
func NewSecret[T comparable](value T) Secret[T] {
	return Secret[T]{value: value}
}

// Value returns the secret. Do not log it.
//
//nolint:ireturn // T is a type parameter, not an interface
func (s Secret[T]) Value() T { return s.value }

// Format writes the same text for every verb of fmt.
func (Secret[T]) Format(state fmt.State, _ rune) {
	_, _ = state.Write([]byte(hidden))
}

// LogValue returns the text that slog writes.
func (Secret[T]) LogValue() slog.Value { return slog.StringValue(hidden) }
