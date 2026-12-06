package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Village works. Thistledown improves itself one project at a time: lamps
// for the river road, benches by the chapel path, a well for the east
// lane, a wayside shrine on the north road, and flower beds for the square.
// The notice board shows what the current project still needs; villagers
// chip in now and then, and anything you give from your pack goes straight
// to it. When a project is finished it's built where everyone can see it,
// the village celebrates on the notice board, and if you gave a good share
// the elder writes to thank you.

type workDef struct {
	Key, Title string
	Short      string // in a sentence: "the road lamps"
	Desc       string
	Needs      map[ItemID]int
	Anchors    [][2]int // where things go up
	Build      func(w *World, m *Map, tx, ty int) *Object
	Exact      bool                // indoors: exactly at the anchors, if the floor's clear
	When       func(w *World) bool // learnt from hard times: comes first once wanted
}

var workDefs = []workDef{
	{"lamps", "Lamps for the Wend road", "the road lamps", "The road west to the bridge is black as pitch after dusk. Four lamps would see folk home.",
		map[ItemID]int{IIronIngot: 4, IFirewood: 6}, [][2]int{{42, 46}, {36, 46}, {30, 46}, {26, 44}},
		func(w *World, m *Map, tx, ty int) *Object {
			w.lamp(m, tx, ty)
			return m.Objects[len(m.Objects)-1]
		}, false, nil},
	{"benches", "Benches by the chapel path", "the chapel-path benches", "The old folk can't manage the chapel hill without a rest on the way.",
		map[ItemID]int{IWood: 8}, [][2]int{{53, 21}, {53, 24}},
		func(w *World, m *Map, tx, ty int) *Object {
			bn := w.put(m, OBench, tx, ty, 2, 1, single(PaintBench(true), 25, 26))
			bn.addSpot(-12, -2, DirDown, SpSit).addSpot(12, -2, DirDown, SpSit)
			return bn
		}, false, nil},
	{"well", "A well for the east lane", "the east-lane well", "The east lane carries every drop from the square. A well of its own would save a lot of backs.",
		map[ItemID]int{IStone: 16, IWood: 4, IRope: 1}, [][2]int{{86, 47}},
		func(w *World, m *Map, tx, ty int) *Object {
			wl := w.put(m, OWell, tx, ty, 2, 1, single(PaintWell(), 26, 60))
			wl.addSpot(0, 14, DirUp, SpUse)
			return wl
		}, false, nil},
	{"shrine", "A wayside shrine", "the wayside shrine", "Travellers on the north road ask for somewhere to stop and say a word for a safe journey.",
		map[ItemID]int{IStone: 12, ICrystal: 1, IFlowers: 3}, [][2]int{{52, 17}},
		func(w *World, m *Map, tx, ty int) *Object {
			o := w.put(m, OShrine, tx, ty, 1, 1, single(PaintShrine(), 12, 40))
			o.Light, o.LightC, o.Lit = 40, 0xffd080, true
			return o
		}, false, nil},
	{"flowers", "Flower beds for the square", "the flower beds", "The square looks bare at the market end. Beds of flowers would cheer the whole village.",
		map[ItemID]int{IFlowers: 6, ISeeds: 4}, [][2]int{{52, 53}, {55, 53}, {65, 53}, {68, 53}, {58, 54}, {62, 54}},
		func(w *World, m *Map, tx, ty int) *Object {
			cols := []uint32{0xe05a7a, 0xf0d040, 0xa060e0, 0xf08a3a}
			col := cols[(tx+ty)%len(cols)]
			f := w.put(m, OFlowers, tx, ty, 0, 0, &Art{Frames: []*Img{PaintFlowers(col, uint32(tx*7+ty), 0), PaintFlowers(col, uint32(tx*7+ty), 1)}, OX: 12, OY: 16})
			f.AnimRate, f.Flat = 1.2, true
			return f
		}, false, nil},
	{"infirmary", "Sick beds at the chapel", "the sick beds", "When the fever comes there's one cot at the chapel and a queue for it. Two more beds would let Brother Aldo keep the very ill where he can watch them.",
		map[ItemID]int{IWood: 6, ICloth: 4, IHerb: 6, IBandage: 2}, [][2]int{{71, 8}, {72, 10}},
		infirmaryBuild, true, nil},
	{Key: "cistern", Title: "A rain cistern by the square", Short: "the rain cistern",
		Desc:    "After the dry summer the elder wants a stone cistern to catch the rain off the chapel roof, so the gardens and Gil's fields have water when the wells can't spare it.",
		Needs:   map[ItemID]int{IStone: 20, IWood: 4, IRope: 1},
		Anchors: [][2]int{{58, 49}}, Build: cisternBuild, When: (*World).cisternWanted},
	{Key: "woodshed", Title: "A village woodshed", Short: "the woodshed",
		Desc:    "After the hard winter, a shed by the woodcutter's that Dorrin fills each autumn, so nobody's hearth goes cold.",
		Needs:   map[ItemID]int{IWood: 10, IFirewood: 10},
		Anchors: [][2]int{{83, 40}}, Build: woodshedBuild, When: (*World).woodshedWanted},
	{Key: "floodbank", Title: "A flood bank by the shallows", Short: "the flood bank",
		Desc:    "The Wend took the low meadow in the great flood. A bank of earth and stone along the margin will keep it from taking more.",
		Needs:   map[ItemID]int{IStone: 16, IWood: 6},
		Anchors: nil, Build: floodBankBuild, When: (*World).floodBankWanted},
}

