package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The day behind you. When you sleep through to morning, the game sums up
// the day you just lived: money in and out, what you caught and gathered,
// the skills you practised, the friends you made and the renown you won.

// DaySnap: how things stood when you got up.
type DaySnap struct {
	Clock   float64
	Purse   int
	Caught  map[ItemID]int     `json:",omitempty"`
	Skills  map[string]float64 `json:",omitempty"`
	Aff     map[int]float64    `json:",omitempty"`
	Fame    float64
	Valor   float64
	Letters int
	Stall   [2]int `json:",omitempty"` // sold and taken at your stall
}

func (w *World) fameTotal() float64 {
	t := 0.0
	for _, v := range w.Player.P.Fame {
		t += v
	}
	return t
}

// snapDay records the morning.
func (w *World) snapDay() {
	p := w.Player
	if p == nil || p.P == nil {
		return
	}
	pd := p.P
	s := &DaySnap{Clock: w.Clock, Purse: p.Coins + pd.Bank, Caught: map[ItemID]int{}, Skills: map[string]float64{}, Aff: map[int]float64{},
		Fame: w.fameTotal(), Valor: pd.Arcana + pd.Vigor + pd.Resolve, Letters: len(pd.Post)}
	for k, v := range pd.Caught {
		s.Caught[k] = v
	}
	if st := pd.Stall; st != nil {
		s.Stall = [2]int{st.Sold, st.Takings}
	}
	for k, v := range pd.Skills {
		s.Skills[k] = v
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !a.Removed {
			if r := a.NPC.Rel[p.ID]; r != nil {
				s.Aff[a.ID] = r.Aff
			}
		}
	}
	pd.Snap = s
}

// daySummary: the lines for the day just ended.
func (w *World) daySummary() []string {
	p := w.Player
	pd := p.P
	s := pd.Snap
	if s == nil {
		return nil
	}
	var out []string
	if d := p.Coins + pd.Bank - s.Purse; d > 0 {
		out = append(out, fmt.Sprintf("You're %d gold better off.", d))
	} else if d < 0 {
		out = append(out, fmt.Sprintf("You spent %d gold more than you made.", -d))
	}
	group := func(title string, kinds []ItemID) {
		n := 0
		for _, id := range kinds {
			n += pd.Caught[id] - s.Caught[id]
		}
		if n > 0 {
			out = append(out, fmt.Sprintf("%s: %d.", title, n))
		}
	}
	if st := pd.Stall; st != nil && st.Sold > s.Stall[0] {
		n := st.Sold - s.Stall[0]
		out = append(out, fmt.Sprintf("Sold %d at your stall, for %d gold.", n, st.Takings-s.Stall[1]))
	}
	group("Fish caught", fishKinds)
	group("Forage gathered", forageKinds)
	group("Game brought down", huntKinds)
	group("Insects netted", bugKinds)
	var skills []string
	for k, v := range pd.Skills {
		if d := v - s.Skills[k]; d >= 0.3 {
			skills = append(skills, fmt.Sprintf("%s +%.1f", k, d))
		}
	}
	sort.Strings(skills)
	if len(skills) > 0 {
		out = append(out, "Practised: "+strings.Join(skills, ", ")+".")
	}
	if d := pd.Arcana + pd.Vigor + pd.Resolve - s.Valor; d >= 0.5 {
		out = append(out, fmt.Sprintf("Your valor grew by %.0f.", math.Round(d)))
	}
	warmer, cooler := 0, 0
	for _, a := range w.Actors {
		if a.NPC == nil || a.Kind != KNPC || a.Removed {
			continue
		}
		r := a.NPC.Rel[p.ID]
		if r == nil {
			continue
		}
		d := r.Aff - s.Aff[a.ID]
		if d >= 3 {
			warmer++
		} else if d <= -3 {
			cooler++
		}
	}
	if warmer > 0 {
		out = append(out, fmt.Sprintf("%d %s warmer to you than this morning.", warmer, map[bool]string{true: "person is", false: "people are"}[warmer == 1]))
	}
	if cooler > 0 {
		out = append(out, fmt.Sprintf("%d %s cooler towards you.", cooler, map[bool]string{true: "person is", false: "people are"}[cooler == 1]))
	}
	if d := w.fameTotal() - s.Fame; d >= 1 {
		out = append(out, "Word of you is spreading.")
	}
	if n := len(pd.Post) - s.Letters; n > 0 {
		out = append(out, fmt.Sprintf("%d %s came for you.", n, map[bool]string{true: "letter", false: "letters"}[n == 1]))
	}
	if len(out) == 0 {
		out = append(out, "A quiet day. Sometimes that's best.")
	}
	return out
}

// DaySummaryMenu shows the day just ended, after a night's sleep.
type DaySummaryMenu struct {
	Date  string
	Lines []string
}

func (m *DaySummaryMenu) Name() string { return "daysummary" }
func (m *DaySummaryMenu) Update(g *Game) bool {
	in := g.In
	if in.Pressed(e.AConfirm) || in.Pressed(e.ACancel) || in.Pressed(e.AInteract) || in.MouseClicked(0) {
		in.Consume(e.AConfirm)
		in.Consume(e.ACancel)
		in.Consume(e.AInteract)
		in.ConsumeMouse(0)
		return true
	}
	return false
}
func (m *DaySummaryMenu) Draw(g *Game, fb *Img) {
	// long lines (a dream, a list of what went off) wrap within the panel
	type row struct {
		text  string
		first bool
	}
	var rows []row
	for _, l := range m.Lines {
		for i, part := range e.Wrap(l, 296) {
			rows = append(rows, row{part, i == 0})
		}
	}
	h := 70 + len(rows)*12
	y0 := ScreenH/2 - h/2
	panel(fb, ScreenW/2-170, y0, 340, h)
	header(fb, ScreenW/2-154, y0+8, "The day behind you")
	fb.Text(ScreenW/2-154, y0+32, m.Date, uiInk2, 1)
	for i, r := range rows {
		x, t := ScreenW/2-154, r.text
		if r.first {
			t = "- " + t
		} else {
			x += e.TextWidth("- ")
		}
		fb.Text(x, y0+48+i*12, t, uiInk, 1)
	}
	fb.Text(ScreenW/2-154, y0+h-14, "Press any key to start the new day.", uiInk2, 1)
}
