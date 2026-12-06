package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Playing for your supper. Bring a lute to the Gilded Kettle's stage when
// Lark isn't on it and play a tune: a marker swings across the bar and you
// strike each note as it crosses the gold. The better you play, the more
// the room gives: every patron listening tips according to the tune and
// their purse, and warms to you; a bad tune earns jeers and nothing. Once
// an evening, so the regulars don't tire of you.

// stageFree: the inn's stage with nobody on it.
func (w *World) stageFree(o *Object) bool {
	if o == nil || len(o.Spots) == 0 {
		return false
	}
	r := o.Spots[0].Res
	return r == nil || r == w.Player || !r.Alive() || r.Map != o.Map
}

func (w *World) stageAction(p *Actor, o *Object) string {
	if p.Inv.Count(ILute) == 0 && p.Inv.Count(IFlute) == 0 {
		return ""
	}
	if !w.stageFree(o) {
		return ""
	}
	if w.judgedTurn(p, "music") != nil {
		return "Play for the judge"
	}
	if p.P != nil && p.P.PlayedDay == w.Day() {
		return "The room's heard you tonight"
	}
	if p.Inv.Count(ILute) == 0 {
		return "Play the flute"
	}
	return "Play the lute"
}

// audience: who in the inn is listening.
func (w *World) audience(b *Building) []*Actor {
	var out []*Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a == w.Player || !a.Alive() || a.Sleeping || a.NPC.Role == RoleChild {
			continue
		}
		if w.BuildingAt(a.Map, a.X, a.Y) == b {
			out = append(out, a)
		}
	}
	return out
}

// PerformMenu is the tune itself.
type PerformMenu struct {
	Stage *Object
	t     float64 // marker position 0..1, bouncing
	dir   float64
	notes []float64 // how close each strike was (1 perfect)
	msg   string
	done  bool
	score float64
}

const performNotes = 6

func (m *PerformMenu) Name() string { return "perform" }

func (m *PerformMenu) Update(g *Game) bool {
	w := g.W
	in := g.In
	if m.done {
		if in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) || in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
			in.Consume(e.AConfirm)
			in.Consume(e.AInteract)
			in.Consume(e.ACancel)
			in.Consume(e.AMenu)
			return true
		}
		return false
	}
	if m.dir == 0 {
		m.dir = 1
	}
	speed := 0.9 + 0.12*float64(len(m.notes)) // each note a little quicker
	m.t += m.dir * speed / 60
	if m.t >= 1 {
		m.t, m.dir = 1, -1
	}
	if m.t <= 0 {
		m.t, m.dir = 0, 1
	}
	if in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) {
		in.Consume(e.AConfirm)
		in.Consume(e.AInteract)
		m.strike(w, m.t)
	}
	if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		for len(m.notes) < performNotes {
			m.notes = append(m.notes, 0)
		}
		m.finish(w)
	}
	return false
}

// strike plays one note; 1 at dead centre, 0 at the edges.
func (m *PerformMenu) strike(w *World, at float64) {
	tol := 0.32
	if forgivingTiming {
		tol = 0.5 // (accessibility.go)
	}
	q := math.Max(0, 1-math.Abs(at-0.5)/tol)
	m.notes = append(m.notes, q)
	switch {
	case q > 0.8:
		w.Sound("light", w.Player)
	case q > 0.4:
		w.Sound("clink", w.Player)
	default:
		w.Sound("ui", w.Player)
	}
	if len(m.notes) >= performNotes {
		m.finish(w)
	}
}

