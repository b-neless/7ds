package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Techniques of one's own. Someone advanced in a style can work out
// something new in it, built only from what fighting really allows: a
// guard that lets less through, a step that costs less breath, a cut that
// lands harder, a heavy blow that lands harder still, or a turn that gives
// a wider moment to parry. It takes hours at the post or the dummies, it
// gets a name, and it's a real thing in the world: whoever knows it fights
// with it, it can be taught to someone who practises the style, written
// down in a journal, and passed down; when the last person who knows it
// dies, it's lost. The valley's own masters work things out too, now and
// then, and teach them on.

// Invented: a technique someone made.
type Invented struct {
	Style, Kind string
	Mag         float64
	Authorship  // the record it keeps (inventions.go)
}

var techKinds = []struct{ Key, Name, What string }{
	{"guard", "guard", "blocks let less through"},
	{"step", "step", "dodging costs less breath"},
	{"cut", "cut", "strikes land harder"},
	{"blow", "heavy blow", "heavy blows land harder still"},
	{"turn", "turn", "a wider moment to parry"},
}

func techKindWhat(k string) string {
	for _, t := range techKinds {
		if t.Key == k {
			return t.What
		}
	}
	return ""
}

const inventLevel = 65

// knowsInvented: the techniques of this kind someone knows, in the style
// they're fighting in right now; their summed effect.
func (w *World) inventedFor(a *Actor, kind string) float64 {
	if a == nil || len(w.Techniques) == 0 {
		return 0
	}
	s := w.activeStyle(a)
	if s == nil {
		return 0
	}
	m := 0.0
	for _, t := range w.Techniques {
		if t.Style == s.Key && t.Kind == kind && hasInt(t.Known, a.ID) {
			m += t.Mag
		}
	}
	return math.Min(0.3, m)
}

// canInvent: "" if someone could work out something new in their style.
func (w *World) canInvent(a *Actor) string {
	s := w.activeStyle(a)
	if s == nil {
		return "You need a style of your own to build on."
	}
	if l := w.styleLevel(a, s.Key); l < inventLevel {
		return fmt.Sprintf("You're %s in %s. Something of your own comes once you're advanced.", youAre(l), s.Name)
	}
	return ""
}

// Invent: hours of working something out; it's yours, named.
func (w *World) Invent(a *Actor, kind, name string) (*Invented, string) {
	if why := w.canInvent(a); why != "" {
		return nil, why
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, "It needs a name."
	}
	if techKindWhat(kind) == "" {
		return nil, "That isn't something a body can do in a fight."
	}
	s := w.activeStyle(a)
	for _, t := range w.Techniques {
		if strings.EqualFold(t.Name, name) {
			return nil, "There's already a technique called that."
		}
		if t.By == a.ID && t.Style == s.Key && t.Kind == kind && !t.Lost {
			return nil, fmt.Sprintf("You've already made a %s of your own in %s: %s.", techKindName(kind), s.Name, t.Name)
		}
	}
	l := w.styleLevel(a, s.Key)
	t := &Invented{Style: s.Key, Kind: kind, Mag: 0.05 + 0.1*math.Min(1, (l-inventLevel)/(100-inventLevel))}
	t.Name, t.By, t.ByName, t.Day = name, a.ID, a.Name, w.dayIndex()
	t.Place = w.placeOf(a)
	t.Needs = fmt.Sprintf("%s %d", s.Name, 30)
	t.History = []string{fmt.Sprintf("%s: worked out over hours at %s.", dateOfDay(w.dayIndex()), t.Place)}
	w.learnt(&t.Authorship, a, "made it")
	w.notePlace(&t.Authorship, w.homeName())
	w.Techniques = append(w.Techniques, t)
	w.ChronicleKind(HDiscovery, 2, fmt.Sprintf("%s devised %s, a %s of the %s style: %s.", a.Name, t.Name, techKindName(kind), s.Name, techKindWhat(kind)), a.ID)
	return t, ""
}

func techKindName(k string) string {
	for _, t := range techKinds {
		if t.Key == k {
			return t.Name
		}
	}
	return k
}

// TeachInvented: passing one on to someone who practises the style.
func (w *World) TeachInvented(from, to *Actor, t *Invented) string {
	if !hasInt(t.Known, from.ID) {
		return "You don't know it yourself."
	}
	if hasInt(t.Known, to.ID) {
		return firstName(to.Name) + " knows it already."
	}
	if w.styleLevel(to, t.Style) < 30 {
		return fmt.Sprintf("%s would need to be well into %s first.", firstName(to.Name), styleByKey(t.Style).Name)
	}
	if to.NPC != nil && to.NPC.R(from.ID).Aff < 15 {
		return firstName(to.Name) + " isn't interested in learning from you."
	}
	w.learnt(&t.Authorship, to, "taught by "+from.Name)
	if to.NPC != nil {
		to.NPC.Remember(w, MemHelped, from.ID, 0.4, "taught me "+t.Name)
		to.NPC.R(from.ID).Respect = math.Min(100, to.NPC.R(from.ID).Respect+8)
	}
	return fmt.Sprintf("You show %s %s until they have it. It'll outlive you now, as long as they pass it on.", firstName(to.Name), t.Name)
}