// Work is a project's progress.
type Work struct {
	Key     string
	Have    map[ItemID]int
	Mine    int      // how much of it came from the player
	Done    bool     `json:",omitempty"`
	DoneDay int      `json:",omitempty"`
	Placed  [][2]int `json:",omitempty"` // where it was built
}

func workDefFor(key string) *workDef {
	for i := range workDefs {
		if workDefs[i].Key == key {
			return &workDefs[i]
		}
	}
	return nil
}

// currentWork: the project under way (started on first use). Works the
// village has learnt it needs from hard times come first.
func (w *World) currentWork() *Work {
	for i := range workDefs {
		d := &workDefs[i]
		if d.When == nil || !d.When(w) {
			continue
		}
		var wk *Work
		for _, x := range w.Works {
			if x.Key == d.Key {
				wk = x
			}
		}
		if wk == nil {
			wk = &Work{Key: d.Key, Have: map[ItemID]int{}}
			w.Works = append(w.Works, wk)
		}
		if !wk.Done {
			return wk
		}
	}
	if w.Pol != nil && w.Pol.WorkFirst != "" {
		if d := workDefFor(w.Pol.WorkFirst); d != nil && d.When == nil {
			var wk *Work
			for _, x := range w.Works {
				if x.Key == d.Key {
					wk = x
				}
			}
			if wk == nil {
				wk = &Work{Key: d.Key, Have: map[ItemID]int{}}
				w.Works = append(w.Works, wk)
			}
			if !wk.Done {
				return wk // the council's choice
			}
		}
	}
	for i := range workDefs {
		if workDefs[i].When != nil {
			continue
		}
		var wk *Work
		for _, x := range w.Works {
			if x.Key == workDefs[i].Key {
				wk = x
			}
		}
		if wk == nil {
			wk = &Work{Key: workDefs[i].Key, Have: map[ItemID]int{}}
			w.Works = append(w.Works, wk)
		}
		if !wk.Done {
			return wk
		}
	}
	return nil
}

func (w *World) currentWorkIs(key string) bool {
	wk := w.currentWork()
	return wk != nil && wk.Key == key
}

