package game

import (
	"fmt"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// CharacterMenu (C) shows who you are: what you're wearing, your strength,
// your body's state and what you've learned. Pick a slot to change what's
// in it; the sprite updates as you do.
type CharacterMenu struct {
	sel     int
	picking bool
	opts    []ItemID
	psel    int
	ptop    int // the first choice shown: a long list scrolls
	t       float64
}

// popRows: how many choices fit on screen at once.
const popRows = 16

// popVisible: the choices shown, as a window on the list that keeps the
// selected one in view.
func (m *CharacterMenu) popVisible() int {
	n := min(len(m.opts), popRows)
	if m.psel < m.ptop {
		m.ptop = m.psel
	}
	if m.psel >= m.ptop+n {
		m.ptop = m.psel - n + 1
	}
	m.ptop = max(0, min(m.ptop, len(m.opts)-n))
	return n
}

func (m *CharacterMenu) Name() string { return "character" }

// slot 0 is the weapon, 1.. are the equipment slots
func (m *CharacterMenu) slotItem(p *PlayerData, i int) ItemID {
	if i == 0 {
		return p.Weapon
	}
	return p.Equip[EquipSlot(i)]
}

func (m *CharacterMenu) slotName(i int) string {
	if i == 0 {
		return "Weapon"
	}
	return SlotNames[i]
}

func (m *CharacterMenu) candidates(a *Actor, i int) []ItemID {
	var out []ItemID
	for _, id := range a.Inv.Sorted(-1) {
		it := Items[id]
		if it == nil {
			continue
		}
		if (i == 0 && it.Weapon != nil) || (i > 0 && it.Slot == EquipSlot(i)) {
			out = append(out, id)
		}
	}
	return append([]ItemID{INone}, out...)
}

func (m *CharacterMenu) Update(g *Game) bool {
	in := g.In
	w := g.W
	a := w.Player
	m.t += 1.0 / 60
	if in.Pressed(e.ACharacter) || in.Pressed(e.AMenu) || (in.Pressed(e.ACancel) && !m.picking) {
		in.Consume(e.ACharacter)
		in.Consume(e.AMenu)
		in.Consume(e.ACancel)
		return true
	}
	if in.Pressed(e.AMap) && !m.picking {
		in.Consume(e.AMap)
		g.UI.open(&MagicMenu{}) // your magic (magic_ui.go)
		return false
	}
	nSlots := int(NumSlots)
	if m.picking {
		if in.Pressed(e.ACancel) {
			in.Consume(e.ACancel)
			m.picking = false
			return false
		}
		if in.Pressed(e.AUp) {
			m.psel = (m.psel + len(m.opts) - 1) % len(m.opts)
		}
		if in.Pressed(e.ADown) {
			m.psel = (m.psel + 1) % len(m.opts)
		}
		if in.Wheel != 0 && len(m.opts) > popRows {
			m.psel = max(0, min(len(m.opts)-1, m.psel-in.Wheel))
		}
		n := m.popVisible()
		for r := 0; r < n; r++ {
			i := m.ptop + r
			if mouseIn(g, 250, m.popY()+6+r*14, 170, 13) {
				if in.MouseMoved {
					m.psel = i
				}
				if in.MouseClicked(0) {
					in.ConsumeMouse(0)
					m.psel = i
					m.apply(g)
					return false
				}
			}
		}
		if in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) {
			in.Consume(e.AConfirm)
			in.Consume(e.AInteract)
			m.apply(g)
		}
		return false
	}
	if in.Pressed(e.AUp) {
		m.sel = (m.sel + nSlots - 1) % nSlots
	}
	if in.Pressed(e.ADown) {
		m.sel = (m.sel + 1) % nSlots
	}
	choose := false
	for i := 0; i < nSlots; i++ {
		if mouseIn(g, 250, 74+i*24, 170, 22) {
			if in.MouseMoved {
				m.sel = i
			}
			if in.MouseClicked(0) {
				in.ConsumeMouse(0)
				m.sel = i
				choose = true
			}
		}
	}
	if in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) {
		in.Consume(e.AConfirm)
		in.Consume(e.AInteract)
		choose = true
	}
	if choose {
		m.opts = m.candidates(a, m.sel)
		m.psel = 0
		cur := m.slotItem(a.P, m.sel)
		for i, id := range m.opts {
			if id == cur {
				m.psel = i
			}
		}
		m.picking = true
	}
	return false
}

// popY places the choice list just under the slot being changed.
func (m *CharacterMenu) popY() int {
	n := min(len(m.opts), popRows)
	y := 74 + m.sel*24 + 22
	if y+n*14+12 > ScreenH-24 {
		y = ScreenH - 24 - n*14 - 12
	}
	return y
}

