package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Prison life. In the cells you can sit out your sentence, work it off in
// the yard, talk to whoever else is locked up, try to bribe the night
// warden, or try the lock. Escaping is a crime of its own: the Wardens will
// come for you, and they'll remember.

type PrisonMenu struct {
	l       list
	msg     string
	picking bool
	t       float64
	hits    int
	tries   int
}

func (m *PrisonMenu) Name() string { return "prison" }

func (w *World) cellmates() []*Actor {
	var out []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Jailed && !a.NPC.Dead && !a.Removed {
			out = append(out, a)
		}
	}
	return out
}

func (w *World) nightWarden() *Actor {
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden && !a.Sleeping && !a.NPC.Dead && a.NPC.BlockAt(w.Hour()) == ActWork {
			if w.IsNight() {
				return a
			}
		}
	}
	return nil
}

func (m *PrisonMenu) options(g *Game) []string {
	w := g.W
	o := []string{fmt.Sprintf("Sit out the sentence (%d hours)", int(math.Ceil(w.Crime.Jailed/60))), "Work it off in the yard (half the time, hard labour)"}
	for _, c := range w.cellmates() {
		o = append(o, "Talk to "+firstName(c.Name)+" in the next cell")
	}
	if wd := w.nightWarden(); wd != nil {
		o = append(o, fmt.Sprintf("Bribe %s (%d gold)", firstName(wd.Name), w.bribePrice()))
	}
	o = append(o, "Try the lock")
	return o
}

func (m *PrisonMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	in := g.In
	if w.Crime.Jailed <= 0 {
		return true
	}
	if m.picking {
		m.t += 1.0 / 60 * 1.6
		if in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) || in.Pressed(e.AAttack) || in.MouseClicked(0) {
			in.Consume(e.AConfirm)
			in.Consume(e.AInteract)
			pos := 0.5 + 0.5*math.Sin(m.t*4)
			win := 0.06 + p.P.Mastery/1000
			if p.P.Race == Wildkin {
				win += 0.03
			}
			m.tries++
			if math.Abs(pos-0.5) < win {
				m.hits++
				w.Sound("clink", p)
			} else {
				w.Sound("block", p)
			}
			if m.tries >= 3 {
				m.picking = false
				if m.hits >= 3 {
					w.Escape("picked the lock")
					return true
				}
				w.Crime.Jailed += 180
				m.msg = "The pick slips and clatters on the floor. A warden glares in: three more hours."
			}
		}
		return false
	}
	opts := m.options(g)
	m.l.items, m.l.off = opts, nil
	m.l.x, m.l.y, m.l.w, m.l.rowH = 150, 120, 340, 15
	c := m.l.update(g)
	if c < 0 {
		return false
	}
	label := opts[c]
	switch {
	case c == 0:
		g.serveSentence(w.Crime.Jailed, "Time passes in the cells...")
		return true
	case c == 1:
		t := w.Crime.Jailed / 2
		w.Grow(p, "vigor", 1.2, 0)
		p.P.Needs.Energy = math.Max(0, p.P.Needs.Energy-30)
		g.serveSentence(t, "You break stones in the yard until your hands bleed...")
		return true
	case strings.HasPrefix(label, "Talk to "):
		name := strings.TrimSuffix(strings.TrimPrefix(label, "Talk to "), " in the next cell")
		for _, mate := range w.cellmates() {
			if firstName(mate.Name) == name {
				g.UI.open(&TalkPanel{NPC: mate})
				return false
			}
		}
	case strings.HasPrefix(label, "Bribe "):
		wd := w.nightWarden()
		total := p.Coins + p.P.Bank
		switch {
		case wd == nil:
			m.msg = "Nobody's listening."
		case total < w.bribePrice():
			m.msg = "You don't have the coin, and everyone knows it."
		case wd.NPC.Tr.Diligent > 0.6 || wd.NPC.R(p.ID).Aff < 10:
			wd.NPC.R(p.ID).Aff -= 10
			w.Crime.Jailed += 120
			m.msg = firstName(wd.Name) + " laughs in your face. \"Two more hours, for the insult.\""
		default:
			bp := w.bribePrice()
			if p.Coins >= bp {
				p.Coins -= bp
			} else {
				p.P.Bank -= bp - p.Coins
				p.Coins = 0
			}
			wd.Coins += bp
			wd.NPC.Remember(w, MemHelped, p.ID, 0.3, "slipped me forty gold")
			w.Escape("bribed " + firstName(wd.Name))
			return true
		}
	case label == "Try the lock":
		if p.P.Race == Hollowborn && p.P.PowerCD <= 0 {
			p.P.PowerCD = racePowers[Hollowborn].Cooldown
			w.Escape("stepped through the bars")
			return true
		}
		m.picking, m.t, m.hits, m.tries = true, 0, 0, 0
		m.msg = ""
	}
	return false
}

