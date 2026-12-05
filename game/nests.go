package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Nests in the valley. Each pair that breeds builds in a real place of its
// kind (a tree, a hole in a tree, a house's eaves, the reeds, a scrape in
// the grass, a cliff ledge, a bank over the water, or a nest box someone
// put up): if there's nowhere left, that pair doesn't breed. The eggs are
// laid a few days after, are sat on, and hatch if they were good; the
// chicks are fed from what the parents can find and fledge, or die. Crows,
// magpies and jays rob open nests, foxes find ground nests, frost and
// hunger and a lost parent take others. Fell the tree and its nests come
// down with it.

// nestSite: a place a nest can go.
type nestSite struct {
	TX, TY int
	Obj    int
	Cap    int
}

func (ec *Eco) nextNestID() int32 {
	ec.NextNest++
	return ec.NextNest
}

// boxTakers: the birds that will take a small nest box: tits and starlings
// (birds of holes) and sparrows (which nest in any nook). Woodpeckers dig
// their own; kestrels and owls want a bigger box than this.
var boxTakers = map[string]bool{"bluetit": true, "starling": true, "sparrow": true}

// buildNests: the region's pairs of a kind settle on nest sites.
func (ec *Eco) buildNests(rg *EcoRegion, bi int, b *BirdDef, st *BirdStock, day int) {
	if ec.nestSites == nil {
		return
	}
	pairs := int(math.Round(st.pairs(b, rg)))
	have := 0
	used := map[[2]int]int{}
	for _, n := range ec.Nests {
		if n.active() {
			used[[2]int{int(n.TX), int(n.TY)}]++
			if int(n.Region) == rg.ID && int(n.Sp) == bi {
				have++
			}
		}
	}
	want := pairs - have
	if want <= 0 {
		return
	}
	sites := ec.nestSites(rg.ID, b.Nest)
	if boxTakers[b.Key] {
		sites = append(sites, ec.nestSites(rg.ID, NestBox)...) // a box is a hole to a bird
	}
	r := &ec.BirdRng
	brood := uint8(1)
	if ec.season(day) == 1 && b.Broods > 1 && emod(day, DaysPerSeason) >= 5 {
		brood = 2
	}
	for want > 0 && len(sites) > 0 {
		i := r.Intn(len(sites))
		s := sites[i]
		k := [2]int{s.TX, s.TY}
		if used[k] >= s.Cap {
			sites = append(sites[:i], sites[i+1:]...)
			continue
		}
		used[k]++
		site := b.Nest
		if s.Obj != 0 && boxTakers[b.Key] && ec.isBox != nil && ec.isBox(s.Obj) {
			site = NestBox
		}
		ec.Nests = append(ec.Nests, &Nest{ID: ec.nextNestID(), Sp: uint8(bi), Region: uint8(rg.ID), Site: uint8(site), TX: int16(s.TX), TY: int16(s.TY), Obj: s.Obj, Built: int32(day), Brood: brood, Fed: 1})
		want--
	}
}

