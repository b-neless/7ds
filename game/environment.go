package game

import (
	"fmt"
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// The valley's land changes, slowly and for good.
//
//   - Soil. Every harvest takes something out of the ground; the same crop
//     twice running takes more, beans give a little back, manure and a
//     fallow season put it back. Tired ground grows slowly and yields less.
//     When Gil's fields get tired he starts resting half of them each year.
//   - Drought. Some summers (the year decides, not how long it's been) the
//     rain all but stops: unwatered crops stand still, the wells can spare
//     nothing for gardens, the Wend runs low. After one, the village puts a
//     rain cistern first among its works, and once it's built Gil's fields
//     and your can have water in the next.
//   - Hard winters. Some winters bite harder: colder, more snow, more colds.
//     After one, the village builds a woodshed by the woodcutter's, and
//     Dorrin fills it each autumn for anyone who needs it.
//   - The Wend's course. A great flood (twice the soaking of an ordinary
//     one) takes the lowest of the meadow by the shallows for good. After
//     it, the village raises a flood bank; behind it the water only comes
//     up the margin, and the river takes no more.
//   - Fields gone wild. Fields nobody farms for a year go to scrub, and
//     after a few years more to young trees.
//
// None of it resets by itself.

type EnvState struct {
	Soil        map[int]float64 `json:",omitempty"` // tile index (the valley) → how much the ground has given (0 fresh)
	LastCrop    map[int]int     `json:",omitempty"` // what was last lifted there
	Worked      map[int]int     `json:",omitempty"` // day it was last harvested
	Rotation    bool            `json:",omitempty"` // Gil rests half his fields each year
	Droughts    []int           `json:",omitempty"` // years
	HardWinters []int           `json:",omitempty"`
	GreatFloods []int           `json:",omitempty"`
	Scoured     []int32         `json:",omitempty"` // meadow the Wend took for good
	Woodshed    int             `json:",omitempty"` // bundles of firewood in the village woodshed
	Wild        map[int]int     `json:",omitempty"` // field square → day it went to scrub
	Saplings    map[int]int     `json:",omitempty"` // square → day young trees came up there
	GreatNow    bool            `json:",omitempty"` // this flood is a great one
	Announced   map[string]bool `json:",omitempty"`
}

func (w *World) env() *EnvState {
	if w.Env == nil {
		w.Env = &EnvState{}
	}
	ev := w.Env
	if ev.Soil == nil {
		ev.Soil = map[int]float64{}
	}
	if ev.LastCrop == nil {
		ev.LastCrop = map[int]int{}
	}
	if ev.Worked == nil {
		ev.Worked = map[int]int{}
	}
	if ev.Wild == nil {
		ev.Wild = map[int]int{}
	}
	if ev.Announced == nil {
		ev.Announced = map[string]bool{}
	}
	if ev.Saplings == nil {
		ev.Saplings = map[int]int{}
	}
	return ev
}

func hasYear(l []int, y int) bool {
	for _, x := range l {
		if x == y {
			return true
		}
	}
	return false
}

// droughtYear / hardWinterYear: some years are like that. The year itself
// decides, never how long it has been since the last.
func (w *World) droughtYear(y int) bool {
	return hash01(fmt.Sprintf("drought:%d:%d", w.Seed, y)) < 0.12*w.cond().disasterFactor()
}

func (w *World) hardWinterYear(y int) bool {
	return hash01(fmt.Sprintf("hardwinter:%d:%d", w.Seed, y)) < 0.15*w.cond().disasterFactor()
}

// inDrought: a dry summer, now.
func (w *World) inDrought() bool { return w.Season() == 1 && w.droughtYear(w.Year()) }

// hardWinter: a bitter one, now.
func (w *World) hardWinter() bool { return w.Season() == 3 && w.hardWinterYear(w.Year()) }

// ---------------------------------------------------------------------------
// Soil

func (w *World) tileKey(o *Object) (int, bool) {
	if o == nil || o.Map != w.Over {
		return 0, false
	}
	return o.TY*w.Over.W + o.TX, true
}

// soilAt: how good the ground is, 0..1 (1 fresh).
func (w *World) soilAt(o *Object) float64 {
	k, ok := w.tileKey(o)
	if !ok {
		return 1
	}
	return 1 - w.env().Soil[k]
}

// soilGrowth: how a crop grows on its ground.
func (w *World) soilGrowth(o *Object) float64 { return 0.55 + 0.45*w.soilAt(o) }

// workSoil: a harvest takes from the ground.
func (w *World) workSoil(o *Object) {
	k, ok := w.tileKey(o)
	if !ok {
		return
	}
	ev := w.env()
	take := 0.12
	if last, had := ev.LastCrop[k]; had && last == o.Var {
		take += 0.08 // the same again: it tires
	}
	if o.Var == 4 {
		take = -0.04 // beans put some back
	}
	if o.Fed {
		take -= 0.15 // dug in manure or scraps
	}
	ev.Soil[k] = math.Max(0, math.Min(0.8, ev.Soil[k]+take))
	if ev.Soil[k] == 0 {
		delete(ev.Soil, k)
	}
	ev.LastCrop[k] = o.Var
	ev.Worked[k] = w.dayIndex()
}

// restSoil: ground not worked last season gets back some of its heart.
func (w *World) restSoil() {
	ev := w.env()
	today := w.dayIndex()
	for k, v := range ev.Soil {
		if today-ev.Worked[k] >= DaysPerSeason {
			v -= 0.12 + 0.1*w.soilWorkersAt(k) // beetles and ants work it back
		}
		if v <= 0 {
			delete(ev.Soil, k)
		} else {
			ev.Soil[k] = v
		}
	}
}

// soilWords: what you'd say of the ground.
func (w *World) soilWords(o *Object) string {
	switch s := w.soilAt(o); {
	case s < 0.45:
		return "The ground here is tired out. Rest it a season, grow beans, or dig in manure."
	case s < 0.75:
		return "The soil here is getting tired."
	}
	return ""
}

// gilsFields: the farm's own squares.
func (w *World) gilsFields() []*Object {
	var l []*Object
	if w.Over == nil {
		return nil
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OCrop && !o.Planted {
			l = append(l, o)
		}
	}
	return l
}

// fallowRow: under rotation, which of the farm's rows rest this year.
func (w *World) fallowRow(o *Object) bool {
	if !w.env().Rotation || o.Planted {
		return false
	}
	return ((o.TY-62)/2+w.Year())%2 == 0
}

// ---------------------------------------------------------------------------
// The year's turns: run at the start of each season.

func (w *World) envSeason() {
	ev := w.env()
	y := w.Year()
	w.restSoil()
	switch w.Season() {
	case 0: // spring: the farm's plan for the year
		if !ev.Rotation {
			var sum float64
			fs := w.gilsFields()
			for _, o := range fs {
				sum += w.soilAt(o)
			}
			if gil := w.farmer(); gil != nil && len(fs) > 0 && sum/float64(len(fs)) < 0.72 {
				ev.Rotation = true
				w.PostNotice(fmt.Sprintf("Day %d: %s is resting half the farm's fields this year and the next, turn and turn about. \"The ground's tired. My father did it this way.\"", w.Day(), gil.Name))
				w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s began resting half the farm's fields each year, the soil being tired.", gil.Name), gil.ID)
			}
		}
		for _, o := range w.gilsFields() {
			if w.fallowRow(o) {
				o.Stage, o.Growth = 0, 0
				o.Art = cropArt(o.Var, 0)
			}
		}
	case 1:
		if w.droughtYear(y) && !hasYear(ev.Droughts, y) {
			ev.Droughts = append(ev.Droughts, y)
			w.PostNotice(fmt.Sprintf("Day %d: A dry summer. Water from the wells is for drinking only, by the elder's word: carry from the river for your gardens.", w.Day()))
			w.ChronicleKind(HDisaster, 2, fmt.Sprintf("The summer of %d was a drought in Thistledown.", y))
		}
	case 2:
		if hasYear(ev.Droughts, y) {
			w.PostNotice(fmt.Sprintf("Day %d: The rains are back. The elder says a cistern must come before anything else, so the next dry summer finds us ready.", w.Day()))
		}
		// after a hard winter, the woodshed is filled in the autumn
		if w.woodshedBuilt() {
			if d := w.woodcutter(); d != nil {
				ev.Woodshed = max(ev.Woodshed, 24)
				w.PostNotice(fmt.Sprintf("Day %d: %s has filled the village woodshed for the winter. Take what you need; bring back what you can.", w.Day(), d.Name))
			}
		}
	case 3:
		if w.hardWinterYear(y) && !hasYear(ev.HardWinters, y) {
			ev.HardWinters = append(ev.HardWinters, y)
			w.PostNotice(fmt.Sprintf("Day %d: A hard winter. Bank your fires, look in on the old folk, and keep the beasts in.", w.Day()))
			w.ChronicleKind(HDisaster, 2, fmt.Sprintf("The winter of %d was a hard one in Thistledown.", y))
		}
	}
}

func (w *World) farmer() *Actor {
	if g := w.ByName["Gil Barrow"]; g != nil && g.NPC != nil && !g.NPC.Dead && !g.Removed && g.NPC.Away == "" {
		return g
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleFarmer && !a.NPC.Dead && !a.Removed && a.NPC.Away == "" {
			return a
		}
	}
	return nil
}

func (w *World) woodcutter() *Actor {
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWoodcutter && !a.NPC.Dead && !a.Removed && a.NPC.Away == "" {
			return a
		}
	}
	return nil
}

