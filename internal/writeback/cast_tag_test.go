package writeback

import (
	"strings"
	"testing"

	"holodex/internal/metadata"
)

// TestCastTagKeyMatchesWriteTargets holds F72 P0-6 together: the file cast is read from
// metadata.CastTagKey, so every container's actors write target must read back under
// that key (exiftool runs without -G, so a group prefix does not survive the read).
func TestCastTagKeyMatchesWriteTargets(t *testing.T) {
	for container, fields := range formatMap {
		target, ok := fields["actors"]
		if !ok {
			continue
		}
		if i := strings.LastIndex(target, ":"); i >= 0 {
			target = target[i+1:]
		}
		if target != metadata.CastTagKey {
			t.Errorf("%s writes actors to %q, which reads back as %q, not metadata.CastTagKey %q",
				container, fields["actors"], target, metadata.CastTagKey)
		}
	}
}
