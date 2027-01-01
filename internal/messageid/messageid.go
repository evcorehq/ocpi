// Package messageid makes the message IDs of OCPI requests.
//
// The spec advises a UUID for X-Request-ID and X-Correlation-ID (OCPI 2.3.0
// Edition 2, Transport and format, Unique message IDs).
package messageid

import (
	"crypto/rand"
	"fmt"

	"github.com/evcorehq/ocpi230http"
)

// The size of a UUID, and where RFC 9562 puts its version and its variant.
const (
	uuidSize    = 16
	versionByte = 6
	variantByte = 8

	versionMask = 0xf0
	version4    = 0x40
	variantMask = 0xc0
	variantRFC  = 0x80
)

// The other two places of a hyphen.
const (
	endOfFirst  = 4
	startOfLast = 10
)

// New returns two new IDs.
func New() ocpi230http.MessageIDs {
	// The only error is that of an empty ID.
	ids, _ := ocpi230http.NewMessageIDs(ocpi230http.MessageIDsFields{
		RequestId: uuid(), CorrelationId: uuid(),
	})

	return ids
}

// uuid returns a random UUID, version 4 of RFC 9562.
func uuid() string {
	var random [uuidSize]byte

	// Read never returns an error: it stops the program instead.
	_, _ = rand.Read(random[:])
	random[versionByte] = random[versionByte]&^versionMask | version4
	random[variantByte] = random[variantByte]&^variantMask | variantRFC

	return fmt.Sprintf("%x-%x-%x-%x-%x",
		random[:endOfFirst],
		random[endOfFirst:versionByte],
		random[versionByte:variantByte],
		random[variantByte:startOfLast],
		random[startOfLast:],
	)
}
