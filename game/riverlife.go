package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// What lies on the riverbed, what the fishers know, and what you can see
// of the fish.
//
// The Wend has things in it: a few lost over the years before the story
// (an old coin, a broken pot, a horseshoe, a knife), and anything that
// goes in since, like a fly left in a fish's lip when a line parts. A
// hook dragged near one may snag it and bring it up; once up it's gone
// from the river. Most casts catch fish or nothing: the river only gives
// back what's in it.
//
// The village fisher learns from every fish they land, kind by kind. Once
// a friend, they'll teach you a little each day: practice at their side,
// and what they know of a kind they've caught often enough to know.
//
// In clear, shallow water by day you can see fish: dark shapes holding in
// the current, shoals turning. How many you see is how many live in that
// reach; you can't see into the deep, at night or through rain.

// SunkThing: something lying on the riverbed.
type SunkThing struct {
	TX, TY int
	Item   ItemID
	Why    string // how it got there
}

func init() {
	Items[IHorseshoe] = &ItemDef{Name: "Rusted horseshoe", Cat: CatMisc, Price: 2, Desc: "Thrown in a ford years ago. Iron, if the smith wants it; lucky, if you believe that."}
	Items[IOldKnife] = &ItemDef{Name: "River-black knife", Cat: CatMisc, Price: 4, Desc: "A knife lost off a boat or a bridge long ago, its handle rotted away and the blade black with the river."}
	finishItems(IHorseshoe, IOldKnife)
}

func paintRiverFindIcon(m *Img, id ItemID) bool {
	switch id {
	case IHorseshoe:
		c := e.Hex(0x8a5a3a)
		for a := 0.0; a <= math.Pi; a += 0.15 {
			x, y := 8+int(math.Cos(a)*5), 9-int(math.Sin(a)*6)
			m.FillRect(x-1, y, 2, 2, c)
		}
		m.FillRect(2, 9, 2, 4, c)
		m.FillRect(12, 9, 2, 4, c)
		m.Set(5, 5, e.Hex(0x3a2a1a))
		m.Set(11, 5, e.Hex(0x3a2a1a))
	case IOldKnife:
		m.Line(2, 13, 7, 8, e.Hex(0x3a3028))
		m.Line(7, 8, 14, 2, e.Hex(0x4a4a50))
		m.Line(8, 8, 14, 3, e.Hex(0x6a6a70))
	default:
		return false
	}
	return true
}

// sinkFinds: what the river held before the story, laid down once per
// world from its seed.
func (w *World) sinkFinds() {
	if w.SunkLaid {
		return
	}
	w.SunkLaid = true
	m := w.Over
	if m == nil {
		return
	}
	r := e.NewRand(w.Seed*0x51ed27 + 77)
	finds := []struct {
		id  ItemID
		why string
	}{
		{IHorseshoe, "thrown in a ford"}, {IOldKnife, "lost off a boat"}, {IDominionCoin, "an old coin dropped long ago"},
		{IPotsherd, "a broken jar"}, {IHorseshoe, "lost at the crossing"}, {IOldBones, "something that drowned"},
	}
	var water []int
	for i, t := range m.T {
		if Tile(t).IsWater() && !m.pond[i] {
			water = append(water, i)
		}
	}
	if len(water) == 0 {
		return
	}
	for _, f := range finds {
		i := water[r.Intn(len(water))]
		w.Sunk = append(w.Sunk, &SunkThing{TX: i % m.W, TY: i / m.W, Item: f.id, Why: f.why})
	}
}

// sinkInRiver: something goes into the water and stays there.
func (w *World) sinkInRiver(tx, ty int, id ItemID, why string) {
	w.Sunk = append(w.Sunk, &SunkThing{TX: tx, TY: ty, Item: id, Why: why})
	if len(w.Sunk) > 60 {
		w.Sunk = w.Sunk[len(w.Sunk)-60:]
	}
}

// snag: a cast dragged near something on the bed may hook it. Returns it,
// gone from the river, or nil.
func (w *World) snag(tx, ty int) *SunkThing {
	for i, s := range w.Sunk {
		if abs(s.TX-tx) <= 1 && abs(s.TY-ty) <= 1 && w.amb().Chance(0.06) {
			w.Sunk = append(w.Sunk[:i], w.Sunk[i+1:]...)
			return s
		}
	}
	return nil
}

// landSnag: what came up on the hook instead of a fish.
func (w *World) landSnag(a *Actor, s *SunkThing) {
	a.Inv.Add(s.Item, 1)
	w.Float(a.Map, a.X, a.Y-36, "+"+Items[s.Item].Name, 0xd8c8a0)
	w.Toast(fmt.Sprintf("Snagged on something... you haul up %s, %s.", aOrAn(lower(Items[s.Item].Name)), s.Why), 0xd8c8a0)
	w.Sound("splash", a)
}

// --------------------------------------------------------------------------
// The fishers' knowledge

// noteAngler: someone landed a fish: they know that kind a little better.
func (w *World) noteAngler(a *Actor, fi int) {
	if a.NPC == nil {
		return
	}
	if w.AnglerLog == nil {
		w.AnglerLog = map[int]map[string]int{}
	}
	if w.AnglerLog[a.ID] == nil {
		w.AnglerLog[a.ID] = map[string]int{}
	}
	w.AnglerLog[a.ID][Fishes[fi].Key]++
}

// knowsFish: the kinds someone has landed often enough to know.
func (w *World) knowsFish(a *Actor) []int {
	var out []int
	for fi, f := range Fishes {
		if w.AnglerLog[a.ID][f.Key] >= 5 {
			out = append(out, fi)
		}
	}
	return out
}

