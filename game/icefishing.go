package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Ice fishing. Once the shallows of the Wend freeze, the bank spots face
// ice instead of water. Stand on (or at the edge of) the ice with an axe
// or a pick in hand and hack a hole; then fish through it like anywhere
// else. Under the ice the perch and the pike still feed, the summer fish
// are gone, and after dark the burbot comes up: a whiskered winter fish
// that bites nowhere else. Wen cuts his own holes in front of his spots
// and sits over them through the cold months. A skin of new ice closes
// every hole overnight, so a hole lasts the day you cut it.

func init() {
	Items[IBurbot] = &ItemDef{Name: "Burbot", Cat: CatFood, Price: 15, Food: 26, Held: HFish,
		Desc: "A mottled, whiskered winter fish that bites only under the ice, best after dark. Firm white flesh."}
	finishItems(IBurbot)
}

func paintIceFishIcon(m *Img, id ItemID) bool {
	if id != IBurbot {
		return false
	}
	body, belly, mott := e.Hex(0x7a7040), e.Hex(0xd0c890), e.Hex(0x45401e)
	m.FillEllipse(1, 5, 12, 6, body)
	m.FillEllipse(2, 8, 10, 3, belly)
	m.FillRect(11, 6, 4, 4, body) // the long tail fin
	m.VLine(15, 5, 10, body)
	for _, p := range [][2]int{{5, 6}, {8, 7}, {10, 6}, {7, 5}, {12, 7}} {
		m.Set(p[0], p[1], mott)
	}
	m.Set(3, 7, cOutline) // eye
	m.Set(1, 10, mott)    // the chin barbel
	m.Set(1, 11, mott)
	return true
}

// iceHoleImg: a round black hole in the ice, chips heaped round it.
// Painted at native size: a tile is 16 art pixels.
func iceHoleImg() *Art {
	m := e.NewImage(14, 10)
	chip, rim, edge := e.Hex(0xf4fafe), e.Hex(0xb8d8ec), e.Hex(0x6a98bc)
	m.FillEllipse(1, 1, 12, 8, chip) // the heap of chipped ice
	m.FillEllipse(2, 2, 10, 6, rim)
	m.FillEllipse(3, 3, 8, 4, edge) // the cut wall going down
	m.FillEllipse(3, 4, 8, 3, e.Hex(0x10263e))
	m.Set(5, 4, e.Hex(0x3c6a90)) // a glint on the black water
	m.Set(6, 4, e.Hex(0x3c6a90))
	for _, p := range [][2]int{{0, 5}, {13, 4}, {3, 9}, {10, 9}, {12, 7}, {1, 2}} {
		m.Set(p[0], p[1], chip) // loose chips thrown about
	}
	for _, p := range [][2]int{{2, 7}, {11, 6}, {7, 8}} {
		m.Set(p[0], p[1], rim)
	}
	a := single(m, 7, 13)
	a.Native = true
	return a
}

// iceTool: an axe or a pick in hand will cut ice.
func iceTool(a *Actor) bool {
	return a.P != nil && (baseItem(a.P.Weapon) == IAxe || baseItem(a.P.Weapon) == IPickaxe)
}

// iceAhead: a sound sheet of ice in front of you, clear to cut.
func (w *World) iceAhead(a *Actor) (int, int, bool) {
	m := a.Map
	if m == nil || m.Indoor || m.Under || a.InBoat != nil {
		return 0, 0, false
	}
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	nx, ny := tx+int(math.Round(fx)), ty+int(math.Round(fy))
	if !m.In(nx, ny) || m.At(nx, ny) != TIce || m.BldAt(nx, ny) >= 0 || w.objAtTile(m, nx, ny) != nil {
		return 0, 0, false
	}
	if w.thawing(m, int32(ny*m.W+nx)) {
		return 0, 0, false // a spell's ice, melting already
	}
	return nx, ny, true
}

// placeIceHole opens the ice at a tile.
func (w *World) placeIceHole(m *Map, tx, ty int, by *Actor) *Object {
	o := w.put(m, OIceHole, tx, ty, 1, 1, iceHoleImg())
	o.Flat = true
	o.Owner = by
	return o
}

