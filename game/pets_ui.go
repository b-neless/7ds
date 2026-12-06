package game

import (
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// petInteract: feed a stray, or open the menu for your own animal.
func (g *Game) petInteract(a *Actor) {
	w := g.W
	pl := w.Player
	pl.FaceToward(a.X, a.Y)
	p := a.Pet
	if p.Kind == PetGoat {
		switch {
		case p.Owner != pl.ID:
			w.Toast("Maaah. (She's "+w.keeperName(p)+"'s.)", 0xe0e0e0)
		case w.goatMilkable(p):
			w.Toast(w.MilkGoat(pl, a), 0xffe0c0)
		default:
			w.Toast(w.FeedGoat(pl, a), 0xffe0c0)
		}
		return
	}
	if p.Kind == PetSheep {
		w.Sound("baa", a)
		if p.Owner == pl.ID && !p.Shorn && pl.Inv.Count(IShears) > 0 {
			w.Toast(w.ShearOwn(pl, a), 0xffe0c0) // (shears.go)
			return
		}
		w.Toast(w.sheepRemark(a), 0xe0e0e0)
		return
	}
	if p.species().Livestock {
		switch {
		case p.Owner != pl.ID:
			w.Toast("Bwaaak. (She's "+w.keeperName(p)+"'s.)", 0xe0e0e0)
		case p.FedDay == w.Day():
			w.Toast(p.PetName+" has had her grain today.", 0xe0e0e0)
		default:
			if f := petFood(pl.Inv, p); f != INone {
				pl.Inv.Take(f, 1)
				p.FedDay = w.Day()
				w.Sound("cluck", a)
				w.Toast("You scatter some grain. "+p.PetName+" pecks it up. Expect an egg tomorrow.", 0xffe0c0)
			} else {
				w.Toast(p.PetName+" looks at you expectantly. Hens eat wheat or seeds.", 0xe0e0e0)
			}
		}
		return
	}
	if p.Owner == pl.ID {
		g.UI.open(&PetMenu{Pet: a})
		return
	}
	if p.Owner != 0 {
		w.Toast(a.Name+" belongs to someone else.", 0xc0c0c0)
		return
	}
	if p.Trust >= 0.5 && (p.FedDay == w.Day() || petFood(pl.Inv, p) == INone) {
		w.Toast(w.PetAnimal(pl, a), 0xffe0c0)
		return
	}
	msg, tamed := w.FeedPet(pl, a)
	w.Toast(msg, 0xffe0c0)
	if tamed {
		m := &PetMenu{Pet: a}
		m.startNaming(true)
		g.UI.open(m)
	}
}

// PetMenu: pet, feed, give orders and name your animal.
type PetMenu struct {
	Pet    *Actor
	l      list
	naming bool
	fresh  bool
	armed  bool
	name   []rune
	msg    string
}

func (m *PetMenu) Name() string { return "pet" }

func (m *PetMenu) startNaming(fresh bool) {
	m.naming, m.fresh, m.armed = true, fresh, false
	m.name = []rune(m.Pet.Pet.PetName)
}

func (m *PetMenu) Update(g *Game) bool {
	w := g.W
	a, pl := m.Pet, w.Player
	p := a.Pet
	if a.Removed || p.Owner != pl.ID {
		return true
	}
	in := g.In
	if m.naming {
		if !m.armed {
			// the key that opened the menu is not part of the name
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
				p.PetName = n
				a.Name = n
			}
			m.naming = false
			if m.fresh {
				m.msg = "Welcome home, " + p.PetName + "."
			} else {
				m.msg = "From now on: " + p.PetName + "."
			}
		}
		return false
	}
	food := petFood(pl.Inv, p)
	feed := "Feed"
	switch {
	case p.FedDay == w.Day():
		feed = "Feed (fed today)"
	case food == INone:
		feed = "Feed (no " + likesList(p) + ")"
	default:
		feed = "Feed " + strings.ToLower(Items[food].Name)
	}
	mark := func(mode PetMode, s string) string {
		if p.Mode == mode {
			return s + "  (now)"
		}
		return s
	}
	dose := "Dose with herbs"
	if p.ill(w) {
		dose = "Dose with herbs for " + p.illName()
	}
	m.l.items = []string{"Pet " + p.PetName, feed, mark(PetFollow, "Follow me"), mark(PetStay, "Stay here"), mark(PetHome, "Go home"), "Rename", "Throw a stick", dose, "Done"}
	m.l.off = []bool{false, food == INone || p.FedDay == w.Day(), false, false, w.petHome() == nil, false, pl.Map.Indoor || !fetches(p), !p.ill(w) || p.IllTreated || pl.Inv.Count(IHerb) == 0, false}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-112, 192, 224, 13
	switch m.l.update(g) {
	case 0:
		m.msg = w.PetAnimal(pl, a)
	case 1:
		m.msg, _ = w.FeedPet(pl, a)
	case 2:
		m.msg = w.SetPetMode(a, PetFollow)
	case 3:
		m.msg = w.SetPetMode(a, PetStay)
	case 4:
		m.msg = w.SetPetMode(a, PetHome)
	case 5:
		m.startNaming(false)
	case 6:
		if msg := w.ThrowStick(pl, a); msg != "" {
			m.msg = msg
			return false
		}
		return true
	case 7:
		m.msg = w.DoseAnimal(pl, a)
	case 8, -2:
		return true
	}
	return false
}

