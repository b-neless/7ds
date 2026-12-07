package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Building plans. A small building isn't an item you set down: you mark
// out a plan on the ground in build mode (a cottage, a cabin, a shed, a
// workshop, a stable, an animal shelter, a watch hut, a market stall), and
// it's a building site from then on. Every timber, stone and sheaf of
// thatch it needs has to be brought to it, and every hour of work done on
// it by you or by builders you hire, who come by day, work a shift, go
// home and want paying. The site shows how far it's got: stakes and string,
// then the stone footing, then the timber frame rising, then the rafters;
// finished, it's a real building of yours, with its door, windows, roof
// and inside, to furnish and alter. There are no castles to set down:
// nothing bigger than a workshop is on offer, and nothing goes up without
// its materials and its hours.

type prefabDef struct {
	Key, Name string
	Desc      string
	W, H      int
	Kind      BKind
	Door      int // across the front
	Windows   []int
	BackWin   []int
	Style     BStyle
	Needs     map[ItemID]int
	Hours     float64
	Stall     bool // a market stall: an open stall, not a building
	Fit       string
	Inv       int // someone's own plan (inventions.go)
}

var prefabs = []prefabDef{
	{Key: "cottage", Name: "One-room cottage", Desc: "Plastered walls, a thatched roof, a hearth and a window either side of the door.", W: 6, H: 6, Kind: BHouse, Door: 2, Windows: []int{4}, BackWin: []int{1},
		Style: BStyle{Wall: 0, WallC: 0xeee2c8, TrimC: 0x5a3a24, Roof: 1, RoofC: 0xc8a050, Facade: 2, Chimney: 1, Shutters: 0x5a8a5a, InnerC: 0xeee0c8},
		Needs: map[ItemID]int{IWood: 30, IStone: 16, IWheat: 12}, Hours: 40, Fit: "bed"},
	{Key: "cabin", Name: "Small wooden cabin", Desc: "Squared logs and a shingle roof: warm, plain, quick to raise.", W: 6, H: 6, Kind: BCabin, Door: 2, Windows: []int{4}, BackWin: []int{2},
		Style: BStyle{Wall: 2, WallC: 0x8a5a32, Roof: 0, RoofC: 0x5a4a3a, Facade: 2, Chimney: 4, InnerC: 0x9a6a3a, Inner: 1},
		Needs: map[ItemID]int{IWood: 40, IStone: 6}, Hours: 34, Fit: "bed"},
	{Key: "shed", Name: "Storage shed", Desc: "Four boarded walls and a roof to keep things dry.", W: 5, H: 5, Kind: BHouse, Door: 2, Windows: nil, BackWin: nil,
		Style: BStyle{Wall: 2, WallC: 0x7a5a3a, Roof: 0, RoofC: 0x4a3e34, Facade: 2, Chimney: -1, InnerC: 0x8a6a4a, Inner: 1},
		Needs: map[ItemID]int{IWood: 18}, Hours: 16, Fit: "chest"},
	{Key: "workshop", Name: "Simple workshop", Desc: "A timber workshop with a stone footing and a proper workbench inside.", W: 7, H: 6, Kind: BCabin, Door: 3, Windows: []int{1, 5}, BackWin: nil,
		Style: BStyle{Wall: 2, WallC: 0x9a6a3a, Roof: 0, RoofC: 0x6a4a3a, Facade: 2, Chimney: -1, InnerC: 0xa87a4a, Inner: 1},
		Needs: map[ItemID]int{IWood: 28, IStone: 12, IIronIngot: 2}, Hours: 36, Fit: "workbench"},
	{Key: "stable", Name: "Basic stable", Desc: "Boarded stalls under a thatch, with hay and a manger.", W: 7, H: 5, Kind: BCabin, Door: 3, Windows: []int{1, 5}, BackWin: nil,
		Style: BStyle{Wall: 2, WallC: 0x8a6a42, Roof: 1, RoofC: 0xb89048, Facade: 2, Chimney: -1, InnerC: 0x9a7a4a, Inner: 1},
		Needs: map[ItemID]int{IWood: 30, IWheat: 10}, Hours: 30, Fit: "hay"},
	{Key: "shelter", Name: "Small animal shelter", Desc: "A low hut of boards and thatch for animals to get out of the weather.", W: 5, H: 5, Kind: BCabin, Door: 2, Windows: nil, BackWin: nil,
		Style: BStyle{Wall: 2, WallC: 0x8a6a48, Roof: 1, RoofC: 0xb08a48, Facade: 2, Chimney: -1, InnerC: 0x9a7a52, Inner: 1},
		Needs: map[ItemID]int{IWood: 14, IWheat: 6}, Hours: 14, Fit: "hay"},
	{Key: "watch", Name: "Small watch hut", Desc: "A stone hut with a hearth for someone keeping watch on a road.", W: 5, H: 5, Kind: BHouse, Door: 2, Windows: []int{1}, BackWin: nil,
		Style: BStyle{Wall: 1, WallC: 0x9a9088, Roof: 0, RoofC: 0x5a5048, Facade: 2, Chimney: 3, InnerC: 0xb0a898},
		Needs: map[ItemID]int{IStone: 20, IWood: 8}, Hours: 20, Fit: "stool"},
	{Key: "stall", Name: "Basic market stall", Desc: "A trestle counter under a fleece awning.", W: 2, H: 1, Stall: true,
		Needs: map[ItemID]int{IWood: 8, IFleece: 2}, Hours: 6},
}

