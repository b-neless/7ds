package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Accessibility. Besides rebinding every key, large text, the volumes,
// captions, colour-blind markers, reduced flashing and shaking, simple
// fishing and how often bodily needs come up, there's high contrast
// (brighter text on plainer, darker panels), forgiving timing games (wider
// windows at the workbench, anvil, stove and stage), and first-time tips:
// a line the first time you meet something new, each once, which can be
// turned off.

// forgivingTiming: the timing games forgive more (the setting, live).
var forgivingTiming bool

// applyContrast: the interface's colours, ordinary or high contrast.
func applyContrast(on bool) {
	if on {
		// white on near-black, the frame bright
		uiInk, uiInk2, uiSel = e.Hex(0xffffff), e.Hex(0xe0e0e0), e.Hex(0xffe066)
		uiFrame, uiGold = e.Hex(0xffd070), e.Hex(0x5a4010)
		uiParch, uiParch2, uiShadow = e.Hex(0x101010), e.Hex(0x2a2a2a), e.Hex(0x000000)
		return
	}
	uiInk, uiInk2, uiSel = e.Hex(0x4a2a14), e.Hex(0x86603e), e.Hex(0xa83a14)
	uiFrame, uiGold = e.Hex(0xb46a34), e.Hex(0xf6c66a)
	uiParch, uiParch2, uiShadow = e.Hex(0xf2dcae), e.Hex(0xe2c088), e.Hex(0xd8b478)
}

// tip: a first-time explanation.
type tip struct {
	Key  string
	When func(g *Game) bool
	Text string
}

var tips = []tip{
	{"stove", func(g *Game) bool { return g.near(OStove) }, "A stove: cook here ({Interact}). You can work out a dish of your own here too."},
	{"anvil", func(g *Game) bool { return g.near(OAnvil) }, "An anvil: forge here with iron and a hammer. A tool of your own design is worked out here too."},
	{"bench", func(g *Game) bool { return g.near(OWorkbench) }, "A workbench: make furniture kits, tools and gear. Strike when the marker crosses the gold."},
	{"rain", func(g *Game) bool { return g.W.Weather.Raining() && g.W.Player.Map == g.W.Over }, "Rain soaks you through. A hood and cloak help; shelter keeps it off."},
	{"dark", func(g *Game) bool { return g.W.IsNight() && g.W.Player.Map == g.W.Over }, "Night: wolves come closer, and people go to bed. A torch lights the way; sleep in a bed (rent one at the Kettle)."},
	{"hungry", func(g *Game) bool { return g.W.Player.P.Needs.Hunger < 30 }, "You're hungry. Eat something from your pack ({Inventory}), or buy a meal at the Kettle."},
	{"tired", func(g *Game) bool { return g.W.Player.P.Needs.Energy < 25 }, "You're tired. Sleep in a bed, or on a bedroll out of doors."},
	{"wanted", func(g *Game) bool { return g.W.Crime.Level >= 1 }, "The Wardens want a word with you. Pay the fine at the Warden Post, or make amends with whoever you wronged."},
	{"notice", func(g *Game) bool { return g.near(ONotice) }, "The notice board: news, hearings, the moot, showings at the well and what folk want done."},
	{"talk", func(g *Game) bool { return g.nearPerson() }, "Talk to people ({Interact}): ask, help, trade, teach, learn. You can also say things in your own words."},
	{"journal", func(g *Game) bool { return g.W.Day() >= 2 }, "Your journal ({Journal}) keeps people, places, deeds, letters and the things you invent."},
}

// near: within a step of a kind of thing.
func (g *Game) near(k ObjKind) bool {
	p := g.W.Player
	for _, o := range p.Map.Objects {
		if o.Kind == k && dist(o.X, o.Y, p.X, p.Y) < 2*TS {
			return true
		}
	}
	return false
}

func (g *Game) nearPerson() bool {
	p := g.W.Player
	for _, a := range g.W.Actors {
		if a.NPC != nil && a.Map == p.Map && !a.Sleeping && dist(a.X, a.Y, p.X, p.Y) < 2*TS {
			return true
		}
	}
	return false
}

// tipTick: once a second, the first tip that's newly true.
func (g *Game) tipTick() {
	w := g.W
	p := w.Player
	if g.Set.NoTips || p == nil || p.P == nil || g.UI.Modal() {
		return
	}
	g.tipT++
	if g.tipT%60 != 0 {
		return
	}
	if p.P.Tipped == nil {
		p.P.Tipped = map[string]bool{}
	}
	for _, t := range tips {
		if !p.P.Tipped[t.Key] && t.When(g) {
			p.P.Tipped[t.Key] = true
			w.Toast("Tip: "+t.Text, 0xe0d0a0)
			return
		}
	}
}
