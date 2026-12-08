package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Build mode. One place to put up everything you can build: a panel down
// the left with the things sorted into kinds, a cursor on the ground with
// a see-through preview of the piece where it would go (green if it can,
// red if it can't, and why), turning, taking things down again, and what
// each piece needs. A piece goes up from a kit in your bag, or, for fences,
// gates and yard pieces, from the raw materials on the spot if you carry
// them and the tool, which takes time. Furniture goes in a home of yours;
// everything else outside, on open ground that isn't someone else's,
// a road, a field or a doorway. Nothing is free: a piece taken down comes
// back as its kit, never as more than went into it.

const (
	buildReach  = 8  // tiles from you the cursor may go
	siteMinutes = 15 // building a piece on the spot from materials
)

// buildCats: the kinds, in the panel's order.
var buildCats = []string{"Recent", "Favourites", "Fences", "Gates", "Animals", "Yard", "Furniture", "Storage", "Lighting", "Buildings", "All"}

// entryName / entryIcon: build mode's names and pictures, for pieces and
// for building plans alike.
func entryName(id ItemID) string {
	if isPrefabEntry(id) {
		return prefabOf(id).Name
	}
	return Items[id].Name
}

var planIcon *Img

func entryIcon(id ItemID) *Img {
	if isPrefabEntry(id) {
		if planIcon == nil {
			m := e.NewImage(16, 16)
			m.FillRect(3, 7, 10, 7, e.Hex(0xc8a868))
			for i := 0; i < 6; i++ {
				m.HLine(2+i, 13-i, 7-i, e.Hex(0x8a5a32))
			}
			m.FillRect(7, 10, 2, 4, e.Hex(0x4a3020))
			m.Outline(cOutline)
			planIcon = m
		}
		return planIcon
	}
	return Items[id].Icon
}

// buildCatOf: which kind a buildable thing is.
func buildCatOf(id ItemID) string {
	switch {
	case fenceKindFor(id) != nil:
		return "Fences"
	case id == IGateKit:
		return "Gates"
	case id == ITrough || id == IHutch || id == IFeedBin || id == IParkSign || id == IBirdTable || id == IHangingFeeder || id == IBirdBath || id == INestBox || id == IBirdCage || id == IAviary || id == IWaterButt:
		return "Animals"
	case isOutdoorKit(id):
		return "Yard"
	case id == IChestKit || id == ICrockKit || id == IBrewBarrelKit || id == IFishTubKit:
		return "Storage"
	case id == ILampKit:
		return "Lighting"
	case isKit(id):
		return "Furniture"
	}
	return ""
}