func prefabByKey(k string) *prefabDef {
	for i := range prefabs {
		if prefabs[i].Key == k {
			return &prefabs[i]
		}
	}
	return nil
}

// prefab build entries are coded as negative ids in build mode
func prefabEntry(i int) ItemID      { return ItemID(-1 - i) }
func isPrefabEntry(id ItemID) bool  { return id < 0 }
func prefabOf(id ItemID) *prefabDef { return &prefabs[int(-1-id)] }

// Project: a building site.
type Project struct {
	ID      int
	Key     string
	TX, TY  int // top-left of the footprint
	Owner   int
	Begun   int
	Have    map[ItemID]int     // brought to the site
	Used    map[ItemID]float64 // gone into the building
	Hours   float64            // work done
	Purse   int                // coins left at the site for the builders
	Builder *Hire              `json:",omitempty"`
	Log     []string
	Done    bool `json:",omitempty"`
	site    *Object
}

// Hire: a builder taken on for a site.
type Hire struct {
	Who   int
	Wage  int
	Since int
	Owed  int // days unpaid
	Shift int // the day of their last shift
	Hours float64
}

const builderWage = 4

// Raised: a building that went up during the story, to be raised again
// when the world is loaded.
type Raised struct {
	Key    string
	Name   string
	TX, TY int
	Owner  int
	Day    int
	Seed   uint32
}

func (pj *Project) def() *prefabDef { return prefabByKey(pj.Key) }

func (pj *Project) note(w *World, s string) {
	pj.Log = append(pj.Log, fmt.Sprintf("Day %d: %s", w.Day(), s))
	if len(pj.Log) > 12 {
		pj.Log = pj.Log[len(pj.Log)-12:]
	}
}

// stage: how far it has got.
func (pj *Project) stage() int {
	f := pj.Hours / pj.def().Hours
	switch {
	case f <= 0:
		return 0 // stakes and string
	case f < 0.3:
		return 1 // the footing
	case f < 0.7:
		return 2 // the frame and walls rising
	case f < 1:
		return 3 // the roof
	}
	return 4
}

var stageNames = []string{"marked out", "the footing going in", "the walls going up", "the roof going on", "finished"}

// wanting: what must still be brought for the next hour's work ("" when
// there's enough).
func (pj *Project) wanting() map[ItemID]int {
	d := pj.def()
	out := map[ItemID]int{}
	for id, n := range d.Needs {
		per := float64(n) / d.Hours
		if float64(pj.Have[id])-pj.Used[id] < per-1e-9 {
			out[id] = int(math.Ceil(per - (float64(pj.Have[id]) - pj.Used[id])))
		}
	}
	return out
}

// stillNeeded: everything not yet brought.
func (pj *Project) stillNeeded() map[ItemID]int {
	out := map[ItemID]int{}
	for id, n := range pj.def().Needs {
		if pj.Have[id] < n {
			out[id] = n - pj.Have[id]
		}
	}
	return out
}

func itemList(m map[ItemID]int) string {
	var parts []string
	for _, id := range sortedItems(m) {
		parts = append(parts, fmt.Sprintf("%d %s", m[id], lower(Items[id].Name)))
	}
	return strings.Join(parts, ", ")
}

// work: hours of building, as far as the materials go. Returns the hours
// actually worked.
func (w *World) work(pj *Project, hours float64, who string) float64 {
	d := pj.def()
	done := 0.0
	for done < hours-1e-9 && pj.Hours < d.Hours {
		step := math.Min(0.25, math.Min(hours-done, d.Hours-pj.Hours))
		ok := true
		for id, n := range d.Needs {
			if float64(pj.Have[id])-pj.Used[id] < float64(n)/d.Hours*step-1e-9 {
				ok = false
			}
		}
		if !ok {
			break
		}
		for id, n := range d.Needs {
			pj.Used[id] += float64(n) / d.Hours * step
		}
		before := pj.stage()
		pj.Hours += step
		done += step
		if s := pj.stage(); s != before && s < 4 {
			pj.note(w, fmt.Sprintf("%s: %s", who, stageNames[s]))
		}
	}
	w.refreshSite(pj)
	if pj.Hours >= d.Hours-1e-9 && !pj.Done {
		w.finishProject(pj)
	}
	return done
}