// nestsDay: every nest in the valley, a day on.
func (ec *Eco) nestsDay(day, s int) {
	r := &ec.BirdRng
	keep := ec.Nests[:0]
	for _, n := range ec.Nests {
		if !n.active() {
			if day-int(n.Done) < DaysPerSeason*2 {
				keep = append(keep, n)
			}
			continue
		}
		keep = append(keep, n)
		b := Birds[n.Sp]
		rg := ec.Regions[n.Region]
		st := &rg.Birds[n.Sp]
		// a parent lost: the other can't keep the eggs warm alone
		if r.Chance(b.AdultMort / DaysPerYear * 1.5) {
			ec.loseNest(n, day, "abandoned when a parent didn't come back")
			continue
		}
		switch {
		case n.Laid == 0:
			if day-int(n.Built) >= 2 {
				lo, hi := b.Clutch[0], b.Clutch[1]
				eggs := lo + r.Intn(hi-lo+1)
				if st.Cond < 0.8 {
					eggs = max(1, eggs-1) // a thin hen lays fewer
				}
				n.Eggs, n.Laid = uint8(eggs), int32(day)
				good := 0
				for i := 0; i < eggs; i++ {
					if r.Chance(0.88 * math.Min(1, st.Cond+0.1)) {
						good++
					}
				}
				n.Viable = uint8(good)
			}
		case n.Hatched == 0:
			if p := ec.raidPressure(rg, b); r.Chance(p) {
				ec.loseNest(n, day, "robbed by "+ec.raiderName(rg, b))
				continue
			}
			if s == 0 && ec.Clim.Winter > 1.4 && r.Chance(0.02) {
				ec.loseNest(n, day, "chilled in a late frost")
				continue
			}
			if day-int(n.Laid) >= b.Incubate {
				if n.Viable == 0 {
					ec.loseNest(n, day, "the eggs never hatched")
					continue
				}
				n.Chicks, n.Hatched = n.Viable, int32(day)
				n.Eggs = 0
			}
		default:
			// the chicks are fed from what the parents find
			n.Fed = float32(st.Cond)
			for i := 0; i < int(n.Chicks); i++ {
				// (hungry chicks weaken; starving ones don't last)
				if st.Cond < 0.85 && r.Chance((0.85-st.Cond)*0.6+math.Max(0, 0.5-st.Cond)*1.2) {
					n.Chicks--
				}
			}
			if p := ec.raidPressure(rg, b) * 0.5; r.Chance(p) {
				ec.loseNest(n, day, "robbed by "+ec.raiderName(rg, b))
				continue
			}
			if n.Chicks == 0 {
				ec.loseNest(n, day, "the chicks starved")
				continue
			}
			if day-int(n.Hatched) >= b.Fledge {
				n.Fledged = n.Chicks
				st.Young += float64(n.Chicks)
				n.Chicks = 0
				n.Done = int32(day)
				n.Fate = "fledged"
			}
		}
	}
	ec.Nests = keep
}

func (ec *Eco) loseNest(n *Nest, day int, why string) {
	n.Done, n.Fate = int32(day), why
	n.Eggs, n.Chicks = 0, 0
}

// raiderName: who robbed it, by who's about.
func (ec *Eco) raiderName(rg *EcoRegion, b *BirdDef) string {
	if b.Nest == NestGround {
		if fi := spIdx("fox"); fi >= 0 && len(ec.cen.in) > rg.ID && len(ec.cen.in[rg.ID][fi]) > 0 && ec.BirdRng.Chance(0.5) {
			return "a fox"
		}
	}
	best, bw := "a crow", 0.0
	for oi, o := range Birds {
		if o.Raider > 0 && o != b {
			if wgt := rg.Birds[oi].count() * o.Raider * ec.BirdRng.FRange(0.5, 1.5); wgt > bw {
				best, bw = aOrAn(strings.ToLower(o.Name)), wgt
			}
		}
	}
	return best
}

// NestsAt: the nests at a tile (a tree, a box, a stretch of eaves).
func (ec *Eco) NestsAt(tx, ty int) []*Nest {
	var out []*Nest
	for _, n := range ec.Nests {
		if int(n.TX) == tx && int(n.TY) == ty {
			out = append(out, n)
		}
	}
	return out
}

// NestsIn: the nests in a tree or box (by object).
func (ec *Eco) NestsIn(obj int) []*Nest {
	var out []*Nest
	for _, n := range ec.Nests {
		if n.Obj == obj && obj != 0 {
			out = append(out, n)
		}
	}
	return out
}

// --------------------------------------------------------------------------
// The valley's places to nest