// CutIceHole: hack a fishing hole in the ice in front of you.
func (w *World) CutIceHole(a *Actor) string {
	tx, ty, ok := w.iceAhead(a)
	if !ok {
		return "Face a sheet of ice to cut a hole in it."
	}
	if !iceTool(a) {
		return "You'd need an axe or a pick to get through ice this thick."
	}
	if a.St < 15 {
		return "You're too winded to hack through ice. Catch your breath first."
	}
	a.St -= 15
	for i := 0; i < 3; i++ {
		w.wearHit(a, true)
	}
	a.PlayAnim(AnWork, Items[a.P.Weapon].Weapon.Held, 1.2)
	o := w.placeIceHole(a.Map, tx, ty, a)
	w.Sound("ice", a)
	w.EmitAmb(a.Map, PDebris, o.X, o.Y-16, 4, 10, 0xe8f4fc)
	w.EmitAmb(a.Map, PSplash, o.X, o.Y-16, 0, 3, 0x6a9ac0)
	return "You chop and chip until black water wells up through the ice. A fishing hole."
}

// iceHoleAhead: the hole you're fishing over, if any.
func (w *World) iceHoleAhead(a *Actor) *Object {
	if a.Map == nil {
		return nil
	}
	fx, fy := dirVec(a.Dir)
	px, py := a.X+fx*24, a.Y+fy*20
	var best *Object
	bd := 40.0
	for _, o := range a.Map.Objects {
		if o.Kind != OIceHole || o.Hidden {
			continue
		}
		if d := dist(px, py, o.X, o.Y-16); d < bd {
			best, bd = o, d
		}
	}
	return best
}

// IceCatch: what bites under the ice.
func (w *World) IceCatch(a *Actor) ItemID {
	h := w.Hour()
	dark := h >= 16 || h < 8
	type bite struct {
		id ItemID
		wt float64
	}
	bites := []bite{{IFish, 3}, {IPerch, 4}, {IPike, 1.5}, {IBurbot, 1}}
	if dark {
		bites[3].wt = 4 // the burbot feeds in the dark
	}
	total := 0.0
	for _, b := range bites {
		total += b.wt
	}
	r := w.amb().Float() * total
	for _, b := range bites {
		if r < b.wt {
			return b.id
		}
		r -= b.wt
	}
	return IPerch
}

// iceHolesDay: overnight a skin of new ice closes every hole, and by the
// thaw there's no ice left to have holes in.
func (w *World) iceHolesDay() {
	for _, m := range w.Maps {
		for _, o := range append([]*Object(nil), m.Objects...) {
			if o.Kind == OIceHole {
				w.RemoveObject(o)
			}
		}
	}
}

// fishSpotIce: the water in front of a bank spot has frozen. It returns the
// tile, and the hole cut there if there is one.
func (w *World) fishSpotIce(o *Object) (int, int, *Object, bool) {
	tx, ty := o.TX+dirOfSpot(o), o.TY
	m := o.Map
	if m.At(tx, ty) != TIce {
		return 0, 0, nil, false
	}
	for _, h := range m.Objects {
		if h.Kind == OIceHole && !h.Hidden && h.TX == tx && h.TY == ty {
			return tx, ty, h, true
		}
	}
	return tx, ty, nil, true
}

// iceFisherSteps: Wen's winter: a hole in front of his spot, then a long
// cold sit over it.
func (w *World) iceFisherSteps(a *Actor, s *Object) []*Step {
	tx, ty, hole, frozen := w.fishSpotIce(s)
	if !frozen {
		return nil
	}
	st := []*Step{goObj(s, SpUse)}
	if hole == nil {
		st = append(st, use(AnWork, HAxe, 8, func(w *World, a *Actor) bool {
			if w.objAtTile(s.Map, tx, ty) == nil && s.Map.At(tx, ty) == TIce {
				h := w.placeIceHole(s.Map, tx, ty, a)
				w.Sound("ice", a)
				w.EmitAmb(s.Map, PDebris, h.X, h.Y-16, 4, 8, 0xe8f4fc)
			}
			return true
		}))
	}
	st = append(st, useTick(AnFish, HRod, 50, func(w *World, a *Actor, dm float64) {
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.02) {
			a.Say(pickAmb(w, "Cold enough to freeze the line.", "They're down there. Sulking.", "Burbot after dark. Worth the chill."), 2.5)
		}
	}, func(w *World, a *Actor) bool {
		got := 0
		for cast := 0; cast < 3; cast++ {
			if id, _ := w.npcCast(a, s.Map, tx, ty, 0.8); id != INone {
				a.Inv.Add(id, 1)
				got++
			}
		}
		w.tallyFishing(s.Map, tx, ty, 3, got)
		return true
	}))
	return st
}
