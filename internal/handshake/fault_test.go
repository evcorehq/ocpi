//go:build !functional && !integration

package handshake_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/peer"
)

var (
	errFirst  = errors.New("first cause")
	errSecond = errors.New("second cause")
)

func TestCauses(t *testing.T) {
	t.Parallel()

	both := errors.Join(errFirst, errSecond)

	for name, test := range map[string]struct {
		err  error
		want []error
	}{
		"no error":  {nil, nil},
		"no fault":  {fmt.Errorf("refused: %w", peer.ErrRefused), nil},
		"one fault": {handshake.FaultError{Cause: errFirst}, []error{errFirst}},
		"two faults": {
			errors.Join(
				fmt.Errorf("%w: save: %w", peer.ErrNoAnswer,
					handshake.FaultError{Cause: errFirst}),
				fmt.Errorf("end: %w", handshake.FaultError{Cause: errSecond}),
			),
			[]error{errFirst, errSecond},
		},
		"a fault with two errors": {
			fmt.Errorf("save: %w", handshake.FaultError{Cause: both}),
			[]error{both},
		},
	} {
		got := handshake.Causes(test.err)
		if !slices.Equal(got, test.want) {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}

// The text is for an operator, and a program still finds the cause.
func TestFaultError_HidesCause(t *testing.T) {
	t.Parallel()

	err := handshake.FaultError{Cause: errFirst}

	if strings.Contains(err.Error(), errFirst.Error()) {
		t.Errorf("the text has the cause: %v", err)
	}

	if !errors.Is(err, errFirst) {
		t.Error("the error does not wrap its cause")
	}
}
