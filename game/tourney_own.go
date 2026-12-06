package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Organising your own competition. Anyone can put up a purse: from the
// notice board's Competitions page, choose what kind, how many days off,
// how much of your own coin goes in the purse and what the entry is. The
// notice goes up in your name, the crier calls it, and villagers register
// as they would for any other (a bigger purse draws more). On the day you
// have to be there to open it; then it runs like the yearly ones, you
// call it and you hand over the prize. If you don't come, it's called off
// and everyone's money goes back, yours included.

// openedByYou: you're at the venue to open your own competition (or it's
// called off when you don't come within the hour).
func (w *World) openedByYou(t *Tourney) bool {
	d := t.def()
	p := w.Player
	m, vx, vy, b := w.venue(t)
	here := p.Map == m && dist(p.X, p.Y, vx, vy) < 10*TS
	if b != nil {
		here = w.BuildingAt(p.Map, p.X, p.Y) == b
	}
	switch {
	case here:
		p.Say("Welcome, everyone! Let's begin!", 3)
		return true
	case w.Hour() >= d.Hour+1:
		w.callOff(t, "The organiser never came.")
	case w.Hour() < d.Hour+0.05:
		w.Toast(fmt.Sprintf("Your %s is due to start. Go to %s to open it.", d.Kind, d.Where), 0xffe060)
	}
	return false
}

// OrganiseTourney: your own competition, announced in your name.
func (w *World) OrganiseTourney(d *tourneyDef, days, purse, fee int) string {
	p := w.Player
	day := w.dayIndex() + days
	switch {
	case days < 2 || days > 20:
		return "Give people at least two days' notice, and no more than twenty."
	case purse < 0 || purse > p.Coins:
		return "You haven't that much to put in the purse."
	case fee < 0 || fee > 20:
		return "Entry has to be between nothing and twenty pennies."
	case w.tourneyFor(d.Key, day) != nil:
		return "There's one of those that day already."
	}
	for _, t := range w.Tourneys {
		if t.OrgID == p.ID && t.State <= 1 {
			return "You've one of your own coming up already. See that through first."
		}
	}
	p.Coins -= purse
	t := &Tourney{Key: d.Key, Year: StartYear + day/DaysPerYear, Day: day, Fee: fee, Own: true, OrgID: p.ID, Sponsor: p.Name, Gold: purse}
	w.Tourneys = append(w.Tourneys, t)
	when := fmt.Sprintf("%d %s", day%DaysPerSeason+1, MonthNames[(day/DaysPerSeason)%4])
	w.PostNotice(fmt.Sprintf("%s's %s: %s, %s from %s. %s Entry %d pennies; register with %s or here.", p.Name, d.Kind, d.Where, when, clockWord(d.Hour), w.prizeLine(t), fee, firstName(p.Name)))
	w.registerNPCs(t, days)
	return fmt.Sprintf("Your %s is announced for %s. %d gold of yours is in the purse; the notice is up.", d.Kind, when, purse)
}

// OrganiseMenu: choosing what to put on.
type OrganiseMenu struct {
	kind, days, purse, fee int
	row                    int
	msg                    string
}

func (m *OrganiseMenu) Name() string { return "organise" }

func (m *OrganiseMenu) Update(g *Game) bool {
	in := g.In
	w := g.W
	if m.days == 0 {
		m.days, m.purse, m.fee = 5, 10, 2
	}
	if in.Pressed(e.ACancel) {
		in.Consume(e.ACancel)
		return true
	}
	if in.Pressed(e.AUp) && m.row > 0 {
		m.row--
	}
	if in.Pressed(e.ADown) && m.row < 4 {
		m.row++
	}
	step := 0
	if in.Pressed(e.ALeft) {
		step = -1
	}
	if in.Pressed(e.ARight) {
		step = 1
	}
	if step != 0 {
		switch m.row {
		case 0:
			m.kind = (m.kind + step + len(tourneyDefs)) % len(tourneyDefs)
		case 1:
			m.days = min(20, max(2, m.days+step))
		case 2:
			m.purse = min(max(0, w.Player.Coins), max(0, m.purse+step*5))
		case 3:
			m.fee = min(20, max(0, m.fee+step))
		}
	}
	clicked := false
	for i := 0; i < 5; i++ {
		if in.MouseClicked(0) && mouseIn(g, 146, 88+i*22, 348, 18) {
			in.ConsumeMouse(0)
			m.row = i
			clicked = i == 4
		}
	}
	if (in.Pressed(e.AConfirm) || clicked) && m.row == 4 {
		in.Consume(e.AConfirm)
		m.msg = w.OrganiseTourney(tourneyDefs[m.kind], m.days, m.purse, m.fee)
		if strings.HasPrefix(m.msg, "Your ") {
			w.Toast(m.msg, 0xffe060)
			return true
		}
	}
	return false
}

func (m *OrganiseMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 130, 50, 380, 230)
	header(fb, 146, 58, "Organise a competition")
	d := tourneyDefs[m.kind]
	rows := []string{
		"What: " + capFirst(d.Kind) + " (" + d.Where + ")",
		fmt.Sprintf("When: in %d days, from %s", m.days, clockWord(d.Hour)),
		fmt.Sprintf("Purse from your coins: %d gold (you have %d)", m.purse, g.W.Player.Coins),
		fmt.Sprintf("Entry: %d pennies (they go in the purse)", m.fee),
		"Announce it",
	}
	for i, r := range rows {
		col := uiInk
		if i == m.row {
			fb.FillRect(146, 88+i*22, 348, 18, uiGold)
			col = uiSel
		}
		fb.Text(154, 93+i*22, r, col, 1)
	}
	fb.Text(146, 206, "Up/Down to choose a line, Left/Right to change it.", uiInk2, 1)
	fb.Text(146, 218, "On the day you must be there to open it.", uiInk2, 1)
	for i, l := range e.Wrap(m.msg, 350) {
		fb.Text(146, 236+i*10, l, uiSel, 1)
	}
}