// WriteTechnique: down in your journal, for whoever reads it after.
func (w *World) WriteTechnique(a *Actor, t *Invented) string {
	if w.ownJournal(a) == nil {
		return "You've no journal to write it in."
	}
	w.WriteEntry(a, fmt.Sprintf("%s, a %s of %s: %s. %s", t.Name, techKindName(t.Kind), styleByKey(t.Style).Name, techKindWhat(t.Kind), techHowTo(t)))
	t.Written = true
	return "You write it down: the stance, the timing, the count. Whoever has this journal after you will have it."
}

func techHowTo(t *Invented) string {
	switch t.Kind {
	case "guard":
		return "Take the blow on the forte, and turn the wrist as it lands."
	case "step":
		return "Small steps; let the weight do the moving, not the legs."
	case "cut":
		return "Strike from the hip, not the shoulder, and finish the line."
	case "blow":
		return "Wind it from the back foot and drop into it."
	}
	return "Meet the blade early, before it has its strength."
}

// LearnFromWriting: reading a written technique in a journal, if you know
// the style well enough to follow it.
func (w *World) LearnFromWriting(a *Actor, j *Journal) string {
	learned := []string{}
	for _, t := range w.Techniques {
		if !t.Written || hasInt(t.Known, a.ID) || t.Lost && len(t.Known) > 0 {
			continue
		}
		for _, en := range j.Entries {
			if strings.HasPrefix(en.Text, t.Name+", a ") && w.styleLevel(a, t.Style) >= 30 && !hasInt(t.Known, a.ID) {
				w.learnt(&t.Authorship, a, "from "+j.Author+"'s journal")
				learned = append(learned, t.Name)
			}
		}
	}
	learned = append(learned, w.learnFromJournal(a, j)...)
	if len(learned) == 0 {
		return ""
	}
	return "From the writing you work out " + strings.Join(learned, " and ") + "."
}

// techniquesDay: masters work things out and teach them; the dead take
// with them what nobody else knows.
func (w *World) techniquesDay() {
	for _, t := range w.Techniques {
		var keep []int
		for _, id := range t.Known {
			if a := w.actorByID(id); a != nil && (a.P != nil && !a.P.Dead || a.NPC != nil && !a.NPC.Dead) {
				keep = append(keep, id)
			}
		}
		if len(keep) == 0 && !t.Lost {
			t.Lost = true
			if t.Written {
				w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s is known to no one living now, but it's written down.", t.Name))
			} else {
				w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s died with the last who knew it.", t.Name))
			}
		}
		t.Known = keep
	}
	// a villager master, now and then
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || n.Dead {
			continue
		}
		s := w.activeStyle(a)
		if s == nil || w.styleLevel(a, s.Key) < 85 || hash01(fmt.Sprintf("inv:%d:%d", a.ID, w.dayIndex())) > 0.004 {
			continue
		}
		kind := techKinds[int(hash01(fmt.Sprintf("invk:%d:%d", a.ID, w.dayIndex()))*float64(len(techKinds)))%len(techKinds)].Key
		name := fmt.Sprintf("%s's %s", firstName(a.Name), map[string]string{"guard": "Iron Gate", "step": "Light Foot", "cut": "True Line", "blow": "Falling Oak", "turn": "Quick Turn"}[kind])
		w.Invent(a, kind, name)
	}
	// and they teach their students what they made
	for _, t := range w.Techniques {
		by := w.actorByID(t.By)
		if by == nil || by.NPC == nil || by.NPC.Dead {
			continue
		}
		for _, x := range w.Actors {
			if x.NPC == nil || x == by || x.NPC.Dead || hasInt(t.Known, x.ID) || w.styleLevel(x, t.Style) < 30 {
				continue
			}
			if r := x.NPC.Rel[by.ID]; r != nil && (r.Kin == "mentor" || r.Kin == "student" || r.Aff > 50) && hash01(fmt.Sprintf("teach:%s:%d:%d", t.Name, x.ID, w.dayIndex())) < 0.05 {
				w.learnt(&t.Authorship, x, "from "+by.Name+", who made it")
			}
		}
	}
}

