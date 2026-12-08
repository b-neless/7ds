package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Expeditions into the parts of the realm nobody in the valley has mapped.
//
// The map at the Archive is dark wherever no one has been or heard of; the
// expedition planner (ask Mira) offers the uncharted regions and the
// places the old histories speak of. An expedition is a company with real
// work for everyone: warriors and adventurers to see off beasts and
// bandits, a guide to keep it from losing days, a cartographer to chart
// the land (and leave the Archive a map), a researcher to understand what
// it finds, a physician for the hurt and the sick, a cook to make the food
// go further, an interpreter for strangers' tongues, labourers to build
// the camp, an animal handler to keep the pack animals alive, a merchant
// to trade with whoever is found.
//
// It needs real provisions: food and water for every member for every day
// (water can be found by lakes, rivers and marshes), tents, tools, and
// medicine, pack animals to carry it, wages paid before setting out, and
// a map or a guide to go far. Carrier pigeons bring letters home. The
// planner won't let a small, ill-found company set out for a long road.
//
// At its goal it raises a base camp that grows as the labourers work on
// it (shelters, a store, a pen, a workshop) and stays for the next
// company; a camp with people who choose to stay can become a founding.
// What it finds is real: unmapped land, settlements nobody in the valley
// knew of, the beasts of that country, the ruins and relics the histories
// tell of (and the forgotten knowledge in their inscriptions), the
// mountains and lakes, the places where the weave runs strange.
//
// Afterwards, members' lives go on: most come home, some settle in a town
// they came to love, some stay at the camp, some join a company of
// adventurers.

var expRoles = []string{"warrior", "adventurer", "guide", "cartographer", "researcher", "physician", "cook", "interpreter", "labourer", "animal handler", "merchant"}

var expWage = map[string]int{"warrior": 3, "adventurer": 3, "guide": 3, "cartographer": 4, "researcher": 4, "physician": 4, "cook": 2, "interpreter": 4, "labourer": 2, "animal handler": 2, "merchant": 2}

type ExpMember struct {
	ID    int
	Name  string
	Role  string
	Hurt  int    `json:",omitempty"` // days hurt
	Dead  bool   `json:",omitempty"`
	Fate  string `json:",omitempty"`
	Stays string `json:",omitempty"` // where they chose to stay
	Lost  bool   `json:",omitempty"` // lost sight of, not seen to die (missing.go)
}

type Expedition struct {
	ID         int
	Name       string
	Target     string
	TX, TY     int
	From       string // the place it set out from
	FX, FY     int
	Leader     string
	Player     bool `json:",omitempty"` // the player organised it
	Along      bool `json:",omitempty"` // the player went with it
	Members    []*ExpMember
	Food       float64 // person-days
	Water      float64
	Tents      int
	Tools      int
	Medicine   int
	Pack       int // pack animals
	Pigeons    int
	Map        bool // the Archive's map
	State      int  // 0 planning, 1 outbound, 2 at camp, 3 returning, 4 home, 5 lost
	Travelled  float64
	Days       int // the road's length, in days
	CampDays   int // days planned at the camp
	AtCamp     int
	Day        int
	Began      int
	Camp       string `json:",omitempty"`
	Log        []string
	Finds      []string `json:",omitempty"`
	LastLetter int      `json:",omitempty"`
}

type Camp struct {
	Name     string
	X, Y     int
	Built    []string // what's been raised there
	Work     float64  // towards the next
	Uses     int
	Keepers  []string `json:",omitempty"` // who stayed to keep it
	Founding bool     `json:",omitempty"` // it's becoming a settlement
	Day      int
}

var campBuilds = []string{"shelters", "a store", "a pen for the animals", "a workshop"}

type Site struct {
	Kind  string // ruin, formation, phenomenon, relic-ground
	Name  string
	Text  string // what a researcher makes of it
	Topic string // what the histories call it
	X, Y  int
	Found bool `json:",omitempty"`
}

type Discovery struct {
	Kind  string
	Name  string
	Text  string
	Where string
	Day   int
	By    string
}

// realmFauna: the beasts of each country (the valley's own are in its
// ecology; these live beyond it).
var realmFauna = map[uint8][]string{
	RBCoast: {"grey seals hauled out on the skerries", "shore-pipers in their thousands"}, RBPlains: {"plains bustards", "herds of red deer"},
	RBForest: {"wild boar", "pine martens"}, RBPine: {"grey lynx", "capercaillie"}, RBHills: {"crag goats", "golden eagles"},
	RBMountain: {"snow-pards", "crag goats"}, RBSnow: {"white bears", "snow hares"}, RBTundra: {"herds of reindeer", "arctic foxes"},
	RBDesert: {"glass-scaled sand adders", "long-eared desert foxes"}, RBSavanna: {"striped grassbuck", "maned hunting cats"},
	RBMarsh: {"reed-cranes", "giant marsh eels"}, RBJungle: {"lantern-tailed tree-runners", "great green parrots"},
	RBAshland: {"ember beetles that live in the warm ash"}, RBHollow: {"weave-moths that fly where the threads are thin"},
}

// ---------------------------------------------------------------------------
// The charted realm

func (r *Realm) charted(x, y int) bool {
	if len(r.Charted) != r.W*r.H || x < 0 || y < 0 || x >= r.W || y >= r.H {
		return true
	}
	return r.Charted[y*r.W+x] != 0
}

func (r *Realm) chart(cx, cy, rad int) int {
	if len(r.Charted) != r.W*r.H {
		r.Charted = make([]uint8, r.W*r.H)
	}
	n := 0
	for y := cy - rad; y <= cy+rad; y++ {
		for x := cx - rad; x <= cx+rad; x++ {
			if x < 0 || y < 0 || x >= r.W || y >= r.H || (x-cx)*(x-cx)+(y-cy)*(y-cy) > rad*rad {
				continue
			}
			if r.Charted[y*r.W+x] == 0 {
				r.Charted[y*r.W+x] = 1
				n++
			}
		}
	}
	return n
}

// chartKnown: what the valley knows of: round home, and round every place
// it has heard of.
func (w *World) chartKnown() {
	r := w.Realm
	if r == nil {
		return
	}
	if len(r.Charted) != r.W*r.H {
		r.Charted = make([]uint8, r.W*r.H)
		if h := r.Home(); h != nil {
			r.chart(h.X, h.Y, 9)
		}
	}
	for _, s := range r.Settlements {
		if s.Known && !s.Abandoned {
			rad := map[string]int{"hamlet": 1, "village": 1, "town": 2, "city": 3}[s.Kind]
			r.chart(s.X, s.Y, rad)
		}
	}
}