func (wk *Work) needs() []ItemID {
	d := workDefFor(wk.Key)
	var ids []ItemID
	for id := range d.Needs {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (wk *Work) total() (have, need int) {
	d := workDefFor(wk.Key)
	for id, n := range d.Needs {
		need += n
		have += min(n, wk.Have[id])
	}
	return
}

// GiveToWorks hands over whatever the project still needs from the
// player's pack.
func (w *World) GiveToWorks(p *Actor) string {
	wk := w.currentWork()
	if wk == nil {
		return "Every project is finished. Thistledown thanks you."
	}
	d := workDefFor(wk.Key)
	var gave []string
	for _, id := range wk.needs() {
		want := d.Needs[id] - wk.Have[id]
		n := min(want, p.Inv.Count(id))
		if n <= 0 {
			continue
		}
		p.Inv.Take(id, n)
		wk.Have[id] += n
		wk.Mine += n
		gave = append(gave, itemCount(id, n))
	}
	if len(gave) == 0 {
		return "You've nothing " + d.Short + " need just now."
	}
	msg := "You give " + strings.Join(gave, ", ") + " towards " + d.Short + "."
	if w.finishWork(wk) {
		msg += " That's everything!"
	}
	return msg
}

// worksDay: villagers chip in now and then.
func (w *World) worksDay() {
	wk := w.currentWork()
	if wk == nil || !w.amb().Chance(0.3) {
		return
	}
	d := workDefFor(wk.Key)
	var short []ItemID
	for _, id := range wk.needs() {
		if wk.Have[id] < d.Needs[id] {
			short = append(short, id)
		}
	}
	var folk []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !a.Removed && !a.NPC.Dead && a.NPC.Role != RoleChild && a.NPC.Away == "" {
			folk = append(folk, a)
		}
	}
	if len(short) == 0 || len(folk) == 0 {
		return
	}
	id := short[w.amb().Intn(len(short))]
	who := folk[w.amb().Intn(len(folk))]
	n := min(d.Needs[id]-wk.Have[id], 1+w.amb().Intn(2))
	wk.Have[id] += n
	w.PostNotice(fmt.Sprintf("Day %d: %s gave %s towards %s.", w.Day(), who.Name, itemCount(id, n), d.Short))
	w.finishWork(wk)
}

// finishWork builds the project once everything's in.
func (w *World) finishWork(wk *Work) bool {
	if wk.Done {
		return false
	}
	have, need := wk.total()
	if have < need {
		return false
	}
	d := workDefFor(wk.Key)
	wk.Done, wk.DoneDay = true, w.dayIndex()
	wk.Placed = nil
	if len(d.Anchors) == 0 && d.Build(w, w.Over, 0, 0) != nil {
		wk.Placed = append(wk.Placed, [2]int{0, 0}) // it finds its own ground
	}
	for _, an := range d.Anchors {
		if d.Exact {
			if w.floorClear(w.Over, an[0], an[1]) && d.Build(w, w.Over, an[0], an[1]) != nil {
				wk.Placed = append(wk.Placed, an)
			}
			continue
		}
		if tx, ty, ok := w.freeSpotNear(w.Over, an[0], an[1]); ok {
			d.Build(w, w.Over, tx, ty)
			wk.Placed = append(wk.Placed, [2]int{tx, ty})
		}
	}
	w.PostNotice(fmt.Sprintf("Day %d: Work on %s is finished! Thank you, everyone who gave.", w.Day(), d.Short))
	w.ChronicleKind(HDiscovery, 1, "Thistledown finished "+d.Short+".")
	p := w.Player
	if p != nil && p.P != nil && need > 0 && float64(wk.Mine)/float64(need) >= 0.3 {
		w.AddFame(2)
		for _, a := range w.Actors {
			if a.NPC != nil && a.Kind == KNPC && !a.Removed && a.NPC.R(p.ID).Fam >= 10 {
				r := a.NPC.R(p.ID)
				r.Aff = math.Min(100, r.Aff+2)
			}
		}
		if voice := w.villageVoice(); voice != nil {
			m := w.mailFrom(voice, d.Title, "Everyone knows who gave the most towards "+d.Short+". The work's done, and it's grand. The village is in your debt, and I am too.")
			m.Day = w.dayIndex()
			w.sendLetter(m)
		}
	}
	return true
}

// freeSpotNear: the nearest open square to a spot, for building on.
func (w *World) freeSpotNear(m *Map, ax, ay int) (int, int, bool) {
	// beside the road rather than on it, if there's room
	for _, grassOnly := range []bool{true, false} {
		if tx, ty, ok := w.freeSpotNearOn(m, ax, ay, grassOnly); ok {
			return tx, ty, true
		}
	}
	return 0, 0, false
}

func (w *World) freeSpotNearOn(m *Map, ax, ay int, grassOnly bool) (int, int, bool) {
	for r := 0; r <= 4; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if iabs(dx) != r && iabs(dy) != r {
					continue
				}
				tx, ty := ax+dx, ay+dy
				if !m.In(tx, ty) || !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || m.At(tx, ty).IsWater() {
					continue
				}
				if grassOnly && m.At(tx, ty) != TGrass {
					continue
				}
				clear := true
				for yy := ty - 1; yy <= ty+1 && clear; yy++ {
					for xx := tx - 1; xx <= tx+1; xx++ {
						if w.objAt(m, xx, yy) || m.BldAt(xx, yy) >= 0 {
							clear = false
							break
						}
					}
				}
				if clear {
					return tx, ty, true
				}
			}
		}
	}
	return 0, 0, false
}

