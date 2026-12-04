package scenes

import "github.com/ekcolson/shellpaper/internal/compose"

// rooms are the scenes drawn on the pix canvas, in the order Names lists
// them after the original five.
var rooms = []struct {
	name string
	make func() compose.Backdrop
}{
	{"library", Library},
	{"fishtank", FishTank},
	{"tomb", Tomb},
	{"alchemy", Alchemy},
	{"occult", Occult},
	{"temple", Temple},
	{"warmap", WarMap},
	{"desk", Desk},
	{"typewriter", Typewriter},
	{"cabin", Cabin},
	{"clockmaker", Clockmaker},
	{"observatory", Observatory},
	{"catacombs", Catacombs},
	{"noir", Noir},
	{"churchyard", Churchyard},
	{"belfry", Belfry},
	{"tarot", Tarot},
	{"fortuneteller", FortuneTeller},
	{"gallery", Gallery},
	{"seance", Seance},
	{"hoard", Hoard},
	{"bog", Bog},
	{"lighthouse", Lighthouse},
	{"hearth", Hearth},
	{"forge", Forge},
	{"stones", Stones},
	{"faerie", Faerie},
	{"gatehouse", Gatehouse},
	{"spire", Spire},
	{"airship", Airship},
	{"station", Station},
	{"engine", Engine},
	{"submersible", Submersible},
	{"musicbox", Musicbox},
	{"teashop", Teashop},
	{"bakery", Bakery},
	{"windowseat", Windowseat},
	{"greenhouse", Greenhouse},
	{"treehouse", Treehouse},
}

func roomNames() []string {
	n := make([]string, len(rooms))
	for i, r := range rooms {
		n[i] = r.name
	}
	return n
}

func newRoom(name string) compose.Backdrop {
	for _, r := range rooms {
		if r.name == name {
			return r.make()
		}
	}
	return nil
}