// sites: the places the histories speak of, set on the map once.
func (w *World) sites() []*Site {
	r := w.Realm
	if len(r.Sites) > 0 {
		return r.Sites
	}
	centre := func(b uint8) (int, int, bool) {
		sx, sy, n := 0, 0, 0
		for y := 0; y < r.H; y++ {
			for x := 0; x < r.W; x++ {
				if r.at(x, y) == b {
					sx += x
					sy += y
					n++
				}
			}
		}
		if n == 0 {
			return 0, 0, false
		}
		return sx / n, sy / n, true
	}
	if x, y, ok := centre(RBHollow); ok {
		r.Sites = append(r.Sites, &Site{Kind: "phenomenon", Name: "the heart of the Hollowed land", Topic: "Hollowing", X: x, Y: y,
			Text: "Here the weave runs thin: stones hang a finger's breadth off the ground, colours bleed, and the violet blight the histories call the Hollowing has its root."})
	}
	if x, y, ok := centre(RBAshland); ok {
		r.Sites = append(r.Sites, &Site{Kind: "formation", Name: "the ash-cone", Topic: "Burning", X: x, Y: y,
			Text: "A mountain of grey ash and black glass, still warm underfoot. The old accounts put the worst of the Burning of the Weave here."})
	}
	if x, y, ok := centre(RBLake); ok {
		r.Sites = append(r.Sites, &Site{Kind: "formation", Name: "the great lake", X: x, Y: y,
			Text: "A lake so wide its far shore is lost in haze, fed by a hundred streams."})
	}
	if x, y, ok := centre(RBMountain); ok {
		r.Sites = append(r.Sites, &Site{Kind: "formation", Name: "the high peaks", X: x, Y: y,
			Text: "The roof of the realm: peaks white the year round, where the passes close in the first snow."})
	}
	// Dominion watchtowers along the old roads, between the capitals
	for i := 0; i+1 < len(r.Kingdoms) && i < 3; i++ {
		a, b := r.Kingdoms[i], r.Kingdoms[i+1]
		x, y := (a.CX+b.CX)/2, (a.CY+b.CY)/2
		if !r.land(x, y) {
			continue
		}
		r.Sites = append(r.Sites, &Site{Kind: "ruin", Name: fmt.Sprintf("a Dominion watchtower between %s and %s", a.Capital, b.Capital), Topic: "Dominion", X: x, Y: y,
			Text: "A ring of burnt stone on a rise by the line of an old road, its doorway carved with the Dominion's script."})
	}
	return r.Sites
}

// ExpTarget: somewhere an expedition could go.
type ExpTarget struct {
	Name   string
	X, Y   int
	Days   int
	Unseen int // uncharted squares round it
}

func compass8(dx, dy int) string {
	a := math.Atan2(float64(dy), float64(dx)) * 180 / math.Pi
	dirs := []string{"east", "south-east", "south", "south-west", "west", "north-west", "north", "north-east"}
	i := int(math.Floor((a+22.5)/45)+8) % 8
	return dirs[i]
}

// expTargets: the uncharted regions, and the places the histories tell of.
func (w *World) expTargets() []ExpTarget {
	r := w.Realm
	w.chartKnown()
	h := r.Home()
	if h == nil {
		return nil
	}
	var out []ExpTarget
	for _, s := range w.sites() {
		if !s.Found {
			out = append(out, ExpTarget{Name: s.Name, X: s.X, Y: s.Y, Days: max(2, r.roadDays(h, &Settlement{X: s.X, Y: s.Y}))})
		}
	}
	// the darkest parts of the map, by region
	type cell struct{ x, y, n int }
	var cells []cell
	for cy := 0; cy < r.H; cy += 12 {
		for cx := 0; cx < r.W; cx += 12 {
			c := cell{cx + 6, cy + 6, 0}
			for y := cy; y < min(r.H, cy+12); y++ {
				for x := cx; x < min(r.W, cx+12); x++ {
					if r.land(x, y) && !r.charted(x, y) {
						c.n++
					}
				}
			}
			if c.n >= 20 && r.land(c.x, c.y) {
				cells = append(cells, c)
			}
		}
	}
	sort.Slice(cells, func(i, j int) bool {
		return cells[i].n > cells[j].n || cells[i].n == cells[j].n && cells[i].x*100+cells[i].y < cells[j].x*100+cells[j].y
	})
	for i, c := range cells {
		if i >= 5 {
			break
		}
		name := fmt.Sprintf("the uncharted %s %s of here", RBiomeNames[r.at(c.x, c.y)], compass8(c.x-h.X, c.y-h.Y))
		out = append(out, ExpTarget{Name: name, X: c.x, Y: c.y, Days: max(2, r.roadDays(h, &Settlement{X: c.x, Y: c.y})), Unseen: c.n})
	}
	return out
}

// ---------------------------------------------------------------------------
// Planning

// expCandidates: villagers who could fill a role, and would.
func (w *World) expCandidates(role string) []*Actor {
	var l []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || a.Kind != KNPC || isChild(a) || n.Role == RoleChild || n.Away != "" || n.Companion || n.Expedition != 0 ||
			n.Sick.bedridden() || n.Injured || w.AgeOf(a) > 70 {
			continue
		}
		fits := false
		switch role {
		case "warrior":
			fits = n.Role == RoleWarden
		case "adventurer":
			fits = n.Tr.Brave > 0.6 && n.Role != RoleWarden
		case "guide":
			fits = n.Role == RoleWoodcutter || n.Role == RoleFisher || n.Tr.Brave > 0.5 && n.Tr.Curious > 0.5
		case "cartographer", "researcher":
			fits = n.Role == RoleScholar || n.Tr.Curious > 0.75 && n.Tr.Diligent > 0.5
		case "physician":
			fits = n.Role == RoleHerbalist || n.Role == RolePriest
		case "cook":
			fits = n.Role == RoleCook || n.Role == RoleBaker || n.Role == RoleInnkeeper
		case "interpreter":
			for _, t := range w.foreignTongues() {
				if w.profOf(a, t) >= 0.5 {
					fits = true
				}
			}
		case "labourer":
			fits = n.Role == RoleFarmer || n.Role == RoleWoodcutter || n.Role == RoleSmith || n.Tr.Diligent > 0.6
		case "animal handler":
			fits = n.Role == RoleFarmer || n.Title == "Stablehand"
		case "merchant":
			fits = n.Role == RoleMerchant
		}
		if fits {
			l = append(l, a)
		}
	}
	sort.Slice(l, func(i, j int) bool { return l[i].ID < l[j].ID })
	return l
}

// willing: whether someone will sign on with the player.
func (w *World) willing(a *Actor) bool {
	r := a.NPC.R(w.Player.ID)
	return r.Aff+r.Respect*0.5+a.NPC.Tr.Brave*20+a.NPC.Tr.Curious*15 > 30
}

// expNeeds: what an expedition must carry.
func (x *Expedition) total() int { return x.Days*2 + x.CampDays }

func (x *Expedition) people(withPlayer bool) int {
	n := 0
	for _, m := range x.Members {
		if !m.Dead && m.Stays == "" {
			n++
		}
	}
	if withPlayer && x.Along {
		n++
	}
	return n
}