// --------------------------------------------------------------------------
// Marking out

// planCheck: whether a plan's footprint can go with its top-left at x,y.
func (w *World) planCheck(a *Actor, d *prefabDef, m *Map, x, y int) (bool, string) {
	if m != w.Over || m.Indoor {
		return false, "Buildings go up outdoors."
	}
	ptx, pty := a.TileXY()
	if math.Max(math.Abs(float64(x-ptx)), math.Abs(float64(y-pty))) > buildReach+2 {
		return false, "Too far: come closer."
	}
	for yy := y; yy < y+d.H+1; yy++ { // and a row in front to reach the door
		for xx := x - boolI(!d.Stall); xx < x+d.W+boolI(!d.Stall); xx++ {
			front := yy == y+d.H || xx < x || xx >= x+d.W
			if !m.In(xx, yy) {
				return false, "Off the edge of the world."
			}
			t := m.At(xx, yy)
			switch {
			case t.IsWater():
				return false, "Not on water."
			case !front && (t == TCobble || t == TDirt || t == TBridge):
				return false, "That's the road: it would block the way."
			case t == TFarm:
				return false, "That's tilled field."
			case !m.Walkable(xx, yy) || t == TRock || t == TCliff || m.BldAt(xx, yy) >= 0:
				if front {
					return false, "The door would open onto something in the way."
				}
				return false, "The ground there won't take a building."
			}
			if b := w.othersLand(a, m, xx, yy); b != nil {
				return false, "That's by " + b.Display() + ": not your land."
			}
			if o := w.objAtTile(m, xx, yy); o != nil && o.Kind != OFlowers && o.Kind != OGrass {
				return false, "In the way: " + w.objLabel(o) + "."
			}
			if pj := w.projectAt(xx, yy); pj != nil {
				return false, "That's another building site."
			}
			if !front && !d.Stall {
				if why := w.buildLeave(xx, yy); why != "" {
					return false, why
				}
			}
		}
	}
	return true, ""
}

func boolI(b bool) int {
	if b {
		return 1
	}
	return 0
}

// projectAt: the site whose footprint covers a tile.
func (w *World) projectAt(tx, ty int) *Project {
	for _, pj := range w.Projects {
		d := pj.def()
		if !pj.Done && tx >= pj.TX && tx < pj.TX+d.W && ty >= pj.TY && ty < pj.TY+d.H {
			return pj
		}
	}
	return nil
}

// MarkOut: a plan pegged out on the ground. It costs nothing to mark out;
// it's a site from now on.
func (w *World) MarkOut(a *Actor, d *prefabDef, x, y int) string {
	if ok, why := w.planCheck(a, d, a.Map, x, y); !ok {
		return why
	}
	for _, o := range append([]*Object(nil), a.Map.Objects...) {
		if (o.Kind == OFlowers || o.Kind == OGrass) && o.TX >= x && o.TX < x+d.W && o.TY >= y && o.TY < y+d.H {
			w.RemoveObject(o)
		}
	}
	w.NextProject++
	pj := &Project{ID: w.NextProject, Key: d.Key, TX: x, TY: y, Owner: a.ID, Begun: w.Day(), Have: map[ItemID]int{}, Used: map[ItemID]float64{}}
	pj.note(w, "marked out by "+a.Name)
	w.Projects = append(w.Projects, pj)
	w.placeSite(pj)
	w.Sound("hammer", a)
	return fmt.Sprintf("You peg out the %s with stakes and string. It needs %s and %.0f hours' work: bring the materials to the site board, and work on it or hire a builder there.", lower(d.Name), itemList(d.Needs), d.Hours)
}

// placeSite: the site board in front of the plan.
func (w *World) placeSite(pj *Project) {
	if pj.site != nil {
		w.RemoveObject(pj.site)
	}
	d := pj.def()
	sx, sy := pj.TX-1, pj.TY+d.H
	if d.Stall {
		sx = pj.TX + d.W
	}
	o := &Object{Kind: OSite, Map: w.Over, TX: sx, TY: sy, Bld: -1}
	o.X, o.Y = float64(sx*TS)+TS/2, float64((sy+1)*TS)
	o.Art = single(PaintSiteBoard(), 8, 27)
	o.Name = "Building site"
	o.site = pj.ID
	w.AddObject(o)
	pj.site = o
}

func (w *World) projectByID(id int) *Project {
	for _, pj := range w.Projects {
		if pj.ID == id {
			return pj
		}
	}
	return nil
}

func (w *World) refreshSite(pj *Project) {}

// restoreProjects: site boards back after a load; raised buildings up.
func (w *World) restoreProjects() {
	for _, pj := range w.Projects {
		if !pj.Done {
			pj.site = nil
			w.placeSite(pj)
		}
	}
}