// finish: the room's verdict.
func (m *PerformMenu) finish(w *World) {
	p := w.Player
	m.done = true
	sum := 0.0
	for _, q := range m.notes {
		sum += q
	}
	m.score = sum / performNotes
	p.P.PlayedDay = w.Day()
	b := w.BuildingAt(m.Stage.Map, m.Stage.X, m.Stage.Y)
	aud := w.audience(b)
	// a song of your own (or one you've learnt) instead of an old tune
	song := ""
	if v := w.bestSong(p); v != nil {
		ensureSongSound(v)
		w.Sound(songSound(v), p)
		m.score = math.Min(1, m.score+0.12*v.Quality)
		song = v.Name
		for _, a := range aud {
			if hasIt(v, a) {
				a.NPC.R(p.ID).Aff = math.Min(100, a.NPC.R(p.ID).Aff+1)
			} else if m.score >= 0.45 && v.canLearn(w, a) && hash01(fmt.Sprintf("stage:%d:%d:%d", v.ID, a.ID, w.dayIndex())) < 0.3 {
				w.learnt(&v.Authorship, a, "hearing "+p.Name+" play it at the Kettle")
			}
		}
		w.checkSignificant(v)
	}
	p.P.GrowSkill("music", 0.5+m.score)
	tips := 0
	for _, a := range aud {
		r := a.NPC.R(p.ID)
		if m.score >= 0.45 {
			tip := int(math.Round(m.score * 3 * (0.5 + a.NPC.Tr.Generous)))
			tip = min(tip, a.Coins)
			a.Coins -= tip
			tips += tip
			r.Aff = math.Min(100, r.Aff+m.score*3)
			if a.BubbleT <= 0 && w.amb().Chance(0.5) {
				a.Say(pickAmb(w, "Bravo!", "Play another!", "Lovely, that.", "*claps*"), 2.5)
			}
		} else if a.BubbleT <= 0 && w.amb().Chance(0.5) {
			a.Say(pickAmb(w, "Boo!", "My ears!", "Lark does it better.", "Stick to adventuring."), 2.5)
		}
	}
	p.Coins += tips
	w.Grow(p, "resolve", 0.05+m.score*0.15, 0)
	judged := w.playForJudges(p, m.score)
	w.hobby("music", 1)
	defer func() {
		if song != "" {
			m.msg = "You play " + song + ". " + m.msg
		}
		m.msg += judged
	}()
	switch {
	case len(aud) == 0:
		m.msg = "You play to an empty room. The tables don't tip."
	case m.score >= 0.8:
		m.msg = fmt.Sprintf("A fine tune! The room roars for more. Tips: %d coins.", tips)
	case m.score >= 0.45:
		m.msg = fmt.Sprintf("A decent tune. Polite applause and %d coins in tips.", tips)
	default:
		m.msg = "A rough tune. Someone throws a crust. No tips tonight."
	}
	if tips > 0 {
		w.Sound("coin", nil)
	}
}

func (m *PerformMenu) Draw(g *Game, fb *Img) {
	x0, y0 := ScreenW/2-140, 230
	panel(fb, x0, y0, 280, 92)
	fb.Text(x0+14, y0+10, "Play the lute", uiSel, 1)
	if !m.done {
		fb.Text(x0+14, y0+22, fmt.Sprintf("Strike each note as the marker crosses the gold. %d of %d.", len(m.notes), performNotes), uiInk2, 1)
	}
	bx, by, bw := x0+20, y0+40, 240
	fb.FillRect(bx, by, bw, 10, e.Hex(0x1a1e26))
	gold := int(0.64 * float64(bw) / 2)
	fb.FillRect(bx+bw/2-gold/2, by, gold, 10, e.Hex(0x6a5a2a))
	fb.FillRect(bx+bw/2-gold/6, by, gold/3, 10, e.Hex(0xc8a848))
	fb.RectLine(bx-1, by-1, bw+2, 12, uiFrame)
	if !m.done {
		mx := bx + int(m.t*float64(bw-2))
		fb.FillRect(mx, by-3, 3, 16, cWhite)
	}
	for i, q := range m.notes {
		c := e.Hex(0x8a3a3a)
		if q > 0.8 {
			c = e.Hex(0xe8d070)
		} else if q > 0.4 {
			c = e.Hex(0x8ac06a)
		}
		fb.FillRect(bx+i*14, by+16, 10, 6, c)
	}
	if m.done {
		for i, l := range e.Wrap(m.msg, 250) {
			if i < 2 {
				fb.Text(x0+14, y0+64+i*11, l, e.Hex(0xffe0c0), 1)
			}
		}
	}
}
