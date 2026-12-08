package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Picnics. On a fine summer Restday afternoon some of the village's
// families take a blanket and a basket out to the meadow: the grown-ups
// sit and eat and talk, the children tear about round the blanket. When
// the afternoon's done they pack it up and go home.

const (
	picnicFrom = 12.5
	picnicTo   = 16.5
)

// picnicWeather: a summer Restday afternoon fit for it.
func (w *World) picnicWeather() bool {
	h := w.Hour()
	return w.Season() == 1 && w.IsRestDay() && h >= picnicFrom && h < picnicTo && !w.Weather.Raining() && w.Weather.Cloud < 0.7
}

// picnicArt: a checked blanket with a basket on it, at the game's scale.
func picnicArt(seed int) *Art {
	cols := []uint32{0xc83c3c, 0x3c6eb8, 0x4a9a4a, 0xd8a030}
	r := hueRamp(cols[seed%len(cols)])
	m := e.NewImage(24, 15)
	m.FillRect(0, 0, 24, 15, r[rBase])
	cream := hueRamp(0xf0ece0)
	for y := 0; y < 15; y += 3 {
		for x := (y / 3 % 2) * 3; x < 24; x += 6 {
			m.FillRect(x, y, 3, 3, cream[rBase])
		}
	}
	m.HLine(0, 23, 14, r[rShade])
	basket := hueRamp(0xb08040)
	m.FillEllipse(15, 2, 7, 5, basket[rBase]) // the basket
	m.HLine(16, 20, 3, basket[rDark])
	m.Set(17, 4, basket[rLight])
	m.FillEllipse(4, 8, 3, 3, e.Hex(0xd84030)) // an apple or two
	m.FillEllipse(7, 9, 3, 3, e.Hex(0xc83020))
	m.Set(5, 8, e.Hex(0xf08070))
	return nativeArt(12, 13, m)
}

// household: everyone who lives in a house.
func (w *World) household(b *Building) []*Actor {
	var out []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Home == b && !a.Removed && !a.NPC.Dead {
			out = append(out, a)
		}
	}
	return out
}

// planPicnic: start the family's picnic, or join it.
func (w *World) planPicnic(a *Actor) *Activity {
	n := a.NPC
	if !w.picnicWeather() || n.Home == nil || n.Companion || a.Map != w.Over {
		return nil
	}
	b := n.Home
	if b.Kind == BTavern || b.Kind == BWarden || b.Kind == BChapel {
		return nil
	}
	if w.picnics == nil {
		w.picnics = map[*Building]*Object{}
	}
	blanket := w.picnics[b]
	if blanket == nil {
		// on a fine Restday somebody always goes; after that, half of them
		if b.picnicked == w.today1() || len(w.household(b)) < 2 || (len(w.picnics) > 0 && !w.Rng.Chance(0.5)) {
			b.picnicked = w.today1() // they've decided, one way or the other
			return nil
		}
		b.picnicked = w.today1()
		x, y, ok := w.openGround(a, 22)
		if !ok {
			return nil
		}
		tx, ty := int(x)/TS, int(y)/TS
		blanket = w.put(w.Over, OProp, tx, ty, 0, 0, picnicArt(b.ID))
		blanket.Flat = true
		blanket.Name = "Picnic blanket"
		w.picnics[b] = blanket
	}
	until := float64(int(w.Clock/1440))*1440 + picnicTo*60
	r := w.Rng
	if isChild(a) {
		var st []*Step
		for i := 0; i < 5; i++ {
			st = append(st, runTo(w.Over, blanket.X+r.FRange(-4, 4)*TS, blanket.Y+r.FRange(-3, 3)*TS),
				useTick(AnIdle, HNone, 1+r.Float()*2, func(w *World, a *Actor, dm float64) {
					if a.BubbleT <= 0 && w.amb().Chance(dm*0.15) {
						a.Say(pickAmb(w, "Can't catch me!", "Is there more cake?", "I found a frog!", "Race you to the tree!"), 2)
					}
				}, nil))
		}
		act := newAct(ActPlay, "playing by the picnic", st...)
		act.Until = until
		return act
	}
	x := blanket.X + r.FRange(-18, 18)
	y := blanket.Y - 14 + r.FRange(-6, 6)
	act := newAct(ActRelax, "picnicking", goTo(w.Over, x, y), &Step{Kind: SFace, X: blanket.X, Y: blanket.Y - 14},
		useTick(AnSit, HNone, 120, func(w *World, a *Actor, dm float64) {
			if w.amb().Chance(dm * 0.1) {
				a.SetAnim(AnEat, HNone)
			}
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.04) {
				a.Say(pickAmb(w, "Pass the bread, love.", "This is the life.", "Look at that sky.", "Don't let the wasps at the jam."), 2.5)
			}
		}, nil))
	act.Until = until
	return act
}

// picnicTick packs the blankets away when the afternoon's over.
func (w *World) picnicTick() {
	if len(w.picnics) == 0 || w.picnicWeather() {
		return
	}
	for b, o := range w.picnics {
		w.RemoveObject(o)
		delete(w.picnics, b)
	}
}
