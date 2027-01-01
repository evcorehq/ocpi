package peer

import (
	"errors"
	"fmt"
	"net/netip"
)

// errAddress means that the core does not call an address.
var errAddress = errors.New("the address is not allowed")

// The ranges that netip has no method for: the shared addresses of providers
// (RFC 6598), and the IPv6 form of each IPv4 address in NAT64 (RFC 6052).
//
//nolint:gochecknoglobals // constants that Go can only write as variables
var (
	sharedRange = netip.MustParsePrefix("100.64.0.0/10")
	nat64Range  = netip.MustParsePrefix("64:ff9b::/96")
)

// nat64Start is where the IPv4 address starts in a NAT64 address.
const nat64Start = 12

// CheckAddress returns an error if the core must not connect to the address, an
// IP address with a port. Without allowPrivate, it refuses the addresses of our
// own host and network. It always refuses link-local and multicast addresses.
func CheckAddress(address string, allowPrivate bool) error {
	parsed, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("%w: %w", errAddress, err)
	}

	host := plain(parsed.Addr())

	switch {
	case host.IsLinkLocalUnicast(), host.IsMulticast():
		return fmt.Errorf("%w: %s is link-local or multicast", errAddress, host)
	case !allowPrivate && isPrivate(host):
		return fmt.Errorf("%w: %s is private", errAddress, host)
	default:
		return nil
	}
}

// plain returns the IPv4 address in an IPv6 address, if it has one.
func plain(host netip.Addr) netip.Addr {
	host = host.Unmap().WithZone("")
	if !nat64Range.Contains(host) {
		return host
	}

	bytes := host.As16()
	inside, _ := netip.AddrFromSlice(bytes[nat64Start:])

	return inside
}

func isPrivate(host netip.Addr) bool {
	return host.IsPrivate() || host.IsLoopback() || host.IsUnspecified() ||
		sharedRange.Contains(host)
}
