package game

import (
	"fmt"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The menus for inventions: working out something new, the record of a
// made thing and what you can do with it, and a chooser for teaching and
// learning.

// stationIdeas: whether something of one's own can be worked out here.
func (w *World) stationIdeas(st Station) bool {
	return len(ideaKindsAt(st)) > 0
}

// ideaKindsAt: the kinds worked out at a station (or, from the journal,
// everything).
func ideaKindsAt(st Station) []string {
	var l []string
	for _, k := range invKinds {
		switch {
		case k.Key == "technique":
			if st < 0 {
				l = append(l, k.Key)
			}
		case st < 0:
			l = append(l, k.Key)
		case k.Where == "station" && k.Station == st:
			l = append(l, k.Key)
		case k.Key == "garment" && (st == StLoom || st == StBench):
			l = append(l, k.Key)
		}
	}
	return l
}

type ideaRow struct {
	label func() string
	lr    func(d int)
	ok    func(g *Game) string
	name  bool
}

// IdeaMenu: working out something new.
type IdeaMenu struct {
	St     Station // -1 from the journal
	Parent string  // your own version of something
	kinds  []string
	kind   int
	base   int
	ing    int
	spec   IdeaSpec
	name   []rune
	row    int
	msg    string
	rows   []ideaRow
	init   bool
	plans  []string
	ideas  []*Invention
}

func (m *IdeaMenu) Name() string { return "idea" }

func cycle(i, d, n int) int {
	if n <= 0 {
		return 0
	}
	return ((i+d)%n + n) % n
}

func (m *IdeaMenu) setup(w *World) {
	m.init = true
	m.kinds = ideaKindsAt(m.St)
	if m.spec.Kind != "" {
		for i, k := range m.kinds {
			if k == m.spec.Kind {
				m.kind = i
			}
		}
	} else {
		m.resetKind(w)
	}
	for _, d := range prefabs {
		if d.Inv == 0 && !d.Stall {
			m.plans = append(m.plans, d.Key)
		}
	}
}

func (m *IdeaMenu) resetKind(w *World) {
	k := invKindOf(m.kinds[m.kind])
	m.spec = IdeaSpec{Kind: k.Key, In: map[ItemID]int{}}
	m.base = 0
	if len(k.Bases) > 0 {
		m.spec.Base = k.Bases[0]
	}
	switch k.Key {
	case "tool":
		m.spec.Mod = "light"
	case "weave":
		m.spec.Mod = "tight"
	case "plan":
		m.spec.Plan, m.spec.Mod = "cottage", "same"
	case "song":
		m.spec.Song = &SongDef{Len: 12}
	case "game":
		m.spec.Game = &GameRules{Track: 20, Pieces: 2, Capture: true}
	case "dance":
		m.spec.Dance, m.spec.Mod, m.spec.Occasion = "reel", "quick", "tavern"
		if l := m.dances(w); len(l) > 0 {
			m.spec.Dance = l[0]
		}
	}
}

// dances: the dances you know, to build on.
func (m *IdeaMenu) dances(w *World) []string {
	var l []string
	d := w.dancesOf(w.Player)
	for _, s := range danceStyles {
		if knows(d, s.Key) {
			l = append(l, s.Key)
		}
	}
	return l
}

func (m *IdeaMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	in := g.In
	if !m.init {
		m.setup(w)
	}
	if in.Pressed(e.ACancel) {
		in.Consume(e.ACancel)
		return true
	}
	m.build(w)
	if in.Pressed(e.AUp) {
		m.row = cycle(m.row, -1, len(m.rows))
	}
	if in.Pressed(e.ADown) {
		m.row = cycle(m.row, 1, len(m.rows))
	}
	for i := range m.rows {
		if mouseIn(g, 150, 76+i*13, 340, 12) && in.MouseClicked(0) {
			in.ConsumeMouse(0)
			if m.row == i && m.rows[i].ok != nil {
				m.msg = m.rows[i].ok(g)
			} else if m.row == i && m.rows[i].lr != nil {
				m.rows[i].lr(1)
			}
			m.row = i
		}
	}
	if m.row >= len(m.rows) {
		m.row = 0
	}
	r := m.rows[m.row]
	if r.name {
		for _, c := range in.Text {
			if len(m.name) < 28 && (c == ' ' || c == '\'' || c == '-' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
				m.name = append(m.name, c)
			}
		}
		for i := 0; i < in.Backspace && len(m.name) > 0; i++ {
			m.name = m.name[:len(m.name)-1]
		}
	}
	if r.lr != nil {
		if in.Pressed(e.ALeft) {
			r.lr(-1)
		}
		if in.Pressed(e.ARight) {
			r.lr(1)
		}
	}
	if in.Pressed(e.AConfirm) && r.ok != nil {
		in.Consume(e.AConfirm)
		m.msg = r.ok(g)
		if m.msg == "#close" {
			return true
		}
	}
	_ = p
	return false
}

// build: the rows for the kind chosen.
func (m *IdeaMenu) build(w *World) {
	p := w.Player
	k := invKindOf(m.kinds[m.kind])
	s := &m.spec
	m.rows = m.rows[:0]
	add := func(label func() string, lr func(int), ok func(*Game) string) {
		m.rows = append(m.rows, ideaRow{label: label, lr: lr, ok: ok})
	}
	// ideas already under way
	m.ideas = m.ideas[:0]
	for _, v := range w.Inventions {
		if !v.Done && v.By == p.ID {
			v := v
			m.ideas = append(m.ideas, v)
			add(func() string { return fmt.Sprintf("Go on with %s (two hours)", v.Name) }, nil, func(g *Game) string {
				msg := w.WorkOn(p, v)
				if !strings.HasPrefix(msg, "You'd") {
					g.PassTime(w.Clock+120, "Working it out...", nil)
				}
				return msg
			})
		}
	}
	add(func() string { return "Kind: " + k.Name }, func(d int) {
		m.kind = cycle(m.kind, d, len(m.kinds))
		m.resetKind(w)
	}, nil)
	if k.Key == "technique" {
		add(func() string { return "Fighting techniques are worked out at the training post." }, nil, nil)
		add(func() string { return "Done" }, nil, func(*Game) string { return "#close" })
		return
	}
	if len(k.Bases) > 0 {
		add(func() string { return "Starting from: " + itemBaseName(s.Base) }, func(d int) {
			m.base = cycle(m.base, d, len(k.Bases))
			s.Base = k.Bases[m.base]
		}, nil)
	}
	switch k.Key {
	case "bake", "dish", "drink", "remedy":
		have := m.stuffs(w)
		add(func() string {
			if len(have) == 0 {
				return "You've nothing to cook with on you."
			}
			id := have[cycle(m.ing, 0, len(have))]
			return fmt.Sprintf("Add: %s (you have %d)", itemBaseName(id), p.Inv.Count(id))
		}, func(d int) { m.ing = cycle(m.ing, d, len(have)) }, func(*Game) string {
			if len(have) == 0 {
				return ""
			}
			id := have[cycle(m.ing, 0, len(have))]
			if s.In[id] >= 3 {
				return "That's plenty of that."
			}
			if s.In[id] == 0 && len(s.In) >= 4 {
				return "Four things is as many as it'll hold."
			}
			s.In[id]++
			return ""
		})
		add(func() string {
			if len(s.In) == 0 {
				return "In it: nothing yet"
			}
			return "In it: " + ingredientCounts(s.In) + " (choose to clear)"
		}, nil, func(*Game) string { s.In = map[ItemID]int{}; return "" })
		if k.Key == "remedy" {
			add(func() string {
				if s.Ill == 0 {
					return "For: any ailment"
				}
				return "For: " + illDef(s.Ill-1).Name
			}, func(d int) { s.Ill = cycle(s.Ill, d, len(illnessDefs)+1) }, nil)
		}
	case "garment":
		add(func() string { return "Dyed: " + dyeName(s.C1) }, func(d int) { s.C1 = dyes[cycle(dyeIndex(s.C1), d, len(dyes))].C }, nil)
		add(func() string { return "Trimmed: " + dyeName(s.C2) }, func(d int) { s.C2 = dyes[cycle(dyeIndex(s.C2), d, len(dyes))].C }, nil)
	case "furniture":
		add(func() string { return "Finish: " + finishName(s.C1) }, func(d int) { s.C1 = finishes[cycle(finishIndex(s.C1), d, len(finishes))].C }, nil)
	case "tool":
		add(func() string { return "The head: " + toolModName(s.Mod) + " (" + toolModWhat(s.Mod) + ")" }, func(d int) {
			s.Mod = toolMods[cycle(modIndex(toolMods, s.Mod), d, len(toolMods))].Key
		}, nil)
	case "plan":
		add(func() string {
			if d := prefabByKey(s.Plan); d != nil {
				return "Drawn from: " + d.Name
			}
			return ""
		}, func(d int) { s.Plan = m.plans[cycle(strIndex(m.plans, s.Plan), d, len(m.plans))] }, nil)
		add(func() string { return "Size: " + planModName(s.Mod) }, func(d int) {
			i := 0
			for j, pm := range planMods {
				if pm.Key == s.Mod {
					i = j
				}
			}
			s.Mod = planMods[cycle(i, d, len(planMods))].Key
		}, nil)
		walls := append([]uint32{0, 0xe8e0d0}, dyeCols()[1:]...)
		add(func() string {
			if s.C1 == 0xe8e0d0 {
				return "Walls: limewashed"
			}
			return "Walls: " + dyeName(s.C1)
		}, func(d int) { s.C1 = walls[cycle(colIndex(walls, s.C1), d, len(walls))] }, nil)
		add(func() string { return "Roof trim: " + dyeName(s.C2) }, func(d int) { s.C2 = dyes[cycle(dyeIndex(s.C2), d, len(dyes))].C }, nil)
	case "weave":
		add(func() string {
			return fmt.Sprintf("Weave (%s): %s, %s", AffNames[p.P.Aff], weaveModName(s.Mod), weaveModWhat(s.Mod))
		}, func(d int) { s.Mod = weaveMods[cycle(modIndex(weaveMods, s.Mod), d, len(weaveMods))].Key }, nil)
	case "song":
		sg := s.Song
		add(func() string { return "Mode: " + songModes[sg.Mode] }, func(d int) { sg.Mode = cycle(sg.Mode, d, 4) }, nil)
		add(func() string { return "Tempo: " + songTempos[sg.Tempo] }, func(d int) { sg.Tempo = cycle(sg.Tempo, d, 3) }, nil)
		add(func() string { return "Shape: " + songShapes[sg.Shape] }, func(d int) { sg.Shape = cycle(sg.Shape, d, 4) }, nil)
		add(func() string { return fmt.Sprintf("Length: %d notes", sg.Len) }, func(d int) {
			sg.Len = []int{8, 12, 16}[cycle(map[int]int{8: 0, 12: 1, 16: 2}[sg.Len], d, 3)]
		}, nil)
		add(func() string { return "Hum it over" }, nil, func(g *Game) string {
			sg.compose(string(m.name))
			if sfx != nil {
				sfx["song:draft"] = []*e.Sound{renderSong(sg)}
				w.Sound("song:draft", p)
			}
			return "It goes: " + sg.notation()
		})
	case "dance":
		ds := m.dances(w)
		add(func() string {
			if b := danceByKey(s.Dance); b != nil {
				return "After the " + b.Name
			}
			return "You know no dance to build on."
		}, func(d int) {
			if len(ds) > 0 {
				s.Dance = ds[cycle(strIndex(ds, s.Dance), d, len(ds))]
			}
		}, nil)
		add(func() string { return "Danced: " + danceMoveWhat(s.Mod) }, func(d int) {
			s.Mod = danceMoves[cycle(modIndex(danceMoves, s.Mod), d, len(danceMoves))].Key
		}, nil)
		add(func() string { return "For: " + occasionName(s.Occasion) }, func(d int) {
			i := 0
			for j, o := range danceOccasions {
				if o.Key == s.Occasion {
					i = j
				}
			}
			s.Occasion = danceOccasions[cycle(i, d, len(danceOccasions))].Key
		}, nil)
	case "game":
		gr := s.Game
		add(func() string { return fmt.Sprintf("Squares to home: %d", gr.Track) }, func(d int) {
			gr.Track = []int{12, 20, 30}[cycle(map[int]int{12: 0, 20: 1, 30: 2}[gr.Track], d, 3)]
		}, nil)
		add(func() string { return fmt.Sprintf("Pieces a side: %d", gr.Pieces) }, func(d int) { gr.Pieces = 1 + cycle(gr.Pieces-1, d, 3) }, nil)
		add(func() string { return "Thrown with: " + throwNames[gr.Throw] }, func(d int) { gr.Throw = cycle(gr.Throw, d, 3) }, nil)
		add(func() string { return "Land on a rival to send it home: " + yesNo(gr.Capture) }, func(int) { gr.Capture = !gr.Capture }, nil)
		add(func() string {
			if gr.Safe == 0 {
				return "Safe squares: none"
			}
			return fmt.Sprintf("Safe squares: every %dth", gr.Safe)
		}, func(d int) { gr.Safe = []int{0, 4, 6}[cycle(map[int]int{0: 0, 4: 1, 6: 2}[gr.Safe], d, 3)] }, nil)
		add(func() string { return "The top throw goes again: " + yesNo(gr.Again) }, func(int) { gr.Again = !gr.Again }, nil)
		add(func() string { return "Home only on the exact count: " + yesNo(gr.Exact) }, func(int) { gr.Exact = !gr.Exact }, nil)
		add(func() string { return "Play it through against yourself" }, nil, func(*Game) string {
			if !gr.valid() {
				return "Those rules wouldn't make a game."
			}
			wins, turns := 0, 0
			for i := 0; i < 20; i++ {
				r := playBoard(gr, [2]float64{0.5, 0.5}, uint64(i*977+gr.Track))
				wins += 1 - r.Winner
				turns += r.Turns
			}
			return fmt.Sprintf("Twenty games: the first player won %d, about %d throws a game.", wins, turns/20)
		})
	}
	m.rows = append(m.rows, ideaRow{label: func() string { return "Name: " + string(m.name) + "_" }, name: true})
	add(func() string { return "Begin, and work at it (two hours)" }, nil, func(g *Game) string {
		sp := *s
		sp.Name = string(m.name)
		if sp.Song != nil {
			sg := *sp.Song
			sg.compose(sp.Name)
			sp.Song = &sg
		}
		if sp.Game != nil {
			gr := *sp.Game
			sp.Game = &gr
		}
		in := map[ItemID]int{}
		for id, n := range sp.In {
			in[id] = n
		}
		sp.In = in
		v, why := w.StartIdea(p, sp)
		if v == nil {
			return why
		}
		if m.Parent != "" {
			v.Parent = m.Parent
			v.History = append(v.History, "Begun as "+firstName(p.Name)+"'s own version of "+m.Parent+".")
		}
		msg := w.WorkOn(p, v)
		if !strings.HasPrefix(msg, "You'd") {
			g.PassTime(w.Clock+120, "Working it out...", nil)
		}
		m.name = nil
		return msg
	})
	add(func() string { return "Done" }, nil, func(*Game) string { return "#close" })
}

// stuffs: what you have on you to cook with.
func (m *IdeaMenu) stuffs(w *World) []ItemID {
	var l []ItemID
	for _, id := range foodStuffs {
		if w.Player.Inv.Count(id) > 0 {
			l = append(l, id)
		}
	}
	return l
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
func dyeIndex(c uint32) int {
	for i, d := range dyes {
		if d.C == c {
			return i
		}
	}
	return 0
}
func finishIndex(c uint32) int {
	for i, d := range finishes {
		if d.C == c {
			return i
		}
	}
	return 0
}
func dyeCols() []uint32 {
	var l []uint32
	for _, d := range dyes {
		l = append(l, d.C)
	}
	return l
}
func colIndex(l []uint32, c uint32) int {
	for i, x := range l {
		if x == c {
			return i
		}
	}
	return 0
}
func modIndex(l []struct{ Key, Name, What string }, k string) int {
	for i, m := range l {
		if m.Key == k {
			return i
		}
	}
	return 0
}
func strIndex(l []string, s string) int {
	for i, x := range l {
		if x == s {
			return i
		}
	}
	return 0
}

func (m *IdeaMenu) Draw(g *Game, fb *Img) {
	if !m.init {
		return
	}
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 130, 40, 380, 300)
	title := "Something of your own"
	if m.Parent != "" {
		title = "Your own version of " + m.Parent
	}
	header(fb, 146, 48, title)
	fb.Text(146, 62, "Up/Down to choose, Left/Right to change, Enter to act; type a name.", uiInk2, 1)
	for i, r := range m.rows {
		y := 76 + i*13
		if y > 290 {
			break
		}
		col := uiInk
		if i == m.row {
			fb.FillRect(146, y-2, 350, 12, uiGold)
			col = uiSel
		}
		l := r.label()
		if r.lr != nil {
			l = "< " + l + " >"
		}
		fb.Text(150, y, l, col, 1)
	}
	for i, l := range e.Wrap(m.msg, 350) {
		if i < 3 {
			fb.Text(146, 300+i*10, l, uiSel, 1)
		}
	}
}

// ---------------------------------------------------------------------------
// The record of a made thing

// InventionView: everything kept about it, and what you can do with it.
type InventionView struct {
	C      creation
	l      list
	acts   []func(g *Game) string
	msg    string
	scroll int
}

func (m *InventionView) Name() string { return "inventionview" }

func (m *InventionView) Update(g *Game) bool {
	w := g.W
	p := w.Player
	c := m.C
	au := c.au()
	v, _ := c.(*Invention)
	var items []string
	m.acts = nil
	add := func(s string, f func(g *Game) string) {
		items = append(items, s)
		m.acts = append(m.acts, f)
	}
	mine := hasIt(c, p)
	if v != nil && !v.Done && v.By == p.ID {
		add("Work at it (two hours)", func(g *Game) string {
			msg := w.WorkOn(p, v)
			if !strings.HasPrefix(msg, "You'd") {
				g.PassTime(w.Clock+120, "Working it out...", nil)
			}
			return msg
		})
	}
	if mine && !au.Written {
		add("Write it down in your journal", func(g *Game) string { return w.WriteCreation(p, c) })
	}
	if mine && c.kindKey() != "weave" {
		add("Show it to whoever's about", func(g *Game) string { return w.Demonstrate(p, c) })
	}
	if v != nil && mine && v.Done && v.By == p.ID {
		add("Go over it again, to better it", func(g *Game) string { return w.Refine(p, v, "quality") })
	}
	if v != nil && v.Kind == "weave" && mine {
		if p.P.Weave == v.ID {
			add("Cast as you always did", func(g *Game) string { p.P.Weave = 0; return "You go back to the weave you were taught." })
		} else {
			add("Cast with this weave", func(g *Game) string {
				p.P.Weave = v.ID
				return "Your spells go by " + v.Name + " now."
			})
		}
	}
	if v != nil && v.Song != nil && mine {
		add("Play it here", func(g *Game) string { return w.PlaySong(p, v) })
	}
	if v != nil && v.Done && mine && v.Kind != "weave" {
		add("Make your own version of it", func(g *Game) string {
			sp := IdeaSpec{Kind: v.Kind, Base: v.Base, In: map[ItemID]int{}, Ill: v.Ill, C1: v.C1, C2: v.C2, Mod: v.Mod, Plan: v.Plan, Dance: v.Dance, Occasion: v.Occasion}
			for id, n := range v.In {
				sp.In[id] = n
			}
			if v.Song != nil {
				sg := *v.Song
				sp.Song = &sg
			}
			if v.Game != nil {
				gr := *v.Game
				sp.Game = &gr
			}
			g.UI.open(&IdeaMenu{St: -1, Parent: v.Name, spec: sp})
			return ""
		})
	}
	add("Back", func(g *Game) string { return "#close" })
	m.l.items = items
	m.l.off = make([]bool, len(items))
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 340, 250, 180, 12, 7
	r := m.l.update(g)
	if r == -2 {
		return true
	}
	if r >= 0 && r < len(m.acts) {
		msg := m.acts[r](g)
		if msg == "#close" {
			return true
		}
		if msg != "" {
			m.msg = msg
		}
	}
	if g.In.Pressed(e.AUp) && g.In.Pressed(e.AMenu) {
		m.scroll = max(0, m.scroll-1)
	}
	return false
}

// recordLines: §125, all of it.
func (w *World) recordLines(c creation) []string {
	au := c.au()
	k := invKindOf(c.kindKey())
	l := []string{
		fmt.Sprintf("%s: %s.", k.Name, capFirst(c.what(w))),
		fmt.Sprintf("Made by %s, %s, at %s.", au.ByName, dateOfDay(au.Day), orStr(au.Place, "somewhere unrecorded")),
	}
	if au.Needs != "" {
		l = append(l, "It asks: "+au.Needs+".")
	}
	if lin := w.lineage(c); len(lin) > 0 {
		l = append(l, "Descended from: "+strings.Join(lin, ", from ")+".")
	}
	if au.Significant {
		l = append(l, "It's become part of how folk live.")
	}
	if au.Lost {
		l = append(l, "No one living knows it now.")
	}
	if len(au.Places) > 0 {
		l = append(l, "Known in: "+strings.Join(au.Places, ", ")+".")
	}
	for _, h := range au.History {
		l = append(l, "  "+h)
	}
	for _, md := range au.Mods {
		l = append(l, "  Changed: "+md)
	}
	if n := len(au.Learned); n > 0 {
		l = append(l, fmt.Sprintf("Learnt by %d:", n+au.LearnedMore))
		for i := max(0, n-6); i < n; i++ {
			lr := au.Learned[i]
			l = append(l, fmt.Sprintf("  %s, %s (%s)", lr.Who, lr.How, dateOfDay(lr.Day)))
		}
	}
	return l
}

func orStr(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func (m *InventionView) Draw(g *Game, fb *Img) {
	w := g.W
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 60, 30, 520, 320)
	header(fb, 76, 38, m.C.au().Name)
	y := 56
	for _, ln := range w.recordLines(m.C) {
		for _, ll := range e.Wrap(ln, 490) {
			if y < 244 {
				fb.Text(76, y, ll, uiInk, 1)
				y += 10
			}
		}
	}
	m.l.draw(fb, uiInk)
	for i, ll := range e.Wrap(m.msg, 250) {
		if i < 6 {
			fb.Text(76, 254+i*10, ll, uiSel, 1)
		}
	}
}

// inventionRows: the journal's page of inventions.
func (w *World) inventionRows() ([]string, []creation, []*Invention) {
	p := w.Player
	rows := []string{"Work out something new..."}
	var cs []creation
	var ideas []*Invention
	cs = append(cs, nil)
	for _, v := range w.Inventions {
		if !v.Done && v.By == p.ID {
			rows = append(rows, "(under way) "+v.Name)
			cs = append(cs, v)
			ideas = append(ideas, v)
		}
	}
	var known, heard []creation
	home := w.homeName()
	for _, c := range w.creations() {
		switch {
		case hasIt(c, p):
			known = append(known, c)
		case hasStr(c.au().Places, home) || c.au().By != 0:
			heard = append(heard, c)
		}
	}
	sort.SliceStable(known, func(i, j int) bool { return known[i].au().Name < known[j].au().Name })
	sort.SliceStable(heard, func(i, j int) bool { return heard[i].au().Name < heard[j].au().Name })
	for _, c := range known {
		rows = append(rows, fmt.Sprintf("%s (%s)", c.au().Name, invKindOf(c.kindKey()).Noun))
		cs = append(cs, c)
	}
	for _, c := range heard {
		rows = append(rows, fmt.Sprintf("  heard of: %s", c.au().Name))
		cs = append(cs, c)
	}
	return rows, cs, ideas
}

// ---------------------------------------------------------------------------
// A chooser, for teaching and learning

type PickMenu struct {
	Title string
	Items []string
	Acts  []func(g *Game) string
	l     list
	msg   string
}

func (m *PickMenu) Name() string { return "pick" }

func (m *PickMenu) Update(g *Game) bool {
	m.l.items = append(append([]string(nil), m.Items...), "Never mind")
	m.l.off = make([]bool, len(m.l.items))
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = ScreenW/2-150, 110, 300, 13, 12
	c := m.l.update(g)
	if c == -2 || c == len(m.Items) {
		return true
	}
	if c >= 0 && c < len(m.Acts) {
		m.msg = m.Acts[c](g)
		g.W.Toast(m.msg, 0xffe0a0)
		return true
	}
	return false
}

func (m *PickMenu) Draw(g *Game, fb *Img) {
	panel(fb, ScreenW/2-160, 86, 320, 40+min(len(m.Items)+1, 12)*13)
	fb.Text(ScreenW/2-150, 94, m.Title, uiSel, 1)
	m.l.draw(fb, uiInk)
}

// inventionTalk: the talk options inventions add.
func (g *Game) inventionTalk(npc *Actor, add func(string, func() string)) {
	w := g.W
	p := w.Player
	if npc.NPC == nil {
		return
	}
	var teach, learn, games []creation
	for _, c := range w.creations() {
		switch {
		case hasIt(c, p) && !hasIt(c, npc) && c.canLearn(w, npc) && c.kindKey() != "technique": // (techniques: their own option)
			teach = append(teach, c)
		case hasIt(c, npc) && !hasIt(c, p) && c.canLearn(w, p):
			learn = append(learn, c)
		}
		if v, ok := c.(*Invention); ok && v.Game != nil && (hasIt(c, p) || hasIt(c, npc)) {
			games = append(games, c)
		}
	}
	if len(teach) > 0 && npc.NPC.R(p.ID).Aff >= 15 {
		add("Teach them something of yours", func() string {
			pm := &PickMenu{Title: "Teach " + firstName(npc.Name) + "..."}
			for _, c := range teach {
				c := c
				pm.Items = append(pm.Items, c.au().Name+" ("+invKindOf(c.kindKey()).Noun+")")
				pm.Acts = append(pm.Acts, func(g *Game) string { return w.TeachCreation(p, npc, c) })
			}
			g.UI.open(pm)
			return ""
		})
	}
	if len(learn) > 0 {
		add("Ask them to show you something they know", func() string {
			pm := &PickMenu{Title: "Ask " + firstName(npc.Name) + " to show you..."}
			for _, c := range learn {
				c := c
				pm.Items = append(pm.Items, c.au().Name+" ("+invKindOf(c.kindKey()).Noun+", "+c.au().ByName+"'s)")
				pm.Acts = append(pm.Acts, func(g *Game) string { return w.LearnCreation(npc, p, c) })
			}
			g.UI.open(pm)
			return ""
		})
	}
	if len(games) > 0 && npc.NPC.R(p.ID).Aff >= 0 && !npc.NPC.Sick.bedridden() {
		add("Play a board game", func() string {
			pm := &PickMenu{Title: "Play with " + firstName(npc.Name) + "..."}
			for _, c := range games {
				v := c.(*Invention)
				pm.Items = append(pm.Items, v.Name)
				pm.Acts = append(pm.Acts, func(g *Game) string { return w.PlayBoardGame(npc, v) })
			}
			g.UI.open(pm)
			return ""
		})
	}
}
