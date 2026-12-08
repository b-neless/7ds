package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Bird cages and aviaries (WORLD §75). A wicker cage, made at the bench and
// put up in the yard with food in it, is a cage trap: a small songbird that
// lives in that part of the valley (a sparrow, a finch, a robin, a blue
// tit) may go in after what's there, and the door drops; it's one of the
// land's own birds, so there's one fewer of them out there. Nothing is ever
// conjured: no birds about, or no food in it, and nothing goes in. An
// aviary, a bigger wicker house with a roofed end, holds six, and has room
// for a blackbird or a starling, which a little cage hasn't.
//
// What they need, every day: their own food (a finch or a sparrow lives on
// seed; a robin, a blue tit, a blackbird or a starling wants worms and
// grubs, and berries or apple for the last two, and only gets thin on seed
// alone); water in the dish (rain tops it up; you fill it from a well or
// the river); and, in a snowy winter, shelter: a cage hung out in the open
// away from any wall is a cold place for a small bird. Three bad days
// running and one dies. The wicker wears, the faster in the wet; let it go
// and a gap opens that a bird will find, and a gale can throw a hung cage
// down and spring its door; an escaped bird is back among the land's own.
// Of a morning they sing. Kept birds by a park sign are on show with the
// penned animals, and people walk out to look at them and say what they
// think. Let one go and it's away over the hedge, one of the land's again.

func init() {
	Items[IBirdCage] = &ItemDef{Name: "Bird cage", Cat: CatMaterial, Price: 6, Desc: "A little domed cage of woven withies, its door on a string. Put food in it and a small bird that lives about here may go in after it. Room for one finch, sparrow, robin or tit. Put it up in build mode."}
	Items[IAviary] = &ItemDef{Name: "Aviary", Cat: CatMaterial, Price: 20, Desc: "A wicker bird-house for the yard with a roofed end, room for six small birds to fly about in, blackbirds and starlings among them. Put it up in build mode."}
	finishItems(IBirdCage, IAviary)
	outdoorKits = append(outdoorKits, IBirdCage, IAviary)
	Recipes = append(Recipes,
		Recipe{IBirdCage, 1, StBench, map[ItemID]int{IWood: 1, IRope: 1}, 1},
		Recipe{IAviary, 1, StBench, map[ItemID]int{IWood: 4, IRope: 2}, 1},
	)
}

// The cage's own record, kept in its Items under keys no real item has.
const (
	cageWaterKey ItemID = 59990 // days of water in the dish
	cageThinKey  ItemID = 59991 // days running a bird has had only the wrong food
	cagedBase    ItemID = 60000 // + the bird's kind: how many of it are kept
)

// caged: the Items key a kept bird of a kind is held under.
func caged(sp int) ItemID { return cagedBase + ItemID(sp) }

// cageFoods: what can go in a cage for its birds.
var cageFoods = []ItemID{IBirdSeed, IWorm, IGrub, IBerries, IApple}

func isCage(o *Object) bool { return o != nil && (o.Kind == OBirdCage || o.Kind == OAviary) }

// cageable: a songbird small enough to keep; big: a blackbird or a
// starling, which want the aviary's room.
func cageable(b *BirdDef) (ok, big bool) {
	switch b.Family {
	case "Sparrow", "Finch", "Chat", "Tit":
		return true, false
	case "Thrush", "Starling":
		return true, true
	}
	return false, false
}

// seedBird: lives on seed (a sparrow, a finch).
func seedBird(b *BirdDef) bool { return b.Food[BFSeeds] >= 0.5 }

// eatsFruit: a blackbird or a starling takes berries and apple.
func eatsFruit(b *BirdDef) bool { return b.Family == "Thrush" || b.Family == "Starling" }

// goodFood: what a kind of bird lives on, best first.
func goodFood(b *BirdDef) []ItemID {
	if seedBird(b) {
		return []ItemID{IBirdSeed, IGrub, IWorm}
	}
	if eatsFruit(b) {
		return []ItemID{IWorm, IGrub, IBerries, IApple}
	}
	return []ItemID{IWorm, IGrub}
}

// cageRoom: how many a cage holds.
func cageRoom(o *Object) int {
	if o.Kind == OAviary {
		return 6
	}
	return 1
}

