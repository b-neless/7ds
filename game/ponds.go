package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Stew ponds and digging. A spade (from the anvil, or the store) turns
// the earth for worms, more after rain and none when the ground's frozen.
// With pond stakes (a workbench: wood and cord) you can mark out a stew
// pond on open grass within reach of the Wend, then dig it out with the
// spade, a spit at a time; a channel lets the river in. A new pond holds
// nothing: put fish in from your keepnet (let them go facing the pond).
// The pond's fish live as the river's do, spawning, growing, eating each
// other's fry and dying, as still warm water suits them: carp, tench,
// bream, roach and perch thrive; trout and grayling pine for running
// water. The pond feeds a few fish on its own; feed it (bread, grain,
// grubs or worms, at its post) to keep more. Too many fish, or food left
// to rot, foul the water, and in foul water the fish sicken. Fish it with
// a rod like any water, or net grown fish out at the post. It won't give
// more than it can raise.

const pondDigSpits = 12
const pondW, pondH = 3, 2
const pondTiles = 30.0 // a stew pond feeds about as many fish as this much river

func init() {
	Items[ISpade] = &ItemDef{Name: "Spade", Cat: CatTool, Price: 9, Desc: "An iron-shod wooden spade. Turns the earth for worms, and digs a pond if you've the back for it."}
	Items[IPondStakes] = &ItemDef{Name: "Pond stakes", Cat: CatTool, Price: 6, Desc: "Stakes and a cord to mark out a stew pond on open ground near the river. You'll need a spade to dig it."}
	finishItems(ISpade, IPondStakes)
	Recipes = append(Recipes,
		Recipe{ISpade, 1, StAnvil, map[ItemID]int{IIronIngot: 1, IWood: 1}, 2},
		Recipe{IPondStakes, 1, StBench, map[ItemID]int{IWood: 2, IRope: 1}, 1},
	)
}

func paintPondIcon(m *Img, id ItemID) bool {
	switch id {
	case ISpade:
		m.Line(4, 1, 9, 9, e.Hex(0x8a6a3a))
		m.FillRect(8, 9, 5, 6, e.Hex(0x9a9aa4))
		m.HLine(3, 6, 1, e.Hex(0x6a4a2a))
	case IPondStakes:
		for _, x := range []int{3, 8, 13} {
			m.VLine(x, 3, 13, e.Hex(0xa8844a))
			m.Set(x, 13, e.Hex(0x6a4a2a))
		}
		m.HLine(3, 13, 5, e.Hex(0xd8d0b0))
	default:
		return false
	}
	return true
}

// Pond: a stew pond someone dug.
type Pond struct {
	ID      int
	TX, TY  int // top-left tile
	Owner   int
	Spits   int     // digging done
	Built   int     // the day the water came in (0: still being dug)
	Feed    float64 // food in the water not yet eaten, in pounds
	Quality float64 // 1 clear, 0 foul
	Fish    []FishStock
	Log     []string `json:",omitempty"`
	rg      *EcoRegion
	post    *Object
}

func (p *Pond) water() *EcoRegion {
	if p.rg == nil {
		p.rg = &EcoRegion{ID: -1, Name: "your stew pond", Water: pondTiles, Kind: WMarsh}
	}
	if len(p.Fish) != len(Fishes) {
		p.Fish = make([]FishStock, len(Fishes))
	}
	p.rg.Fish = p.Fish
	return p.rg
}

func (p *Pond) note(day int, s string) {
	p.Log = append(p.Log, fmt.Sprintf("Day %d: %s", day, s))
	if len(p.Log) > 12 {
		p.Log = p.Log[len(p.Log)-12:]
	}
}

// pondAt: the pond whose water is at a tile.
func (w *World) pondAt(m *Map, tx, ty int) *Pond {
	if m != w.Over {
		return nil
	}
	for _, p := range w.Ponds {
		if p.Built > 0 && tx >= p.TX && tx < p.TX+pondW && ty >= p.TY && ty < p.TY+pondH {
			return p
		}
	}
	return nil
}

// --------------------------------------------------------------------------
// Digging

