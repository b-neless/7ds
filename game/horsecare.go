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

var horseFoods = []ItemID{IApple, ICarrot, IWheat, IFeedBundle}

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
		return "You've nothing she'll eat. (An apple, a carrot, some wheat or a feed bundle.)"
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
	if p.Inv.Count(IBrush) > 0 {
		hs.Bond = math.Min(100, hs.Bond+8)
		return "You work the brush through " + h.Name + "'s coat, knots and all. She leans into you, eyes half closed."
	}
	hs.Bond = math.Min(100, hs.Bond+5)
	return pickAmb(w, h.Name+" sighs and leans into the brush.", "You brush the dust out of "+h.Name+"'s coat until it gleams.", h.Name+" stamps happily as you work the knots out of her mane.")
}

// refusesRider: a neglected horse won't be ridden.
func (w *World) refusesRider(h *Actor) string {
	hs := h.Horse
	if w.hungryDays(hs) >= 4 && hs.Bond < 60 {
		return h.Name + " tosses her head and sidesteps. She hasn't been fed in days."
	}
	if w.thirstyDays(hs) >= 3 && hs.Bond < 60 {
		return h.Name + " won't stand for the saddle. She's had no water in days."
	}
	return ""
}

// horsesDay: grazing, and what neglect does.
func (w *World) horsesDay() {
	w.mountsDay()
	w.mountsCareDay() // water and lameness (mount_care.go)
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
	type act struct {
		label string
		off   bool
		do    func() (string, bool)
	}
	var acts []act
	add := func(l string, off bool, do func() (string, bool)) { acts = append(acts, act{l, off, do}) }
	if why := w.canRide(h); why == "" {
		add("Ride", false, func() (string, bool) {
			if msg := w.Mount(p, h); msg != "" {
				return msg, false
			}
			return "", true
		})
	} else {
		add("Ride ("+shortWhy(why)+")", true, nil)
	}
	if hs.Trained < 3 {
		add("Work her on the lead rein", hs.TrainDay == w.today1(), func() (string, bool) { return w.TrainOnRein(p, h), false })
	}
	if !hs.Stabled {
		if hs.Led {
			add("Let her graze here", false, func() (string, bool) {
				hs.Led = false
				hs.HomeX, hs.HomeY = h.X, h.Y
				return h.Name + " puts her head down to the grass.", false
			})
		} else {
			add("Lead her", false, func() (string, bool) {
				hs.Led = true
				return "You take " + h.Name + "'s halter rope. She follows at your shoulder.", false
			})
		}
	}
	add(feed, food == INone, func() (string, bool) { return w.FeedHorse(p, h), false })
	add("Brush her down", false, func() (string, bool) { return w.BrushHorse(p, h), false })
	if w.mountWater(h, 2) {
		add("Let her drink", false, func() (string, bool) { return w.LetHerDrink(h), false })
	}
	if hs.Lame > 0 {
		add("Bind a poultice on her leg (silverleaf)", p.Inv.Count(IHerb) == 0 || hs.PoulticeDay == w.today1(), func() (string, bool) { return w.PoulticeLeg(p, h), false })
	}
	for _, id := range []ItemID{IBridle, ISaddle, ISaddlebags, IPackSaddle} {
		id := id
		on := map[ItemID]bool{IBridle: hs.Bridle, ISaddle: hs.Saddle, ISaddlebags: hs.Bags, IPackSaddle: hs.Pack}[id]
		if on {
			add("Take off the "+strings.ToLower(Items[id].Name), false, func() (string, bool) { return w.Tack(p, h, id, false), false })
		} else if p.Inv.Count(id) > 0 {
			add("Put on the "+strings.ToLower(Items[id].Name), false, func() (string, bool) { return w.Tack(p, h, id, true), false })
		}
	}
	if hs.Bags || hs.Pack {
		what := "saddlebags"
		if hs.Pack {
			what = "packs"
		}
		add(fmt.Sprintf("Her %s (%d of %d)", what, mountLoad(hs), mountCapacity(hs)), false, func() (string, bool) {
			g.UI.open(&MountBagsMenu{Horse: h})
			return "", true
		})
	}
	if hs.Stabled {
		add("Take her out of Gil's stable", false, func() (string, bool) { return w.StableMount(p, h), false })
	} else {
		add(fmt.Sprintf("Stable her with Gil (%d a day)", stableFee), false, func() (string, bool) { return w.StableMount(p, h), false })
	}
	add("Rename", false, func() (string, bool) {
		m.naming, m.armed = true, false
		m.name = []rune(hs.Name)
		return "", false
	})
	add("Done", false, func() (string, bool) { return "", true })
	m.l.items, m.l.off = nil, nil
	for _, a := range acts {
		m.l.items = append(m.l.items, a.label)
		m.l.off = append(m.l.off, a.off)
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-112, 128, 224, 12
	c := m.l.update(g)
	if c == -2 {
		return true
	}
	if c >= 0 && c < len(acts) && !acts[c].off && acts[c].do != nil {
		msg, done := acts[c].do()
		if msg != "" {
			m.msg = msg
		}
		return done
	}
	return false
}

// shortWhy: a reason, cut down for a menu line.
func shortWhy(s string) string {
	switch {
	case strings.Contains(s, "lead rein"):
		return "not broken to the saddle yet"
	case strings.Contains(s, "bridle"):
		return "no bridle"
	case strings.Contains(s, "packed"):
		return "she's packed"
	case strings.Contains(s, "stable"):
		return "she's in the stable"
	}
	return "she won't"
}

func (m *HorseMenu) Draw(g *Game, fb *Img) {
	w := g.W
	h := m.Horse
	hs := h.Horse
	x0, y0, W, H := ScreenW/2-128, 56, 256, 282
	if m.naming {
		H = 96
	}
	panel(fb, x0, y0, W, H)
	sheet := mountSheet(hs.Kind, hs.Coat)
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
	fb.Text(tx, y0+14, hs.Name+", your "+horseCoats[hs.Coat%len(horseCoats)].name+" "+mkOf(hs).Name, uiSel, 1)
	fb.Text(tx, y0+28, "She's "+horseBondWord(hs.Bond)+".", uiInk, 1)
	brushed := "needs brushing"
	if hs.BrushDay == w.today1() {
		brushed = "brushed today"
	}
	state := w.horseFedText(hs) + ", " + brushed
	if ws := w.waterText(hs); ws != "" {
		state += ", " + ws
	}
	fb.Text(tx, y0+40, state+".", uiInk2, 1)
	tired := "fresh"
	switch {
	case hs.Tire > 0.85:
		tired = "blown"
	case hs.Tire > 0.5:
		tired = "tired"
	case hs.Tire > 0.2:
		tired = "warm"
	}
	fb.Text(tx, y0+52, fmt.Sprintf("Pace: %d%%, %s", int(math.Round(w.horseSpeed(hs)*100)), tired), uiInk2, 1)
	m.l.draw(fb, uiInk)
	if m.msg != "" {
		for i, l := range e.Wrap(m.msg, W-24) {
			fb.Text(x0+12, y0+H-26+i*10, l, uiSel, 1)
		}
	}
}