// keptBirds: the birds in a cage, by kind (sorted).
func keptBirds(o *Object) []int {
	var out []int
	for id, n := range o.Items {
		if id >= cagedBase && int(id-cagedBase) < len(Birds) {
			for i := 0; i < n; i++ {
				out = append(out, int(id-cagedBase))
			}
		}
	}
	sort.Ints(out)
	return out
}

// cageFood: the food in a cage, by kind.
func cageFood(o *Object) int {
	n := 0
	for _, id := range cageFoods {
		n += o.Items[id]
	}
	return n
}

// againstWall: a cage hung by a house wall is out of the worst of the cold.
func againstWall(m *Map, tx, ty int) bool {
	for _, d := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		if m.In(tx+d[0], ty+d[1]) && m.BldAt(tx+d[0], ty+d[1]) >= 0 {
			return true
		}
	}
	return false
}

// cageRegion: the part of the valley a cage stands in.
func (w *World) cageRegion(o *Object) *EcoRegion {
	ri := w.ecoRegionAt(w.Over, o.X, o.Y)
	if w.Eco == nil || ri < 0 || ri >= len(w.Eco.Regions) {
		return nil
	}
	return w.Eco.Regions[ri]
}

// freeBird: a kept bird out of the cage and back among the land's own.
func (w *World) freeBird(o *Object, sp int) {
	o.Items[caged(sp)]--
	if o.Items[caged(sp)] <= 0 {
		delete(o.Items, caged(sp))
	}
	if rg := w.cageRegion(o); rg != nil && sp < len(rg.Birds) {
		rg.Birds[sp].Adult++
	}
}

// loseBird: a kept bird dead.
func loseBird(o *Object, sp int) {
	o.Items[caged(sp)]--
	if o.Items[caged(sp)] <= 0 {
		delete(o.Items, caged(sp))
	}
}

// birdCagesDay: at first light, each cage put up: its birds eat and drink,
// or go without; the cold; the wicker's wear and what gets out through it;
// and a bird may go in after the food.
func (w *World) birdCagesDay() {
	m := w.Over
	if m == nil {
		return
	}
	for _, o := range m.Objects {
		if !isCage(o) || o.Hidden || !o.Placed {
			continue
		}
		if o.Items == nil {
			o.Items = map[ItemID]int{}
		}
		w.cageDay(m, o)
	}
}