func (m *PetMenu) Draw(g *Game, fb *Img) {
	w := g.W
	a := m.Pet
	p := a.Pet
	sp := p.species()
	x0, y0, W, H := ScreenW/2-128, 80, 256, 226
	if m.naming {
		H = 96
	}
	panel(fb, x0, y0, W, H)
	// the animal itself, three times life size, facing you
	saved, mv := a.Dir, a.Moving
	a.Dir, a.Moving = DirDown, false
	img := petFrame(a)
	a.Dir, a.Moving = saved, mv
	fb.DrawScaled(img, x0+14, y0+12+(22-img.H)*3/2, 3)
	tx := x0 + 14 + 22*3 + 10
	if m.naming {
		title := "Name your " + sp.Noun
		if !m.fresh {
			title = "Rename " + p.PetName
		}
		fb.Text(tx, y0+16, title, uiSel, 1)
		s := string(m.name)
		if int(g.Time*2)%2 == 0 {
			s += "_"
		}
		fb.FillRect(tx-2, y0+32, 150, 14, e.Hex(0x161b24))
		fb.Text(tx+2, y0+35, s, uiInk, 1)
		fb.Text(tx, y0+54, "Type a name, Enter to confirm.", uiInk2, 1)
		fb.Text(tx, y0+66, "Esc keeps \""+p.PetName+"\".", uiInk2, 1)
		return
	}
	fb.Text(tx, y0+14, p.PetName+" the "+sp.Noun, uiSel, 1)
	fb.Text(tx, y0+28, capFirst(petAffectionWord(p))+".", uiInk, 1)
	fb.Text(tx, y0+40, w.petFedText(p)+", "+petModeNames[p.Mode]+".", uiInk2, 1)
	line := y0 + 52
	if p.HurtDay == w.Day() {
		fb.Text(tx, line, "Limping after a fight.", e.Hex(0xe09080), 1)
		line += 12
	}
	if p.ill(w) {
		s := "Sick with " + p.illName() + "."
		if p.IllTreated {
			s = "Dosed for " + p.illName() + "; mending."
		}
		fb.Text(tx, line, s, e.Hex(0xe0b070), 1)
		line += 12
	}
	if p.Gift != INone {
		fb.Text(tx, line, "Has something for you.", e.Hex(0xe8d080), 1)
		line += 12
	}
	for _, l := range wrapText("Likes "+likesList(p)+".", x0+W-12-tx) {
		if line < y0+76 {
			fb.Text(tx, line, l, uiInk2, 1)
			line += 11
		}
	}
	if m.msg != "" {
		for i, l := range wrapText(m.msg, W-28) {
			if i < 2 {
				fb.Text(x0+14, y0+84+i*11, l, e.Hex(0xffe0c0), 1)
			}
		}
	}
	m.l.draw(fb, uiInk)
}
