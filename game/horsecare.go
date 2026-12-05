package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Horse care. Your horse grazes for herself from spring to autumn
// wherever there's grass; in winter, or kept off the grass, she needs
// feeding. Feed her an apple, a carrot or some wheat and brush her down
// once a day, and ride her, and she comes to trust you: a trusting horse
// runs faster and comes quicker when you whistle. Go days without feeding
// her and she slows, sulks, and may not let you up at all. Talk to her (E)
// to ride, feed, brush or rename her.

var horseFoods = []ItemID{IApple, ICarrot, IWheat}

func horseFood(inv *Inventory) ItemID {
	for _, id := range horseFoods {
		if inv.Count(id) > 0 {
			return id
		}
	}
	return INone
}

// hungryDays: how long since she last ate.
func (w *World) hungryDays(hs *Horse) int {
	if hs.FedDay == 0 {
		return 0 // a new horse comes fed
	}
	return w.today1() - hs.FedDay
}

// today1: today's index plus one, so that a stored zero means "never".
func (w *World) today1() int { return w.dayIndex() + 1 }

func horseBondWord(b float64) string {
	switch {
	case b >= 75:
		return "devoted to you"
	case b >= 45:
		return "trusting"
	case b >= 20:
		return "getting used to you"
	}
	return "wary of you"
}

func (w *World) horseFedText(hs *Horse) string {
	switch d := w.hungryDays(hs); {
	case d <= 0:
		return "Well fed"
	case d == 1:
		return "Fed yesterday"
	case d < 4:
		return "Hungry"
	}
	return "Starving"
}

// horseSpeed: how hard she'll run for you.
func (w *World) horseSpeed(hs *Horse) float64 {
	f := 0.85 + math.Min(100, hs.Bond)/100*0.3
	if d := w.hungryDays(hs); d >= 2 {
		f *= 0.9
		if d >= 4 {
			f *= 0.85
		}
	}
	return f
}

// FeedHorse: a treat, once a day for the bond.
func (w *World) FeedHorse(p, h *Actor) string {
	hs := h.Horse
	id := horseFood(p.Inv)
	if id == INone {
		return "You've nothing she'll eat. (An apple, a carrot or some wheat.)"
	}
	p.Inv.Take(id, 1)
	first := hs.TreatDay != w.today1()
	hs.FedDay, hs.TreatDay = w.today1(), w.today1()
	h.FaceToward(p.X, p.Y)
	w.Emit(h.Map, PHeart, h.X, h.Y-30, 0, 1, 0)
	if first {
		hs.Bond = math.Min(100, hs.Bond+6)
		return fmt.Sprintf("%s crunches the %s and noses your pockets for more.", h.Name, strings.ToLower(Items[id].Name))
	}
	return h.Name + " takes it greedily, but she's had her fill today."
}

// BrushHorse: a good brushing, once a day.
func (w *World) BrushHorse(p, h *Actor) string {
	hs := h.Horse
	p.PlayAnim(AnSweep, HNone, 1.5)
	if hs.BrushDay == w.today1() {
		return h.Name + " already shines. She leans into the brush anyway."
	}
	hs.BrushDay = w.today1()
	hs.Bond = math.Min(100, hs.Bond+5)
	return pickAmb(w, h.Name+" sighs and leans into the brush.", "You brush the dust out of "+h.Name+"'s coat until it gleams.", h.Name+" stamps happily as you work the knots out of her mane.")
}

// refusesRider: a neglected horse won't be ridden.
func (w *World) refusesRider(h *Actor) string {
	hs := h.Horse
	if w.hungryDays(hs) >= 4 && hs.Bond < 60 {
		return h.Name + " tosses her head and sidesteps. She hasn't been fed in days."
	}
	return ""
}

// horsesDay: grazing, and what neglect does.
func (w *World) horsesDay() {
	for _, h := range w.Actors {
		hs := h.Horse
		if hs == nil || h.Removed {
			continue
		}
		if hs.FedDay == 0 {
			hs.FedDay = w.today1()
		}
		tx, ty := int(h.X)/TS, int(h.Y)/TS
		if h.Map == w.Over && w.Season() != 3 && h.Map.In(tx, ty) && h.Map.At(tx, ty) == TGrass {
			hs.FedDay = w.today1() // she grazed
		}
		if w.hungryDays(hs) >= 3 {
			hs.Bond = math.Max(0, hs.Bond-5)
		}
	}
}