func (w *World) cageDay(m *Map, o *Object) {
	day := w.dayIndex()
	roll := func(what string) float64 { return hash01(fmt.Sprintf("cage%s:%d:%d", what, o.ID, day)) }
	wx := w.Weather
	// rain tops up the dish
	if wx.Rain > 0.4 && o.Items[cageWaterKey] < 1 {
		o.Items[cageWaterKey] = 1
	}
	kept := keptBirds(o)
	lost := false // a bird died or got out today: the door's not set
	if len(kept) > 0 {
		bad, thin := false, false
		for _, sp := range kept {
			b := Birds[sp]
			ate := false
			for _, id := range goodFood(b) {
				if o.Items[id] > 0 {
					o.Items[id]--
					ate = true
					break
				}
			}
			if !ate && o.Items[IBirdSeed] > 0 {
				o.Items[IBirdSeed]-- // seed, when it wants worms: it'll eat it, and get thin
				thin = true
			} else if !ate {
				bad = true // nothing it can eat
			}
		}
		for _, id := range cageFoods {
			if o.Items[id] <= 0 {
				delete(o.Items, id)
			}
		}
		if thin {
			o.Items[cageThinKey]++
			if o.Items[cageThinKey] > 3 {
				bad = true
			}
		} else {
			delete(o.Items, cageThinKey)
		}
		// water: a dish lasts a few days
		if o.Items[cageWaterKey] > 0 {
			o.Items[cageWaterKey]--
		} else {
			bad = true
		}
		// a snowy winter morning in an open cage away from any wall
		if o.Kind == OBirdCage && w.Season() == 3 && wx.Snow > 0.2 && !againstWall(m, o.TX, o.TY) {
			bad = true
		}
		if bad {
			o.Stage++
		} else {
			o.Stage = 0
		}
		if o.Stage >= 3 {
			sp := kept[0]
			loseBird(o, sp)
			lost = true
			o.Stage = 2 // another tomorrow, if still nothing's put right
			w.Toast(fmt.Sprintf("The %s in your cage has died. They need their own food, water and, in the snow, shelter.", strings.ToLower(Birds[sp].Name)), 0xc0a0a0)
			if len(keptBirds(o)) == 0 {
				o.Stage = 0
			}
		}
	}
	// the wicker wears, the faster in the wet
	wear := 0.4
	if wx.Rain > 0.4 || w.groundWet > 0.5 {
		wear += 1.2
	}
	o.HP = math.Max(1, o.HP-wear)
	kept = keptBirds(o)
	switch {
	case len(kept) > 0 && o.HP < 35 && roll("gap") < 0.3:
		sp := kept[len(kept)-1]
		w.freeBird(o, sp)
		lost = true
		w.Toast(fmt.Sprintf("The %s has found the gap in the worn wicker and got out.", strings.ToLower(Birds[sp].Name)), 0xd0c0a0)
	case len(kept) > 0 && o.Kind == OBirdCage && wx.Wind > 0.85 && roll("gale") < 0.4:
		sp := kept[0]
		w.freeBird(o, sp)
		lost = true
		w.Toast(fmt.Sprintf("The gale threw your bird cage down and sprang the door: the %s is gone.", strings.ToLower(Birds[sp].Name)), 0xd0c0a0)
	}
	// one more may go in after the food
	kept = keptBirds(o)
	if lost || len(kept) >= cageRoom(o) || cageFood(o) == 0 || o.HP < 35 {
		return
	}
	rg := w.cageRegion(o)
	if rg == nil {
		return
	}
	var cands []int
	for sp, b := range Birds {
		ok, big := cageable(b)
		if !ok || big && o.Kind != OAviary || sp >= len(rg.Birds) || rg.Birds[sp].Adult < 2 {
			continue
		}
		draws := false
		for _, id := range goodFood(b) {
			draws = draws || o.Items[id] > 0
		}
		if draws || o.Items[IBirdSeed] > 0 && b.Food[BFSeeds] >= 0.15 {
			cands = append(cands, sp)
		}
	}
	if len(cands) == 0 || roll("in") > 0.35 {
		return
	}
	sp := cands[int(roll("sp")*float64(len(cands)))%len(cands)]
	rg.Birds[sp].Adult-- // one of the land's own birds: one fewer out there
	o.Items[caged(sp)]++
	for _, id := range append(goodFood(Birds[sp]), IBirdSeed) {
		if o.Items[id] > 0 {
			o.Items[id]-- // what it went in for
			if o.Items[id] == 0 {
				delete(o.Items, id)
			}
			break
		}
	}
	if p := w.Player; p != nil && p.Map == m && dist(o.X, o.Y, p.X, p.Y) < 12*TS {
		w.Toast(fmt.Sprintf("A %s has gone into your %s after the food. The door's dropped.", strings.ToLower(Birds[sp].Name), strings.ToLower(Items[o.Kit].Name)), 0xd0e0b0)
	}
}

// birdCagesMorning: of a morning, kept birds sing, and you hear them near.
func (w *World) birdCagesMorning() {
	p := w.Player
	if p == nil || p.Map != w.Over {
		return
	}
	for _, o := range w.Over.Objects {
		if isCage(o) && !o.Hidden && len(keptBirds(o)) > 0 && dist(o.X, o.Y, p.X, p.Y) < 10*TS {
			sp := keptBirds(o)[0]
			w.Sound("bird", p)
			w.Toast(fmt.Sprintf("The %s in the cage sings in the morning light.", strings.ToLower(Birds[sp].Name)), 0xd0e0b0)
			return
		}
	}
}

// cageAction: what using a cage is called.
func (w *World) cageAction(a *Actor, o *Object) string {
	if len(keptBirds(o)) > 0 {
		return "See to the birds"
	}
	return "See to the cage"
}

// useCage: opens the cage's menu.
func (w *World) useCage(a *Actor, o *Object) string { return "cage" }

// cageBait: put food from your bag in the cage.
func (w *World) cageBait(a *Actor, o *Object, id ItemID) string {
	if a.Inv.Count(id) == 0 {
		return "You've none of that."
	}
	if o.Items == nil {
		o.Items = map[ItemID]int{}
	}
	n := min(3, a.Inv.Count(id))
	a.Inv.Take(id, n)
	o.Items[id] += n
	if len(keptBirds(o)) == 0 {
		return fmt.Sprintf("You put %d %s in the cage and set the door on its string. If a little bird that lives about here goes in after it, the door will drop.", n, lower(Items[id].Name))
	}
	return fmt.Sprintf("You put %d %s in for them.", n, lower(Items[id].Name))
}

