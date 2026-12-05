package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Worms after rain. While it rains (spring to autumn), earthworms come up
// out of the wet ground on the grass and paths around you; they stay a
// couple of hours after the rain stops before they burrow back down. Pick
// them up: carried, they bait your hook (one a cast), and fish bite
// better on a worm. Hens love them too.

const wormMax = 8

func init() {
	Items[IWorm] = &ItemDef{Name: "Earthworm", Cat: CatMaterial, Price: 1,
		Desc: "Fat and wriggling, fresh up from the wet. Carry worms and you bait your hook with them: fish bite better on a worm."}
	finishItems(IWorm)
	sp := &petSpeciesList[PetHen]
	sp.Likes = append(sp.Likes[:2:2], append([]ItemID{IWorm}, sp.Likes[2:]...)...) // after grain, before scraps
}

func paintWormIcon(m *Img, id ItemID) bool {
	if id != IWorm {
		return false
	}
	c, d := e.Hex(0xd88a8a), e.Hex(0xa85a5a)
	pts := [][2]int{{2, 10}, {3, 9}, {4, 8}, {5, 8}, {6, 9}, {7, 10}, {8, 10}, {9, 9}, {10, 8}, {11, 7}, {12, 7}, {13, 8}}
	for _, p := range pts {
		m.FillRect(p[0], p[1], 2, 2, c)
		m.Set(p[0], p[1]+1, d)
	}
	m.Set(13, 8, e.Hex(0xe8a8a8))
	return true
}

// wormArt: a pink squiggle in the mud, two frames of wriggle.
func wormArt() *Art {
	frame := func(k int) *Img {
		m := e.NewImage(8, 4)
		c, d := e.Hex(0xd88a8a), e.Hex(0x9a5050)
		for x := 0; x < 7; x++ {
			y := 1 + (x/2+k)%2
			m.Set(x, y, c)
			m.Set(x, y+1, d)
		}
		return m
	}
	a := &Art{Frames: []*Img{frame(0), frame(1)}, OX: 4, OY: 12, Native: true}
	return a
}

// wormTick: once a game minute. Rain brings them up; dry weather sends
// them down again.
func (w *World) wormTick() {
	p := w.Player
	if p == nil || p.Map != w.Over {
		return
	}
	m := w.Over
	worms := w.ObjectsOf(m, OWorm)
	for _, o := range worms {
		if !w.Weather.Raining() && w.Clock > o.Growth {
			w.RemoveObject(o) // burrowed back down
		}
	}
	if !w.Weather.Raining() || w.Season() == 3 || len(worms) >= wormMax || !w.amb().Chance(0.12) {
		return
	}
	r := w.amb()
	tx, ty := p.TileXY()
	for k := 0; k < 10; k++ {
		x, y := tx+r.Intn(17)-8, ty+r.Intn(13)-6
		t := m.At(x, y)
		if !m.In(x, y) || !(t == TGrass || t == TDirt || t == TFarm) || !m.Walkable(x, y) || m.BldAt(x, y) >= 0 || w.objAtTile(m, x, y) != nil {
			continue
		}
		o := w.put(m, OWorm, x, y, 0, 0, wormArt())
		o.Flat = true
		o.AnimRate = 2
		o.Growth = w.Clock + 120 // stays two hours after the rain stops
		return
	}
}

// keepWormsUp: while it rains, the worms out stay out.
func (w *World) keepWormsUp() {
	if !w.Weather.Raining() {
		return
	}
	for _, o := range w.ObjectsOf(w.Over, OWorm) {
		o.Growth = w.Clock + 120
	}
}

// PickWorm puts a worm in your bait tin.
func (w *World) PickWorm(a *Actor, o *Object) string {
	if o.Kind != OWorm || o.Hidden {
		return ""
	}
	w.RemoveObject(o)
	a.Inv.Add(IWorm, 1)
	a.PlayAnim(AnFarm, HNone, 0.5)
	n := a.Inv.Count(IWorm)
	if n == 1 {
		return "You pick up a fat earthworm. Bait for your hook."
	}
	return "Another worm for the tin (" + itoa(n) + ")."
}

// baitOdds: how a worm on the hook changes a bite's odds.
func baitOdds(odds float64, baited bool) float64 {
	if !baited {
		return odds
	}
	return odds + (1-odds)*0.4
}
