package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// A founding's camp, lived in (WORLD BIRTH §3-7, §24, §27; liveplace.go).
// Settlers out founding a new place live in the open while they build it:
// tents round a fire in a clearing, the timber and tools they've gathered,
// later a well and the first broken ground, a way back along the road they
// came by. A child born among them is born there, in their tent, with no
// roof but canvas. The camp is laid out from the founding as it stood when
// someone's life began there, and kept like any live place. Its people eat
// from the common store the founding keeps (its funds buy for it), and
// work at the common work, whatever their old trades were.

// campFacts: a founding's camp as it stands.
func (w *World) campFacts(fd *Founding) *TownFacts {
	f := &TownFacts{S: Settlement{Name: fd.Name, Kingdom: fd.Kingdom, Kind: "camp", Pop: fd.Settlers * familySize, Prosper: 15, X: fd.X, Y: fd.Y}}
	if r := w.Realm; r != nil {
		f.S.Biome = int(r.at(fd.X, fd.Y))
		if k := r.K(fd.Kingdom); k != nil {
			f.KName, f.KColor = k.Name, k.Color
		}
	}
	f.Stage = fd.Stage
	f.From = fd.From
	return f
}

// founding: the founding a camp belongs to (nil if none now).
func (w *World) founding(name string) *Founding {
	if w.Realm == nil {
		return nil
	}
	for _, fd := range w.Realm.Foundings {
		if fd.Name == name {
			return fd
		}
	}
	return nil
}

// layCamp: a founding's camp from its facts: a clearing, the fire, a tent
// to each household (theirs with their own bedrolls), the common store,
// what the founding has got to by then, and the road back.
func (w *World) layCamp(f *TownFacts, id string, homes []*LiveHome) *Map {
	s := &f.S
	r := w.townRng(s)
	W, H := 46, 34
	m := NewMap(id, s.Name, W, H, TGrass)
	m.Seed = uint32(r.Intn(1 << 30))
	m.Town = s.Name
	m.facAt = make([]int16, W*H)
	for i := range m.facAt {
		m.facAt[i] = -1
	}
	w.AddMap(m)
	cx, cy := W/2, H/2
	// the clearing, trodden to earth
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			dx, dy := float64(x-cx)/11, float64(y-cy)/7
			if dx*dx+dy*dy < 1 {
				m.Set(x, y, TDirt)
			}
		}
	}
	// the road back, west to the edge
	for x := 0; x < cx-8; x++ {
		m.Fill(x, cy+1, 1, 2, TDirt)
	}
	sign := w.put(m, OProp, 2, cy, 0, 0, signArt())
	sign.Name, sign.Town = "The road back to "+f.From, "gate"
	m.townSpawn = [2]float64{float64(3*TS + TS/2), float64((cy+1)*TS + TS/2)}
	// the fire in the middle, with logs to sit on
	fire := w.put(m, OCampfire, cx, cy, 1, 1, campfireArt())
	fire.AnimRate, fire.Light, fire.LightC, fire.Lit = 8, 110, 0xff8a30, true
	fire.Name = "The camp fire"
	fire.addSpot(0, 18, DirUp, SpSit).addSpot(-24, 0, DirRight, SpSit).addSpot(24, 0, DirLeft, SpSit)
	// the common store
	store := w.container(m, OCrate, cx+3, cy-2, PaintCrate(), map[ItemID]int{IBread: 6})
	store.Name, store.Town = "The common store", "store"
	// what the work has got to
	if f.Stage >= 1 {
		pile := w.put(m, OProp, cx-6, cy-4, 2, 1, nativeArt(7, 14, paintCrateN(uint32(cx+cy)%4)))
		pile.Name = "Timber and tools"
	}
	if f.Stage >= 3 {
		wl := w.put(m, OProp, cx+6, cy+3, 2, 1, wellArt())
		wl.Name, wl.Town = "The new well", "well"
		for y := cy + 7; y < cy+10 && y < H-1; y++ {
			m.Fill(cx-4, y, 9, 1, TFarm)
		}
	}
	// the tents: the households living as themselves first, round the fire
	ring := func(i, n int) (int, int) { return campRing(cx, cy, i, n) }
	n := f.Tents // (the same tents each time it's laid out, whoever's come since)
	if n == 0 {
		n = max(len(homes)+3, min(10, f.S.Pop/familySize))
		f.Tents = n
	}
	n = max(n, len(homes))
	for i := 0; i < n; i++ {
		tx, ty := ring(i, n)
		t := w.put(m, OTent, tx, ty, 0, 0, tentArt())
		t.Name = "A tent"
		if i < len(homes) {
			h := homes[i]
			t.Name = "The " + lastNameOf(h) + "s' tent"
			t.Var = h.House
			if h.X == 0 && h.Y == 0 {
				h.X, h.Y = tx-1, ty+1
			}
		}
	}
	// the woods round the clearing
	for i, tries := 0, 0; i < 40 && tries < 600; tries++ {
		x, y := r.Intn(W), r.Intn(H)
		if m.At(x, y) != TGrass || w.objAtTile(m, x, y) != nil {
			continue
		}
		if r.Chance(0.65) {
			o := w.put(m, OProp, x, y, 1, 1, TreeArt(r.Intn(3), uint32(r.Intn(1<<20))))
			o.Name = "Tree"
		} else {
			o := w.put(m, OProp, x, y, 0, 0, bushArt(uint32(r.Intn(1<<20)), false))
			o.Name = "Bush"
		}
		i++
	}
	_ = e.Hex
	return m
}

