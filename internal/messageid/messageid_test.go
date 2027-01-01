//go:build !functional && !integration

package messageid_test

import (
	"regexp"
	"testing"

	"github.com/evcorehq/ocpi/internal/messageid"
)

// uuid4 is the form of version 4 in RFC 9562.
var uuid4 = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`,
)

func TestNew(t *testing.T) {
	t.Parallel()

	first, second := messageid.New(), messageid.New()
	seen := map[string]bool{}

	for _, messageID := range []string{
		first.RequestId(), first.CorrelationId(),
		second.RequestId(), second.CorrelationId(),
	} {
		if !uuid4.MatchString(messageID) || seen[messageID] {
			t.Errorf("%q is not a new UUID", messageID)
		}

		seen[messageID] = true
	}
}