// rideBond: time in the saddle builds trust.
func (w *World) rideBond(h *Actor, dm float64) {
	h.Horse.Bond = math.Min(100, h.Horse.Bond+dm/60)
}

// HorseMenu: ride, feed, brush, rename.
type HorseMenu struct {
	Horse  *Actor
	l      list
	naming bool
	armed  bool
	name   []rune
	msg    string
}

func (m *HorseMenu) Name() string { return "horse" }

func (m *HorseMenu) Update(g *Game) bool {
	w := g.W
	h, p := m.Horse, w.Player
	hs := h.Horse
	if h.Removed || hs.Owner != p.ID {
		return true
	}
	in := g.In
	if m.naming {
		if !m.armed {
			m.armed = true
			in.Consume(e.AConfirm)
			return false
		}
		done := false
		for _, r := range in.Text {
			if r == '\n' || r == '\r' {
				done = true
			} else if r >= 32 && r < 127 && len(m.name) < 14 {
				m.name = append(m.name, r)
			}
		}
		for i := 0; i < in.Backspace && len(m.name) > 0; i++ {
			m.name = m.name[:len(m.name)-1]
		}
		if in.UsingPad && in.Pressed(e.AConfirm) {
			done = true
		}
		if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
			in.Consume(e.ACancel)
			in.Consume(e.AMenu)
			m.naming = false
			return false
		}
		if done {
			in.Consume(e.AConfirm)
			if n := strings.TrimSpace(string(m.name)); n != "" {
				hs.Name, h.Name = n, n
				m.msg = "From now on: " + n + "."
			}
			m.naming = false
		}
		return false
	}
	food := horseFood(p.Inv)
	feed := "Feed her"
	if food == INone {
		feed = "Feed her (no apples, carrots or wheat)"
	} else {
		feed = "Feed her " + aOrAn(strings.ToLower(Items[food].Name))
	}
	m.l.items = []string{"Ride", feed, "Brush her down", "Rename", "Done"}
	m.l.off = []bool{false, food == INone, false, false, false}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-112, 200, 224, 13
	switch m.l.update(g) {
	case 0:
		if msg := w.Mount(p, h); msg != "" {
			m.msg = msg
			return false
		}
		return true
	case 1:
		m.msg = w.FeedHorse(p, h)
	case 2:
		m.msg = w.BrushHorse(p, h)
	case 3:
		m.naming, m.armed = true, false
		m.name = []rune(hs.Name)
	case 4, -2:
		return true
	}
	return false
}

func (m *HorseMenu) Draw(g *Game, fb *Img) {
	w := g.W
	h := m.Horse
	hs := h.Horse
	x0, y0, W, H := ScreenW/2-128, 92, 256, 216
	if m.naming {
		H = 96
	}
	panel(fb, x0, y0, W, H)
	sheet := horseSheet(hs.Coat)
	img := sheet.frame(DirLeft, 0)
	fb.DrawScaled(img, x0+10, y0+12, 2)
	tx := x0 + 14 + img.W*2
	if m.naming {
		fb.Text(tx, y0+16, "Rename "+hs.Name, uiSel, 1)
		s := string(m.name)
		if int(g.Time*2)%2 == 0 {
			s += "_"
		}
		fb.FillRect(tx-2, y0+32, 130, 14, e.Hex(0x161b24))
		fb.Text(tx+2, y0+35, s, uiInk, 1)
		fb.Text(tx, y0+54, "Type a name, Enter to confirm.", uiInk2, 1)
		return
	}
	fb.Text(tx, y0+14, hs.Name+", your "+horseCoats[hs.Coat%len(horseCoats)].name+" horse", uiSel, 1)
	fb.Text(tx, y0+28, "She's "+horseBondWord(hs.Bond)+".", uiInk, 1)
	brushed := "needs brushing"
	if hs.BrushDay == w.today1() {
		brushed = "brushed today"
	}
	fb.Text(tx, y0+40, w.horseFedText(hs)+", "+brushed+".", uiInk2, 1)
	fb.Text(tx, y0+52, fmt.Sprintf("Pace: %d%%", int(math.Round(w.horseSpeed(hs)*100))), uiInk2, 1)
	m.l.draw(fb, uiInk)
	if m.msg != "" {
		for i, l := range e.Wrap(m.msg, W-24) {
			fb.Text(x0+12, y0+H-26+i*10, l, uiSel, 1)
		}
	}
}