// nearWater: a well or open water close enough to carry a dishful from.
func nearWater(m *Map, tx, ty int) bool {
	for _, x := range m.Objects {
		if x.Kind == OWell && !x.Hidden && math.Hypot(float64(x.TX-tx), float64(x.TY-ty)) < 16 {
			return true
		}
	}
	for y := ty - 12; y <= ty+12; y++ {
		for x := tx - 12; x <= tx+12; x++ {
			if m.In(x, y) && m.At(x, y).IsWater() {
				return true
			}
		}
	}
	return false
}

// cageWater: fill the dish.
func (w *World) cageWater(a *Actor, o *Object) string {
	if ok, _ := w.waterFor(a, o.Map, o.TX, o.TY, 4); !ok {
		return "No well or river near enough to carry water from, and no water carried."
	}
	if o.Items == nil {
		o.Items = map[ItemID]int{}
	}
	o.Items[cageWaterKey] = 4
	a.St = math.Max(0, a.St-2)
	return "You fill the water dish."
}

// cageMend: weave new withies into the worn places.
func (w *World) cageMend(a *Actor, o *Object) string {
	if o.HP >= 70 {
		return "The wicker's sound enough."
	}
	if a.Inv.Count(IWood) == 0 {
		return "You'd need a bit of wood for withies."
	}
	a.Inv.Take(IWood, 1)
	o.HP = 100
	return "You weave new withies into the worn places. It's sound again."
}

// cageRelease: open the door and let one go.
func (w *World) cageRelease(o *Object, sp int) string {
	if o.Items[caged(sp)] <= 0 {
		return ""
	}
	w.freeBird(o, sp)
	return fmt.Sprintf("You open the door. The %s hesitates, then it's away over the hedge.", strings.ToLower(Birds[sp].Name))
}

// cageState: how the cage and its birds are, in words.
func (w *World) cageState(o *Object) []string {
	var out []string
	kept := keptBirds(o)
	if len(kept) == 0 {
		out = append(out, fmt.Sprintf("Empty; room for %d.", cageRoom(o)))
	} else {
		n := map[int]int{}
		for _, sp := range kept {
			n[sp]++
		}
		var names []string
		for _, sp := range uniqInts(kept) {
			if n[sp] == 1 {
				names = append(names, "a "+strings.ToLower(Birds[sp].Name))
			} else {
				names = append(names, fmt.Sprintf("%d %s", n[sp], Birds[sp].Plural))
			}
		}
		out = append(out, "In it: "+strings.Join(names, ", ")+".")
	}
	var food []string
	for _, id := range cageFoods {
		if o.Items[id] > 0 {
			food = append(food, fmt.Sprintf("%d %s", o.Items[id], lower(Items[id].Name)))
		}
	}
	if len(food) == 0 {
		food = []string{"no food"}
	}
	water := "the water dish dry"
	if d := o.Items[cageWaterKey]; d > 0 {
		water = fmt.Sprintf("water for %d %s", d, plural(d, "day", "days"))
	}
	out = append(out, strings.Join(food, ", ")+"; "+water+".")
	if o.Items[cageThinKey] > 0 {
		out = append(out, "They're getting thin on seed: they want worms or grubs.")
	}
	if o.Stage > 0 && len(kept) > 0 {
		out = append(out, "They're fluffed up and quiet: something's wrong.")
	}
	switch {
	case o.HP < 35:
		out = append(out, "The wicker's worn through in places: there's a gap a bird could get out by.")
	case o.HP < 70:
		out = append(out, "The wicker's wearing.")
	}
	if o.Kind == OBirdCage && w.Season() == 3 && !againstWall(o.Map, o.TX, o.TY) {
		out = append(out, "Out in the open in winter: if it snows, a wall would shelter it.")
	}
	return out
}

func uniqInts(s []int) []int {
	var out []int
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}