// rebuildWorks puts finished projects back after loading.
func (w *World) rebuildWorks() {
	for _, wk := range w.Works {
		d := workDefFor(wk.Key)
		if d == nil || !wk.Done {
			continue
		}
		for _, p := range wk.Placed {
			d.Build(w, w.Over, p[0], p[1])
		}
	}
}

// PaintShrine: a little stone shrine with a lamp in its niche.
func PaintShrine() *Img {
	m := e.NewImage(24, 42)
	st := e.Hex(0xa49c90)
	shadedRect(m, 3, 12, 18, 28, st)
	m.FillRect(1, 8, 22, 5, e.Shade(st, 0.85))
	m.FillRect(5, 4, 14, 5, e.Shade(st, 0.95))
	m.FillRect(9, 0, 6, 5, e.Shade(st, 0.9))
	m.FillRect(8, 17, 8, 11, e.Hex(0x2a2430))
	m.FillEllipse(10, 21, 4, 5, e.Hex(0xffd070))
	m.Set(11, 20, e.Hex(0xfff4c0))
	m.FillRect(2, 38, 20, 3, e.Shade(st, 0.7))
	m.Outline(cOutline)
	return m
}

// PrayAtShrine: a word for a safe road, once a day.
func (w *World) PrayAtShrine(a *Actor) string {
	a.PlayAnim(AnPray, HNone, 2)
	if a.P.ShrineDay == w.today1() {
		return "You bow your head a moment."
	}
	a.P.ShrineDay = w.today1()
	a.HP = math.Min(a.MaxHP, a.HP+a.MaxHP*0.2)
	a.St = a.MaxSt
	w.Grow(a, "resolve", 0.4, 0)
	w.Emit(a.Map, PMagic, a.X, a.Y-20, 10, 10, 0xfff0a0)
	return "You say a word for the road ahead. You feel steadier. (+Resolve, some health)"
}

// WorksMenu: the current project and what it still needs.
type WorksMenu struct{ msg string }

func (m *WorksMenu) Name() string { return "works" }
func (m *WorksMenu) Update(g *Game) bool {
	in := g.In
	if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		return true
	}
	if in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) || in.MouseClicked(0) && mouseIn(g, 380, 288, 140, 16) {
		in.Consume(e.AConfirm)
		in.Consume(e.AInteract)
		in.ConsumeMouse(0)
		if g.W.currentWork() == nil {
			return true
		}
		m.msg = g.W.GiveToWorks(g.W.Player)
	}
	return false
}
func (m *WorksMenu) Draw(g *Game, fb *Img) {
	w := g.W
	p := w.Player
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 110, 40, 420, 270)
	header(fb, 126, 48, "Village works")
	wk := w.currentWork()
	y := 76
	if wk == nil {
		fb.Text(126, y, "Every project is finished. Thistledown has never looked better.", uiInk, 1)
	} else {
		d := workDefFor(wk.Key)
		fb.Text(126, y, d.Title, uiSel, 1)
		y += 14
		for _, l := range e.Wrap(d.Desc, 390) {
			fb.Text(126, y, l, uiInk, 1)
			y += 10
		}
		y += 8
		for _, id := range wk.needs() {
			need := d.Needs[id]
			have := min(need, wk.Have[id])
			fb.Draw(Items[id].Icon, 126, y-3)
			fb.Text(146, y, fmt.Sprintf("%s  %d / %d", Items[id].Name, have, need), uiInk, 1)
			bar(fb, 300, y+1, 120, 6, float64(have), float64(need), 0x7ad07a, "")
			if c := p.Inv.Count(id); c > 0 && have < need {
				fb.Text(430, y, fmt.Sprintf("(you have %d)", c), uiInk2, 1)
			}
			y += 18
		}
		fb.FillRect(380, 288, 140, 16, uiGold)
		fb.RectLine(380, 288, 140, 16, uiDark)
		fb.TextCentered(450, 292, "Give what you have", uiInk, 1)
	}
	var done []string
	for _, x := range w.Works {
		if x.Done {
			done = append(done, workDefFor(x.Key).Title)
		}
	}
	if len(done) > 0 {
		fb.Text(126, 240, "Finished: "+strings.Join(done, "; "), uiInk2, 1)
	}
	if m.msg != "" {
		for i, l := range e.Wrap(m.msg, 240) {
			fb.Text(126, 262+i*10, l, uiSel, 1)
		}
	}
}
