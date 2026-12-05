package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Writing letters. From your post box (or via Marta at the Kettle) you can
// write to anyone you know: a friendly note, an apology, or a love letter.
// Postage is a gold piece; the letter's read the next morning and they
// write back. A note warms a friendship a little (not every day); an
// apology soothes a real grievance, if they're ready to forgive; a love
// letter delights someone who feels the same, and embarrasses someone who
// doesn't.

const postage = 1

type LetterKind int

const (
	LNote LetterKind = iota
	LApology
	LLove
	NumLetterKinds
)

var letterKindNames = [NumLetterKinds]string{"A friendly note", "An apology", "A love letter"}

// Outgoing is a letter waiting for the morning.
type Outgoing struct {
	To   int
	Kind LetterKind
	Day  int
}

// grievance: the worst thing they hold against you.
func grievance(n *NPC, pid int) *Memory {
	var worst *Memory
	for _, m := range n.Mem {
		if m.Who != pid || m.Str < 0.05 {
			continue
		}
		switch m.Kind {
		case MemInsult, MemBrokenPromise, MemAssault, MemTheft, MemThreat:
			if worst == nil || m.Str > worst.Str {
				worst = m
			}
		}
	}
	return worst
}

// SendLetter: written and posted, to be read tomorrow.
func (w *World) SendLetter(to *Actor, k LetterKind) string {
	p := w.Player
	pd := p.P
	if p.Coins < postage {
		return "You can't pay the postage."
	}
	for _, o := range pd.Outbox {
		if o.To == to.ID {
			return "You've already a letter on its way to " + firstName(to.Name) + "."
		}
	}
	if k == LLove && isChild(to) {
		return ""
	}
	p.Coins -= postage
	pd.Outbox = append(pd.Outbox, Outgoing{To: to.ID, Kind: k, Day: w.dayIndex()})
	return fmt.Sprintf("You write %s to %s and send it off. They'll have it in the morning.", strings.ToLower(letterKindNames[k]), firstName(to.Name))
}

// lettersDay: yesterday's letters are read, and answered.
func (w *World) lettersDay() {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	pd := p.P
	keep := pd.Outbox[:0]
	for _, o := range pd.Outbox {
		if o.Day >= w.dayIndex() {
			keep = append(keep, o)
			continue
		}
		if a := w.actorByID(o.To); a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed {
			w.readLetter(a, o.Kind)
		}
	}
	pd.Outbox = keep
}

func (w *World) readLetter(a *Actor, k LetterKind) {
	p := w.Player
	n := a.NPC
	r := n.R(p.ID)
	reply := ""
	switch k {
	case LNote:
		if last := w.postOnce("note:" + a.Name); last == 0 || last < w.today1()-3 {
			r.Aff = math.Min(100, r.Aff+3)
			r.Fam = math.Min(100, r.Fam+3)
		}
		w.markPost("note:"+a.Name, w.today1())
		reply = pickAmb(w, "Thank you for your note. It made my morning. Come and see me soon.",
			"What a nice thing, a letter! Nobody writes any more. I'll keep it.",
			"Got your note. You're a kind soul.")
		if r.Aff < 0 {
			reply = "I got your note. I'm not sure what you want from me."
		}
	case LApology:
		g := grievance(n, p.ID)
		switch {
		case g == nil:
			reply = "An apology? What for? You've done nothing to me that I know of. ...Have you?"
		case r.Aff < -40 && r.Resent > 50:
			reply = "Words are cheap. I read it. That's all I'll say."
			r.Resent = math.Max(0, r.Resent-5)
		default:
			g.Str *= 0.3
			r.Resent = math.Max(0, r.Resent-20)
			r.Aff = math.Min(100, r.Aff+5)
			n.Remember(w, MemApology, p.ID, 0.4, "wrote to say sorry")
			reply = pickAmb(w, "I read your letter twice. Thank you for writing it. Let's put it behind us.",
				"It took something to write that. Apology accepted.")
		}
	case LLove:
		courting := r.Romance >= RomCourting && r.Romance <= RomMarried
		switch {
		case courting:
			r.Aff = math.Min(100, r.Aff+4)
			r.Attract = math.Min(100, r.Attract+3)
			reply = pickAmb(w, "I've read it so many times the ink's going. You're impossible. Come and find me.",
				"Your letter's under my pillow. Don't tell anyone.")
		case r.Attract >= 30 && w.unmarriedAdult(a):
			r.Attract = math.Min(100, r.Attract+5)
			r.Aff = math.Min(100, r.Aff+2)
			reply = "I don't know what to say. Yes I do: I've been hoping you'd say something. Come and talk to me."
		default:
			r.Aff = math.Max(-100, r.Aff-2)
			reply = "I got your letter. I'm flattered, truly, but I don't feel that way. I hope we can still be friends."
		}
	}
	if reply != "" {
		m := w.mailFrom(a, "Re: your letter", reply)
		m.Day = w.dayIndex() + 1
		w.sendLetter(m)
	}
}