// DigWorms: turn the earth ahead for worms.
func (w *World) DigWorms(a *Actor) string {
	m := a.Map
	if m == nil || m.Indoor || m.Under {
		return "Not indoors."
	}
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	nx, ny := tx+int(fx), ty+int(fy)
	if m.At(nx, ny) != TGrass || m.BldAt(nx, ny) >= 0 || w.objAtTile(m, nx, ny) != nil {
		return "Face a patch of open ground to dig."
	}
	if w.Season() == 3 && w.iceOn() {
		return "The ground's frozen hard. No worms till the thaw."
	}
	if a.St < 8 {
		return "You're too tired to dig."
	}
	if w.dugAt == nil {
		w.dugAt = map[int]int{}
	}
	k := ny*m.W + nx
	if d, ok := w.dugAt[k]; ok && w.Day()-d < 3 {
		return "You've dug here already. Try fresh ground."
	}
	if liveBaitCount(a) >= baitRoom(a) {
		return "Your pockets are full of wriggling things: you'd need a bait tin to carry more."
	}
	w.dugAt[k] = w.Day()
	a.St -= 8
	a.PlayAnim(AnFarm, HNone, 0.8)
	w.Emit(m, PDebris, float64(nx*TS+TS/2), float64(ny*TS+TS/2), 4, 5, 0x6a4a2a)
	wet := w.groundWet
	if w.Season() == 1 && w.Weather.Rain == 0 {
		wet *= 0.6 // a dry summer sends them deep
	}
	n := 0
	for i := 0; i < 4; i++ {
		if w.Rng.Chance(0.15 + 0.6*wet) {
			n++
		}
	}
	n = min(n, baitRoom(a)-liveBaitCount(a))
	if n == 0 {
		return "Dry earth and stones. Not a worm in it: try after rain."
	}
	a.Inv.Add(IWorm, n)
	logCatch(a, IWorm, n)
	return fmt.Sprintf("You turn over a spadeful of earth: %d %s.", n, plural(n, "worm", "worms"))
}

// pondSite: the tiles ahead for a pond, if they'll do.
func (w *World) pondSite(a *Actor) (int, int, string) {
	m := a.Map
	if m != w.Over {
		return 0, 0, "A stew pond goes outdoors, near the river."
	}
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	// the pond's near edge is the tile ahead
	x0, y0 := tx+int(fx), ty+int(fy)
	switch a.Dir {
	case DirLeft:
		x0 -= pondW - 1
	case DirUp:
		y0 -= pondH - 1
	}
	if a.Dir == DirUp || a.Dir == DirDown {
		x0--
	}
	for y := y0 - 2; y <= y0+pondH+1; y++ {
		for x := x0 - 2; x <= x0+pondW+1; x++ {
			inner := x >= x0 && x < x0+pondW && y >= y0 && y < y0+pondH
			if !m.In(x, y) || m.BldAt(x, y) >= 0 {
				return 0, 0, "Too close to a building."
			}
			if m.At(x, y).IsWater() || m.At(x, y) == TIce {
				return 0, 0, "Leave a bank between the pond and the river: you'll cut a channel through it."
			}
			if inner && (m.At(x, y) != TGrass || w.objAtTile(m, x, y) != nil) {
				return 0, 0, "You need open grass for a pond, three paces by two, clear of everything."
			}
		}
	}
	near := false
	for y := y0 - 10; y <= y0+pondH+10 && !near; y++ {
		for x := x0 - 10; x <= x0+pondW+10 && !near; x++ {
			near = m.In(x, y) && m.At(x, y).IsWater() && w.pondAt(m, x, y) == nil
		}
	}
	if !near {
		return 0, 0, "Too far from the river to cut a channel to it."
	}
	return x0, y0, ""
}

// MarkPond: stake out a stew pond on the ground ahead.
func (w *World) MarkPond(a *Actor) string {
	x0, y0, why := w.pondSite(a)
	if why != "" {
		return why
	}
	if !a.Inv.Take(IPondStakes, 1) {
		return ""
	}
	w.NextPondID++
	p := &Pond{ID: w.NextPondID, TX: x0, TY: y0, Owner: a.ID, Quality: 1}
	w.Ponds = append(w.Ponds, p)
	w.placePond(p)
	return "You drive in the stakes and run the cord round. Now dig it out with a spade."
}

