package game

import (
	"math"
	"sort"
	"strings"
)

// Weather lore. The old sayings hold true in the valley, if you know how
// to read the sky. A red sunset means a fair day tomorrow; a pale, watery
// one means wet. A red dawn means rain before the day is out. From late
// spring to early autumn the swallows hunt over the meadows and the river,
// skimming low over the grass when rain is coming and high up when the
// weather will hold. Gil Barrow, Wen Lo and old Nanette will teach you the
// sayings if you ask; what they teach goes in the codex.

type loreSaying struct {
	Key, Title, Text, Teach string
}

var weatherLore = []loreSaying{
	{"red sky at night", "Red sky at night",
		"Red sky at night, shepherd's delight: a red sunset means a fair day tomorrow.",
		"Red sky at night, shepherd's delight. If the sun goes down red, you'll have a fair day after. Never known it fail."},
	{"red sky in the morning", "Red sky in the morning",
		"Red sky in the morning, shepherd's warning: a red dawn means rain before evening.",
		"Red sky in the morning, shepherd's warning. A red dawn and you'll want your cloak by supper."},
	{"swallows low", "Swallows flying low",
		"Swallows skimming low over the grass mean rain is coming; high up, the weather holds.",
		"Watch the swallows of an evening. Low over the grass, there's rain coming. Up high, it'll hold."},
	{"watery sunset", "A watery sunset",
		"A pale, watery sunset with no colour in it means a wet day tomorrow.",
		"A sunset with no colour in it, pale and watery, that's rain tomorrow, sure as eggs."},
}

// rainComing: tomorrow's going to be wet, or today's turning.
func (w *World) rainComing() bool {
	t := w.Weather.Tomorrow
	return t == OutWet || t == OutStormy
}

// skyGlow: how the sunset or sunrise should colour the light (1 a full red
// sky, -1 a pale watery one), for render.
func (w *World) skyGlow() float64 {
	wt := w.Weather
	if wt.Raining() || wt.Fog > 0.4 {
		return 0
	}
	h := w.solarHour()
	if f := 1 - math.Abs(h-19.4)/1.3; f > 0 {
		switch wt.Tomorrow {
		case OutFair:
			return f
		case OutWet, OutStormy:
			return -f
		}
		return 0
	}
	if f := 1 - math.Abs(h-6.3)/0.9; f > 0 && (wt.Outlook == OutWet || wt.Outlook == OutStormy) {
		return f // a red dawn: rain before evening
	}
	return 0
}

// swallowSeason: from late spring to early autumn.
func (w *World) swallowSeason() bool {
	s, d := w.Season(), w.SeasonDay()
	return s == 1 || s == 0 && d >= 5 || s == 2 && d <= 4
}

// swallowsTick: each game minute, a few swallows over the open ground
// near you, low or high as the weather will be.
func (w *World) swallowsTick() {
	p := w.Player
	h := w.solarHour()
	if p == nil || p.Map != w.Over || !w.swallowSeason() || h < 9 || h > 20.3 || w.Weather.Raining() || w.BuildingAt(p.Map, p.X, p.Y) != nil {
		return
	}
	evening := h > 16.5
	r := w.amb()
	if !r.Chance(0.35) && !evening {
		return
	}
	low := w.rainComing()
	n := 1 + r.Intn(2)
	if evening {
		n += 2
	}
	for i := 0; i < n; i++ {
		x, y := p.X+r.FRange(-9, 9)*TS, p.Y+r.FRange(-6, 5)*TS
		tx, ty := int(x)/TS, int(y)/TS
		if !w.Over.In(tx, ty) || w.Over.BldAt(tx, ty) >= 0 {
			continue
		}
		z := r.FRange(70, 110)
		if low {
			z = r.FRange(5, 12) // skimming the grass
		}
		w.EmitAmb(p.Map, PSwallow, x, y, z, 1, 0)
	}
}

// LoreTeachers: who'll tell you the sayings.
func loreTeacher(a *Actor) bool {
	switch a.Name {
	case "Gil Barrow", "Wen Lo", "Nanette Fairweather":
		return true
	}
	return false
}

// TeachLore: the next saying the player doesn't know.
func (w *World) TeachLore(npc *Actor) string {
	pd := w.Player.P
	for _, s := range weatherLore {
		if !pd.Codex["lore:"+s.Key] {
			pd.Codex["lore:"+s.Key] = true
			w.Toast("Weather lore learned: "+s.Title+". (Codex)", 0xc0d8ff)
			return "\"" + s.Teach + "\""
		}
	}
	return pickStr(w, "\"You know all I know now. The rest, the sky tells you.\"", "\"That's the lot. Now watch the sky.\"")
}

// loreKnown: the sayings the player has learned, by title.
func (w *World) loreKnown() []loreSaying {
	var out []loreSaying
	for _, s := range weatherLore {
		if w.Player.P.Codex["lore:"+s.Key] {
			out = append(out, s)
		}
	}
	return out
}

// codexEntries: the codex page's rows, with their keys, readable.
func codexEntries(codex map[string]bool) (rows, keys []string) {
	var ks []string
	for k := range codex {
		if strings.HasPrefix(k, "bday:") {
			continue // birthdays live on the Calendar page
		}
		ks = append(ks, k)
	}
	label := func(k string) string {
		switch {
		case strings.HasPrefix(k, "find:"):
			return "Found: " + strings.TrimPrefix(k, "find:")
		case strings.HasPrefix(k, "lore:"):
			for _, s := range weatherLore {
				if "lore:"+s.Key == k {
					return "Lore: " + s.Title
				}
			}
			return "Lore: " + strings.TrimPrefix(k, "lore:")
		case strings.HasPrefix(k, "creature:"):
			return "Creature: " + capFirst(strings.TrimPrefix(k, "creature:"))
		}
		return strings.TrimPrefix(strings.TrimPrefix(k, "place:"), "npc:")
	}
	sort.Slice(ks, func(i, j int) bool { return label(ks[i]) < label(ks[j]) })
	for _, k := range ks {
		rows = append(rows, label(k))
	}
	return rows, ks
}

// codexText: what the codex says about an entry, if it has words of its own.
func codexText(k string) string {
	for _, s := range weatherLore {
		if "lore:"+s.Key == k {
			return s.Text
		}
	}
	if k == "creature:hedgehog" {
		return "Hedgehogs come out round the gardens at dusk from spring to autumn, snuffling for worms and beetles, and roll into a ball when you come close. They sleep through the winter."
	}
	return ""
}