// valleyNestSites: what a part of the valley offers each kind of nest.
func (w *World) valleyNestSites(region, kind int) []nestSite {
	ec := w.Eco
	if ec == nil || region >= len(ec.Regions) {
		return nil
	}
	rg := ec.Regions[region]
	m := w.Over
	var out []nestSite
	in := func(x, y int) bool { return x >= rg.X0 && x < rg.X1 && y >= rg.Y0 && y < rg.Y1 }
	switch kind {
	case NestCanopy, NestCavity:
		for _, o := range m.Objects {
			if o.Kind == OTree && !o.Hidden && in(o.TX, o.TY) && treeGrown(o, 0.6) {
				if kind == NestCavity && ((o.ID*2654435761)%5 > 1 || !treeGrown(o, 1)) {
					continue // not every tree has a hole
				}
				c := 2
				if kind == NestCavity {
					c = 1
				}
				out = append(out, nestSite{o.TX, o.TY, o.ID, c})
			}
		}
	case NestBox:
		for _, o := range m.Objects {
			if o.Kind == ONestBox && !o.Hidden && in(o.TX, o.TY) {
				out = append(out, nestSite{o.TX, o.TY, o.ID, 1})
			}
		}
	case NestEaves:
		for _, b := range w.Buildings {
			if b.Map != m || !in(b.X, b.Y) {
				continue
			}
			for x := b.X; x < b.X+b.W; x += 2 {
				out = append(out, nestSite{x, b.Y, 0, 2})
			}
		}
	case NestReeds, NestBank:
		for y := rg.Y0; y < rg.Y1; y += 2 {
			for x := rg.X0; x < rg.X1; x += 2 {
				if m.At(x, y) != TGrass || m.pond[y*m.W+x] {
					continue
				}
				if w.waterWithin(x, y, 1) {
					out = append(out, nestSite{x, y, 0, 1})
				}
			}
		}
	case NestGround:
		for y := rg.Y0; y < rg.Y1; y += 3 {
			for x := rg.X0; x < rg.X1; x += 3 {
				if m.At(x, y) == TGrass && m.Walkable(x, y) && m.BldAt(x, y) < 0 && !w.objAt(m, x, y) {
					out = append(out, nestSite{x, y, 0, 1})
				}
			}
		}
	case NestCliff:
		for y := rg.Y0; y < rg.Y1; y++ {
			for x := rg.X0; x < rg.X1; x++ {
				if m.At(x, y) == TCliff {
					out = append(out, nestSite{x, y, 0, 1})
				}
			}
		}
	}
	return out
}

// treeFelled: a tree comes down, and its nests with it.
func (w *World) treeFelled(t *Object) {
	ec := w.Eco
	if ec == nil {
		return
	}
	var lost []string
	for _, n := range ec.NestsIn(t.ID) {
		if !n.active() {
			n.Obj = 0
			continue
		}
		b := Birds[n.Sp]
		what := "its nest"
		switch {
		case n.Chicks > 0:
			what = fmt.Sprintf("a nest with %d %s", n.Chicks, plural(int(n.Chicks), "chick", "chicks"))
		case n.Eggs > 0:
			what = fmt.Sprintf("a nest with %d %s", n.Eggs, plural(int(n.Eggs), "egg", "eggs"))
		}
		lost = append(lost, aOrAn(strings.ToLower(b.Name))+"'s "+strings.TrimPrefix(what, "a "))
		ec.loseNest(n, ec.Day, "came down with the tree it was in")
		n.Obj = 0
	}
	if len(lost) > 0 {
		if p := w.Player; p != nil && p.Map == t.Map && dist(p.X, p.Y, t.X, t.Y) < 12*TS {
			w.Toast("The tree came down with "+strings.Join(lost, " and ")+" in it. The parents circle, calling.", 0xd0c0a0)
		}
		ec.note(fmt.Sprintf("Day %d: a tree felled in %s took %s with it.", ec.dayNo(ec.Day), ec.Regions[0].Name, strings.Join(lost, " and ")))
	}
}

// treeHasNest: a tree with a nest in use (that someone who knows might
// spare).
func (w *World) treeHasNest(t *Object) bool {
	if w.Eco == nil {
		return false
	}
	for _, n := range w.Eco.NestsIn(t.ID) {
		if n.active() {
			return true
		}
	}
	return false
}