// techniquesKnown: what a person knows (for the journal and talk).
func (w *World) techniquesKnown(a *Actor) []*Invented {
	var out []*Invented
	for _, t := range w.Techniques {
		if hasInt(t.Known, a.ID) {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// InventMenu: working out something of your own, at the post.
type InventMenu struct {
	kind int
	name []rune
	row  int
	msg  string
}

func (m *InventMenu) Name() string { return "invent" }

func (m *InventMenu) Update(g *Game) bool {
	in := g.In
	w := g.W
	if in.Pressed(e.ACancel) {
		in.Consume(e.ACancel)
		return true
	}
	if in.Pressed(e.AUp) && m.row > 0 {
		m.row--
	}
	if in.Pressed(e.ADown) && m.row < 2 {
		m.row++
	}
	if m.row == 0 {
		if in.Pressed(e.ALeft) {
			m.kind = (m.kind + len(techKinds) - 1) % len(techKinds)
		}
		if in.Pressed(e.ARight) {
			m.kind = (m.kind + 1) % len(techKinds)
		}
	}
	if m.row == 1 {
		for _, r := range in.Text {
			if len(m.name) < 28 && (r == ' ' || r == '\'' || r == '-' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
				m.name = append(m.name, r)
			}
		}
		for i := 0; i < in.Backspace && len(m.name) > 0; i++ {
			m.name = m.name[:len(m.name)-1]
		}
	}
	if in.Pressed(e.AConfirm) && m.row == 2 {
		in.Consume(e.AConfirm)
		p := w.Player
		t, why := w.Invent(p, techKinds[m.kind].Key, string(m.name))
		if t == nil {
			m.msg = why
			return false
		}
		g.PassTime(w.Clock+4*60, "Over and over, until it's yours...", nil)
		w.Toast(fmt.Sprintf("You've made %s: %s.", t.Name, techKindWhat(t.Kind)), 0xffe060)
		return true
	}
	return false
}

func (m *InventMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 140, 80, 360, 170)
	header(fb, 156, 88, "A technique of your own")
	rows := []string{
		"Kind: " + capFirst(techKinds[m.kind].Name) + " - " + techKinds[m.kind].What,
		"Name: " + string(m.name) + "_",
		"Work it out (four hours)",
	}
	for i, r := range rows {
		col := uiInk
		if i == m.row {
			fb.FillRect(154, 114+i*20, 336, 16, uiGold)
			col = uiSel
		}
		fb.Text(160, 118+i*20, r, col, 1)
	}
	fb.Text(156, 186, "Up/Down to choose, Left/Right for the kind, type the name.", uiInk2, 1)
	for i, l := range e.Wrap(m.msg, 330) {
		fb.Text(156, 200+i*10, l, uiSel, 1)
	}
}

// PractiseMenu: at the post: forms, something of your own, or writing one
// down.
type PractiseMenu struct {
	l    list
	acts []func(g *Game) bool
}

func (m *PractiseMenu) Name() string { return "practisemenu" }

func (m *PractiseMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	m.l.items = m.l.items[:0]
	m.acts = m.acts[:0]
	add := func(s string, f func(g *Game) bool) {
		m.l.items = append(m.l.items, s)
		m.acts = append(m.acts, f)
	}
	if w.judgedTurn(p, "forms") != nil {
		add("Show your forms for the captain (the Martial Showing)", func(g *Game) bool {
			w.Toast(w.ShowForms(), 0xffe0a0)
			return true
		})
	}
	add("Practise your forms (half an hour)", func(g *Game) bool {
		w.Toast(g.PractiseForms(), 0xffe0a0)
		return true
	})
	if w.canInvent(p) == "" {
		add("Work out a technique of your own", func(g *Game) bool {
			g.UI.close(m)
			g.UI.open(&InventMenu{})
			return false
		})
	}
	for _, t := range w.techniquesKnown(p) {
		t := t
		if !t.Written && t.By == p.ID {
			add("Write "+t.Name+" down in your journal", func(g *Game) bool {
				w.Toast(w.WriteTechnique(p, t), 0xe0e0d0)
				return true
			})
		}
	}
	add("Never mind", func(g *Game) bool { return true })
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = ScreenW/2-120, 140, 240, 14, 8
	c := m.l.update(g)
	if c == -2 {
		return true
	}
	if c >= 0 && c < len(m.acts) {
		return m.acts[c](g)
	}
	return false
}

func (m *PractiseMenu) Draw(g *Game, fb *Img) {
	panel(fb, ScreenW/2-130, 116, 260, 30+min(len(m.l.items), 8)*14)
	fb.Text(ScreenW/2-120, 124, "At the post:", uiSel, 1)
	m.l.draw(fb, uiInk)
}