// DigPond: a spit of earth out of the marked pond.
func (w *World) DigPond(a *Actor, p *Pond) string {
	if p.Built > 0 {
		return ""
	}
	if !hasDigger(a) {
		return "You'll need a spade or a shovel to dig it."
	}
	if a.St < 20 {
		return "Your back won't take another spit. Rest a while."
	}
	a.St -= 20
	p.Spits++
	a.PlayAnim(AnFarm, HNone, 1)
	cx, cy := tileCenter(p.TX+1, p.TY)
	w.Emit(w.Over, PDebris, cx, cy, 8, 8, 0x6a4a2a)
	w.Sound("chop", a)
	if a.P != nil {
		a.P.Vigor += 0.02
	}
	if p.Spits < pondDigSpits {
		return fmt.Sprintf("You dig out a spit of earth (%d of %d).", p.Spits, pondDigSpits)
	}
	p.Built = w.Day()
	p.Quality = 1
	p.note(w.Day(), "dug out, and the river let in through a channel")
	w.placePond(p)
	return "The last spit out, you cut the channel. The Wend runs in and the pond fills, brown and then clearing. It holds no fish yet: put some in from your keepnet."
}

// placePond: the pond on the map, as far as it's got.
func (w *World) placePond(p *Pond) {
	m := w.Over
	if p.post != nil {
		w.RemoveObject(p.post)
		p.post = nil
	}
	var old []*Object
	for _, o := range m.Objects {
		if o.Kind == OPond && o.Stage == p.ID {
			old = append(old, o)
		}
	}
	for _, o := range old {
		w.RemoveObject(o)
	}
	if p.Built == 0 {
		o := w.put(m, OPond, p.TX, p.TY, pondW, pondH, nativeArt(2, 6, paintPondStakesN(p.Spits)))
		o.Stage, o.Placed, o.Flat = p.ID, true, true
		o.Name = "Marked-out pond"
		p.post = o
		return
	}
	if m.pond == nil {
		m.pond = map[int]bool{}
	}
	for y := p.TY; y < p.TY+pondH; y++ {
		for x := p.TX; x < p.TX+pondW; x++ {
			w.SetTile(m, x, y, TWater)
			m.pond[y*m.W+x] = true
		}
	}
	// the post on the bank below
	px, py := p.TX+1, p.TY+pondH
	if !m.Walkable(px, py) || w.objAtTile(m, px, py) != nil {
		px, py = p.TX+pondW, p.TY
	}
	o := w.put(m, OPond, px, py, 0, 0, nativeArt(2, 9, paintPondPostN()))
	o.Stage, o.Placed = p.ID, true
	o.Name = "Stew pond"
	o.addSpot(0, 8, DirUp, SpUse)
	p.post = o
}

func (w *World) restorePonds() {
	for _, p := range w.Ponds {
		p.post, p.rg = nil, nil
		w.placePond(p)
	}
}

func paintPondStakes(spits int) *Img {
	m := e.NewImage(pondW*TS, pondH*TS)
	dug := float64(spits) / pondDigSpits
	if dug > 0 {
		r := int(math.Max(2, dug*float64(pondW*TS/2-2)))
		m.FillEllipse(pondW*TS/2-r, pondH*TS/2-r*2/3, r*2, r*4/3, e.Hex(0x5a3e24))
	}
	for _, p := range [][2]int{{1, 1}, {pondW*TS - 3, 1}, {1, pondH*TS - 3}, {pondW*TS - 3, pondH*TS - 3}} {
		m.FillRect(p[0], p[1], 2, 3, e.Hex(0xa8844a))
	}
	for x := 2; x < pondW*TS-2; x += 2 {
		m.Set(x, 2, e.Hex(0xd8d0b0))
		m.Set(x, pondH*TS-2, e.Hex(0xd8d0b0))
	}
	return m
}