// spareTree: a woodcutter who sees a nest in use may leave the tree for
// now, by their nature.
func (w *World) spareTree(a *Actor, t *Object) bool {
	if !w.treeHasNest(t) {
		return false
	}
	care := 0.5
	if a != nil && a.NPC != nil {
		care = 0.3 + 0.4*a.NPC.Tr.Curious + 0.3*a.NPC.Tr.Pious
	}
	return w.amb().Chance(care)
}

// nestLook: what you see looking up into a tree, or at eaves.
func (w *World) nestLook(obj, tx, ty int) []string {
	ec := w.Eco
	if ec == nil {
		return nil
	}
	ns := ec.NestsIn(obj)
	if obj == 0 {
		ns = ec.NestsAt(tx, ty)
	}
	var out []string
	for _, n := range ns {
		b := Birds[n.Sp]
		out = append(out, fmt.Sprintf("%s's nest %s: %s.", capFirst(aOrAn(strings.ToLower(b.Name))), nestSiteNames[n.Site], n.stageWords(ec.Day)))
		w.birdNoted(b.Key, "nest")
	}
	return out
}

// --------------------------------------------------------------------------
// Nest boxes

// lookInBox: lift the lid. A nest, or what's left of last year's, or
// nothing yet (and why that might be).
func (w *World) lookInBox(o *Object) string {
	if l := w.nestLook(o.ID, o.TX, o.TY); len(l) > 0 {
		return strings.Join(l, " ")
	}
	if w.Eco == nil {
		return "The box is empty."
	}
	used := false
	for _, n := range w.Eco.Nests {
		if n.Obj == o.ID {
			used = true
		}
	}
	if used {
		return "Only an old nest of moss and feathers: it was used, and the birds are done with it."
	}
	ri := w.ecoRegionAt(o.Map, o.X, o.Y)
	if ri < 0 {
		return "The box is empty."
	}
	rg := w.Eco.Regions[ri]
	any := false
	for k := range boxTakers {
		if bi := birdIdx(k); bi >= 0 && rg.Birds[bi].count() >= 2 {
			any = true
		}
	}
	switch {
	case !any:
		return "The box is empty, and no tits, sparrows or starlings live hereabouts to use it."
	case w.Season() != 0:
		return "The box is empty. The birds look for holes in spring."
	}
	return "The box is empty. The birds here have holes enough for now; a box is taken when they're short of them."
}

func init() {
	Items[INestBox] = &ItemDef{Name: "Nest box", Cat: CatMaterial, Price: 4, Desc: "A little wooden box with a round hole, on a post. Tits, sparrows and starlings may nest in it in spring, if they're about and short of holes. No promises."}
	finishItems(INestBox)
	outdoorKits = append(outdoorKits, INestBox)
	Recipes = append(Recipes, Recipe{INestBox, 1, StBench, map[ItemID]int{IWood: 1}, 1})
}

func paintNestBoxIcon(m *Img, id ItemID) bool {
	if id != INestBox {
		return false
	}
	m.FillRect(4, 4, 8, 8, e.Hex(0x9a6a3a))
	m.FillRect(3, 3, 10, 2, e.Hex(0x6a4a2a))
	m.FillCircle(8, 8, 1, e.Hex(0x1a1008))
	m.VLine(8, 12, 15, e.Hex(0x6a4a2a))
	return true
}

func PaintNestBox() *Img {
	m := e.NewImage(12, 30)
	m.FillRect(5, 12, 2, 17, e.Hex(0x6a4a2a))
	m.FillRect(1, 2, 10, 11, e.Hex(0x9a6a3a))
	m.FillRect(0, 1, 12, 2, e.Hex(0x6a4a2a))
	m.FillCircle(6, 7, 1, e.Hex(0x1a1008))
	m.Outline(cOutline)
	return m
}