// buildables: everything build mode can put up.
func buildables() []ItemID {
	var out []ItemID
	seen := map[ItemID]bool{}
	for _, l := range [][]ItemID{outdoorKits, furnitureKits} {
		for _, id := range l {
			if !seen[id] && Items[id] != nil && buildCatOf(id) != "" {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

// buildOutdoor: whether a piece goes outside (else in a home of yours).
func buildOutdoor(id ItemID) bool { return isOutdoorKit(id) }

// recipeFor: how a kit is made.
func recipeFor(id ItemID) *Recipe {
	for i := range Recipes {
		if Recipes[i].Out == id {
			return &Recipes[i]
		}
	}
	return nil
}

// siteBuildable: pieces you can put together on the spot from materials:
// fences, gates and yard pieces made at the workbench.
func siteBuildable(id ItemID) bool {
	r := recipeFor(id)
	return r != nil && r.Station == StBench && buildOutdoor(id)
}

// siteTool: what you need in hand to build it on the spot.
func siteTool(id ItemID) ItemID {
	if id == IStoneWall {
		return INone // stones are laid by hand
	}
	return IHammer
}

// canAfford: whether you can put one up now, and how ("kit" or "site").
func (w *World) canAfford(a *Actor, id ItemID) (string, []string) {
	if isPrefabEntry(id) {
		return "plan", nil
	}
	if a.Inv.Count(id) > 0 {
		return "kit", nil
	}
	var missing []string
	if !siteBuildable(id) {
		r := recipeFor(id)
		where := "made"
		if r != nil {
			where = "made " + strings.ToLower(atStation(r.Station))
		}
		return "", []string{"a " + lower(Items[id].Name) + " kit (" + where + ")"}
	}
	r := recipeFor(id)
	for _, in := range sortedItems(r.In) {
		need := int(math.Ceil(float64(r.In[in]) / float64(r.N)))
		if a.Inv.Count(in) < need {
			missing = append(missing, fmt.Sprintf("%d %s", need-a.Inv.Count(in), lower(Items[in].Name)))
		}
	}
	if t := siteTool(id); t != INone && a.Inv.Count(t) == 0 {
		missing = append(missing, "a "+lower(Items[t].Name))
	}
	if len(missing) > 0 {
		return "", missing
	}
	return "site", nil
}

// doorFront: the tile just outside a door of a building.
func (w *World) doorFront(m *Map, tx, ty int) *Building {
	for _, b := range w.Buildings {
		if b.Map != m {
			continue
		}
		for _, d := range b.Doors {
			if tx == b.X+d && ty == b.Y+b.H {
				return b
			}
		}
	}
	return nil
}

// othersLand: a building's surroundings that aren't yours to build on.
func (w *World) othersLand(a *Actor, m *Map, tx, ty int) *Building {
	for _, b := range w.Buildings {
		if b.Map != m || b.Owner == a || w.homeOfSpouse(a) == b {
			continue
		}
		if b.Owner == nil && len(b.Residents) == 0 && !b.Public && b.Kind == BHouse {
			continue // empty and unclaimed
		}
		if tx >= b.X-1 && tx < b.X+b.W+1 && ty >= b.Y && ty < b.Y+b.H+2 {
			return b
		}
	}
	return nil
}

// buildCheck: whether a piece can go on a tile, and if not, why. how says
// whether it would come from a kit or be built on the spot.
func (w *World) buildCheck(a *Actor, id ItemID, m *Map, tx, ty int) (ok bool, why, how string) {
	if isPrefabEntry(id) {
		ok, why := w.planCheck(a, prefabOf(id), m, tx, ty)
		return ok, why, "plan"
	}
	how, missing := w.canAfford(a, id)
	ptx, pty := a.TileXY()
	switch {
	case !m.In(tx, ty):
		return false, "Off the edge of the world.", how
	case math.Max(math.Abs(float64(tx-ptx)), math.Abs(float64(ty-pty))) > buildReach:
		return false, "Too far: come closer.", how
	}
	if o := w.objAtTile(m, tx, ty); o != nil {
		return false, "In the way: " + w.objLabel(o) + ".", how
	}
	if buildOutdoor(id) {
		t := m.At(tx, ty)
		switch {
		case m.Indoor || m != w.Over:
			return false, "That goes up outdoors.", how
		case t.IsWater():
			return false, "Not on water.", how
		case t == TCobble || t == TDirt || t == TBridge:
			return false, "That's the road: it would block the way.", how
		case t == TFarm:
			return false, "That's tilled field.", how
		case !m.Walkable(tx, ty) || t == TRock || t == TCliff:
			return false, "The ground there won't take it.", how
		case m.BldAt(tx, ty) >= 0:
			return false, "Not inside a building.", how
		}
		if b := w.doorFront(m, tx, ty); b != nil {
			return false, "It would block the door of " + b.Display() + ".", how
		}
		if b := w.othersLand(a, m, tx, ty); b != nil {
			return false, "That's by " + b.Display() + ": not your land.", how
		}
		if w.inAllotment(m, tx, ty) {
			return false, "That's the allotment.", how
		}
	} else {
		b := w.ownedHome(a)
		if b == nil || m.BldAt(tx, ty) != b.ID {
			return false, "Furniture goes in a home of yours.", how
		}
		if !m.Walkable(tx, ty) || ty >= b.Y+b.H-1 {
			return false, "There's no floor there.", how
		}
		if id == IBedKit && (!m.Walkable(tx, ty+1) || w.objAtTile(m, tx, ty+1) != nil || m.BldAt(tx, ty+1) != b.ID || ty+1 >= b.Y+b.H-1) {
			return false, "A bed needs two tiles of floor, the second towards you.", how
		}
	}
	if w.objAt(m, tx, ty) {
		return false, "Something's in the way.", how
	}
	for _, x := range w.Actors {
		if x.Map == m && !x.Removed && int(x.X)/TS == tx && int(x.Y-1)/TS == ty {
			return false, "Someone's standing there.", how
		}
	}
	if how == "" {
		return false, "Missing: " + strings.Join(missing, ", ") + ".", how
	}
	return true, "", how
}

// objLabel: what to call something in the way.
func (w *World) objLabel(o *Object) string {
	if o.Name != "" {
		return lower(o.Name)
	}
	if n := objNames[o.Kind]; n != "" {
		return lower(n)
	}
	return "something"
}

// BuildAt: put a piece up on a tile.
func (g *Game) BuildAt(id ItemID, tx, ty, dir int) string {
	w := g.W
	a := w.Player
	m := a.Map
	ok, why, how := w.buildCheck(a, id, m, tx, ty)
	if !ok {
		return why
	}
	if isPrefabEntry(id) {
		return w.MarkOut(a, prefabOf(id), tx, ty)
	}
	if how == "site" {
		r := recipeFor(id)
		for in, n := range r.In {
			a.Inv.Take(in, int(math.Ceil(float64(n)/float64(r.N))))
		}
		if a.St < 15 {
			return "You're too tired to build."
		}
		a.St -= 15
		a.Inv.Add(id, 1) // made on the spot, and set straight down
	}
	var msg string
	if buildOutdoor(id) {
		msg = w.placePenPieceAt(a, id, tx, ty)
	} else {
		msg = w.placeKitAt(a, id, tx, ty, dir)
	}
	if o := w.objAtTile(m, tx, ty); o != nil && o.Placed {
		o.PlacedDir = dir
	}
	w.noteBuilt(id)
	if how == "site" {
		g.SkipTime(w.Clock+siteMinutes, "You build it where it stands...", nil)
		msg += fmt.Sprintf(" (Built on the spot: %d minutes.)", siteMinutes)
	}
	return msg
}

func (w *World) noteBuilt(id ItemID) {
	pd := w.Player.P
	out := []ItemID{id}
	for _, x := range pd.BuildRecent {
		if x != id && len(out) < 8 {
			out = append(out, x)
		}
	}
	pd.BuildRecent = out
}

// Demolish: take down a piece of yours; it comes back as its kit.
func (g *Game) Demolish(tx, ty int, sure bool) (string, bool) {
	w := g.W
	a := w.Player
	m := a.Map
	o := w.objAtTile(m, tx, ty)
	if o == nil || !o.Placed || o.Kit == INone {
		return "Nothing of yours to take down there.", false
	}
	if o.Owner != nil && o.Owner != a {
		return "That isn't yours.", false
	}
	if math.Max(math.Abs(float64(tx-int(a.X)/TS)), math.Abs(float64(ty-int(a.Y)/TS))) > buildReach {
		return "Too far: come closer.", false
	}
	if (o.Kind == OChest || o.Kind == OFeedBin || o.Kind == OCrock || o.Kind == OBrewBarrel) && len(o.Items) > 0 {
		return "Empty it first.", false
	}
	if o.Kind == OFishTub && len(w.tubFishIn(o)) > 0 {
		return "There are fish in it: take them out first.", false
	}
	if isCage(o) {
		if msg := w.cageTakeDown(a, o); msg != "" {
			return msg, false
		}
	}
	// taking a panel out of a pen with animals in it opens it
	if (o.Kind == OFence || o.Kind == OGate) && !sure {
		if n := w.keptBehind(o); n > 0 {
			return fmt.Sprintf("That would open a pen with %d %s in it. Take it down again to do it anyway.", n, plural(n, "animal", "animals")), true
		}
	}
	if o.Kind == OTrough {
		for id, n := range o.Items {
			a.Inv.Add(id, n)
		}
	}
	w.RemoveObject(o)
	a.Inv.Add(o.Kit, 1)
	w.Sound("pickup", a)
	return "You take down the " + lower(Items[o.Kit].Name) + ". It's in your bag.", false
}

// keptBehind: how many kept animals a fence panel holds in.
func (w *World) keptBehind(o *Object) int {
	n := 0
	for _, c := range w.Captives {
		if c.PenX < 0 {
			continue
		}
		if math.Abs(float64(c.PenX-o.TX))+math.Abs(float64(c.PenY-o.TY)) > 40 {
			continue
		}
		tiles := w.enclosure(o.Map, c.PenX, c.PenY)
		if tiles == nil {
			continue
		}
		fences, _ := w.penFences(o.Map, tiles)
		for _, f := range fences {
			if f == o {
				n++
				break
			}
		}
	}
	return n
}

// tubFishIn: the fish living in a tub.
func (w *World) tubFishIn(o *Object) []*TubFish {
	var out []*TubFish
	for _, f := range w.TubFish {
		if f.TX == o.TX && f.TY == o.TY {
			out = append(out, f)
		}
	}
	return out
}

// placePenPieceAt / placeKitAt: the placing itself, on a chosen tile.
func (w *World) placePenPieceAt(a *Actor, id ItemID, tx, ty int) string {
	ox, oy, od := a.X, a.Y, a.Dir
	// stand the placer beside the tile, facing it, for the shared code path
	a.X, a.Y = float64(tx*TS+TS/2), float64((ty+1)*TS+TS/2)
	a.Dir = DirUp
	msg := w.PlacePenPiece(a, id)
	a.X, a.Y, a.Dir = ox, oy, od
	return msg
}

func (w *World) placeKitAt(a *Actor, id ItemID, tx, ty, dir int) string {
	if !a.Inv.Take(id, 1) {
		return ""
	}
	o := w.makeFurniture(a.Map, id, tx, ty, dir)
	o.Owner = a
	o.PlacedDir = dir
	w.Sound("pickup", a)
	return "You set down the " + strings.TrimSuffix(Items[id].Name, " kit") + "."
}

// --------------------------------------------------------------------------
// The panel

type BuildMenu struct {
	cat, sel   int
	cx, cy     int
	dir        int
	onlyCan    bool
	search     string
	searching  bool
	demolish   bool
	sure       bool // a warned demolition, pressed again
	msg        string
	msgT       float64
	cursorInit bool
	top        int
}

func (m *BuildMenu) Name() string { return "build" }

func (m *BuildMenu) entries(g *Game) []ItemID {
	w := g.W
	pd := w.Player.P
	var src []ItemID
	switch buildCats[m.cat] {
	case "Recent":
		src = append(src, pd.BuildRecent...)
	case "Favourites":
		for _, id := range buildables() {
			if pd.BuildFav[id] {
				src = append(src, id)
			}
		}
	case "All":
		src = buildables()
		for i := range prefabs {
			src = append(src, prefabEntry(i))
		}
	case "Buildings":
		for i := range prefabs {
			src = append(src, prefabEntry(i))
		}
	default:
		for _, id := range buildables() {
			if buildCatOf(id) == buildCats[m.cat] {
				src = append(src, id)
			}
		}
	}
	var out []ItemID
	q := strings.ToLower(strings.TrimSpace(m.search))
	for _, id := range src {
		if !w.mayBuildEntry(id) {
			continue // someone's own design: only for those who know it
		}
		if q != "" && !strings.Contains(strings.ToLower(entryName(id)), q) {
			continue
		}
		if m.onlyCan {
			if how, _ := w.canAfford(w.Player, id); how == "" {
				continue
			}
		}
		out = append(out, id)
	}
	if buildCats[m.cat] == "All" || q != "" {
		sort.SliceStable(out, func(i, j int) bool { return entryName(out[i]) < entryName(out[j]) })
	}
	return out
}

func (m *BuildMenu) selected(g *Game) ItemID {
	es := m.entries(g)
	if m.sel >= 0 && m.sel < len(es) {
		return es[m.sel]
	}
	return INone
}

func (m *BuildMenu) say(s string) { m.msg, m.msgT = s, 4 }

func (m *BuildMenu) Update(g *Game) bool {
	in := g.In
	w := g.W
	p := w.Player
	if !m.cursorInit {
		m.cursorInit = true
		fx, fy := dirVec(p.Dir)
		tx, ty := p.TileXY()
		m.cx, m.cy = tx+int(fx), ty+int(fy)
		m.dir = DirDown
		if len(p.P.BuildRecent) == 0 {
			m.cat = 2 // fences
		}
	}
	m.msgT = math.Max(0, m.msgT-1.0/60)
	if g.skipTo > 0 {
		return false
	}
	// typing a search
	if m.searching {
		for _, r := range in.Text {
			if r >= 32 && r < 127 && len(m.search) < 20 {
				m.search += string(r)
			}
		}
		for i := 0; i < in.Backspace && len(m.search) > 0; i++ {
			m.search = m.search[:len(m.search)-1]
		}
		if in.Pressed(e.AConfirm) || in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
			in.Consume(e.AConfirm)
			in.Consume(e.ACancel)
			in.Consume(e.AMenu)
			m.searching = false
		}
		m.sel = 0
		return false
	}
	if in.Pressed(e.ABuild) || in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
		in.Consume(e.ABuild)
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		return true
	}
	es := m.entries(g)
	// kinds
	if in.Pressed(e.ACast) {
		in.Consume(e.ACast)
		m.cat = (m.cat + len(buildCats) - 1) % len(buildCats)
		m.sel, m.top = 0, 0
	}
	if in.Pressed(e.ACast2) {
		in.Consume(e.ACast2)
		m.cat = (m.cat + 1) % len(buildCats)
		m.sel, m.top = 0, 0
	}
	// picking from the list: number keys, the wheel, a click
	for i, act := range []e.Action{e.AHot1, e.AHot2, e.AHot3, e.AHot4, e.AHot5, e.AHot6, e.AHot7, e.AHot8, e.AHot9, e.AHot10} {
		if in.Pressed(act) {
			in.Consume(act)
			if m.top+i < len(es) {
				m.sel = m.top + i
				m.demolish = false
			}
		}
	}
	if in.Wheel != 0 && len(es) > 0 {
		m.sel = (m.sel - in.Wheel + len(es)*4) % len(es)
	}
	if m.sel >= len(es) {
		m.sel = max(0, len(es)-1)
	}
	if m.sel < m.top {
		m.top = m.sel
	}
	if m.sel >= m.top+10 {
		m.top = m.sel - 9
	}
	if in.UsingMouse && in.MouseClicked(0) {
		mx, my := in.MouseX, in.MouseY
		switch {
		case mx < buildPanelW:
			in.ConsumeMouse(0)
			if my >= 44 && my < 56 {
				// the kind arrows
				if mx < buildPanelW/2 {
					m.cat = (m.cat + len(buildCats) - 1) % len(buildCats)
				} else {
					m.cat = (m.cat + 1) % len(buildCats)
				}
				m.sel, m.top = 0, 0
			} else if my >= 58 && my < 70 {
				m.searching = true
			} else if i := (my - buildListY) / buildRowH; my >= buildListY && i >= 0 && i < 10 && m.top+i < len(es) {
				m.sel = m.top + i
				m.demolish = false
			}
		default:
			in.ConsumeMouse(0)
			m.act(g)
		}
	}
	if in.UsingMouse && in.MouseMoved && in.MouseX >= buildPanelW {
		x, y := g.screenToWorld(in.MouseX, in.MouseY)
		m.cx, m.cy = int(math.Floor(x/TS)), int(math.Floor(y/TS))
	}
	// the cursor
	step := 1
	if in.Held(e.ARun) {
		step = 3
	}
	for _, d := range []struct {
		a      e.Action
		dx, dy int
	}{{e.AUp, 0, -1}, {e.ADown, 0, 1}, {e.ALeft, -1, 0}, {e.ARight, 1, 0}} {
		if in.Pressed(d.a) {
			in.Consume(d.a)
			m.cx += d.dx * step
			m.cy += d.dy * step
			m.sure = false
		}
	}
	tx, ty := p.TileXY()
	m.cx = clampI(m.cx, tx-buildReach, tx+buildReach)
	m.cy = clampI(m.cy, ty-buildReach, ty+buildReach)
	if in.Pressed(e.AUse) {
		in.Consume(e.AUse)
		m.dir = map[int]int{DirDown: DirLeft, DirLeft: DirUp, DirUp: DirRight, DirRight: DirDown}[m.dir]
	}
	if in.Pressed(e.AGrip) {
		in.Consume(e.AGrip)
		m.demolish = !m.demolish
		m.sure = false
	}
	if in.Pressed(e.AInsight) {
		in.Consume(e.AInsight)
		if id := m.selected(g); id != INone && !isPrefabEntry(id) {
			if p.P.BuildFav == nil {
				p.P.BuildFav = map[ItemID]bool{}
			}
			p.P.BuildFav[id] = !p.P.BuildFav[id]
			if !p.P.BuildFav[id] {
				delete(p.P.BuildFav, id)
			}
		}
	}
	if in.Pressed(e.AZoom) {
		in.Consume(e.AZoom)
		m.onlyCan = !m.onlyCan
		m.sel, m.top = 0, 0
	}
	if in.Pressed(e.AInventory) {
		in.Consume(e.AInventory)
		m.searching = true
		m.search = ""
	}
	if in.Pressed(e.AConfirm) {
		in.Consume(e.AConfirm)
		m.act(g)
	}
	return false
}

// act: build or take down at the cursor.
func (m *BuildMenu) act(g *Game) {
	if m.demolish {
		s, warn := g.Demolish(m.cx, m.cy, m.sure)
		m.sure = warn
		m.say(s)
		return
	}
	id := m.selected(g)
	if id == INone {
		m.say("Choose something to build.")
		return
	}
	m.say(g.BuildAt(id, m.cx, m.cy, m.dir))
}

const (
	buildPanelW = 176
	buildListY  = 74
	buildRowH   = 18
)

func (m *BuildMenu) Draw(g *Game, fb *Img) {
	w := g.W
	p := w.Player
	es := m.entries(g)
	// the cursor's footprint, in the world
	g.drawBuildFootprint(fb, m)
	panel(fb, 2, 18, buildPanelW, ScreenH-58)
	header(fb, 14, 22, "Build")
	if m.demolish {
		fb.Text(110, 28, "Taking down", e.Hex(0xff9a7a), 1)
	}
	cat := buildCats[m.cat]
	fb.FillRect(10, 44, buildPanelW-16, 12, uiParch2)
	fb.Text(14, 46, "<", uiSel, 1)
	fb.Text(buildPanelW-16, 46, ">", uiSel, 1)
	fb.Text(10+(buildPanelW-16-e.TextWidth(cat))/2, 46, cat, uiSel, 1)
	// search
	fb.FillRect(10, 58, buildPanelW-16, 12, uiParch2)
	q := m.search
	if q == "" && !m.searching {
		q = "Search (Tab)"
	}
	if m.searching && int(g.Time*2)%2 == 0 {
		q += "_"
	}
	col := uiInk2
	if m.searching {
		col = uiInk
	}
	fb.Text(14, 60, q, col, 1)
	if m.onlyCan {
		fb.Text(buildPanelW-58, 60, "can build", e.Hex(0x90d080), 1)
	}
	// the list
	for i := 0; i < 10 && m.top+i < len(es); i++ {
		id := es[m.top+i]
		y := buildListY + i*buildRowH
		if m.top+i == m.sel && !m.demolish {
			fb.FillRect(8, y-1, buildPanelW-12, buildRowH-1, uiGold)
		}
		fb.Draw(entryIcon(id), 12, y)
		name := entryName(id)
		if len(name) > 17 {
			name = name[:16] + "."
		}
		how, _ := w.canAfford(p, id)
		c := uiInk2
		if how != "" {
			c = uiInk
		}
		fb.Text(32, y+4, name, c, 1)
		tag := ""
		switch how {
		case "kit":
			tag = "x" + itoa(p.Inv.Count(id))
		case "site":
			tag = "site"
		case "plan":
			tag = "plan"
		}
		if p.P.BuildFav[id] {
			fb.Text(buildPanelW-44, y+4, "*", uiSel, 1)
		}
		fb.Text(buildPanelW-10-e.TextWidth(tag), y+4, tag, e.Hex(0x90d080), 1)
		fb.Text(1+2, y+4, itoa((i+1)%10), uiInk2, 1)
	}
	if len(es) == 0 {
		fb.Text(14, buildListY+4, "(nothing here)", uiInk2, 1)
	}
	// what the selected piece needs, and the verdict at the cursor
	y := buildListY + 10*buildRowH + 2
	line := func(s string, c uint32) {
		for _, l := range e.Wrap(s, buildPanelW-20) {
			if y < ScreenH-48 {
				fb.Text(12, y, l, c, 1)
			}
			y += 10
		}
	}
	if id := m.selected(g); id != INone && !m.demolish {
		line(m.needsLine(g, id), uiInk2)
		ok, why, _ := w.buildCheck(p, id, p.Map, m.cx, m.cy)
		if ok {
			line("Can go here.", e.Hex(0x90d080))
		} else {
			line(why, e.Hex(0xff8a6a))
		}
	} else if m.demolish {
		line("Point at a piece of yours to take it down: it comes back as its kit.", uiInk2)
	}
	if m.msgT > 0 {
		line(m.msg, uiSel)
	}
	hint := "Arrows: move  E: build  R: turn  G: take down  Q/F: kind  V: favourite  Z: can build  K: done"
	tw := e.TextWidth(hint) + 10
	darkPanel(fb, ScreenW/2-tw/2+buildPanelW/2, ScreenH-46, tw, 13)
	fb.Text(ScreenW/2-tw/2+buildPanelW/2+5, ScreenH-43, hint, hudInk, 1)
}

// needsLine: what a piece takes: kits in the bag, or materials and a tool
// and time on the spot.
func (m *BuildMenu) needsLine(g *Game, id ItemID) string {
	p := g.W.Player
	if isPrefabEntry(id) {
		d := prefabOf(id)
		return fmt.Sprintf("%s %d by %d. Mark it out free; then bring %s and put in %.0f hours' work, yourself or with a hired builder.", d.Desc, d.W, d.H, itemList(d.Needs), d.Hours)
	}
	r := recipeFor(id)
	var parts []string
	if n := p.Inv.Count(id); n > 0 {
		parts = append(parts, fmt.Sprintf("In your bag: %d.", n))
	}
	if r != nil {
		var ins []string
		for _, in := range sortedItems(r.In) {
			ins = append(ins, fmt.Sprintf("%d %s (have %d)", r.In[in], lower(Items[in].Name), p.Inv.Count(in)))
		}
		made := fmt.Sprintf("Made %s from %s, %d at a time.", atStation(r.Station), strings.Join(ins, ", "), r.N)
		parts = append(parts, made)
		if siteBuildable(id) {
			tool := "no tool"
			if t := siteTool(id); t != INone {
				tool = "a " + lower(Items[t].Name)
				if p.Inv.Count(t) > 0 {
					tool += " (have)"
				}
			}
			parts = append(parts, fmt.Sprintf("Or build it here with %s: %d minutes.", tool, siteMinutes))
		}
	}
	if buildOutdoor(id) {
		parts = append(parts, "Goes outdoors.")
	} else {
		parts = append(parts, "Goes in a home of yours.")
	}
	return strings.Join(parts, " ")
}

// drawBuildFootprint: the outline of the tile under the cursor, green or
// red, and the preview of the piece if it can't be drawn in the scene.
func (g *Game) drawBuildFootprint(fb *Img, m *BuildMenu) {
	w := g.W
	p := w.Player
	col := e.Hex(0x80e070)
	if m.demolish {
		col = e.Hex(0xff9a5a)
	} else if id := m.selected(g); id == INone {
		col = e.Hex(0xc0c0c0)
	} else if ok, _, _ := w.buildCheck(p, id, p.Map, m.cx, m.cy); !ok {
		col = e.Hex(0xff6a5a)
	}
	x0, z0 := float64(m.cx*TS), float64(m.cy*TS)
	fw, fh := float64(TS), float64(TS)
	if id := m.selected(g); isPrefabEntry(id) && !m.demolish {
		fw, fh = float64(prefabOf(id).W*TS), float64(prefabOf(id).H*TS)
	}
	pts := [4][2]int{}
	for i, c := range [4][2]float64{{x0, z0}, {x0 + fw, z0}, {x0 + fw, z0 + fh}, {x0, z0 + fh}} {
		pts[i][0], pts[i][1] = g.worldToScreen(c[0], c[1])
	}
	for i := 0; i < 4; i++ {
		a, b := pts[i], pts[(i+1)%4]
		fb.Line(a[0], a[1], b[0], b[1], col)
	}
	// a little arrow for which way it faces
	cx, cy := (pts[0][0]+pts[2][0])/2, (pts[0][1]+pts[2][1])/2
	dx, dy := dirVec(m.dir)
	fb.Line(cx, cy, cx+int(dx*6), cy+int(dy*4), col)
}

// --------------------------------------------------------------------------
// The ghost in the scene

// buildGhost: what build mode would put where, for the renderer.
func (g *Game) buildGhost() (*BuildMenu, ItemID, bool) {
	t, ok := g.UI.top().(*BuildMenu)
	if !ok || t.demolish {
		return nil, INone, false
	}
	id := t.selected(g)
	if id == INone {
		return nil, INone, false
	}
	okk, _, _ := g.W.buildCheck(g.W.Player, id, g.W.Player.Map, t.cx, t.cy)
	return t, id, okk
}

var ghostTexCache = map[*Img]*Img{}
var ghostTexBad = map[*Img]*Img{}

// ghostTex: a see-through tinted copy of a texture.
func ghostTex(src *Img, ok bool) *Img {
	cache := ghostTexCache
	tint := e.Hex(0x70ff70)
	if !ok {
		cache, tint = ghostTexBad, e.Hex(0xff6050)
	}
	if t := cache[src]; t != nil {
		return t
	}
	t := e.NewImage(src.W, src.H)
	for i, c := range src.Pix {
		if c>>24 == 0 {
			continue
		}
		t.Pix[i] = e.Mix(c|0xff000000, tint, 0.45)&0xffffff | 0x90<<24
	}
	cache[src] = t
	return t
}

// drawBuildGhost3D: the piece, see-through, where it would go.
func (g *Game) drawBuildGhost3D(s *scene3, m *Map) {
	bm, id, ok := g.buildGhost()
	if bm == nil || g.W.Player.Map != m {
		return
	}
	w := g.W
	if isPrefabEntry(id) {
		ms := ghostBuildingMesh(m, prefabOf(id), bm.cx, bm.cy)
		s.r.Cull = false
		for _, t := range ms.tris {
			s.r.Tri(&s.cam, t.a, t.b, t.c, ghostTex(t.tex, ok), e.ModeBlend)
		}
		s.r.Cull = true
		return
	}
	// a stand-in object, never added to the world
	o := &Object{Map: m, TX: bm.cx, TY: bm.cy, TW: 1, TH: 1, Bld: -1, PlacedDir: bm.dir}
	o.X = float64(bm.cx*TS) + TS/2
	o.Y = float64((bm.cy + 1) * TS)
	if k := fenceKindFor(id); k != nil || id == IGateKit {
		o.Kind = OFence
		if id == IGateKit {
			o.Kind = OGate
		} else {
			o.Var = k.Var
		}
		idx := fenceIndex(m)
		idx[o.TY*m.W+o.TX] = o
		links := fenceLinks(m, idx, o)
		var ms *mesh3
		if o.Kind == OGate {
			ms = buildGate(m, o, links, false)
		} else {
			ms = buildFence(m, o, links, false, false)
		}
		s.r.Cull = false
		for _, t := range ms.tris {
			s.r.Tri(&s.cam, t.a, t.b, t.c, ghostTex(t.tex, ok), e.ModeBlend)
		}
		s.r.Cull = true
		return
	}
	// anything else: its picture, see-through
	_ = w
	tmp := ghostArt(id)
	if tmp == nil {
		return
	}
	img := ghostTex(tmp.Frames[0], ok)
	sx, sy, _ := s.cam.Project(o.X, m.GroundY(o.X, o.Y), o.Y)
	d := s.cam.Depth(o.X, m.GroundY(o.X, o.Y), o.Y)
	s.r.Sprite(img, sx-float64(tmp.OX), sy-float64(tmp.OY), d*0.98, e.SpriteOpt{Upright: &s.cam, BaseRow: tmp.OY})
}

var ghostArtCache = map[ItemID]*Art{}

// ghostArt: what a piece looks like, painted without touching the world.
func ghostArt(id ItemID) *Art {
	if a := ghostArtCache[id]; a != nil {
		return a
	}
	var a *Art
	switch id {
	case ITrough:
		a = nativeArt(8, 9, paintTroughN(false, false)) // as they'll stand (yardart.go)
	case IHutch:
		a = nativeArt(8, 17, paintHutchN()) // as it'll stand (furniture2.go)
	case IMewsKit:
		a = nativeArt(12, 32, paintMewsN())
	case IParkSign:
		a = nativeArt(5, 15, paintParkSignN())
	case IFeedBin:
		a = nativeArt(6, 10, paintFeedBinN())
	case ITrainingPost:
		a = nativeArt(5, 17, paintTrainingPostN())
	default:
		ic := Items[id].Icon
		if ic == nil {
			return nil
		}
		big := e.NewImage(ic.W*2, ic.H*2)
		for y := 0; y < big.H; y++ {
			for x := 0; x < big.W; x++ {
				big.Pix[y*big.W+x] = ic.Pix[(y/2)*ic.W+x/2]
			}
		}
		a = single(big, big.W/2, big.H-1)
	}
	ghostArtCache[id] = a
	return a
}

func clampI(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// buildButton: the Build button by the hotbar.
func buildButtonRect() (int, int, int, int) {
	const sw, gap = 24, 2
	hx := ScreenW/2 - (10*(sw+gap)+2*28+8)/2
	return hx - 30, ScreenH - 30, 24, 24
}

func (g *Game) drawBuildButton(fb *Img) {
	x, y, bw, bh := buildButtonRect()
	fb.BlendRect(x, y, bw, bh, 0xd0201820)
	fb.RectLine(x, y, bw, bh, e.WithAlpha(0x8a7050, 230))
	// a hammer
	fb.FillRect(x+11, y+8, 2, 11, e.Hex(0x9a6a3a))
	fb.FillRect(x+7, y+5, 10, 4, e.Hex(0x8a8a96))
	fb.FillRect(x+7, y+5, 10, 1, e.Hex(0xc0c0cc))
	fb.TextShadow(x+2, y+1, "K", e.Hex(0xd8c8a8), e.Hex(0x140e14), 1)
}