func paintPondPost() *Img {
	m := e.NewImage(8, 20)
	m.FillRect(3, 4, 2, 16, e.Hex(0x8a6a3a))
	m.FillRect(0, 2, 8, 6, e.Hex(0xb8945a))
	m.HLine(1, 6, 4, e.Hex(0x5a3a1a))
	m.Outline(cOutline)
	return m
}

// --------------------------------------------------------------------------
// A day in the pond

func (w *World) pondsDay() {
	ec := w.Eco
	if ec == nil {
		return
	}
	day := ec.Day
	s := ec.season(day)
	ds := emod(day, DaysPerSeason)
	newYear := emod(day, DaysPerYear) == 0
	for _, p := range w.Ponds {
		if p.Built == 0 {
			continue
		}
		rg := p.water()
		// what's been fed goes into the water's food, and some rots
		rg.Feed = p.Feed
		ec.fishWater(rg, s, ds, newYear)
		eaten := math.Min(p.Feed, rg.fed)
		p.Feed = math.Max(0, (p.Feed-eaten)*0.6)
		// crowding and rotting food foul the water; it clears slowly
		bio := 0.0
		for fi, f := range Fishes {
			st := p.Fish[fi]
			bio += (st.Adult*st.Cond + st.Young*0.3) * f.AvgOz / 16
		}
		natural := 0.0
		for g := 0; g < FFish; g++ {
			natural += pondTiles * fishFoodPerTile[WMarsh][g]
		}
		crowd := bio / math.Max(1, natural*2)
		target := clampF(1.25-0.7*crowd-0.15*p.Feed/math.Max(1, natural*0.1), 0, 1)
		p.Quality += (target - p.Quality) * 0.08
		if p.Quality < 0.35 {
			// sickness in the foul water
			for fi := range p.Fish {
				st := &p.Fish[fi]
				st.Adult *= 0.97
				st.Young *= 0.95
				st.Fry *= 0.9
			}
			if w.Rng.Chance(0.2) {
				p.note(w.Day(), "the water's gone foul and fish are dying")
			}
		}
	}
}

// pondReport: what you can see of a pond's fish and water.
func (w *World) pondReport(p *Pond) []string {
	if p.Built == 0 {
		return []string{fmt.Sprintf("A pond marked out with stakes: %d of %d spits dug.", p.Spits, pondDigSpits)}
	}
	water := "clear"
	switch {
	case p.Quality < 0.35:
		water = "foul, green and stinking"
	case p.Quality < 0.6:
		water = "cloudy"
	}
	lines := []string{fmt.Sprintf("Your stew pond, dug on day %d. The water's %s.", p.Built, water)}
	var seen []string
	fry := 0.0
	for fi, f := range Fishes {
		st := p.Fish[fi]
		fry += st.Fry + st.Young
		if n := int(st.Adult + 0.5); n > 0 {
			seen = append(seen, fmt.Sprintf("about %d %s", n, plural(n, f.Key, f.Plural)))
		}
	}
	switch {
	case len(seen) == 0 && fry < 1:
		lines = append(lines, "No fish in it. Let some in from your keepnet.")
	case len(seen) == 0:
		lines = append(lines, "Little fish in the shallows, nothing grown yet.")
	default:
		lines = append(lines, "You can make out "+strings.Join(seen, ", ")+".")
		if fry >= 5 {
			lines = append(lines, "There are young fish in the shallows.")
		}
	}
	if p.Feed > 0.5 {
		lines = append(lines, "There's food still lying in the water.")
	}
	for i := len(p.Log) - 1; i >= 0 && i >= len(p.Log)-2; i-- {
		lines = append(lines, "- "+p.Log[i])
	}
	return lines
}

// pondFood: what you could feed the pond with.
func pondFood(inv *Inventory) ItemID {
	for _, id := range []ItemID{IBreadPaste, IBread, IWheat, IGrub, IWorm} {
		if inv.Count(id) > 0 {
			return id
		}
	}
	return INone
}