func (x *Expedition) has(role string) bool {
	for _, m := range x.Members {
		if m.Role == role && !m.Dead && m.Hurt == 0 {
			return true
		}
	}
	return false
}

func (x *Expedition) count(role string) int {
	n := 0
	for _, m := range x.Members {
		if m.Role == role && !m.Dead && m.Hurt == 0 {
			n++
		}
	}
	return n
}

// wellWatered: country where a company can fill its casks.
func (w *World) wellWatered(x, y int) bool {
	r := w.Realm
	b := r.at(x, y)
	return b == RBLake || b == RBMarsh || b == RBForest || b == RBPine || b == RBJungle ||
		r.near(&Settlement{X: x, Y: y}, 1, func(c uint8) bool { return c == RBLake || c == RBSea })
}

// readiness: what's missing before it can set out (empty: ready).
func (w *World) readiness(x *Expedition) []string {
	var miss []string
	n := x.people(true)
	need := float64(n * x.total())
	if x.has("cook") {
		need *= 0.8
	}
	if x.expGrown() < 4 {
		miss = append(miss, "at least four members")
	}
	if x.Food < need {
		miss = append(miss, fmt.Sprintf("food for %d person-days (have %d)", int(need), int(x.Food)))
	}
	wneed := n * x.total()
	if w.wellWatered(x.TX, x.TY) {
		wneed = n * x.Days // there's water at the goal, and on the way home
	}
	if x.Water < float64(wneed) {
		miss = append(miss, fmt.Sprintf("water for %d person-days (have %d)", wneed, int(x.Water)))
	}
	if x.Tents*3 < n {
		miss = append(miss, fmt.Sprintf("tents for %d (a tent sleeps three)", n))
	}
	if x.Tools == 0 {
		miss = append(miss, "a set of tools and rope")
	}
	if x.Medicine == 0 {
		miss = append(miss, "a medicine chest")
	}
	load := x.Food + x.Water + float64(x.Tents*5+x.Tools*5+x.Medicine*2)
	carry := float64(n*5 + x.Pack*40)
	if load > carry {
		miss = append(miss, fmt.Sprintf("pack animals to carry %d (members carry %d)", int(load), n*5))
	}
	if x.Days > 5 && !x.Map && !x.has("guide") {
		miss = append(miss, "a guide or the Archive's map for so long a road")
	}
	return miss
}

// ---------------------------------------------------------------------------
// The road

func (w *World) expeditionAt(x *Expedition) (int, int) {
	f := math.Min(1, x.Travelled/float64(max(1, x.Days)))
	if x.State == 3 {
		f = math.Max(0, 1-x.Travelled/float64(max(1, x.Days)))
	}
	if x.State == 2 {
		f = 1
	}
	return x.FX + int(math.Round(float64(x.TX-x.FX)*f)), x.FY + int(math.Round(float64(x.TY-x.FY)*f))
}

func (x *Expedition) note(w *World, s string) {
	x.Log = append(x.Log, fmt.Sprintf("Day %d: %s", x.Day, s))
	if len(x.Log) > 80 {
		x.Log = x.Log[len(x.Log)-80:]
	}
}

// expeditionsDay: a day for every company in the field.
func (w *World) expeditionsDay() {
	r := w.Realm
	if r == nil {
		return
	}
	w.chartKnown()
	for _, x := range r.Expeditions {
		if x.State == 0 || x.State >= 4 || x.Along {
			continue // (one you're with goes day by day as you say)
		}
		w.expeditionDay(x)
	}
	// the realm's own colleges send companies now and then
	w.realmExpeditions()
}

func (w *World) expeditionDay(x *Expedition) {
	r := w.Realm
	x.Day++
	k := fmt.Sprintf("%d:%d", x.ID, x.Day)
	px, py := w.expeditionAt(x)
	b := r.at(px, py)
	n := float64(x.people(true))
	// eat and drink
	eat := n
	if x.has("cook") {
		eat *= 0.8
	}
	x.Food -= eat
	if w.wellWatered(px, py) {
		x.Water = math.Max(x.Water, n*3) // springs, streams, the lake
	} else {
		x.Water -= n
	}
	if x.Food < 0 || x.Water < 0 {
		x.Food, x.Water = math.Max(0, x.Food), math.Max(0, x.Water)
		if x.State != 3 {
			x.note(w, "Out of food or water: we've turned for home.")
			w.turnHome(x)
		} else if hash01("starve:"+k) < 0.25 {
			w.loseMember(x, "of hunger and thirst on the road home", k)
		}
	}
	// the hurt mend, or don't
	for _, m := range x.Members {
		if m.Hurt > 0 && !m.Dead {
			m.Hurt--
			if x.has("physician") || x.Medicine > 0 {
				m.Hurt = max(0, m.Hurt-1)
				if !x.has("physician") && hash01("med:"+k+m.Name) < 0.3 {
					x.Medicine = max(0, x.Medicine-1)
				}
			} else if hash01("hurtdie:"+k+m.Name) < 0.08 {
				m.Dead, m.Fate = true, "died of their wounds"
				x.note(w, m.Name+" died of their wounds. We had no one to tend them.")
			}
		}
	}
	// the land's dangers
	danger := map[uint8]float64{RBMountain: 0.12, RBSnow: 0.12, RBJungle: 0.12, RBMarsh: 0.1, RBHollow: 0.2, RBAshland: 0.12, RBDesert: 0.1, RBTundra: 0.08}[b] + 0.04
	if hash01("danger:"+k) < danger {
		power := float64(x.count("warrior"))*2 + float64(x.count("adventurer"))*1.5 + boolf(x.Along)*2
		what := map[uint8]string{RBMountain: "a rockfall", RBSnow: "a white bear", RBJungle: "a fever-swamp", RBMarsh: "the sucking mire", RBHollow: "Hollow-twisted beasts", RBAshland: "a vent of hot gas", RBDesert: "a sandstorm"}[b]
		if what == "" {
			what = either(hash01("bandit:"+k) < 0.5, "bandits", "wolves")
		}
		if power >= 3 || hash01("fend:"+k) < power/4 {
			x.note(w, fmt.Sprintf("We came through %s with no harm, thanks to our fighters.", what))
		} else if m := w.expMemberAt(x, "hurt:"+k); m != nil {
			m.Hurt = 3 + int(hash01("hd:"+k)*4)
			x.note(w, fmt.Sprintf("%s: %s was hurt.", capFirst(what), m.Name))
		}
	}
	// the animals
	if x.Pack > 0 && !x.has("animal handler") && hash01("pack:"+k) < 0.06 {
		x.Pack--
		x.note(w, "We lost a pack animal; nobody knew how to keep it going.")
	}
	// storms without tents
	if x.Tents*3 < int(n) && hash01("storm:"+k) < 0.1 {
		if m := w.expMemberAt(x, "ill:"+k); m != nil {
			m.Hurt = 2
			x.note(w, m.Name+" took a chill sleeping out in the wet.")
		}
	}
	// charting along the way
	if x.has("cartographer") {
		r.chart(px, py, 2)
	}
	switch x.State {
	case 1:
		lost := 0.2
		if x.has("guide") {
			lost = 0.04
		} else if x.Map && r.charted(px, py) {
			lost = 0.08
		}
		if !r.charted(px, py) && hash01("lost:"+k) < lost {
			x.note(w, "We lost the way and spent the day finding it again.")
		} else {
			x.Travelled += 1
		}
		w.passBy(x, px, py)
		if x.Travelled >= float64(x.Days) {
			x.State, x.AtCamp = 2, 0
			w.makeCamp(x)
		}
	case 2:
		x.AtCamp++
		w.campDay(x)
		w.explore(x, k)
		if x.AtCamp >= x.CampDays {
			w.turnHome(x)
		}
	case 3:
		x.Travelled += 1
		if x.has("guide") || hash01("homeway:"+k) > 0.1 {
			x.Travelled += 0.2
		}
		if x.Travelled >= float64(x.Days) {
			w.expeditionHome(x)
		}
	}
	// letters home by pigeon, every five days
	if x.Player && !x.Along && x.Pigeons > 0 && x.Day-x.LastLetter >= 5 && x.State < 4 {
		x.Pigeons--
		x.LastLetter = x.Day
		last := x.Log
		if len(last) > 4 {
			last = last[len(last)-4:]
		}
		w.sendLetter(Mail{From: x.Name, Sign: x.Leader, Subject: "A pigeon from " + x.Name, Body: strings.Join(last, " "), Day: w.dayIndex() + 1})
	}
}

