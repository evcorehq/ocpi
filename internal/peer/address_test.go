//go:build !functional && !integration

package peer_test

import (
	"testing"

	"github.com/evcorehq/ocpi/internal/peer"
)

// The other platform chooses the address, so the core refuses those of its own
// network. A link-local one is always refused: cloud providers serve secrets
// there.
func TestCheckAddress(t *testing.T) {
	t.Parallel()

	const (
		public  = "public"
		private = "private"
		never   = "never"
	)

	for address, kind := range map[string]string{
		"93.184.215.14:443":         public,
		"[2606:4700:4700::1111]:80": public,
		"127.0.0.1:443":             private,
		"[::1]:443":                 private,
		"10.0.0.1:443":              private,
		"172.16.0.1:443":            private,
		"192.168.1.1:443":           private,
		"100.64.0.1:443":            private,
		"[fd00::1]:443":             private,
		"[::ffff:10.0.0.1]:443":     private,
		"[64:ff9b::a00:1]:443":      private,
		"0.0.0.0:443":               private,
		"[::]:443":                  private,
		"169.254.169.254:80":        never,
		"[fe80::1%eth0]:443":        never,
		"[::ffff:169.254.1.1]:443":  never,
		"[64:ff9b::a9fe:a9fe]:443":  never,
		"224.0.0.1:443":             never,
		"[ff02::1]:443":             never,
		"not an address":            never,
	} {
		err := peer.CheckAddress(address, false)
		if (err == nil) != (kind == public) {
			t.Errorf("CheckAddress(%s) by default: %v", address, err)
		}

		err = peer.CheckAddress(address, true)
		if (err == nil) != (kind != never) {
			t.Errorf("CheckAddress(%s) with the setting: %v", address, err)
		}
	}
}