// mayTeachFishing: a fisher who's a friend, and hasn't taught you today.
func (w *World) mayTeachFishing(npc *Actor) bool {
	p := w.Player
	if npc.NPC == nil || npc.NPC.Role != RoleFisher || npc.Sleeping || p == nil || p.P == nil {
		return false
	}
	r := npc.NPC.Rel[p.ID]
	return r != nil && r.Aff >= 20 && p.P.LessonDay != w.Day()
}

// lightWords: dawn, day, dusk, night.
var lightWords = [...]string{"at dawn", "by day", "at dusk", "after dark"}

// fishTip: what a fisher says about a kind, from having caught them.
func fishTip(f *FishDef) string {
	best, bb := INone, 0.0
	for id, v := range f.Baits {
		if id != INone && (v > bb || v == bb && id < best) {
			best, bb = id, v
		}
	}
	when := []string{"at dawn and dusk", "by day", "after dark"}[f.Active]
	where := "close in"
	if f.Deep >= 0.6 {
		where = "out in the deep water"
	}
	season := map[int]string{TempCold: "even in the cold", TempCool: "most of the year", TempWarm: "in the warm months"}[f.Temp]
	bait := "anything"
	if best != INone {
		bait = lower(Items[best].Name)
	}
	return fmt.Sprintf("%s: %s, %s, %s. Try %s.", capFirst(f.Plural), when, where, season, bait)
}

// LearnFishing: a lesson at the fisher's side.
func (w *World) LearnFishing(npc *Actor) string {
	p := w.Player
	if !w.mayTeachFishing(npc) {
		return ""
	}
	p.P.LessonDay = w.Day()
	p.P.GrowSkill("fishing", 2.5)
	known := w.knowsFish(npc)
	var fresh []int
	for _, fi := range known {
		if !hasStr(p.P.FishLessons, Fishes[fi].Key) {
			fresh = append(fresh, fi)
		}
	}
	name := firstName(npc.Name)
	if len(fresh) == 0 {
		return fmt.Sprintf("You fish beside %s a while, watching how they read the water. (Fishing improves.) They've nothing new to tell you about the fish: you know what they know.", name)
	}
	fi := fresh[w.Rng.Intn(len(fresh))]
	p.P.FishLessons = append(p.P.FishLessons, Fishes[fi].Key)
	return fmt.Sprintf("You fish beside %s a while. (Fishing improves.) \"%s\"", name, fishTip(Fishes[fi]))
}

func hasStr(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// --------------------------------------------------------------------------
// Seeing the fish

// drawFishShadows: the dark shapes of fish in the clear shallows near you,
// as many as live in that reach.
func (g *Game) drawFishShadows(fb *Img) {
	w := g.W
	if w == nil || w.Player == nil || w.Eco == nil {
		return
	}
	p := w.Player
	m := p.Map
	if m != w.Over || w.lightNow() == LightNight || w.Weather.Rain > 0.3 || w.Weather.Kind == WStorm {
		return
	}
	ptx, pty := p.TileXY()
	for ty := pty - 6; ty <= pty+6; ty++ {
		for tx := ptx - 11; tx <= ptx+11; tx++ {
			cnt := w.fishSeen(m, tx, ty)
			for i := 0; i < cnt; i++ {
				ph := e.Rnd01(tx*7+i, ty, 517) * 6.28
				fx := float64(tx*TS) + 4 + e.Rnd01(tx, ty*3+i, 41)*(TS-8) + math.Sin(w.Clock*0.6+ph)*3
				fy := float64(ty*TS) + 4 + e.Rnd01(tx+i, ty, 77)*(TS-8) + math.Cos(w.Clock*0.4+ph)*1.5
				sx, sy := g.worldToScreen(fx, fy)
				dir := 1
				if math.Cos(w.Clock*0.6+ph) < 0 {
					dir = -1
				}
				fb.BlendRect(sx-3, sy, 6, 2, e.WithAlpha(0x0c1820, 140))
				fb.BlendRect(sx-3*dir-dir, sy, 1, 2, e.WithAlpha(0x0c1820, 110))
			}
		}
	}
}

// fishLessonLine: the bestiary's note of what you were taught.
func (w *World) fishLessonLine(fi int) string {
	p := w.Player
	if p == nil || p.P == nil || !hasStr(p.P.FishLessons, Fishes[fi].Key) {
		return ""
	}
	return "What the fisher told you: " + strings.TrimSuffix(fishTip(Fishes[fi]), ".") + "."
}

// fishSeen: how many fish show in a tile of clear shallow water: a few at
// most, as many as the water holds (each tile's own share, the same each
// look).
func (w *World) fishSeen(m *Map, tx, ty int) int {
	if w.Eco == nil || !m.In(tx, ty) || m.At(tx, ty) != TWater {
		return 0
	}
	c := FishCast{Region: w.ecoRegionAt(m, float64(tx*TS), float64(ty*TS)), Pond: w.pondAt(m, tx, ty)}
	rg := w.Eco.waterOf(c)
	if rg == nil || len(rg.Fish) != len(Fishes) || rg.Water <= 0 {
		return 0
	}
	dens := 0.0
	for fi, f := range Fishes {
		if f.Deep < 0.5 && f.AvgOz >= 2 {
			dens += rg.Fish[fi].Adult / rg.Water
		}
	}
	n := dens * 0.12
	cnt := int(n)
	if e.Rnd01(tx, ty, 913) < n-float64(cnt) {
		cnt++
	}
	return min(cnt, 3)
}