func PaintSiteBoard() *Img {
	m := e.NewImage(16, 28)
	m.FillRect(7, 10, 2, 17, e.Hex(0x6a4a2a))
	m.FillRect(1, 2, 14, 10, e.Hex(0xc8a868))
	m.HLine(3, 12, 5, e.Hex(0x5a4030))
	m.HLine(3, 10, 8, e.Hex(0x5a4030))
	m.Outline(cOutline)
	return m
}

// --------------------------------------------------------------------------
// At the site

// Deliver: what the site still needs, out of your bag.
func (w *World) Deliver(a *Actor, pj *Project) string {
	var gave []string
	for _, id := range sortedItems(pj.stillNeeded()) {
		n := min(pj.stillNeeded()[id], a.Inv.Count(id))
		if n > 0 {
			a.Inv.Take(id, n)
			pj.Have[id] += n
			gave = append(gave, fmt.Sprintf("%d %s", n, lower(Items[id].Name)))
		}
	}
	if len(gave) == 0 {
		if len(pj.stillNeeded()) == 0 {
			return "Everything it needs is here."
		}
		return "You've nothing it needs. Still wanted: " + itemList(pj.stillNeeded()) + "."
	}
	pj.note(w, a.Name+" brought "+strings.Join(gave, ", "))
	left := pj.stillNeeded()
	if len(left) == 0 {
		return "You stack " + strings.Join(gave, ", ") + " by the site. That's everything it needs."
	}
	return "You stack " + strings.Join(gave, ", ") + " by the site. Still wanted: " + itemList(left) + "."
}

// WorkOnSite: an hour's building yourself.
func (g *Game) WorkOnSite(pj *Project) string {
	w := g.W
	a := w.Player
	switch {
	case a.Inv.Count(IHammer) == 0:
		return "You'll want a hammer."
	case a.St < 30:
		return "You're too tired to build."
	case w.IsNight():
		return "Too dark to build."
	}
	if len(pj.wanting()) > 0 {
		return "There's nothing to build with: it wants " + itemList(pj.wanting()) + " first."
	}
	g.SkipTime(w.Clock+60, "You work on the "+lower(pj.def().Name)+"...", func() {
		a.St = math.Max(0, a.St-30)
		h := w.work(pj, 1, a.Name)
		w.Grow(a, "vigor", 0.3, 0)
		if pj.Done {
			return
		}
		left := pj.def().Hours - pj.Hours
		w.Toast(fmt.Sprintf("%.0f of an hour's work done: %s. %.0f hours to go.", h*60/60, stageNames[pj.stage()], left), 0xe0d0a0)
	})
	return "You set to work."
}

// builderCandidate: someone with time and the hands for it.
func (w *World) builderCandidate(pj *Project) *Actor {
	var best *Actor
	bs := -1.0
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || n.Role == RoleChild || n.Age < 16 || n.Age > 65 || n.Role == RoleTraveller {
			continue
		}
		if w.Park != nil && w.Park.Keeper != nil && w.Park.Keeper.Who == a.ID {
			continue
		}
		busy := false
		for _, o := range w.Projects {
			if o.Builder != nil && o.Builder.Who == a.ID && !o.Done {
				busy = true
			}
		}
		if busy {
			continue
		}
		s := n.Tr.Diligent + (1 - math.Min(1, float64(a.Coins)/200))
		switch n.Role {
		case RoleWoodcutter, RoleSmith:
			s += 1 // handy with timber and iron
		case RoleFarmer:
			s += 0.5
		}
		if s > bs {
			best, bs = a, s
		}
	}
	return best
}

// HireBuilder: take someone on, or let them go.
func (w *World) HireBuilder(pj *Project) string {
	if pj.Builder != nil {
		b := w.actorByID(pj.Builder.Who)
		pj.Builder = nil
		if b != nil {
			pj.note(w, b.Name+" let go")
			return firstName(b.Name) + " downs tools, with thanks."
		}
		return "You let the builder go."
	}
	a := w.builderCandidate(pj)
	if a == nil {
		return "Nobody's free to take it on."
	}
	if a.NPC.R(w.Player.ID).Aff < -10 {
		return firstName(a.Name) + " won't work for you."
	}
	pj.Builder = &Hire{Who: a.ID, Wage: builderWage, Since: w.Day()}
	pj.note(w, a.Name+" taken on")
	return fmt.Sprintf("%s takes the work: %d coins a day, paid from what you leave at the site (or your purse). They'll come by in the mornings and work while there's material.", a.Name, builderWage)
}