// envDay: the daily part: fields going wild, and the season's turn.
func (w *World) envDay() {
	if w.SeasonDay() == 1 {
		w.envSeason()
	}
	ev := w.env()
	today := w.dayIndex()
	// a farm nobody works goes to scrub, and scrub to young trees
	if w.farmer() == nil {
		for _, o := range w.gilsFields() {
			k, _ := w.tileKey(o)
			if o.Hidden {
				continue
			}
			last, ok := ev.Worked[k]
			if !ok {
				ev.Worked[k] = today
				continue
			}
			if today-last >= DaysPerYear {
				w.HideObject(o)
				ev.Wild[k] = today
				w.scrubAt(o.TX, o.TY)
			}
		}
	}
	keys := make([]int, 0, len(ev.Wild))
	for k := range ev.Wild {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	gone := 0
	for _, k := range keys {
		if today-ev.Wild[k] >= 3*DaysPerYear {
			w.saplingAt(k%w.Over.W, k/w.Over.W)
			delete(ev.Wild, k)
			gone++
		}
	}
	if gone > 0 && !ev.Announced[fmt.Sprintf("wood:%d", w.Year())] {
		ev.Announced[fmt.Sprintf("wood:%d", w.Year())] = true
		w.ChronicleKind(HGeneral, 1, "Young trees came up where the old farm's fields had been.")
	}
}

// scrub and saplings: what grows over a field.
func (w *World) scrubAt(tx, ty int) {
	m := w.Over
	for _, o := range m.Objects {
		if o.TX == tx && o.TY == ty && o.Kind == OBush && !o.Hidden {
			return
		}
	}
	b := w.put(m, OBush, tx, ty, 0, 0, withPlant(single(PaintBush(uint32(tx*7+ty), false), 17, 25), plantBush))
	b.Name = "Scrub"
}

func (w *World) saplingAt(tx, ty int) {
	m := w.Over
	for _, o := range m.Objects {
		if o.TX == tx && o.TY == ty && o.Kind == OBush && o.Name == "Scrub" {
			w.RemoveObject(o)
		}
	}
	kind := []int{0, 1, 2}[int(hash01(fmt.Sprintf("sap:%d:%d", tx, ty))*3)%3]
	t := w.put(m, OTree, tx, ty, 1, 1, TreeArt(kind, uint32(tx*131+ty)))
	t.Var = kind
	t.HP, t.MaxHP = 40, 40
	ev := w.env()
	k := ty*m.W + tx
	day, ok := ev.Saplings[k]
	if !ok {
		day = w.dayIndex()
		ev.Saplings[k] = day
	}
	t.Growth = math.Min(1, saplingSize+float64(w.dayIndex()-day)*(1-saplingSize)/growUpDays)
}

// rebuildWild: after loading, the scrub and saplings on the old fields
// (objects aren't saved; the valley is rebuilt from its record).
func (w *World) rebuildWild() {
	if w.Env == nil || w.Over == nil {
		return
	}
	ev := w.env()
	for k := range ev.Wild {
		tx, ty := k%w.Over.W, k/w.Over.W
		for _, o := range w.gilsFields() {
			if o.TX == tx && o.TY == ty {
				w.HideObject(o)
			}
		}
		w.scrubAt(tx, ty)
	}
	for k := range ev.Saplings {
		tx, ty := k%w.Over.W, k/w.Over.W
		for _, o := range w.gilsFields() {
			if o.TX == tx && o.TY == ty {
				w.HideObject(o)
			}
		}
		w.saplingAt(tx, ty)
	}
	// the scour: the meadow the Wend took
	if len(ev.Scoured) > 0 {
		gone := map[int32]bool{}
		for _, i := range ev.Scoured {
			gone[i] = true
		}
		keep := w.plain[:0]
		for _, i := range w.plain {
			if !gone[i] {
				keep = append(keep, i)
			}
		}
		w.plain = keep
	}
	if w.floodBankBuilt() {
		w.bankPlain()
	}
}

// ---------------------------------------------------------------------------
// Water in a drought

// wellsLow: in a drought the wells are for drinking.
func (w *World) wellsLow(o *Object) bool {
	return w.inDrought() && (o == nil || o.Name != "Rain cistern")
}

// ---------------------------------------------------------------------------
// The great flood and the Wend's new course

// greatFloodNow: a soaking twice what brings an ordinary flood.
func (w *World) greatFloodRain() bool { return w.floodRain >= 2*floodRainNeeded }

// scourBanks: when a great flood goes down, the river keeps the lowest of
// the meadow by the shallows.
func (w *World) scourBanks() int {
	ev := w.env()
	if w.floodBankBuilt() || hasYear(ev.GreatFloods, w.Year()) {
		return 0
	}
	m := w.Over
	took := 0
	var keep []int32
	for _, i := range w.plain {
		x, y := int(i)%m.W, int(i)/m.W
		wet := false
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if m.At(x+d[0], y+d[1]) == TWater && !inScoured(ev.Scoured, int32((y+d[1])*m.W+x+d[0])) {
				wet = true
			}
		}
		if took < 6 && wet && m.T[i] == TGrass && !w.occupied(m, x, y) && w.objAtTile(m, x, y) == nil {
			w.SetTile(m, x, y, TWater)
			ev.Scoured = append(ev.Scoured, i)
			took++
			continue
		}
		keep = append(keep, i)
	}
	w.plain = keep
	if took > 0 {
		m.ver++
		ev.GreatFloods = append(ev.GreatFloods, w.Year())
		w.PostNotice(fmt.Sprintf("Day %d: The great flood has gone down, but the Wend has kept the low meadow by the shallows: it's river now. The elder asks for timber, stone and spades for a flood bank.", w.Day()))
		w.ChronicleKind(HDisaster, 3, fmt.Sprintf("In the great flood of %d the Wend cut into the meadow by the shallows and kept it.", w.Year()))
	}
	return took
}

