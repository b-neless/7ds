package game

import (
	"fmt"

	e "github.com/b-neless/7ds/engine"
)

// Cradles (BIRTH §52). A cradle is furniture like any other: made at a
// bench from wood and a little cloth (a cradle kit), or by a family
// readying for a child, and set down in the home. A family expecting a
// baby makes one before the birth if they've the wood (from the house, or
// bought at the store with their own coin); a family that can't lays the
// baby in the parents' bed instead. Nothing appears by itself.

func init() {
	Items[ICradleKit] = &ItemDef{Name: "Cradle kit", Cat: CatMisc, Price: 18, Desc: "A rocking cradle in pieces, with a small blanket. Use it in your home to set it up: a baby sleeps in it."}
	ic := e.NewImage(16, 16)
	paintCradleKitIcon(ic)
	Items[ICradleKit].Icon = ic
	Recipes = append(Recipes, Recipe{ICradleKit, 1, StBench, map[ItemID]int{IWood: 3, ICloth: 1}, 3})
	furnitureKits = append(furnitureKits, ICradleKit)
}

// PaintCradle: a little wooden cradle on rockers, a blanket folded in it.
func PaintCradle() *Img {
	m := e.NewImage(22, 18)
	wood, dark := e.Hex(0x9a6a3a), e.Hex(0x6a4424)
	m.FillEllipse(1, 13, 20, 5, dark) // the rockers
	m.FillEllipse(2, 13, 18, 3, e.Hex(0x2a1a10))
	shadedRect(m, 2, 5, 18, 9, wood)
	m.FillRect(2, 5, 18, 2, e.Lighten(wood, 0.25))
	m.FillRect(2, 3, 3, 10, dark) // the head-board
	m.FillRect(5, 6, 13, 4, e.Hex(0xe8d8b8))
	m.FillRect(5, 8, 13, 3, e.Hex(0x8ab0d0)) // the blanket
	m.Outline(cOutline)
	return m
}

// cradleObject: the cradle as it's set down.
func (w *World) cradleObject(m *Map, tx, ty int) *Object {
	o := w.put(m, OCradle, tx, ty, 0, 0, single(PaintCradle(), 11, 17))
	o.Name = "Cradle"
	o.addSpot(0, -4, DirDown, SpSleep)
	return o
}

// paintCradleKitIcon: the kit's icon.
func paintCradleKitIcon(m *Img) {
	wood := e.Hex(0x9a6a3a)
	m.FillEllipse(2, 10, 12, 4, e.Hex(0x6a4424))
	m.FillRect(3, 5, 10, 6, wood)
	m.FillRect(5, 6, 6, 2, e.Hex(0x8ab0d0))
	m.Outline(cOutline)
}

// readyForBaby, each day: a family expecting (or with a little one and no
// cradle) makes one, if they can.
func (w *World) readyForBaby() {
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || n.Home == nil || n.Region != "" {
			continue // (a family out in the realm readies what it can: liveplace.go)
		}
		expecting := n.Expecting > 0
		baby := false
		for _, id := range n.Children {
			if c := w.actorByID(id); c != nil && w.careAge(c) {
				baby = true
			}
		}
		if !expecting && !baby {
			continue
		}
		if w.objIn(n.Home, OCradle) != nil {
			continue
		}
		w.makeFamilyCradle(a)
	}
}