func (m *CharacterMenu) apply(g *Game) {
	w := g.W
	a := w.Player
	id := m.opts[m.psel]
	cur := m.slotItem(a.P, m.sel)
	switch {
	case m.sel == 0:
		a.P.Weapon = id
		if id != INone {
			w.Toast("Equipped "+Items[id].Name, 0xe0e0e0)
		}
		w.Sound("pickup", a)
	case id == INone:
		if cur != INone {
			w.Toast(w.Equip(a, cur), 0xe0e0e0) // equipping the worn item takes it off
		}
	case id != cur:
		w.Toast(w.Equip(a, id), 0xe0e0e0)
	}
	m.picking = false
}

func (m *CharacterMenu) Draw(g *Game, fb *Img) {
	w := g.W
	a := w.Player
	p := a.P
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 16, 16, ScreenW-32, ScreenH-32)
	header(fb, 30, 22, "Character")

	// --- left: who you are
	fb.Text(32, 46, a.Name, uiSel, 2)
	fb.Text(32, 66, fmt.Sprintf("%s  -  %s  -  age %d", RaceNames[p.Race], Backgrounds[p.Background], int(p.Age)), uiInk2, 1)
	if a.Sheet != nil {
		dir := []int{DirDown, DirLeft, DirUp, DirRight}[int(m.t/1.2)%4]
		im := a.Sheet.Frame(AnIdle, dir, int(m.t*3), a.Held)
		if im != nil {
			fb.DrawScaled(im, 70, 82, 3)
		}
	}
	base, eq, tmp := w.PlayerValor(a)
	y := 200
	rank := 0
	if p.Rank >= 0 && p.Rank < len(RankNames) {
		rank = p.Rank
	}
	fb.Text(32, y, fmt.Sprintf("Valor %.0f", base+eq+tmp), uiSel, 1)
	fb.Text(110, y, fmt.Sprintf("(%.0f self, +%.0f gear, +%.0f other)", base, eq, tmp), uiInk2, 1)
	y += 12
	fb.Text(32, y, RankNames[rank], uiInk, 1)
	fb.Text(140, y, fmt.Sprintf("Armour %.0f", p.ArmourValue()), uiInk, 1)
	y += 14
	stats := []struct {
		n string
		v float64
		c uint32
	}{{"Arcana", p.Arcana, 0x8a6ae0}, {"Vigor", p.Vigor, 0xd85a3a}, {"Resolve", p.Resolve, 0x4a9ad0}}
	for _, s := range stats {
		fb.Text(32, y+1, s.n, uiInk, 1)
		bar(fb, 90, y, 120, 7, s.v, 100, s.c, fmt.Sprintf("%.0f", s.v))
		y += 11
	}
	if bornInWorld(a) && !p.MagicKnown {
		known := "Magic: none that you know of" // hidden until it's found (birth.go, potential.go)
		if p.Codex["assessed-none"] {
			known = "Magic: Mira could find none in you"
		}
		fb.Text(32, y+2, known, uiInk2, 1)
	} else {
		fb.Text(32, y+2, fmt.Sprintf("%s affinity, mastery %.0f", AffNames[p.Aff], p.Mastery), uiInk2, 1)
	}

	// --- middle: what you wear
	fb.Text(250, 60, "Equipment", uiSel, 1)
	for i := 0; i < int(NumSlots); i++ {
		yy := 74 + i*24
		bg := uiParch2
		if i == m.sel && !m.picking {
			bg = uiGold
		}
		fb.FillRect(250, yy, 170, 22, bg)
		fb.Text(254, yy+2, m.slotName(i), uiInk2, 1)
		id := m.slotItem(p, i)
		if id != INone && Items[id] != nil {
			if ic := Items[id].Icon; ic != nil {
				fb.Draw(ic, 400, yy+3)
			}
			fb.Text(254, yy+12, Items[id].Name, uiInk, 1)
		} else {
			fb.Text(254, yy+12, "-", uiInk2, 1)
		}
	}
	if m.picking {
		py := m.popY()
		n := m.popVisible()
		fb.FillRect(244, py, 182, n*14+12, uiDark)
		fb.FillRect(246, py+2, 178, n*14+8, uiParch)
		if m.ptop > 0 {
			fb.Text(408, py+3, "^", uiInk2, 1)
		}
		if m.ptop+n < len(m.opts) {
			fb.Text(408, py+n*14+3, "v", uiInk2, 1)
		}
		for r := 0; r < n; r++ {
			i := m.ptop + r
			id := m.opts[i]
			yy := py + 6 + r*14
			if i == m.psel {
				fb.FillRect(248, yy-1, 174, 13, uiGold)
			}
			name := "(nothing)"
			if id != INone {
				name = Items[id].Name
				if it := Items[id]; it.Armour > 0 {
					name += fmt.Sprintf("  [%.0f]", it.Armour)
				} else if it.Weapon != nil {
					name += fmt.Sprintf("  [%.0f dmg]", it.Weapon.Dmg)
				}
			}
			fb.Text(252, yy+2, name, uiInk, 1)
		}
	}

	// --- right: body and learning
	x := 440
	y = 46
	fb.Text(x, y, "Body", uiSel, 1)
	y += 12
	needs := []struct {
		n string
		v float64
		c uint32
	}{{"Hunger", p.Needs.Hunger, 0xd8a040}, {"Thirst", p.Needs.Thirst, 0x4a9ad0}, {"Energy", p.Needs.Energy, 0x8ac04a}, {"Hygiene", p.Needs.Hygiene, 0xa0c8d8}, {"Warmth", p.Needs.Warmth, 0xe87a40}}
	if w.Survival == 0 {
		fb.Text(x, y, "Survival needs are off.", uiInk2, 1)
		y += 12
	} else {
		for _, s := range needs {
			fb.Text(x, y+1, s.n, uiInk, 1)
			bar(fb, x+52, y, 100, 7, s.v, 100, s.c, "")
			y += 11
		}
	}
	if ml := w.mealLine(g.W.Player); ml != "" {
		for _, l := range e.Wrap(ml, 180) {
			fb.Text(x, y+1, l, e.Hex(0xf0d8a0), 1)
			y += 10
		}
	}
	var hurts []string
	inj := p.Injury
	if inj.Bleed > 0 {
		hurts = append(hurts, "bleeding")
	}
	if inj.Head > 0 {
		hurts = append(hurts, "head wound")
	}
	if inj.Leg > 0 {
		hurts = append(hurts, "hurt leg (slower)")
	}
	if inj.Arm > 0 {
		hurts = append(hurts, "hurt arm (weaker)")
	}
	if inj.Burn > 0 {
		hurts = append(hurts, "burns")
	}
	if inj.LostArmL || inj.LostArmR {
		hurts = append(hurts, "lost an arm")
	}
	if p.Sick != nil {
		hurts = append(hurts, "ill with "+p.Sick.Name())
	}
	if inj.Scars > 0 {
		hurts = append(hurts, fmt.Sprintf("%d scars", inj.Scars))
	}
	if len(hurts) == 0 {
		hurts = []string{"unhurt"}
	}
	for _, l := range e.Wrap("Injuries: "+strings.Join(hurts, ", "), 160) {
		fb.Text(x, y+2, l, uiInk, 1)
		y += 10
	}
	y += 8
	fb.Text(x, y, "Skills", uiSel, 1)
	y += 12
	var sk []string
	for k := range p.Skills {
		sk = append(sk, k)
	}
	sort.Strings(sk)
	if len(sk) == 0 {
		fb.Text(x, y, "None yet. Work at a station.", uiInk2, 1)
		y += 11
	}
	for _, k := range sk {
		fb.Text(x, y, fmt.Sprintf("%-10s %3.0f", strings.Title(k), p.Skills[k]), uiInk, 1)
		y += 11
	}
	y += 6
	if gr := giftsRows(p); len(gr) > 0 {
		fb.Text(x, y, "Gifts: "+strings.Join(gr, ", "), e.Hex(0x9a70d0), 1)
		y += 14
	}
	if p.Truthsense > 0 {
		fb.Text(x, y, fmt.Sprintf("Truthsense  %s", langLevel(p.Truthsense+0.2)), e.Hex(0x9a70d0), 1)
		y += 14
	}
	faith := "Faith: none"
	if f := faithDef(p.Faith); f != nil {
		faith = fmt.Sprintf("Faith: %s (%s)", f.Name, map[bool]string{true: "devout", false: "observant"}[p.Devotion >= 0.7])
	}
	fb.Text(x, y, faith, uiInk, 1)
	y += 14
	fb.Text(x, y, "Tongues", uiSel, 1)
	y += 12
	for _, l := range g.W.tonguesRows(g.W.Player) {
		fb.Text(x, y, l, uiInk, 1)
		y += 11
	}
	y += 6
	fb.Text(x, y, "Renown", uiSel, 1)
	y += 12
	if len(p.Fame) == 0 {
		fb.Text(x, y, "Nobody knows your name yet.", uiInk2, 1)
		y += 11
	}
	var regions []string
	for k := range p.Fame {
		regions = append(regions, k)
	}
	sort.Strings(regions)
	for _, k := range regions {
		fb.Text(x, y, fmt.Sprintf("%s  %.0f", k, p.Fame[k]), uiInk, 1)
		y += 11
	}
	if p.Guild != nil {
		fb.Text(x, y, p.Guild.RankName()+", "+p.Guild.Name, uiInk, 1)
		y += 11
	}
	if p.Party != "" {
		fb.Text(x, y, "Rides with "+p.Party, uiInk, 1)
		y += 11
	}
	fb.Text(30, ScreenH-30, fmt.Sprintf("Lore learned: %d   Days lived here: %d", len(p.Lore), p.Days), uiInk2, 1)
	hint := "Up/Down choose a slot, E/Enter change it, M your magic, C or Esc close"
	if m.picking {
		hint = "Pick what to wear. Esc/Backspace goes back."
	}
	fb.Text(ScreenW-30-len(hint)*6, ScreenH-30, hint, uiInk2, 1)
}