// cageTakeDown: a cage with birds in it isn't taken down; the food comes
// back to your bag.
func (w *World) cageTakeDown(a *Actor, o *Object) string {
	if len(keptBirds(o)) > 0 {
		return "There are birds in it: let them go first."
	}
	for _, id := range cageFoods {
		if n := o.Items[id]; n > 0 {
			a.Inv.Add(id, n)
		}
	}
	o.Items = map[ItemID]int{}
	return ""
}

// CageMenu: seeing to a cage: food, water, mending, letting one go.
type CageMenu struct {
	Cage *Object
	l    list
	msg  string
	acts []func() string
}

func (m *CageMenu) Name() string { return "cage" }

func (m *CageMenu) Update(g *Game) bool {
	w := g.W
	a := w.Player
	o := m.Cage
	var items []string
	var off []bool
	m.acts = nil
	add := func(label string, dis bool, f func() string) {
		items = append(items, label)
		off = append(off, dis)
		m.acts = append(m.acts, f)
	}
	for _, id := range cageFoods {
		if n := a.Inv.Count(id); n > 0 {
			id := id
			add(fmt.Sprintf("Put in %s (%d)", lower(Items[id].Name), n), false, func() string { return w.cageBait(a, o, id) })
		}
	}
	add("Fill the water dish", o.Items[cageWaterKey] >= 4, func() string { return w.cageWater(a, o) })
	add("Mend the wicker", o.HP >= 70, func() string { return w.cageMend(a, o) })
	for _, sp := range uniqInts(keptBirds(o)) {
		sp := sp
		add("Let the "+strings.ToLower(Birds[sp].Name)+" go", false, func() string { return w.cageRelease(o, sp) })
	}
	add("Done", false, nil)
	m.l.items, m.l.off = items, off
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-112, 200, 224, 13
	i := m.l.update(g)
	switch {
	case i == -2 || i >= 0 && m.acts[i] == nil:
		return true
	case i >= 0:
		m.msg = m.acts[i]()
	}
	return false
}

func (m *CageMenu) Draw(g *Game, fb *Img) {
	w := g.W
	o := m.Cage
	x0, y0, W, H := ScreenW/2-140, 60, 280, 250
	panel(fb, x0, y0, W, H)
	lines := append([]string{"The " + lower(Items[o.Kit].Name) + "."}, w.cageState(o)...)
	if m.msg != "" {
		lines = append(lines, m.msg)
	}
	y := y0 + 10
	for _, para := range lines {
		for _, l := range e.Wrap(para, W-24) {
			if y > 190 {
				break
			}
			fb.Text(x0+12, y, l, uiInk, 1)
			y += 10
		}
	}
	m.l.draw(fb, uiInk)
}

// parkBirds: kept birds near the park sign, on show with the penned animals.
func (w *World) parkBirds() []*Object {
	pk := w.Park
	if pk == nil || w.Over == nil {
		return nil
	}
	var out []*Object
	for _, o := range w.Over.Objects {
		if isCage(o) && !o.Hidden && len(keptBirds(o)) > 0 && math.Hypot(float64(o.TX-pk.SignX), float64(o.TY-pk.SignY)) <= parkReach {
			out = append(out, o)
		}
	}
	return out
}

// cageViewpoint: a spot in front of a cage to stand and look.
func (w *World) cageViewpoint(o *Object) (float64, float64, bool) {
	m := w.Over
	for _, d := range [][2]int{{0, 1}, {-1, 1}, {1, 1}, {0, 2}} {
		x, y := o.TX+d[0], o.TY+d[1]
		if m.In(x, y) && m.Walkable(x, y) && m.Block[y*m.W+x] == 0 && !m.At(x, y).IsWater() {
			cx, cy := tileCenter(x, y)
			return cx, cy, true
		}
	}
	return 0, 0, false
}

// cageArt: the cage as it is: empty, or with its birds in it.
func (w *World) cageArt(o *Object) *Art {
	kept := keptBirds(o)
	worn := o.HP > 0 && o.HP < 35
	key := fmt.Sprint("cage", o.Kind, kept, worn)
	if o.Kind == OAviary {
		return furnCached(key, func() *Art { return nativeArt(14, 27, paintAviaryN(kept, worn)) })
	}
	return furnCached(key, func() *Art { return nativeArt(5, 15, paintBirdCageN(kept, worn)) })
}