func either(c bool, a, b string) string {
	if c {
		return a
	}
	return b
}

func (w *World) expMemberAt(x *Expedition, key string) *ExpMember {
	var live []*ExpMember
	for _, m := range x.Members {
		if !m.Dead && m.Stays == "" && m.Hurt == 0 && m.Role != "apprentice" {
			live = append(live, m) // (the grown-ups keep the children along back from it: expedition_care.go)
		}
	}
	if len(live) == 0 {
		for _, m := range x.Members {
			if !m.Dead && m.Stays == "" && m.Hurt == 0 {
				live = append(live, m)
			}
		}
	}
	if len(live) == 0 {
		return nil
	}
	return live[int(hash01(key)*float64(len(live)))%len(live)]
}

func (w *World) loseMember(x *Expedition, how, key string) {
	if m := w.expMemberAt(x, "lose:"+key); m != nil {
		if hash01("unseen:"+key) < 0.3 {
			// nobody saw them die: they're lost, and missing (missing.go)
			m.Dead, m.Lost, m.Fate = true, true, "lost "+how
			x.note(w, m.Name+" was lost "+how+": nobody saw what became of them.")
			return
		}
		m.Dead, m.Fate = true, how
		x.note(w, m.Name+" died "+how+".")
	}
}

func (w *World) turnHome(x *Expedition) {
	if x.Camp == "" {
		// turned back before the goal: the way home is as long as the way out was
		x.Days = max(1, int(math.Ceil(x.Travelled)))
	}
	x.State = 3
	x.Travelled = 0
}

// passBy: settlements on the road, and what the merchant does with them.
func (w *World) passBy(x *Expedition, px, py int) {
	r := w.Realm
	for _, s := range r.Settlements {
		if s.Abandoned || abs(s.X-px) > 2 || abs(s.Y-py) > 2 {
			continue
		}
		if !s.Known {
			w.contact(x, s)
		} else if x.has("merchant") && hash01(fmt.Sprintf("trade:%d:%s", x.ID, s.Name)) < 0.5 && !hasStr(x.Finds, "traded at "+s.Name) {
			x.Finds = append(x.Finds, "traded at "+s.Name)
			x.Food += float64(x.people(true) * 3) // bought food there with what we carried
			x.note(w, "Our merchant traded at "+s.Name+" and filled the food sacks.")
		}
	}
}

// contact: a place nobody in the valley knew of. Strangers' tongues need
// someone who speaks them.
func (w *World) contact(x *Expedition, s *Settlement) {
	r := w.Realm
	tongue := common
	if k := r.K(s.Kingdom); k != nil {
		tongue = w.tongueOf(k.Name)
	}
	speaks := tongue == common
	if x.Along && w.profOf(w.Player, tongue) >= 0.5 {
		speaks = true
	}
	for _, m := range x.Members {
		if m.Role == "interpreter" && !m.Dead {
			if a := w.actorByID(m.ID); a == nil || w.profOf(a, tongue) >= 0.4 {
				speaks = true
			}
		}
	}
	if !speaks {
		if !hasStr(x.Finds, "sighted "+s.Name) {
			x.Finds = append(x.Finds, "sighted "+s.Name)
			x.note(w, fmt.Sprintf("We came on a %s whose people speak %s; nobody among us could make ourselves understood, and we went on.", s.Kind, tongue))
		}
		return
	}
	if x.Player {
		s.Known = true
		r.chart(s.X, s.Y, 2)
	} // (others' finds reach the valley as news)
	w.expFind(x, "settlement", s.Name, fmt.Sprintf("a %s of %s, %s, which no one in Thistledown had heard of", s.Kind, s.Kingdom, RBiomeNames[s.Biome]), s.Name)
}

// expFind: a find goes into the record.
func (w *World) expFind(x *Expedition, kind, name, text, where string) {
	r := w.Realm
	for _, d := range r.Discoveries {
		if d.Name == name {
			return
		}
	}
	by := x.Name
	r.Discoveries = append(r.Discoveries, &Discovery{Kind: kind, Name: name, Text: text, Where: where, Day: w.Day(), By: by})
	x.Finds = append(x.Finds, name)
	x.note(w, "Found: "+capFirst(name)+": "+text+".")
	if x.Player {
		w.ChronicleKind(HDiscovery, 2, fmt.Sprintf("%s found %s: %s.", x.Name, name, text))
		w.AddFame(1)
	} else {
		var at *Settlement
		if kind == "settlement" {
			at = r.S(name)
		}
		w.realmNews(w.Day(), at, 0.35, HDiscovery, fmt.Sprintf("%s found %s: %s.", capFirst(x.Name), name, text))
	}
}

// makeCamp: raised at the goal, or an old one taken up again.
func (w *World) makeCamp(x *Expedition) {
	r := w.Realm
	for _, c := range r.Camps {
		if abs(c.X-x.TX) <= 3 && abs(c.Y-x.TY) <= 3 {
			c.Uses++
			x.Camp = c.Name
			x.note(w, fmt.Sprintf("We reached %s and took up the old camp there (%s).", x.Target, strings.Join(c.Built, ", ")))
			return
		}
	}
	h := &histGen{w: w, r: e.NewRand(uint64(x.ID*7919) ^ w.Seed)}
	c := &Camp{Name: h.name(2) + " camp", X: x.TX, Y: x.TY, Uses: 1, Day: w.Day()}
	r.Camps = append(r.Camps, c)
	x.Camp = c.Name
	x.note(w, fmt.Sprintf("We reached %s and pitched camp: %s.", x.Target, c.Name))
}