// PayIntoSite: coins left at the site for the builder.
func (w *World) PayIntoSite(a *Actor, pj *Project, n int) string {
	if a.Coins < n {
		return "You haven't that much."
	}
	a.Coins -= n
	pj.Purse += n
	return fmt.Sprintf("You leave %d coins at the site. %d there now.", n, pj.Purse)
}

// CancelPlan: give it up. What was brought and not yet used comes back;
// what went into it stays in the half-built thing, which is pulled down.
func (w *World) CancelPlan(a *Actor, pj *Project) string {
	var back []string
	for _, id := range sortedItems(pj.Have) {
		n := pj.Have[id] - int(math.Ceil(pj.Used[id]-1e-9))
		if n > 0 {
			a.Inv.Add(id, n)
			back = append(back, fmt.Sprintf("%d %s", n, lower(Items[id].Name)))
		}
	}
	a.Coins += pj.Purse
	pj.Purse = 0
	pj.Builder = nil
	if pj.site != nil {
		w.RemoveObject(pj.site)
	}
	for i, x := range w.Projects {
		if x == pj {
			w.Projects = append(w.Projects[:i], w.Projects[i+1:]...)
			break
		}
	}
	if len(back) == 0 {
		return "You give up the plan and pull up the stakes."
	}
	return "You give up the plan. Back in your bag: " + strings.Join(back, ", ") + "."
}

// --------------------------------------------------------------------------
// Builders

// planBuilderShift: a hired builder's morning at the site.
func (w *World) planBuilderShift(a *Actor) *Activity {
	var pj *Project
	for _, x := range w.Projects {
		if x.Builder != nil && x.Builder.Who == a.ID && !x.Done {
			pj = x
		}
	}
	if pj == nil || pj.Builder.Shift >= w.Day() {
		return nil
	}
	h := w.Hour()
	if h < 8 || h > 12 || w.IsRestDay() || a.NPC.Sick != nil || a.NPC.Injured {
		return nil
	}
	pj.Builder.Shift = w.Day()
	if len(pj.wanting()) > 0 {
		pj.note(w, firstName(a.Name)+" came and found nothing to build with")
		return nil
	}
	d := pj.def()
	sx, sy := tileCenter(pj.TX+d.W/2, pj.TY+d.H)
	owner := "someone"
	if o := w.actorByID(pj.Owner); o != nil {
		owner = firstName(o.Name)
	}
	act := newAct(ActLeisure, "building "+owner+"'s "+lower(d.Name),
		goTo(w.Over, sx, sy), useTick(AnWork, HHammer, 240*w.DayLen/1440, func(w *World, a *Actor, dm float64) {
			if w.amb().Chance(dm * 0.5) {
				w.Sound([]string{"build", "build", "saw"}[w.amb().Intn(3)], a) // the work, heard
			}
		}, func(w *World, a *Actor) bool {
			hours := 4.0
			if extra, how := w.builderMagic(a); extra > 0 {
				hours += extra // a magical builder: stone lifted and set by their power (threads_ai.go)
				pj.note(w, firstName(a.Name)+" "+how)
			}
			got := w.work(pj, hours, a.Name)
			if pj.Builder != nil {
				pj.Builder.Hours += got
			}
			return true
		}))
	act.Interruptible = false
	return act
}

// buildersDay: wages paid from the site's purse or your purse; unpaid
// three days running, a builder stops coming.
func (w *World) buildersDay() {
	for _, pj := range w.Projects {
		b := pj.Builder
		if b == nil || pj.Done {
			continue
		}
		who := w.actorByID(b.Who)
		if who == nil || who.NPC == nil || who.NPC.Dead {
			pj.Builder = nil
			continue
		}
		p := w.Player
		switch {
		case pj.Purse >= b.Wage:
			pj.Purse -= b.Wage
			who.Coins += b.Wage
			b.Owed = 0
		case p.Coins >= b.Wage:
			p.Coins -= b.Wage
			who.Coins += b.Wage
			b.Owed = 0
		default:
			b.Owed++
			if b.Owed >= 3 {
				pj.note(w, who.Name+" stopped coming, unpaid")
				pj.Builder = nil
				who.NPC.R(p.ID).Aff -= 10
				w.Toast(firstName(who.Name)+" has stopped work on your building: three days unpaid.", 0xffa070)
			}
		}
	}
}

// --------------------------------------------------------------------------
// Done