func inScoured(l []int32, i int32) bool {
	for _, x := range l {
		if x == i {
			return true
		}
	}
	return false
}

// bankPlain: behind the bank, only the margin floods.
func (w *World) bankPlain() {
	m := w.Over
	var keep []int32
	for _, i := range w.plain {
		x, y := int(i)%m.W, int(i)/m.W
		near := false
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if m.At(x+d[0], y+d[1]) == TWater {
				near = true
			}
		}
		if near || m.T[i] == TWater {
			keep = append(keep, i)
		}
	}
	w.plain = keep
}

// ---------------------------------------------------------------------------
// The works these teach the village (gated: they come first once learnt).

func (w *World) cisternWanted() bool   { return w.Env != nil && len(w.Env.Droughts) > 0 }
func (w *World) woodshedWanted() bool  { return w.Env != nil && len(w.Env.HardWinters) > 0 }
func (w *World) floodBankWanted() bool { return w.Env != nil && len(w.Env.GreatFloods) > 0 }

func (w *World) workDone(key string) bool {
	for _, wk := range w.Works {
		if wk.Key == key && wk.Done {
			return true
		}
	}
	return false
}

func (w *World) cisternBuilt() bool   { return w.workDone("cistern") }
func (w *World) woodshedBuilt() bool  { return w.workDone("woodshed") }
func (w *World) floodBankBuilt() bool { return w.workDone("floodbank") }

