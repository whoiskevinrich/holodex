package workname

import "testing"

// N23: the limits are derived from the chains, and a name at the limit plus every chain fits.
func TestLimitsFitEveryChain(t *testing.T) {
	if MaxName != 230 {
		t.Errorf("MaxName = %d, want 230 (255 - len(.holodex-tmp_exiftool_tmp))", MaxName)
	}
	if MaxBuiltName != 222 {
		t.Errorf("MaxBuiltName = %d, want 222 (255 - len(.holodex-new.holodex-tmp.tags.xml))", MaxBuiltName)
	}
	for _, c := range restingChains {
		if MaxName+len(c) > MaxBytes {
			t.Errorf("resting chain %q: %d bytes over %d", c, MaxName+len(c), MaxBytes)
		}
	}
	for _, c := range buildingChains {
		if MaxBuiltName+len(c) > MaxBytes {
			t.Errorf("building chain %q: %d bytes over %d", c, MaxBuiltName+len(c), MaxBytes)
		}
	}
}