// finishProject: the building stands.
func (w *World) finishProject(pj *Project) {
	pj.Done = true
	d := pj.def()
	owner := w.actorByID(pj.Owner)
	if owner == nil {
		owner = w.Player
	}
	if pj.site != nil {
		w.RemoveObject(pj.site)
		pj.site = nil
	}
	r := &Raised{Key: d.Key, TX: pj.TX, TY: pj.TY, Owner: owner.ID, Day: w.Day(), Seed: uint32(w.Seed) + uint32(pj.ID)*977}
	n := 1
	for _, x := range w.Raised {
		if x.Key == d.Key {
			n++
		}
	}
	r.Name = fmt.Sprintf("%s's %s", firstName(owner.Name), lower(strings.TrimPrefix(strings.TrimPrefix(d.Name, "One-room "), "Small ")))
	if n > 1 {
		r.Name += fmt.Sprintf(" (%d)", n)
	}
	w.Raised = append(w.Raised, r)
	w.raise(r, true)
	pj.note(w, "finished")
	pj.Builder = nil
	w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s finished building %s.", owner.Name, aOrAn(lower(d.Name))), owner.ID)
	w.AddFame(1)
	if owner == w.Player {
		w.Toast(fmt.Sprintf("The %s is finished. It's yours.", lower(d.Name)), 0xffe080)
	}
}

// raise puts a finished building on the map (when it's finished, and again
// on every load, in the order they went up).
func (w *World) raise(r *Raised, fresh bool) *Building {
	d := prefabByKey(r.Key)
	m := w.Over
	if d.Stall {
		o := w.put(m, OStall, r.TX, r.TY, 2, 1, &Art{Frames: []*Img{PaintStall(0x8a6ab0, 1, 0), PaintStall(0x8a6ab0, 1, 1)}, OX: 38, OY: 64})
		o.Name = r.Name
		o.AnimRate = 0.7
		o.raised = true
		o.Var = -1
		if ow := w.actorByID(r.Owner); ow != nil {
			o.Owner = ow
		} else if w.Player != nil && r.Owner == w.Player.ID {
			o.Owner = w.Player
		}
		o.addSpot(0, -40, DirDown, SpKeeper).addSpot(-10, 14, DirUp, SpCustomer).addSpot(14, 14, DirUp, SpCustomer)
		w.refreshStallArt()
		return nil
	}
	st := d.Style
	st.Seed = r.Seed
	b := w.addBuilding(m, r.Name, d.Kind, r.TX, r.TY, d.W, d.H, []int{d.Door}, d.Windows, d.BackWin, st)
	b.Owner = w.actorByID(r.Owner)
	if b.Owner == nil && r.Owner == w.Player.ID {
		b.Owner = w.Player
	}
	b.raised = true
	// what goes in it
	ix, iy := r.TX+1, r.TY+2
	switch d.Fit {
	case "bed":
		w.bed(m, ix, iy, false, 0x8a6a4a)
	case "workbench":
		o := w.put(m, OWorkbench, ix, iy, 2, 1, nativeArt(15, 20, PaintWorkbench()))
		o.Name = "Workbench"
		o.useBelow()
	case "chest":
		w.container(m, OChest, ix, iy, PaintChest(), map[ItemID]int{})
	case "hay":
		w.put(m, OHay, ix, iy, 1, 1, single(PaintHay(), 16, 23))
	case "stool":
		o := w.put(m, OStool, ix, iy, 0, 0, single(PaintStool(), 9, 22))
		o.addSpot(0, 0, DirDown, SpSit)
	}
	if fresh {
		BakeGround(m)
	}
	return b
}

// restoreRaised: the buildings put up during the story, back up after a
// load, before anyone's ownership is restored.
func (w *World) restoreRaised() {
	for _, r := range w.Raised {
		w.raise(r, false)
	}
}

// --------------------------------------------------------------------------
// The site menu

type SiteMenu struct {
	pj  *Project
	l   list
	msg string
}

func (m *SiteMenu) Name() string { return "site" }

func (m *SiteMenu) Update(g *Game) bool {
	w := g.W
	pj := m.pj
	opts := []string{"Bring materials", "Work on it for an hour", "", "Leave 10 coins for the builder", "Give up the plan", "Leave"}
	if pj.Builder != nil {
		opts[2] = "Let the builder go"
	} else {
		opts[2] = "Hire a builder (" + itoa(builderWage) + " coins a day)"
	}
	m.l.items = opts
	m.l.x, m.l.y, m.l.w = 70, 200, 220
	switch m.l.update(g) {
	case -2, 5:
		return true
	case 0:
		m.msg = w.Deliver(w.Player, pj)
	case 1:
		m.msg = g.WorkOnSite(pj)
		if g.skipTo > 0 {
			return true
		}
	case 2:
		m.msg = w.HireBuilder(pj)
	case 3:
		m.msg = w.PayIntoSite(w.Player, pj, 10)
	case 4:
		m.msg = w.CancelPlan(w.Player, pj)
		w.Toast(m.msg, 0xe0d0a0)
		return true
	}
	return pj.Done
}