// FeedPond: throw in food for the fish.
func (w *World) FeedPond(a *Actor, p *Pond) string {
	id := pondFood(a.Inv)
	if id == INone || p.Built == 0 {
		return "You've nothing to feed them: bread, grain, grubs or worms."
	}
	a.Inv.Take(id, 1)
	lb := map[ItemID]float64{IBread: 2, IBreadPaste: 0.5, IWheat: 3, IGrub: 0.3, IWorm: 0.2}[id]
	p.Feed += lb
	cx, cy := tileCenter(p.TX+1, p.TY)
	w.Emit(w.Over, PSplash, cx, cy, 8, 6, 0xa0d0ff)
	alive := 0.0
	for _, st := range p.Fish {
		alive += st.Adult + st.Young
	}
	if alive < 1 {
		return "You scatter it on the water. Nothing comes up for it."
	}
	return "You scatter " + lower(Items[id].Name) + " on the water and the surface boils with mouths."
}

// NetPond: lift out a few grown fish with a net.
func (w *World) NetPond(a *Actor, p *Pond) string {
	if p.Built == 0 {
		return ""
	}
	if a.Inv.Count(ILandingNet) == 0 && a.Inv.Count(IBugNet) == 0 {
		return "You'll need a net."
	}
	var got []string
	took := 0
	for fi, f := range Fishes {
		st := &p.Fish[fi]
		if took >= 3 || st.Adult < 1 {
			continue
		}
		n := min(3-took, int(st.Adult))
		if f.Run != RunNone && st.Adult < 2 {
			continue
		}
		if n > 0 && w.Rng.Chance(math.Min(0.9, st.Adult/10)) {
			st.Adult -= float64(n)
			a.Inv.Add(f.Item, n)
			logCatch(a, f.Item, n)
			took += n
			got = append(got, fmt.Sprintf("%d %s", n, plural(n, f.Key, f.Plural)))
		}
	}
	if took == 0 {
		return "The net comes up with weed and mud."
	}
	p.note(w.Day(), "netted "+strings.Join(got, ", "))
	return "Out of the pond: " + strings.Join(got, ", ") + "."
}

// stockPond: a live fish let go into the pond.
func (w *World) stockPond(p *Pond, fi int, age float64) {
	st := &p.water().Fish[fi]
	if st.Cond == 0 {
		st.Cond = 1
	}
	st.mature(1, age)
	p.note(w.Day(), "a "+Fishes[fi].Key+" put in")
}

// PondMenu: look, feed, net.
type PondMenu struct {
	Pond *Pond
	l    list
	msg  string
}

func (m *PondMenu) Name() string { return "pond" }

func (m *PondMenu) Update(g *Game) bool {
	w := g.W
	a := w.Player
	p := m.Pond
	if p.Built == 0 {
		return true
	}
	food := pondFood(a.Inv)
	feed := "Feed the fish (no bread, grain, grubs or worms)"
	if food != INone {
		feed = "Feed the fish " + aOrAn(lower(Items[food].Name))
	}
	m.l.items = []string{feed, "Net out some fish", "Done"}
	m.l.off = []bool{food == INone, a.Inv.Count(ILandingNet)+a.Inv.Count(IBugNet) == 0, false}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-112, 230, 224, 13
	switch m.l.update(g) {
	case 0:
		m.msg = w.FeedPond(a, p)
	case 1:
		m.msg = w.NetPond(a, p)
	case 2, -2:
		return true
	}
	return false
}

func (m *PondMenu) Draw(g *Game, fb *Img) {
	w := g.W
	x0, y0, W, H := ScreenW/2-140, 92, 280, 200
	panel(fb, x0, y0, W, H)
	y := y0 + 12
	for _, para := range w.pondReport(m.Pond) {
		for _, l := range e.Wrap(para, W-24) {
			fb.Text(x0+12, y, l, uiInk, 1)
			y += 10
		}
		y += 2
	}
	if m.msg != "" {
		for _, l := range e.Wrap(m.msg, W-24) {
			fb.Text(x0+12, y+4, l, uiSel, 1)
			y += 10
		}
	}
	m.l.draw(fb, uiInk)
}

// pondOf: the pond an object belongs to.
func (w *World) pondOf(o *Object) *Pond {
	if o == nil || o.Kind != OPond {
		return nil
	}
	for _, p := range w.Ponds {
		if p.ID == o.Stage {
			return p
		}
	}
	return nil
}
