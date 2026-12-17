package service

import (
	"maps"
	"slices"
	"testing"

	"github.com/clubapp8/ClubWizard/internal/config"
	"github.com/clubapp8/ClubWizard/internal/warp"
)

// The fingerprints the settings take are the ones the engine has, and one
// set reaches the engine's options.
func TestWarpFingerprints(t *testing.T) {
	if got := slices.Sorted(maps.Keys(warp.Fingerprints)); !slices.Equal(got, slices.Sorted(slices.Values(config.WarpFingerprints))) {
		t.Fatalf("engine %q, settings %q", got, config.WarpFingerprints)
	}
	if o := warpOptions(config.Network{WarpFingerprint: "firefox"}); o.Fingerprint != "firefox" {
		t.Fatalf("%+v", o)
	}
}