func cisternBuild(w *World, m *Map, tx, ty int) *Object {
	o := w.put(m, OWell, tx, ty, 2, 1, single(PaintCistern(), 26, 44))
	o.Name = "Rain cistern"
	o.addSpot(0, 14, DirUp, SpUse)
	return o
}

func woodshedBuild(w *World, m *Map, tx, ty int) *Object {
	o := w.put(m, OProp, tx, ty, 2, 1, single(PaintWoodshed(), 26, 40))
	o.Name = "Village woodshed"
	o.addSpot(0, 14, DirUp, SpUse)
	return o
}

// floodBankBuild: a low bank of earth and turf along the meadow's landward
// edge (it doesn't use its anchor: the meadow decides where it runs).
func floodBankBuild(w *World, m *Map, _, _ int) *Object {
	in := map[int32]bool{}
	for _, i := range w.plain {
		in[i] = true
	}
	var first *Object
	n := 0
	for _, i := range w.plain {
		x, y := int(i)%m.W, int(i)/m.W
		if m.T[i] != TGrass || w.objAtTile(m, x, y) != nil || n >= 12 {
			continue
		}
		rim := false
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			j := int32((y+d[1])*m.W + x + d[0])
			if m.In(x+d[0], y+d[1]) && !in[j] && m.At(x+d[0], y+d[1]) != TWater {
				rim = true
			}
		}
		if !rim {
			continue
		}
		o := w.put(m, OProp, x, y, 0, 0, single(PaintFloodBank(), 12, 10))
		o.Name = "Flood bank"
		o.Flat = true
		n++
		if first == nil {
			first = o
		}
	}
	w.bankPlain()
	return first
}