func (r *Realm) camp(name string) *Camp {
	for _, c := range r.Camps {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// campDay: the labourers build; the camp grows and stays.
func (w *World) campDay(x *Expedition) {
	c := w.Realm.camp(x.Camp)
	if c == nil || len(c.Built) >= len(campBuilds) {
		return
	}
	work := 0.25*float64(x.count("labourer")) + 0.1*float64(x.people(false)-x.count("labourer"))
	if x.Tools == 0 {
		work *= 0.3
	}
	c.Work += work
	if c.Work >= 1 {
		next := campBuilds[len(c.Built)]
		if next == "a pen for the animals" && (x.Pack == 0 || !x.has("animal handler")) {
			return // nothing to pen, or nobody who knows how
		}
		c.Work = 0
		c.Built = append(c.Built, next)
		x.note(w, "The camp has "+next+" now.")
	}
}

// explore: a day's ranging round the camp.
func (w *World) explore(x *Expedition, k string) {
	r := w.Realm
	rad := 4
	if x.has("guide") {
		rad = 5
	}
	if x.has("cartographer") {
		if n := r.chart(x.TX, x.TY, min(rad, 2+x.AtCamp/2)); n > 0 && !hasStr(x.Finds, "charted the land round the camp") {
			x.Finds = append(x.Finds, "charted the land round the camp")
			x.note(w, "Our cartographer has charted the country round the camp.")
		}
	}
	// the places the histories speak of
	for _, s := range w.sites() {
		if s.Found || abs(s.X-x.TX) > rad || abs(s.Y-x.TY) > rad {
			continue
		}
		if s.Kind == "formation" && !x.has("cartographer") && !x.has("guide") {
			continue
		}
		if (s.Kind == "ruin" || s.Kind == "phenomenon") && !x.has("researcher") {
			if !hasStr(x.Finds, "strange stones") {
				x.Finds = append(x.Finds, "strange stones")
				x.note(w, "We found something strange, old stones or worse, and nobody among us could make head or tail of it.")
			}
			continue
		}
		s.Found = true
		w.expFind(x, s.Kind, s.Name, s.Text, s.Name)
		if s.Topic != "" && x.has("researcher") {
			w.forgottenKnowledge(x, s)
		}
		return
	}
	// settlements within reach
	for _, s := range r.Settlements {
		if !s.Abandoned && !s.Known && abs(s.X-x.TX) <= rad && abs(s.Y-x.TY) <= rad {
			w.contact(x, s)
			return
		}
	}
	// the life of the sea, on a coast
	if r.near(&Settlement{X: x.TX, Y: x.TY}, 2, func(c uint8) bool { return c == RBSea }) && (x.has("researcher") || x.has("guide")) {
		if fs := w.marineFinds(x.TX, x.TY); len(fs) > 0 {
			f := fs[int(hash01("sea:"+k)*float64(len(fs)))%len(fs)]
			w.expFind(x, "sea life", f, "off the coast", "the sea")
			return
		}
	}
	// the beasts of the country
	b := r.at(x.TX, x.TY)
	if fauna := realmFauna[b]; len(fauna) > 0 && (x.has("researcher") || x.has("guide") || x.has("animal handler")) {
		f := fauna[int(hash01("fauna:"+k)*float64(len(fauna)))%len(fauna)]
		w.expFind(x, "wildlife", f, "seen in the "+RBiomeNames[b], RBiomeNames[b])
		// and the small life of that country, counted (farlife.go)
		for _, s := range w.farLifeIn(b) {
			x.note(w, "Counted in the "+RBiomeNames[b]+": "+s+".")
		}
	}
}

// forgottenKnowledge: the inscriptions at a ruin tell what the histories
// lost: the oldest piece of history about it nobody in the valley knows.
func (w *World) forgottenKnowledge(x *Expedition, s *Site) {
	for _, h := range w.History {
		if !h.Ancient || !strings.Contains(h.Text, s.Topic) {
			continue
		}
		if x.Player && w.Player.P.Lore[h.Text] {
			continue
		}
		if x.Player {
			w.Player.P.LearnLore(h)
		}
		x.note(w, "Our researcher read the inscriptions: "+h.Text)
		x.Finds = append(x.Finds, "forgotten knowledge of "+s.Topic)
		return
	}
}

// expeditionHome: back, and what becomes of everyone.
func (w *World) expeditionHome(x *Expedition) {
	r := w.Realm
	x.State = 4
	camp := r.camp(x.Camp)
	stayed := 0
	for _, m := range x.Members {
		if m.Dead {
			if a := w.actorByID(m.ID); a != nil && a.NPC != nil && !a.NPC.Dead {
				if m.Lost {
					w.goneMissing(a, x, m) // missing.go
				} else {
					w.diedAway(a, m.Fate+" on "+x.Name)
				}
			}
			continue
		}
		a := w.actorByID(m.ID)
		h := hash01(fmt.Sprintf("life:%d:%s", x.ID, m.Name))
		// a settlement they came to love, the camp, or another company
		var loved *Settlement
		for _, s := range r.Settlements {
			if hasStr(x.Finds, s.Name) || hasStr(x.Finds, "traded at "+s.Name) {
				loved = s
			}
		}
		switch {
		case a != nil && (len(w.youngChildrenOf(a)) > 0 || m.Role == "apprentice"):
			// children at home: they come home to them, whatever they loved
			// out there; and a child along comes home with their family
		case h >= 0.26 && h < 0.36 && w.lifeAfterAbroad(x, m, a, loved, h):
			// married abroad, or a new trade there (exp_lives.go)
		case h < 0.12 && loved != nil:
			m.Stays, m.Fate = loved.Name, "settled in "+loved.Name
		case h < 0.2 && camp != nil && len(camp.Built) >= 2:
			m.Stays, m.Fate = camp.Name, "stayed to keep "+camp.Name
			camp.Keepers = append(camp.Keepers, m.Name)
		case h < 0.26 && len(r.Parties) > 0:
			for _, p := range r.Parties {
				if !p.Gone {
					p.Members = append(p.Members, m.Name)
					m.Stays, m.Fate = p.Home, "joined "+p.Name
					break
				}
			}
		}
		if a != nil && a.NPC != nil {
			a.NPC.Expedition = 0
			if m.Stays != "" {
				stayed++
				a.Removed = false
				w.MoveAway(a, m.Stays)
				w.Travellers = append(w.Travellers, a.ID) // you might meet them there
				continue
			}
			a.Removed = false
			if hm := a.NPC.Home; hm != nil && len(hm.Doors) > 0 {
				dx, dy := hm.DoorTile(0)
				w.Teleport(a, hm.Map, float64(dx)*TS+TS/2, float64(dy+1)*TS+TS/2)
			}
			w.childrenBackHome(a) // expedition_care.go
			a.NPC.Remember(w, MemHelped, w.Player.ID, 0.5, "went with me to "+x.Target)
			w.travelShapesBelief(a, strings.Join(x.Finds, " ")+" "+strings.Join(x.Log, " "))
			a.NPC.R(w.Player.ID).Aff += 5
		}
	}
	// a camp with keepers enough becomes a founding
	if camp != nil && len(camp.Keepers) >= 2 && len(camp.Built) >= 3 && !camp.Founding && w.goodLand(camp.X, camp.Y) {
		camp.Founding = true
		k := r.OwnerAt(camp.X, camp.Y)
		kn := ""
		if k != nil {
			kn = k.Name
		} else if h := r.Home(); h != nil {
			kn = h.Kingdom
		}
		r.Foundings = append(r.Foundings, &Founding{Name: strings.TrimSuffix(camp.Name, " camp"), Kingdom: kn, From: x.From, X: camp.X, Y: camp.Y,
			Founder: camp.Keepers[0], Stage: 3, Settlers: len(camp.Keepers), Funds: 30, Began: w.Day()})
		x.note(w, camp.Name+" has keepers enough to grow into a settlement.")
	}
	if x.Player {
		if x.Along {
			w.homeAgain()
			w.Player.P.Expedition = 0
		}
		if x.has("cartographer") {
			w.recordMap(w.Day())
			if len(w.Maps2) > 0 {
				w.Maps2[len(w.Maps2)-1].Author = x.Name + "'s cartographer"
			}
		}
		lost := 0
		for _, m := range x.Members {
			if m.Dead {
				lost++
			}
		}
		text := fmt.Sprintf("%s came home after %d days with %d finds.", x.Name, x.Day, len(x.Finds))
		if lost > 0 {
			text += fmt.Sprintf(" %d did not come back.", lost)
		}
		if stayed > 0 {
			text += fmt.Sprintf(" %d chose to stay out there.", stayed)
		}
		w.PostNotice(fmt.Sprintf("Day %d: %s", w.Day(), text))
		w.ChronicleKind(HDiscovery, 2, text)
		w.Toast(text, 0xffe080)
	}
}

// diedAway: news of a death far from home (no body comes back).
func (w *World) diedAway(t *Actor, cause string) {
	n := t.NPC
	defer w.childrenBackHome(t) // home to the other parent, or taken in for good (expedition_care.go)
	t.Removed = true
	n.Dead, n.DeathCause, n.DeathDay, n.Expedition = true, cause, w.dayIndex(), 0
	w.ChronicleKind(HDeath, 3, t.Name+" died: "+cause+".", t.ID)
	for _, o := range w.Actors {
		if o.NPC == nil || o == t || o.NPC.Dead {
			continue
		}
		r := o.NPC.Rel[t.ID]
		if r != nil && (r.Aff > 30 || r.Family) || o.NPC.Spouse == t.ID {
			o.NPC.Remember(w, MemGrief, t.ID, 1, "lost "+firstName(t.Name)+" far from home")
			o.NPC.Emo.Sad = math.Min(1, o.NPC.Emo.Sad+0.8)
		}
		if o.NPC.Spouse == t.ID {
			o.NPC.Spouse = 0 // widowed: free to marry again in time (once, never)
		}
	}
	defer w.bereavementHelp(t) // bereavement.go
	defer w.keeperGone(t)      // work_change.go
	if n.Home != nil {
		for i, r := range n.Home.Residents {
			if r == t {
				n.Home.Residents = append(n.Home.Residents[:i], n.Home.Residents[i+1:]...)
				break
			}
		}
	}
}

// ---------------------------------------------------------------------------
// The player's expedition

func (w *World) playerExpedition() *Expedition {
	if w.Realm == nil {
		return nil
	}
	for _, x := range w.Realm.Expeditions {
		if x.Player && x.State < 4 {
			return x
		}
	}
	return nil
}

// PlanExpedition: begin planning one, for a target.
func (w *World) PlanExpedition(t ExpTarget) *Expedition {
	r := w.Realm
	if x := w.playerExpedition(); x != nil {
		return x
	}
	h := r.Home()
	r.NextExp++
	x := &Expedition{ID: r.NextExp, Name: w.Player.Name + "'s expedition to " + t.Name, Target: t.Name, TX: t.X, TY: t.Y, From: h.Name, FX: h.X, FY: h.Y,
		Leader: w.Player.Name, Player: true, Days: t.Days, CampDays: 8}
	r.Expeditions = append(r.Expeditions, x)
	return x
}

// Recruit: sign someone on.
func (w *World) Recruit(x *Expedition, a *Actor, role string) string {
	for _, m := range x.Members {
		if m.ID == a.ID {
			return firstName(a.Name) + " is already signed on, as " + m.Role + "."
		}
	}
	if !w.willing(a) {
		return fmt.Sprintf("%s shakes their head. \"Not with you, not that far.\"", firstName(a.Name))
	}
	if why := w.childcareFor(x, a); why != "" {
		return why // children at home and nobody to mind them (expedition_care.go)
	}
	x.Members = append(x.Members, &ExpMember{ID: a.ID, Name: a.Name, Role: role})
	return fmt.Sprintf("%s signs on as %s (%d coins a day).", a.Name, role, expWage[role]) + w.bringChildren(x, a)
}

func (x *Expedition) wages() int {
	t := 0
	for _, m := range x.Members {
		t += expWage[m.Role] * x.total()
	}
	return t
}

// Provision: buy what it needs.
func (w *World) Provision(x *Expedition, what string) string {
	p := w.Player
	price := map[string]int{"food": 10, "water": 2, "tent": 15, "tools": 20, "medicine": 12, "pack": 15, "pigeon": 5}[what]
	if p.Coins < price {
		return fmt.Sprintf("That costs %d coins.", price)
	}
	p.Coins -= price
	switch what {
	case "food":
		x.Food += 5
		return "Five person-days of food: hard bread, cheese, oats and smoked meat (10 coins)."
	case "water":
		x.Water += 5
		return "A cask: five person-days of water (2 coins)."
	case "tent":
		x.Tents++
		return "A tent that sleeps three (15 coins)."
	case "tools":
		x.Tools++
		return "Axes, spades, saws and rope (20 coins)."
	case "medicine":
		x.Medicine++
		return "A medicine chest: herbs, bandages, a bone-saw (12 coins)."
	case "pack":
		x.Pack++
		return "A pack mule hired from Gil, to carry forty (15 coins)."
	case "pigeon":
		x.Pigeons++
		return "A carrier pigeon in a wicker cage, to bring a letter home (5 coins)."
	}
	p.Coins += price
	return ""
}

// Embark: when it's ready and paid for.
func (w *World) Embark(g *Game, x *Expedition, along bool) string {
	x.Along = along
	if miss := w.readiness(x); len(miss) > 0 {
		return "Not ready: " + strings.Join(miss, "; ") + "."
	}
	p := w.Player
	if p.Coins < x.wages() {
		return fmt.Sprintf("The wages, paid before setting out, come to %d coins.", x.wages())
	}
	p.Coins -= x.wages()
	for _, m := range x.Members {
		if a := w.actorByID(m.ID); a != nil && a.NPC != nil {
			w.leaveChildrenMinded(x, a) // expedition_care.go
			a.Coins += expWage[m.Role] * x.total()
			a.NPC.Expedition = x.ID
			a.Removed = true
		}
	}
	x.State, x.Began = 1, w.Day()
	x.note(w, fmt.Sprintf("Set out from %s for %s with %d companions.", x.From, x.Target, len(x.Members)))
	w.PostNotice(fmt.Sprintf("Day %d: %s has set out, with %s.", w.Day(), x.Name, memberNames(x)))
	w.ChronicleKind(HPlayer, 2, x.Name+" set out.", p.ID)
	if along {
		p.P.Expedition = x.ID
		w.parkPlayer()
		p.P.Away = "on " + x.Name
	}
	return "You're on your way."
}

func memberNames(x *Expedition) string {
	var l []string
	for _, m := range x.Members {
		l = append(l, firstName(m.Name)+" ("+m.Role+")")
	}
	return strings.Join(l, ", ")
}

// ---------------------------------------------------------------------------
// The realm's own expeditions: the colleges and guilds of the great
// cities send companies into the dark parts of the map.

func (w *World) realmExpeditions() {
	r := w.Realm
	day := w.Day()
	if hash01(fmt.Sprintf("rexp:%d:%d", w.Seed, day)) > 0.006 {
		return
	}
	for _, x := range r.Expeditions {
		if !x.Player && x.State > 0 && x.State < 4 {
			return
		}
	}
	var from *Settlement
	for _, s := range r.Settlements {
		if s.Kind == "city" && !s.Abandoned && !s.Home && (from == nil || s.Prosper > from.Prosper) {
			from = s
		}
	}
	ts := w.expTargets()
	if from == nil || len(ts) == 0 {
		return
	}
	t := ts[int(hash01(fmt.Sprintf("rexpt:%d", day))*float64(len(ts)))%len(ts)]
	h := &histGen{w: w, r: e.NewRand(w.Seed ^ uint64(day*977))}
	r.NextExp++
	x := &Expedition{ID: r.NextExp, Name: "the " + from.Name + " expedition to " + t.Name, Target: t.Name, TX: t.X, TY: t.Y, From: from.Name, FX: from.X, FY: from.Y,
		Leader: h.person(), Days: max(2, r.roadDays(from, &Settlement{X: t.X, Y: t.Y})), CampDays: 10, Tents: 4, Tools: 2, Medicine: 2, Pack: 4, Map: true, State: 1, Began: day}
	for _, role := range []string{"warrior", "warrior", "guide", "cartographer", "researcher", "physician", "cook", "interpreter", "labourer", "labourer", "animal handler", "merchant"} {
		x.Members = append(x.Members, &ExpMember{Name: h.person(), Role: role})
	}
	x.Food = float64(len(x.Members) * x.total())
	x.Water = float64(len(x.Members) * x.Days)
	r.Expeditions = append(r.Expeditions, x)
	w.realmNews(day, from, 0.3, HDiscovery, fmt.Sprintf("%s set out from %s under %s, bound for %s.", capFirst(x.Name), from.Name, x.Leader, t.Name))
}

// expeditionLines: the Archive's reports.
func (w *World) expeditionLines() []string {
	r := w.Realm
	var l []string
	if len(r.Seas) > 0 {
		l = append(l, "The seas, as the fishing towns report them: "+strings.Join(w.marineLines(), " "))
	}
	for _, d := range r.Discoveries {
		l = append(l, fmt.Sprintf("Day %d, %s: %s (%s).", d.Day, d.By, capFirst(d.Name), d.Text))
	}
	for _, c := range r.Camps {
		s := fmt.Sprintf("%s: used %d times; %s.", c.Name, c.Uses, strings.Join(c.Built, ", "))
		if len(c.Keepers) > 0 {
			s += " Kept by " + strings.Join(c.Keepers, ", ") + "."
		}
		l = append(l, s)
	}
	for _, x := range r.Expeditions {
		if x.State >= 4 {
			var fates []string
			for _, m := range x.Members {
				if m.Fate != "" {
					fates = append(fates, m.Name+" "+m.Fate)
				}
			}
			if len(fates) > 0 {
				l = append(l, capFirst(x.Name)+": "+strings.Join(fates, "; ")+".")
			}
		}
	}
	return l
}

// ---------------------------------------------------------------------------
// With the expedition: what you can do each day.

func (w *World) expeditionOptions(g *Game, add func(string, func(*Game) bool), m *JourneyMenu) {
	x := w.playerExpedition()
	p := w.Player
	if x == nil {
		p.P.Expedition, p.P.Away = 0, ""
		return
	}
	add("Go on with the day", func(g *Game) bool {
		w.expeditionDay(x)
		end := math.Floor(w.Clock/1440)*1440 + 1440 + 7*60
		p.P.Needs.Thirst, p.P.Needs.Hunger = 100, math.Max(p.P.Needs.Hunger, 60)
		g.PassTimeAway(end)
		if len(x.Log) > 0 {
			m.msg = x.Log[len(x.Log)-1]
		}
		if x.State >= 4 {
			return true
		}
		return false
	})
	add("Go on for five days", func(g *Game) bool {
		for i := 0; i < 5 && x.State < 4; i++ {
			w.expeditionDay(x)
			end := math.Floor(w.Clock/1440)*1440 + 1440 + 7*60
			g.PassTimeAway(end)
		}
		p.P.Needs.Thirst, p.P.Needs.Hunger = 100, math.Max(p.P.Needs.Hunger, 60)
		last := x.Log
		if len(last) > 3 {
			last = last[len(last)-3:]
		}
		m.msg = strings.Join(last, " ")
		return x.State >= 4
	})
	if x.State == 1 || x.State == 2 {
		add("Turn for home now", func(g *Game) bool {
			w.turnHome(x)
			x.note(w, "We turned for home.")
			m.msg = "You give the word: home."
			return false
		})
	}
	add("Read the expedition's log", func(g *Game) bool {
		last := x.Log
		if len(last) > 6 {
			last = last[len(last)-6:]
		}
		m.msg = strings.Join(last, " ")
		return false
	})
}

// expeditionHeader: for the journey panel.
func (w *World) expeditionHeader(x *Expedition) (string, string) {
	state := []string{"planning", "on the way out", "at " + x.Camp, "on the way home", "home", "lost"}[min(x.State, 5)]
	return capFirst(x.Name), fmt.Sprintf("Day %d, %s. %d with you; food for %d person-days, water for %d; %d pack animals; %d finds.",
		x.Day, state, x.people(false), int(x.Food), int(x.Water), x.Pack, len(x.Finds))
}

// ---------------------------------------------------------------------------
// The planner (ask Mira at the Archive).

type ExpeditionMenu struct {
	l       list
	msg     string
	page    int // 0 plan, 1 destination, 2 recruit roles, 3 recruit for a role, 4 provisions
	role    string
	actions []func(g *Game) string
}

func (m *ExpeditionMenu) Name() string { return "expedition" }

func (m *ExpeditionMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	x := w.playerExpedition()
	var items []string
	m.actions = nil
	add := func(s string, f func(g *Game) string) {
		items = append(items, s)
		m.actions = append(m.actions, f)
	}
	if x != nil && x.State > 0 {
		add("The expedition is in the field. Close", func(g *Game) string { return "#close" })
	} else {
		switch m.page {
		case 0:
			if x == nil {
				add("Choose where to go", func(g *Game) string { m.page = 1; return "" })
			} else {
				add("Change where to go", func(g *Game) string { m.page = 1; return "" })
				add("Sign on companions", func(g *Game) string { m.page = 2; return "" })
				add("Provisions, gear and animals", func(g *Game) string { m.page = 4; return "" })
				add(fmt.Sprintf("Days at the camp: %d (change)", x.CampDays), func(g *Game) string {
					x.CampDays = map[int]int{4: 8, 8: 15, 15: 25, 25: 4}[x.CampDays]
					if x.CampDays == 0 {
						x.CampDays = 8
					}
					return ""
				})
				if !x.Map {
					add("Borrow the Archive's map of the realm", func(g *Game) string {
						if mira := w.ByName["Mira"]; mira != nil && mira.NPC != nil && mira.NPC.R(p.ID).Aff < 10 {
							return "\"Lend you the map? I barely know you.\""
						}
						x.Map = true
						return "Mira rolls up the Archive's map and makes you promise to bring it back dry."
					})
				}
				add("Set out, and go with them", func(g *Game) string { return w.Embark(g, x, true) })
				add("Send them out, and wait for pigeons", func(g *Game) string { return w.Embark(g, x, false) })
				add("Give up the plan", func(g *Game) string {
					for i, y := range w.Realm.Expeditions {
						if y == x {
							w.Realm.Expeditions = append(w.Realm.Expeditions[:i], w.Realm.Expeditions[i+1:]...)
							break
						}
					}
					return "The plan's put away."
				})
			}
			add("Close", func(g *Game) string { return "#close" })
		case 1:
			for _, t := range w.expTargets() {
				t := t
				add(fmt.Sprintf("%s (about %d days each way)", capFirst(t.Name), t.Days), func(g *Game) string {
					if x == nil {
						x = w.PlanExpedition(t)
					} else {
						x.Target, x.TX, x.TY, x.Days = t.Name, t.X, t.Y, t.Days
						x.Name = p.Name + "'s expedition to " + t.Name
					}
					m.page = 0
					return "The goal: " + t.Name + "."
				})
			}
			add("Back", func(g *Game) string { m.page = 0; return "" })
		case 2:
			for _, role := range expRoles {
				role := role
				n := x.count(role)
				add(fmt.Sprintf("%s (%d coins a day): %d signed on", capFirst(role), expWage[role], n), func(g *Game) string { m.role, m.page = role, 3; return "" })
			}
			add("Back", func(g *Game) string { m.page = 0; return "" })
		case 3:
			for _, a := range w.expCandidates(m.role) {
				a := a
				add(a.Name+", "+strings.ToLower(roleTitle(a)), func(g *Game) string { return w.Recruit(x, a, m.role) })
			}
			add("Back", func(g *Game) string { m.page = 2; return "" })
		case 4:
			for _, it := range []struct{ k, s string }{{"food", "Food, five person-days (10 coins)"}, {"water", "A cask of water, five person-days (2 coins)"}, {"tent", "A tent for three (15 coins)"},
				{"tools", "Tools and rope (20 coins)"}, {"medicine", "A medicine chest (12 coins)"}, {"pack", "Hire a pack mule (15 coins)"}, {"pigeon", "A carrier pigeon (5 coins)"}} {
				it := it
				add(it.s, func(g *Game) string { return w.Provision(x, it.k) })
			}
			add("Back", func(g *Game) string { m.page = 0; return "" })
		}
	}
	m.l.items = items
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 130, 172, 380, 13, 9
	c := m.l.update(g)
	if c == -2 {
		if m.page != 0 {
			m.page = 0
			return false
		}
		return true
	}
	if c >= 0 && c < len(m.actions) {
		msg := m.actions[c](g)
		if msg == "#close" {
			return true
		}
		if msg != "" {
			m.msg = msg
		}
		if x := w.playerExpedition(); x != nil && x.State > 0 && x.Along {
			return true // off you go
		}
	}
	return false
}

func roleTitle(a *Actor) string {
	if a.NPC.Title != "" {
		return a.NPC.Title
	}
	return RoleTitles[a.NPC.Role]
}

func (m *ExpeditionMenu) Draw(g *Game, fb *Img) {
	w := g.W
	x := w.playerExpedition()
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 110, 40, 420, 290)
	header(fb, 126, 48, "An expedition")
	var lines []string
	if x == nil {
		lines = []string{"Mira unrolls the Archive's map. \"The dark parts are where nobody's been, or nobody's told us. Where would you go?\""}
	} else {
		lines = append(lines, fmt.Sprintf("To %s: about %d days each way and %d at the camp. Companions: %s.", x.Target, x.Days, x.CampDays, either(len(x.Members) > 0, memberNames(x), "none yet")))
		lines = append(lines, fmt.Sprintf("Food %d, water %d, tents %d, tools %d, medicine %d, pack animals %d, pigeons %d%s. Wages: %d coins.",
			int(x.Food), int(x.Water), x.Tents, x.Tools, x.Medicine, x.Pack, x.Pigeons, either(x.Map, ", the Archive's map", ""), x.wages()))
		if miss := w.readiness(x); len(miss) > 0 {
			lines = append(lines, "Still wanted: "+strings.Join(miss, "; ")+".")
		} else {
			lines = append(lines, "Ready to set out.")
		}
	}
	y := 68
	for _, l := range lines {
		for _, ll := range e.Wrap(l, 390) {
			if y < 165 {
				fb.Text(126, y, ll, uiInk, 1)
				y += 10
			}
		}
		y += 2
	}
	m.l.draw(fb, uiInk)
	if m.msg != "" {
		for i, ll := range e.Wrap(m.msg, 390) {
			if i < 2 {
				fb.Text(126, 302+i*10, ll, e.Hex(0x3a5a2a), 1)
			}
		}
	}
}