func (m *SiteMenu) Draw(g *Game, fb *Img) {
	w := g.W
	pj := m.pj
	d := pj.def()
	panel(fb, 60, 40, 420, 270)
	header(fb, 76, 46, d.Name)
	y := 72
	line := func(s string, c uint32) {
		for _, l := range e.Wrap(s, 390) {
			fb.Text(76, y, l, c, 1)
			y += 10
		}
	}
	line(d.Desc, uiInk2)
	line(fmt.Sprintf("Begun day %d. Now: %s. %.0f of %.0f hours' work done.", pj.Begun, stageNames[pj.stage()], pj.Hours, d.Hours), uiInk)
	// a progress bar
	fb.FillRect(76, y+2, 200, 5, e.Hex(0x3a3024))
	fb.FillRect(76, y+2, int(200*pj.Hours/d.Hours), 5, e.Hex(0xe0b050))
	y += 12
	var have []string
	for _, id := range sortedItems(d.Needs) {
		have = append(have, fmt.Sprintf("%s %d/%d", lower(Items[id].Name), pj.Have[id], d.Needs[id]))
	}
	line("Brought: "+strings.Join(have, ", ")+".", uiInk)
	if wn := pj.wanting(); len(wn) > 0 {
		line("Work has stopped for want of "+itemList(wn)+".", e.Hex(0xff9a7a))
	}
	if b := pj.Builder; b != nil {
		if who := w.actorByID(b.Who); who != nil {
			line(fmt.Sprintf("Builder: %s, since day %d, %.0f hours so far. %d coins left here.", who.Name, b.Since, b.Hours, pj.Purse), uiInk)
		}
	} else {
		line(fmt.Sprintf("No builder. %d coins left here.", pj.Purse), uiInk2)
	}
	m.l.draw(fb, uiInk)
	if m.msg != "" {
		y = 268
		for _, l := range e.Wrap(m.msg, 390) {
			fb.Text(76, y, l, uiSel, 1)
			y += 10
		}
	}
	_ = sort.Ints
}

// --------------------------------------------------------------------------
// The site as it stands, in the scene: stakes and string, the stone footing,
// the frame and boarding rising, the rafters.

func (g *Game) drawSites3D(s *scene3, m *Map) {
	w := g.W
	if m != w.Over {
		return
	}
	for _, pj := range w.Projects {
		if pj.Done {
			continue
		}
		ms := siteMesh(m, pj)
		s.r.Cull = false
		s.draw(ms, 0, 0, 0)
		s.r.Cull = true
	}
}

func siteMesh(m *Map, pj *Project) *mesh3 {
	ms := &mesh3{}
	d := pj.def()
	x0, z0 := float64(pj.TX*TS)+4, float64(pj.TY*TS)+4
	x1, z1 := float64((pj.TX+d.W)*TS)-4, float64((pj.TY+d.H)*TS)-4
	gy := m.GroundY((x0+x1)/2, (z0+z1)/2)
	wd, pt := fenceWoodTex(false), fencePostTex(false)
	st := stoneWallTex()
	f := pj.Hours / d.Hours
	// stakes at the corners, string between
	for _, c := range [][2]float64{{x0, z0}, {x1, z0}, {x0, z1}, {x1, z1}} {
		post(ms, c[0], c[1], 1.2, gy, 5*kV, pt, fenceEndTex(), 1)
	}
	if f <= 0 {
		str := cachedTex("string", func() *Img {
			t := e.NewImage(2, 2)
			t.FillRect(0, 0, 2, 2, e.Hex(0xe8e0c8))
			return t
		})
		beamX(ms, x0, x1, z0, 0.3, gy+4*kV, gy+4*kV, 0.4*kV, str, str, 1)
		beamX(ms, x0, x1, z1, 0.3, gy+4*kV, gy+4*kV, 0.4*kV, str, str, 1)
		beamZ(ms, z0, z1, x0, 0.3, gy+4*kV, gy+4*kV, 0.4*kV, str, str, 1)
		beamZ(ms, z0, z1, x1, 0.3, gy+4*kV, gy+4*kV, 0.4*kV, str, str, 1)
		return ms
	}
	// the footing, laid course by course
	fh := 3 * kV * math.Min(1, f/0.3)
	beamX(ms, x0, x1, z0, 3, gy-2, gy-2, fh+2, st, st, 1)
	beamX(ms, x0, x1, z1, 3, gy-2, gy-2, fh+2, st, st, 1)
	beamZ(ms, z0, z1, x0, 3, gy-2, gy-2, fh+2, st, st, 1)
	beamZ(ms, z0, z1, x1, 3, gy-2, gy-2, fh+2, st, st, 1)
	if f < 0.3 {
		return ms
	}
	// the frame: corner posts and studs, boarding rising with the work
	top := gy + fh + 24*kV
	wf := math.Min(1, (f-0.3)/0.4)
	for x := x0; x <= x1+0.1; x += TS * 1.5 {
		post(ms, x, z0, 1.8, gy+fh, top-gy-fh, pt, wd, 1)
		post(ms, x, z1, 1.8, gy+fh, top-gy-fh, pt, wd, 1)
	}
	for z := z0; z <= z1+0.1; z += TS * 1.5 {
		post(ms, x0, z, 1.8, gy+fh, top-gy-fh, pt, wd, 1)
		post(ms, x1, z, 1.8, gy+fh, top-gy-fh, pt, wd, 1)
	}
	bd := boardTex(false)
	bh := (top - gy - fh) * wf
	if bh > 0 {
		beamX(ms, x0, x1, z0, 1.4, gy+fh, gy+fh, bh, bd, wd, 1)
		beamX(ms, x0, x1, z1, 1.4, gy+fh, gy+fh, bh, bd, wd, 1)
		beamZ(ms, z0, z1, x0, 1.4, gy+fh, gy+fh, bh, bd, wd, 1)
		beamZ(ms, z0, z1, x1, 1.4, gy+fh, gy+fh, bh, bd, wd, 1)
	}
	if f < 0.7 {
		return ms
	}
	// the wall plates and the rafters
	beamX(ms, x0, x1, z0, 2, top, top, 2*kV, wd, wd, 1)
	beamX(ms, x0, x1, z1, 2, top, top, 2*kV, wd, wd, 1)
	rf := math.Min(1, (f-0.7)/0.3)
	ridge := top + 14*kV
	zm := (z0 + z1) / 2
	for x := x0; x <= x1+0.1; x += TS * 0.75 {
		if (x-x0)/(x1-x0) > rf+0.01 {
			break
		}
		rafter(ms, x, z0, top, zm, ridge, wd)
		rafter(ms, x, z1, top, zm, ridge, wd)
	}
	beamX(ms, x0, x0+(x1-x0)*rf, zm, 1.6, ridge, ridge, 1.6*kV, wd, wd, 1)
	return ms
}