// TakeFirewood: from the village woodshed.
func (w *World) TakeFirewood(a *Actor) string {
	ev := w.env()
	if ev.Woodshed <= 0 {
		return "The woodshed's empty. Dorrin fills it in the autumn."
	}
	n := min(3, ev.Woodshed)
	ev.Woodshed -= n
	a.Inv.Add(IFirewood, n)
	return fmt.Sprintf("You take %s from the village woodshed (%d left).", itemCount(IFirewood, n), ev.Woodshed)
}

// ---------------------------------------------------------------------------
// Pictures

func PaintCistern() *Img {
	m := e.NewImage(52, 46)
	st := e.Hex(0x9c958a)
	shadedRect(m, 4, 14, 44, 26, st)
	m.FillRect(2, 10, 48, 6, e.Shade(st, 1.08))
	m.FillRect(6, 4, 40, 7, e.Hex(0x7a5a3a)) // the boarded lid
	for x := 8; x < 46; x += 6 {
		m.FillRect(x, 4, 1, 7, e.Hex(0x5a4028))
	}
	m.FillRect(22, 20, 8, 12, e.Hex(0x3a3a44))
	m.FillRect(23, 21, 6, 4, e.Hex(0x6a8ab0)) // water showing at the dipping hole
	m.FillRect(3, 40, 46, 3, e.Shade(st, 0.7))
	m.Outline(cOutline)
	return m
}

func PaintWoodshed() *Img {
	m := e.NewImage(52, 42)
	roof := e.Hex(0x6a4a30)
	m.FillRect(2, 2, 48, 6, roof)
	m.FillRect(2, 7, 48, 1, e.Shade(roof, 0.7))
	m.FillRect(4, 8, 3, 30, e.Hex(0x5a4028))
	m.FillRect(45, 8, 3, 30, e.Hex(0x5a4028))
	log := e.Hex(0xa87848)
	for row := 0; row < 5; row++ {
		for c := 0; c < 6; c++ {
			x, y := 8+c*6+(row%2)*3, 12+row*5
			if x+5 > 45 {
				continue
			}
			m.FillEllipse(x, y, 5, 5, log)
			m.Set(x+2, y+2, e.Shade(log, 0.7))
		}
	}
	m.FillRect(3, 38, 46, 3, e.Hex(0x4a3a2a))
	m.Outline(cOutline)
	return m
}

func PaintFloodBank() *Img {
	m := e.NewImage(24, 12)
	turf := e.Hex(0x5e8a3a)
	earth := e.Hex(0x7a6040)
	m.FillEllipse(0, 3, 24, 9, earth)
	m.FillEllipse(1, 2, 22, 6, turf)
	m.Set(6, 4, e.Lighten(turf, 0.2))
	m.Set(15, 3, e.Lighten(turf, 0.2))
	return m
}
