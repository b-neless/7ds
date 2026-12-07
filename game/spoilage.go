package game

import (
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Food that doesn't keep. Fresh fish, raw meat and milk go off in a few
// days in your bag, soft fruit and mushrooms a little slower, eggs hardly
// at all. Stored in a pantry, crate or chest in your own house it keeps
// twice as long, winter's cold doubles that again, and summer heat
// shortens it. Cooked dishes, bread, preserves, cheese, smoked eel and
// the hardy crops (apples, roots, cabbages, pumpkins, nuts) keep. What
// turns becomes spoiled food: the hens will eat it, and dug in round one
// of your crops it feeds the soil, so the bed grows faster. How fast
// things turn follows the survival setting: never when needs are off,
// half as fast on Gentle.

func init() {
	Items[ISpoiled] = &ItemDef{Name: "Spoiled food", Cat: CatMaterial, Price: 0,
		Desc: "Gone off: not fit to eat. Hens will peck at it, and dug in round one of your crops it feeds the soil."}
	finishItems(ISpoiled)
	sp := &petSpeciesList[PetHen]
	sp.Likes = append(sp.Likes, ISpoiled) // scraps for the hens, after grain
}

func paintSpoiledIcon(m *Img, id ItemID) bool {
	if id != ISpoiled {
		return false
	}
	m.FillEllipse(2, 7, 12, 7, e.Hex(0x6a5a3a))
	m.FillEllipse(3, 6, 6, 4, e.Hex(0x7a7a3a))
	m.FillEllipse(8, 8, 5, 4, e.Hex(0x5a4a30))
	for _, p := range [][2]int{{4, 8}, {9, 7}, {7, 11}, {11, 10}} {
		m.Set(p[0], p[1], e.Hex(0x9aa860)) // mould
	}
	m.Set(6, 3, e.Hex(0x3a3a2a)) // a fly
	m.Set(5, 2, e.Hex(0x9ab0c0))
	m.Set(7, 2, e.Hex(0x9ab0c0))
	return true
}

// perishRate: the chance a day that one of these goes off in your bag
// (normal survival, spring or autumn). Zero keeps.
func perishRate(id ItemID) float64 {
	switch id {
	case IFish, IPerch, IPike, IEel, ISalmon, IBurbot, IRoach, IBream, ITench, ICarp, IChub, IGudgeon, IMinnow,
		IGrayling, ISturgeon, ICrayfish, IChar, IGlimmerdace, IBogjaw:
		return 0.25
	case IFriedFish, ICrayfishTails:
		return 0.12
	case IBreadPaste:
		return 0.35
	case IWorm, IGrub:
		return 0.05 // alive in a tin; loose, much faster (spoilDay)
	case IRabbitMeat, IVenison, IBoarMeat:
		return 0.2
	case IMilk:
		return 0.3
	case IAppleJuice:
		return 0.45
	case IBerries, IStrawberry:
		return 0.15
	case IMushroom, IRamsons:
		return 0.12
	case IEgg:
		return 0.03
	}
	return 0
}

// keepsLine: how long a food keeps, for its description.
func keepsLine(id ItemID, survival int) string {
	r := perishRate(id)
	if r <= 0 || survival <= 0 {
		return ""
	}
	switch {
	case r >= 0.2:
		return "Doesn't keep: a few days, longer in a pantry."
	case r >= 0.1:
		return "Keeps about a week; longer in a pantry."
	}
	return "Keeps for weeks."
}

// spoilFactor: the season and the survival setting.
func (w *World) spoilFactor() float64 {
	f := []float64{0, 0.5, 1, 1.3}[max(0, min(3, w.Survival))]
	switch w.Season() {
	case 1:
		f *= 1.3 // summer heat
		if w.scorcher(w.dayIndex()) && w.Weather.Outlook == OutFair {
			f *= 1.3 // and a scorcher on top
		}
	case 3:
		f *= 0.5 // winter keeps
	}
	return f
}

// homeStores: the pantries, crates and chests in your own house.
func (w *World) homeStores() []*Object {
	b := w.playerHouse()
	if b == nil {
		return nil
	}
	var out []*Object
	for _, o := range b.Map.Objects {
		if o.Bld != b.ID || o.Hidden || o.Items == nil {
			continue
		}
		switch o.Kind {
		case OPantry, OCrate, OChest, OBarrel, OSack:
			out = append(out, o)
		}
	}
	return out
}

// spoilDay: overnight, some of what doesn't keep goes off.
func (w *World) spoilDay() {
	p := w.Player
	if p == nil || p.P == nil || p.Inv == nil {
		return
	}
	f := w.spoilFactor()
	if f <= 0 {
		return
	}
	gone := map[ItemID]int{}
	turn := func(items map[ItemID]int, k float64) int {
		spoilt := 0
		for _, id := range sortedIDs(items) {
			r := perishRate(id) * f * k
			if liveBait(id) && k == 1 && p.Inv.Count(IBaitTin) == 0 {
				if p.Inv.Count(IPouch) > 0 {
					r *= 2 // damp moss in a pouch
				} else {
					r *= 5 // drying out in a pocket
				}
			}
			if (id == IMushroom || id == IRamsons || id == IBerries) && k == 1 && p.Inv.Count(IPouch) > 0 {
				r *= 0.5
			}
			if r <= 0 {
				continue
			}
			n := 0
			for i := 0; i < items[id]; i++ {
				if w.Rng.Chance(r) {
					n++
				}
			}
			if k == 1 {
				n = leafSave(p, id, n) // wrapped in leaves
			}
			if n > 0 {
				items[id] -= n
				if items[id] <= 0 {
					delete(items, id)
				}
				gone[id] += n
				spoilt += n
			}
		}
		return spoilt
	}
	bag, store := 1.0, 0.5
	if p.P.ColdKept != 0 && p.P.ColdKept >= w.dayIndex() {
		bag = 0.15 // kept cold by frost magic (threads_fx.go)
	}
	if p.P.HomeCold != 0 && p.P.HomeCold >= w.dayIndex() {
		store = 0.08
	}
	if n := turn(p.Inv.Items, bag); n > 0 {
		p.Inv.Add(ISpoiled, n)
	}
	for _, o := range w.homeStores() {
		if n := turn(o.Items, store); n > 0 {
			o.Items[ISpoiled] += n
		}
	}
	if st := p.P.Stall; st != nil && st.Goods != nil {
		turn(st.Goods, 1) // left out on the counter: gone to the crows
	}
	if len(gone) == 0 {
		return
	}
	if p.P.Spoiled == nil {
		p.P.Spoiled = map[ItemID]int{}
	}
	for id, n := range gone {
		p.P.Spoiled[id] += n
	}
}

// spoiledNote: what went off since you last heard, as a line; it clears
// the list.
func (w *World) spoiledNote() string {
	pd := w.Player.P
	if len(pd.Spoiled) == 0 {
		return ""
	}
	var parts []string
	for _, id := range sortedIDs(pd.Spoiled) {
		parts = append(parts, countName(id, pd.Spoiled[id]))
	}
	pd.Spoiled = nil
	return "Gone off: " + strings.Join(parts, ", ") + "."
}

// spoilTick: tell an awake player what turned in the night.
func (w *World) spoilTick() {
	p := w.Player
	if p == nil || p.P == nil || len(p.P.Spoiled) == 0 || p.Sleeping || p.Seat != nil {
		return
	}
	w.Toast(w.spoiledNote()+" (Cook it, salt it or keep it cool.)", 0xc8b890)
}

// Compost digs spoiled food in round one of your crops in front of you.
func (w *World) Compost(a *Actor) string {
	if a.Inv.Count(ISpoiled) == 0 {
		return ""
	}
	fx, fy := dirVec(a.Dir)
	px, py := a.X+fx*20, a.Y+fy*16
	var crop *Object
	bd := 30.0
	for _, o := range a.Map.Objects {
		if o.Kind == OCrop && o.Planted && o.Owner == a && !o.Hidden {
			if d := dist(px, py, o.X, o.Y-8); d < bd {
				crop, bd = o, d
			}
		}
	}
	if crop == nil {
		return "Face one of your crops to dig it in round the roots, or feed it to your hens."
	}
	if crop.Fed {
		return "That bed's already been fed. It'll take no more."
	}
	if crop.Stage >= 3 {
		return "That's ready to lift. Feed the next sowing instead."
	}
	a.Inv.Take(ISpoiled, 1)
	crop.Fed = true
	a.SetAnim(AnFarm, HNone)
	w.EmitAmb(crop.Map, PDust, crop.X, crop.Y-4, 2, 4, 0x6a5a3a)
	return "You dig the scraps in round the roots. It'll grow the faster for it."
}
