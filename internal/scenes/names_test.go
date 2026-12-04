package scenes

import (
	"slices"
	"testing"
)

func TestNamesAreErikScenes(t *testing.T) {
	want := []string{"forest", "library", "fishtank", "tomb", "alchemy", "occult", "temple",
		"warmap", "desk", "typewriter", "cabin", "clockmaker", "observatory", "catacombs", "noir",
		"churchyard", "belfry", "tarot", "fortuneteller", "gallery", "seance", "hoard", "bog",
		"lighthouse", "hearth",
		"forge", "stones", "faerie", "gatehouse", "spire",
		"airship", "station", "engine", "submersible", "musicbox",
		"teashop", "bakery", "windowseat", "greenhouse", "treehouse"}
	if got := Names(); !slices.Equal(got, want) {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
	if Default != "forest" {
		t.Fatalf("Default = %q, want forest", Default)
	}
}

func TestRemovedScenesGone(t *testing.T) {
	for _, n := range []string{"aurora", "city", "starfield", "synthwave"} {
		if New(n) != nil {
			t.Errorf("New(%q) is not nil", n)
		}
	}
}