// campRing: where a camp's tent i of n stands, round the fire at cx, cy.
func campRing(cx, cy, i, n int) (int, int) {
	a := float64(i)/float64(max(n, 1))*2*math.Pi + 0.4
	return cx + int(math.Round(math.Cos(a)*8)), cy + int(math.Round(math.Sin(a)*4.5))
}

// lastNameOf: a home's family name (from its building's name, or its people).
func lastNameOf(h *LiveHome) string {
	if h.Family != "" {
		return h.Family
	}
	return "settler"
}

// campStoreDay: each day the founding's funds buy bread for the common
// store, as far as they go (a founding that's run out goes short).
func (w *World) campStoreDay() {
	for _, lp := range w.Live {
		if lp.Facts.S.Kind != "camp" {
			continue
		}
		m := w.liveMap(lp)
		if m == nil {
			continue
		}
		var store *Object
		for _, o := range m.Objects {
			if o.Town == "store" {
				store = o
			}
		}
		if store == nil {
			continue
		}
		people := 0
		for _, a := range w.Actors {
			if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.NPC.Region == lp.Name {
				people++
			}
		}
		want := 2*people - countFood(store.Items)
		fd := w.founding(lp.Name)
		if want <= 0 || fd == nil || fd.Fate != "" {
			continue
		}
		cost := 0.08 * float64(want) // the founding's funds are counted in the realm's units
		if fd.Funds < cost {
			want = int(fd.Funds / 0.08)
			cost = 0.08 * float64(want)
		}
		if want <= 0 {
			continue
		}
		fd.Funds -= cost
		if store.Items == nil {
			store.Items = map[ItemID]int{}
		}
		store.Items[IBread] += want
	}
}

// campWork: a settler's day at the common work: felling and dressing
// timber, raising shelters, digging, breaking ground, by where the
// founding has got to. Unpaid: the founding feeds them.
func (w *World) campWork(a *Actor, lp *LivePlace) *Activity {
	n := a.NPC
	m := w.liveMap(lp)
	fd := w.founding(lp.Name)
	stage := lp.Facts.Stage
	if fd != nil {
		stage = fd.Stage
	}
	label := "at the common work"
	if stage < len(foundingStages) {
		label = "at the common work: " + foundingStages[stage]
	}
	var x, y float64
	found := false
	for _, o := range m.Objects {
		if o.Name == "Timber and tools" || o.Name == "The new well" {
			x, y = tileCenter(o.TX+int(hash01(fmt.Sprintf("cw:%d", a.ID))*3), o.TY+1)
			found = true
			break
		}
	}
	if !found {
		cx, cy := m.W/2, m.H/2
		x, y = tileCenter(cx-5+int(hash01(fmt.Sprintf("cw:%d", a.ID))*10), cy+5)
	}
	end := n.BlockEnd(w)
	return newAct(ActWork, label, goTo(m, x, y), useTick(AnFarm, HNone, math.Max(30, end-w.Clock), func(w *World, a *Actor, dm float64) {
		if n.BlockAt(w.Hour()) != ActWork {
			n.Act.T = 1e9
		}
	}, nil))
}

// commonStore: a founding camp's common store (nil elsewhere).
func (w *World) commonStore(lp *LivePlace) *Object {
	if lp == nil || lp.Facts.S.Kind != "camp" {
		return nil
	}
	m := w.liveMap(lp)
	if m == nil {
		return nil
	}
	for _, o := range m.Objects {
		if o.Town == "store" {
			return o
		}
	}
	return nil
}