// birdColours: a kept bird's look: back, breast.
func birdColours(sp int) (uint32, uint32) {
	switch Birds[sp].Key {
	case "goldfinch":
		return 0xc8a040, 0xd83a2a
	case "robin":
		return 0x8a6a4a, 0xe05a2a
	case "blackbird":
		return 0x1e1a1c, 0x2a2426
	case "bluetit":
		return 0x4a7ad0, 0xe8d040
	case "starling":
		return 0x2a2a3a, 0x6a6a8a
	case "chaffinch":
		return 0x8a6a5a, 0xd08a7a
	}
	return 0x8a6a48, 0xc8b08a // a sparrow's browns
}

// paintKeptBird: a small bird on a perch.
func paintKeptBird(m *Img, x, y, sp int) {
	back, breast := birdColours(sp)
	bill := e.Hex(0x3a3028)
	if Birds[sp].Key == "blackbird" {
		bill = e.Hex(0xe0a030)
	}
	m.FillRect(x, y, 3, 2, e.Hex(back))
	m.Set(x+1, y+1, e.Hex(breast))
	m.Set(x+3, y, e.Hex(back)) // the head
	m.Set(x+4, y, bill)
	m.Set(x-1, y+1, e.Hex(back)) // the tail
}

// paintBirdCageN: a domed wicker cage on its hook-post, a bird in it if one.
func paintBirdCageN(kept []int, worn bool) *Img {
	m := e.NewImage(11, 16)
	wd := woodPlain
	m.VLine(5, 9, 15, wd[rBase]) // the post
	wick := hueRamp(0xc8a868)
	for x := 1; x <= 9; x++ {
		top := 2
		if x == 1 || x == 9 {
			top = 4
		} else if x == 2 || x == 8 {
			top = 3
		}
		m.Set(x, top, wick[rLight])
		if x%2 == 1 && !(worn && x == 7) {
			m.VLine(x, top, 9, wick[rBase]) // the withies, one gone if worn
		}
	}
	m.HLine(1, 9, 9, wick[rShade])
	m.Set(5, 1, wick[rDark])    // the hook
	m.HLine(3, 7, 7, wd[rDark]) // the perch
	if len(kept) > 0 {
		paintKeptBird(m, 4, 5, kept[0])
	}
	outlineOpaque(m, wick[rOut])
	return m
}

// paintAviaryN: a wicker bird-house for the yard, roofed at one end, its
// birds about inside.
func paintAviaryN(kept []int, worn bool) *Img {
	m := e.NewImage(28, 28)
	wd := woodPlain
	wick := hueRamp(0xc8a868)
	for _, x := range []int{1, 26} {
		m.VLine(x, 6, 27, wd[rBase])
	}
	for y := 0; y < 6; y++ {
		m.HLine(13-y*2, 14+y*2, y+1, woodDark[rBase]) // the roof
	}
	m.FillRect(19, 7, 7, 19, woodDark[rShade]) // the roofed end
	for x := 2; x < 26; x += 2 {
		if worn && x == 10 {
			continue
		}
		m.VLine(x, 7, 26, wick[rBase])
	}
	for _, y := range []int{7, 16, 26} {
		m.HLine(1, 26, y, wick[rShade])
	}
	m.HLine(4, 18, 14, wd[rDark]) // the perches
	m.HLine(6, 17, 22, wd[rDark])
	for i, sp := range kept {
		x, y := 5+(i%3)*5, 12+(i/3)*8
		paintKeptBird(m, x, y, sp)
	}
	outlineOpaque(m, wick[rOut])
	return m
}

// paintCageIcon: the cage or the aviary in the bag.
func paintCageIcon(m *Img, id ItemID) {
	wick := hueRamp(0xc8a868)
	if id == IAviary {
		m.FillRect(2, 5, 12, 9, wick[rShade])
		for x := 3; x < 14; x += 2 {
			m.VLine(x, 5, 13, wick[rBase])
		}
		for y := 0; y < 4; y++ {
			m.HLine(7-y*2, 8+y*2, y+1, woodDark[rBase])
		}
		return
	}
	m.VLine(8, 1, 3, wick[rDark])
	for x := 3; x <= 13; x += 2 {
		m.VLine(x, 4, 13, wick[rBase])
	}
	m.HLine(3, 13, 4, wick[rLight])
	m.HLine(3, 13, 13, wick[rShade])
	m.HLine(5, 11, 10, woodPlain[rDark])
}