// rafter: a sloping timber from the wall plate up to the ridge.
func rafter(ms *mesh3, x, za, ya, zb, yb float64, tex *Img) {
	n := 5
	for i := 0; i < n; i++ {
		z0 := za + (zb-za)*float64(i)/float64(n)
		z1 := za + (zb-za)*float64(i+1)/float64(n)
		y0 := ya + (yb-ya)*float64(i)/float64(n)
		y1 := ya + (yb-ya)*float64(i+1)/float64(n)
		if z1 < z0 {
			z0, z1 = z1, z0
			y0, y1 = y1, y0
		}
		beamZ(ms, z0, z1, x, 1.2, y0, y1, 1.6*kV, tex, tex, 0.95)
	}
}

// ghostBuildingMesh: the whole proposed building, walls and roof, for the
// see-through preview before a plan is marked out.
func ghostBuildingMesh(m *Map, d *prefabDef, tx, ty int) *mesh3 {
	ms := &mesh3{}
	x0, z0 := float64(tx*TS), float64(ty*TS)
	x1, z1 := float64((tx+d.W)*TS), float64((ty+d.H)*TS)
	gy := m.GroundY((x0+x1)/2, (z0+z1)/2)
	wall := boardTex(false)
	if d.Style.Wall == 0 {
		wall = paleTex()
	} else if d.Style.Wall == 1 {
		wall = stoneWallTex()
	}
	if d.Stall {
		box3m(ms, x0+2, gy, z0+8, x1-2, gy+10*kV, z1-4, fenceWoodTex(false), wall, 1)
		return ms
	}
	top := gy + 26*kV
	box3m(ms, x0+2, gy, z0+2, x1-2, top, z1-2, wall, wall, 1)
	ridge := top + 16*kV
	zm := (z0 + z1) / 2
	rt := fenceWoodTex(false)
	k := float32(1)
	ms.quad(vtx(x0, top, z1+4, 0, 0, shSouth*k), vtx(x1, top, z1+4, 16, 0, shSouth*k), vtx(x1, ridge, zm, 16, 8, shTop*k), vtx(x0, ridge, zm, 0, 8, shTop*k), rt, e.ModeOpaque)
	ms.quad(vtx(x0, ridge, zm, 0, 0, 0.7), vtx(x1, ridge, zm, 16, 0, 0.7), vtx(x1, top, z0-4, 16, 8, 0.7), vtx(x0, top, z0-4, 0, 8, 0.7), rt, e.ModeOpaque)
	ms.tri(vtx(x1, top, z1+4, 0, 0, shEast), vtx(x1, top, z0-4, 8, 0, shEast), vtx(x1, ridge, zm, 4, 8, shEast), wall, e.ModeOpaque)
	ms.tri(vtx(x0, top, z0-4, 0, 0, shWest), vtx(x0, top, z1+4, 8, 0, shWest), vtx(x0, ridge, zm, 4, 8, shWest), wall, e.ModeOpaque)
	return ms
}