// serveSentence skips the time and releases the player.
func (g *Game) serveSentence(mins float64, msg string) {
	w := g.W
	end := w.Clock + mins
	w.Crime.Jailed = 0
	g.UI.reset()
	g.SkipTime(end, msg, func() {
		post := w.BuildingByKind(BWarden)
		x, y := post.Outside()
		px, py := tileCenter(x, y+1)
		w.Teleport(w.Player, w.Over, px, py)
		w.Toast("You are released. Behave yourself.", 0xffd080)
	})
}

// Escape: out, and wanted again.
func (w *World) Escape(how string) {
	p := w.Player
	c := w.Crime
	c.Jailed = 0
	post := w.BuildingByKind(BWarden)
	x, y := post.Outside()
	px, py := tileCenter(x+2, y+2)
	w.Teleport(p, w.Over, px, py)
	c.Level = math.Max(c.Level, 2)
	c.Bounty += 60
	c.Pursuing = true
	c.LastSeen = w.Clock
	w.ChronicleKind(HCrime, 2, p.Name+" escaped from the cells at the Warden Post ("+how+").", p.ID)
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden {
			a.NPC.Remember(w, MemArrested, p.ID, 0.8, "escaped from our cells")
			a.NPC.R(p.ID).Aff -= 15
		}
	}
	w.Toast("You're out! The Wardens will be after you.", 0xffb060)
}

func (m *PrisonMenu) Draw(g *Game, fb *Img) {
	w := g.W
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x80000000)
	panel(fb, 130, 70, 380, 220)
	header(fb, 146, 76, "The cells")
	fb.Text(150, 98, fmt.Sprintf("%d hours left. Cold stone, a bucket, a barred window.", int(math.Ceil(w.Crime.Jailed/60))), uiInk2, 1)
	if m.picking {
		bx, by, bw := 190, 200, 260
		fb.FillRect(bx-2, by-2, bw+4, 16, e.Hex(0x2a1e18))
		fb.FillRect(bx, by, bw, 12, e.Hex(0x5a4030))
		win := 0.06 + w.Player.P.Mastery/1000
		if w.Player.P.Race == Wildkin {
			win += 0.03
		}
		gw := int(float64(bw) * win * 2)
		fb.FillRect(bx+bw/2-gw/2, by, gw, 12, e.Hex(0x6ac04a))
		fb.FillRect(bx+bw/2-gw/2-1, by-3, 2, 18, cWhite)
		fb.FillRect(bx+bw/2+gw/2-1, by-3, 2, 18, cWhite)
		pos := 0.5 + 0.5*math.Sin(m.t*4)
		fb.FillRect(bx+int(pos*float64(bw))-1, by-4, 3, 20, e.Hex(0xffe060))
		fb.TextCentered(ScreenW/2, by-18, fmt.Sprintf("Lift each pin when the marker's in the green (%d/3, %d set)", m.tries, m.hits), uiSel, 1)
		return
	}
	m.l.draw(fb, uiInk)
	y := 250
	for _, l := range e.Wrap(m.msg, 340) {
		fb.Text(150, y, l, uiSel, 1)
		y += 10
	}
}

// bribePrice: forty gold, unless the thieves' guild has put in a word.
func (w *World) bribePrice() int {
	if w.guildPerk("thieves") > 0 {
		return 20
	}
	return 40
}