// makeFamilyCradle: one of the household makes it, from wood the house
// has, or bought.
func (w *World) makeFamilyCradle(a *Actor) bool {
	if lp := w.livePlace(a.NPC.Region); lp != nil && lp.Facts != nil && w.cultureOf(lp.Facts.S.Kingdom).CoSleep {
		return false // where a baby sleeps in with its mother, no cradle's made (culture.go)
	}
	home := a.NPC.Home
	maker := a
	if sp := w.actorByID(a.NPC.Spouse); sp != nil && sp.NPC != nil && !sp.NPC.Dead && w.livingFree(sp) {
		maker = sp // often the other one, while she rests
	}
	need := 3
	got := 0
	for _, src := range []func() bool{
		func() bool { return maker.Inv != nil && maker.Inv.Take(IWood, 1) },
		func() bool {
			if pan := w.pantryOf(home); pan != nil && pan.Items[IWood] > 0 {
				pan.Items[IWood]--
				return true
			}
			return false
		},
		func() bool { return w.takeFromHomeChest(a, IWood) },
	} {
		for got < need && src() {
			got++
		}
	}
	if got < need {
		if b := w.BuildingByKind(BStore); b != nil && b.Stock[IWood] >= need-got && maker.Coins >= (need-got)*max(1, Items[IWood].Price) {
			cost := (need - got) * max(1, Items[IWood].Price)
			maker.Coins -= cost
			b.Stock[IWood] -= need - got
			if b.Owner != nil {
				b.Owner.Coins += cost
			}
			got = need
		}
	}
	if got < need {
		// timber from the woodcutter's pile, paid for
		if crate := w.objNamedKind(w.Over, OCrate, 34, 15); crate != nil && crate.Items[IWood] >= need-got {
			cost := (need - got) * max(1, Items[IWood].Price)
			if maker.Coins >= cost {
				maker.Coins -= cost
				crate.Items[IWood] -= need - got
				for _, wc := range w.Actors {
					if wc.NPC != nil && wc.NPC.Role == RoleWoodcutter && !wc.NPC.Dead {
						wc.Coins += cost
						break
					}
				}
				got = need
			}
		}
	}
	if got < need {
		return false // the baby will sleep in the parents' bed
	}
	tx, ty, ok := w.freeTileIn(home, a.NPC.Bed)
	if !ok {
		return false
	}
	o := w.cradleObject(home.Map, tx, ty)
	o.Placed, o.Kit, o.Owner = true, ICradleKit, maker
	maker.NPC.Remember(w, MemChild, a.ID, 0.4, fmt.Sprintf("made a cradle for the baby, %s", w.DateString()))
	return true
}

// freeTileIn: a free floor tile in a building, near something if given.
func (w *World) freeTileIn(b *Building, near *Object) (int, int, bool) {
	m := b.Map
	bx, by := -1, -1
	best := 1 << 30
	for y := b.Y + 1; y < b.Y+b.H-1; y++ {
		for x := b.X + 1; x < b.X+b.W-1; x++ {
			if !m.In(x, y) || m.BldAt(x, y) != b.ID || !m.Walkable(x, y) || w.objAtTile(m, x, y) != nil || m.At(x, y) == TDoorway {
				continue
			}
			if !m.Walkable(x, y+1) || !w.keepsWayClear(b, x, y) {
				continue // keep the way in clear, and every bit of the floor reachable
			}
			d := 0
			if near != nil {
				d = (x-near.TX)*(x-near.TX) + (y-near.TY)*(y-near.TY)
			}
			if d < best {
				best, bx, by = d, x, y
			}
		}
	}
	return bx, by, bx >= 0
}

// keepsWayClear: whether putting something on a tile of a building's floor
// leaves the rest of the floor all reachable from the door (in a cramped
// room, one thing in the wrong place shuts a bed or a cradle off, and
// nobody can get to the baby).
func (w *World) keepsWayClear(b *Building, bx, by int) bool {
	return w.keepsWayClearOf(b, [][2]int{{bx, by}})
}

// keepsWayClearOf: the same, for something covering several tiles.
func (w *World) keepsWayClearOf(b *Building, tiles [][2]int) bool {
	m := b.Map
	covered := func(x, y int) bool {
		for _, t := range tiles {
			if t[0] == x && t[1] == y {
				return true
			}
		}
		return false
	}
	count := func(skip bool) int {
		sx, sy := -1, -1
		for x := b.X; x < b.X+b.W && sx < 0; x++ {
			for _, y := range []int{b.Y + b.H - 1, b.Y + b.H - 2} {
				if m.In(x, y) && m.At(x, y) == TDoorway {
					sx, sy = x, y
					break
				}
			}
		}
		if sx < 0 {
			return -1 // (no doorway found: nothing to keep clear to)
		}
		seen := map[int]bool{sy*m.W + sx: true}
		q := [][2]int{{sx, sy}}
		for len(q) > 0 {
			c := q[0]
			q = q[1:]
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				x, y := c[0]+d[0], c[1]+d[1]
				if !m.In(x, y) || seen[y*m.W+x] || m.BldAt(x, y) != b.ID || !m.Walkable(x, y) || skip && covered(x, y) {
					continue
				}
				seen[y*m.W+x] = true
				q = append(q, [2]int{x, y})
			}
		}
		return len(seen)
	}
	before := count(false)
	if before < 0 {
		return true
	}
	n := 0
	for _, t := range tiles {
		if m.In(t[0], t[1]) && m.Walkable(t[0], t[1]) {
			n++
		}
	}
	return count(true) >= before-n
}