// WriteMenu: pick who to write to, then what.
type WriteMenu struct {
	l      list
	people []*Actor
	to     *Actor
	msg    string
	pigeon bool // the pigeon post: to people who've moved away
}

func (m *WriteMenu) Name() string { return "write" }

func (m *WriteMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	if m.people == nil && m.pigeon {
		m.people = w.awayFriends()
		if m.people == nil {
			m.people = []*Actor{}
		}
		if msg := w.FeedLoft(p); msg != "" {
			m.msg = msg
		}
	}
	if m.people == nil {
		for _, a := range w.Actors {
			if a.NPC != nil && a.Kind == KNPC && !a.Removed && !a.NPC.Dead && a.NPC.R(p.ID).Fam >= 10 {
				m.people = append(m.people, a)
			}
		}
		sort.Slice(m.people, func(i, j int) bool { return m.people[i].Name < m.people[j].Name })
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 140, 86, 220, 13, 15
	if m.to == nil {
		m.l.items = m.l.items[:0]
		for _, a := range m.people {
			m.l.items = append(m.l.items, a.Name)
		}
		c := m.l.update(g)
		if c == -2 {
			return true
		}
		if c >= 0 && c < len(m.people) {
			m.to = m.people[c]
			m.l.sel = 0
		}
		return false
	}
	m.l.items = m.l.items[:0]
	m.l.off = m.l.off[:0]
	for k := LetterKind(0); k < NumLetterKinds; k++ {
		m.l.items = append(m.l.items, letterKindNames[k])
		m.l.off = append(m.l.off, k == LLove && isChild(m.to))
	}
	m.l.items = append(m.l.items, "Back")
	m.l.off = append(m.l.off, false)
	c := m.l.update(g)
	switch {
	case c == -2 || c == int(NumLetterKinds):
		m.to = nil
		m.l.sel = 0
		m.l.off = nil
	case c >= 0 && m.pigeon:
		m.msg = w.SendByPigeon(m.to, LetterKind(c))
		m.to = nil
		m.l.sel = 0
		m.l.off = nil
	case c >= 0:
		m.msg = w.SendLetter(m.to, LetterKind(c))
		m.to = nil
		m.l.sel = 0
		m.l.off = nil
	}
	return false
}

func (m *WriteMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 120, 40, 400, 290)
	title := "Write a letter"
	if m.pigeon {
		title = "The pigeon post"
	}
	if m.to != nil {
		title = "To " + m.to.Name
	}
	header(fb, 136, 48, title)
	if len(m.people) == 0 && m.to == nil {
		if m.pigeon {
			fb.Text(140, 86, "Nobody you know has moved away from the valley.", uiInk2, 1)
		} else {
			fb.Text(140, 86, "You don't know anyone well enough to write to yet.", uiInk2, 1)
		}
	}
	m.l.draw(fb, uiInk)
	if m.pigeon {
		fb.Text(380, 86, fmt.Sprintf("Bird and courier: %d gold", pigeonPostage), uiInk2, 1)
		for i, l := range e.Wrap(g.W.loftLine(), 130) {
			fb.Text(380, 100+i*10, l, uiInk2, 1)
		}
	} else {
		fb.Text(380, 86, fmt.Sprintf("Postage: %d gold", postage), uiInk2, 1)
	}
	if m.msg != "" {
		for i, l := range e.Wrap(m.msg, 360) {
			fb.Text(140, 296+i*10, l, uiSel, 1)
		}
	}
}
