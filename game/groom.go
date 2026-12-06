package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Looking after yourself. People notice how you keep: go about grubby and
// they say so, warm to you more slowly, and charge you a little more; go
// about filthy and it's worse, and anyone you're creeping up on smells you
// coming. Fresh from a wash, you're a little better company. Wash at a
// well, in the river or out in the rain, or pay Marta for a hot bath at the
// Kettle, which also warms you through and eases a sore head. Pip will cut
// your hair and trim your beard for a few coins, and a wardrobe in your
// room or your own house lets you change your clothes. Anyone who knows you
// remarks on a new look the first time they see it.

const (
	bathPrice   = 4
	barberPrice = 3
)

func init() {
	d := &ItemDef{Name: "Wardrobe kit", Cat: CatMisc, Price: 34, Desc: "A tall oak wardrobe. Set it up in your home to change your clothes."}
	Items[IWardrobeKit] = d
	finishItems(IWardrobeKit)
	furnitureKits = append(furnitureKits, IWardrobeKit, IStoveKit)
	Recipes = append(Recipes, Recipe{IWardrobeKit, 1, StBench, map[ItemID]int{IWood: 4, IIronIngot: 1}, 3})
	// a cooking stove for a house of your own
	Items[IStoveKit] = &ItemDef{Name: "Stove kit", Cat: CatMisc, Price: 45, Desc: "An iron cooking stove. Set it up in your home to cook without paying for someone else's."}
	finishItems(IStoveKit)
	Recipes = append(Recipes, Recipe{IStoveKit, 1, StAnvil, map[ItemID]int{IIronIngot: 2, IStone: 3}, 3})
}

func paintGroomIcon(m *Img, id ItemID) bool {
	if id == IStoveKit {
		iron := e.Hex(0x4a4a54)
		m.FillRect(3, 4, 10, 10, iron)
		m.FillRect(4, 5, 8, 2, e.Hex(0x6a6a74))
		m.FillRect(5, 9, 6, 4, e.Hex(0xe8782a))
		m.FillRect(11, 1, 2, 4, iron)
		return true
	}
	if id != IWardrobeKit {
		return false
	}
	wood := e.Hex(0x8a5a36)
	m.FillRect(4, 1, 8, 14, wood)
	m.FillRect(5, 2, 3, 12, e.Lighten(wood, 0.15))
	m.FillRect(8, 2, 3, 12, e.Lighten(wood, 0.1))
	m.Set(7, 8, e.Hex(0xe0c060))
	m.Set(8, 8, e.Hex(0xe0c060))
	return true
}

// hygieneLevel: 0 filthy, 1 grubby, 2 ordinary, 3 fresh.
func (pd *PlayerData) hygieneLevel() int {
	h := pd.Needs.Hygiene
	switch {
	case h < 10:
		return 0
	case h < 25:
		return 1
	case h >= 85:
		return 3
	}
	return 2
}

// HygienePrice: shopkeepers charge the unwashed a little more.
func (pd *PlayerData) HygienePrice() float64 {
	switch pd.hygieneLevel() {
	case 0:
		return 1.2
	case 1:
		return 1.1
	}
	return 1
}

// hygieneCharm scales how much a friendly chat warms someone to you.
func (pd *PlayerData) hygieneCharm() float64 {
	switch pd.hygieneLevel() {
	case 0:
		return 0.25
	case 1:
		return 0.5
	case 3:
		return 1.3
	}
	return 1
}

// smellRemark: what people say when you could do with a wash.
func (w *World) smellRemark(npc *Actor) string {
	l := w.Player.P.hygieneLevel()
	if l > 1 {
		return ""
	}
	if npc.NPC.Role == RoleChild {
		return pickAmb(w, "Pooh! You smell like the pig pen!", "Mum says if you don't wash, mushrooms grow on you. Is that true? You might have some.")
	}
	if l == 0 {
		return pickAmb(w, "Gods above, when did you last see water? Stand downwind, would you.",
			"I'm sorry, I can't, not with that smell. Go and wash. Please.",
			"You smell like something the river gave up. The well's in the square.")
	}
	return pickAmb(w, "You've been on the road a while, haven't you? I can tell.",
		"No offence, but a wash wouldn't hurt.", "Is that you or the pig farm?")
}

// newLookRemark: someone who knows you notices a haircut or new clothes,
// once.
func (w *World) newLookRemark(npc *Actor) string {
	pd := w.Player.P
	n := npc.NPC
	if pd.LookDay == 0 || n.LookNoted >= pd.LookDay || n.R(w.Player.ID).Fam < 15 {
		return ""
	}
	n.LookNoted = pd.LookDay
	n.R(w.Player.ID).Aff = math.Min(100, n.R(w.Player.ID).Aff+1)
	if pd.LookWhat == "clothes" {
		return pickAmb(w, "New clothes? They suit you.", "Look at you, all dressed up! Somewhere to be?", "That colour's good on you.")
	}
	return pickAmb(w, "Oh, you've had your hair done! It suits you.", "Something's different. Your hair! Very smart.", "Did Pip cut that? He's better with a knife than I thought.")
}

// TakeBath: a hot bath at the Kettle.
func (g *Game) TakeBath(keeper *Actor) string {
	w := g.W
	p := w.Player
	if p.Coins < bathPrice {
		return fmt.Sprintf("A bath's %d gold, love. Water doesn't heat itself.", bathPrice)
	}
	p.Coins -= bathPrice
	w.payOwner(keeper.NPC.Work, bathPrice)
	g.SkipTime(w.Clock+40, "You soak until the water goes cold...", func() {
		pd := p.P
		pd.Needs.Hygiene = 100
		pd.cleanClothes()
		pd.Needs.Warmth = 100
		pd.Blood = 0
		pd.Hangover = math.Max(0, pd.Hangover-90)
		p.St = p.MaxSt
		w.Toast("Clean, warm and new-made. (Hygiene restored)", 0xa0e0ff)
	})
	return "The tub's out back and the water's hot. Take your time.#close"
}

// ---- the barber's chair and the wardrobe ----------------------------------

// wearable outfits: what you can put on from a wardrobe (armour comes from
// your equipment, not your clothes).
var wardrobeTops = []int{TopTunic, TopVest, TopDress, TopRobe, TopApron, TopCoat, TopSmock}

type lookField struct {
	name string
	n    int
	get  func(l *Look) int
	set  func(l *Look, i int)
	show func(i int) string
}

func colourIndex(xs []uint32, v uint32) int {
	for i, x := range xs {
		if x == v {
			return i
		}
	}
	return 0
}

func barberFields() []lookField {
	return []lookField{
		{"Hair", NumHair, func(l *Look) int { return l.Hair }, func(l *Look, i int) { l.Hair = i }, func(i int) string { return HairNames[i] }},
		{"Hair colour", len(HairColors), func(l *Look) int { return colourIndex(HairColors, l.HairC) }, func(l *Look, i int) { l.HairC = HairColors[i] }, func(i int) string { return HairColorNames[i] }},
		{"Beard", len(BeardNames), func(l *Look) int { return l.Beard }, func(l *Look, i int) { l.Beard = i }, func(i int) string { return BeardNames[i] }},
	}
}

func wardrobeFields() []lookField {
	return []lookField{
		{"Outfit", len(wardrobeTops), func(l *Look) int {
			for i, t := range wardrobeTops {
				if t == l.Top {
					return i
				}
			}
			return 0
		}, func(l *Look, i int) { l.Top = wardrobeTops[i] }, func(i int) string { return TopNames[wardrobeTops[i]] }},
		{"Outfit colour", len(ClothColors), func(l *Look) int { return colourIndex(ClothColors, l.C1) }, func(l *Look, i int) { l.C1 = ClothColors[i] }, func(i int) string { return ClothNames[i] }},
		{"Accent colour", len(ClothColors), func(l *Look) int { return colourIndex(ClothColors, l.C2) }, func(l *Look, i int) { l.C2 = ClothColors[i] }, func(i int) string { return ClothNames[i] }},
		{"Headwear", NumHats, func(l *Look) int { return l.Hat }, func(l *Look, i int) { l.Hat = i }, func(i int) string { return HatNames[i] }},
		{"Cloak", 2, func(l *Look) int {
			if l.Cape {
				return 1
			}
			return 0
		}, func(l *Look, i int) { l.Cape = i == 1 }, func(i int) string { return []string{"No", "Yes"}[i] }},
		{"Cloak colour", len(ClothColors), func(l *Look) int { return colourIndex(ClothColors, l.CapeC) }, func(l *Look, i int) { l.CapeC = ClothColors[i] }, func(i int) string { return ClothNames[i] }},
	}
}

// LookMenu changes how the player looks: the barber's chair (paid) or a
// wardrobe (free). Left/right to change, Enter on "Done" to keep it.
type LookMenu struct {
	Barber bool
	Keeper *Actor
	fields []lookField
	look   Look
	start  Look
	sel    int
	sheet  *Sheet
	t      float64
	inited bool
}

func (m *LookMenu) Name() string { return "look" }

func (m *LookMenu) init(g *Game) {
	m.inited = true
	m.look = g.W.Player.P.Look
	m.start = m.look
	if m.Barber {
		m.fields = barberFields()
	} else {
		m.fields = wardrobeFields()
	}
	m.refresh(g)
}

func (m *LookMenu) refresh(g *Game) {
	l := m.look
	l.Race = g.W.Player.P.Race
	m.sheet = NewSheet(l)
}

func (m *LookMenu) price() int {
	if m.Barber && m.look != m.start {
		return barberPrice
	}
	return 0
}

// apply keeps the new look. Returns what to tell the player.
func (m *LookMenu) apply(g *Game) string {
	w := g.W
	p := w.Player
	if m.look == m.start {
		return ""
	}
	if c := m.price(); c > 0 {
		if p.Coins < c {
			return fmt.Sprintf("That's %d gold for the chair. Come back when you have it.", c)
		}
		p.Coins -= c
		if m.Keeper != nil && m.Keeper.NPC != nil && m.Keeper.NPC.Work != nil {
			w.payOwner(m.Keeper.NPC.Work, c)
		}
	}
	p.P.Look = m.look
	p.P.LookDay = w.dayIndex() + 1 // +1 so day 0 still counts as a change
	p.P.LookWhat = "clothes"
	if m.Barber {
		p.P.LookWhat = "hair"
	}
	w.RefreshLook(p)
	if m.Barber {
		return "Pip stands back and admires his work. \"There. You look almost respectable.\""
	}
	return "You change your clothes."
}

func (m *LookMenu) Update(g *Game) bool {
	if !m.inited {
		m.init(g)
	}
	in := g.In
	m.t += 1.0 / 60
	rows := len(m.fields) + 2 // fields, Done, Cancel
	if in.Pressed(e.ADown) {
		m.sel = (m.sel + 1) % rows
	}
	if in.Pressed(e.AUp) {
		m.sel = (m.sel + rows - 1) % rows
	}
	for i := 0; i < rows; i++ {
		if mouseIn(g, 90, 90+i*16-2, 220, 14) {
			if in.MouseMoved {
				m.sel = i
			}
		}
	}
	step := 0
	if in.Pressed(e.ARight) {
		step = 1
	}
	if in.Pressed(e.ALeft) {
		step = -1
	}
	if m.sel < len(m.fields) && in.MouseClicked(0) && mouseIn(g, 90, 90+m.sel*16-2, 220, 14) {
		in.ConsumeMouse(0)
		step = 1
	}
	if step != 0 && m.sel < len(m.fields) {
		f := m.fields[m.sel]
		f.set(&m.look, (f.get(&m.look)+step+f.n)%f.n)
		m.refresh(g)
		g.W.Sound("ui", nil)
	}
	confirm := in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) || in.MouseClicked(0) && mouseIn(g, 90, 90+m.sel*16-2, 220, 14)
	if in.Pressed(e.ACancel) || confirm && m.sel == len(m.fields)+1 {
		in.Consume(e.ACancel)
		in.Consume(e.AConfirm)
		in.ConsumeMouse(0)
		return true
	}
	if confirm && m.sel == len(m.fields) {
		in.Consume(e.AConfirm)
		in.Consume(e.AInteract)
		in.ConsumeMouse(0)
		if msg := m.apply(g); msg != "" {
			g.UI.Say(m.Keeper, keeperLabel(m.Keeper), msg)
		}
		return true
	}
	return false
}

func keeperLabel(a *Actor) string {
	if a == nil {
		return ""
	}
	return a.Name
}

func (m *LookMenu) Draw(g *Game, fb *Img) {
	if !m.inited {
		return
	}
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 70, 40, 500, 280)
	title := "Your wardrobe"
	if m.Barber {
		title = "The barber's chair"
	}
	header(fb, 86, 48, title)
	for i, f := range m.fields {
		y := 90 + i*16
		c := uiInk
		if i == m.sel {
			c = uiSel
			fb.BlendRect(88, y-3, 224, 14, e.WithAlpha(0x9a3a2a, 40))
		}
		fb.Text(94, y, f.name, uiInk2, 1)
		fb.Text(186, y, "< "+f.show(f.get(&m.look))+" >", c, 1)
	}
	y := 90 + len(m.fields)*16 + 6
	labels := []string{"Done", "Never mind"}
	if c := m.price(); c > 0 {
		labels[0] = fmt.Sprintf("Done (%d gold)", c)
	}
	for i, l := range labels {
		c := uiInk
		if m.sel == len(m.fields)+i {
			c = uiSel
			fb.BlendRect(88, y+i*16-3, 224, 14, e.WithAlpha(0x9a3a2a, 40))
		}
		fb.Text(94, y+i*16, l, c, 1)
	}
	hint := "Left and right to change."
	if m.Barber {
		hint = fmt.Sprintf("Pip charges %d gold for a cut, whatever you choose.", barberPrice)
	}
	fb.Text(94, 290, hint, uiInk2, 1)
	// the preview, turning slowly
	cx, cy := 450, 200
	fb.FillEllipse(cx-50, cy+52, 100, 20, e.WithAlpha(0x000000, 60))
	if m.sheet != nil {
		dir := []int{DirDown, DirLeft, DirUp, DirRight}[int(m.t/1.6)%4]
		fr := m.sheet.Frame(AnIdle, dir, int(m.t*2), HNone)
		fb.DrawScaled(fr, cx-fr.W*2, cy+60-fr.H*4, 4)
		pt := m.sheet.Portrait(false, 1)
		fb.Draw(pt, 340, 60)
	}
}

// ownsWardrobe: the wardrobe in your rented room or your own house.
func (w *World) ownsWardrobe(a *Actor, o *Object) bool {
	if o.Kind != OWardrobe {
		return false
	}
	if o.Map.ID == "kettle_up" || o.Owner == a {
		return true
	}
	b := w.BuildingAt(o.Map, o.X, o.Y-8)
	return b != nil && b == w.playerHouse()
}

// dingy: the grubby look, as a light multiplier on the player's sprite.
func (pd *PlayerData) dingy() (float32, float32, float32, bool) {
	r, g, b, ok := float32(1), float32(1), float32(1), false
	switch pd.hygieneLevel() {
	case 0:
		r, g, b, ok = 0.78, 0.7, 0.6, true
	case 1:
		r, g, b, ok = 0.9, 0.84, 0.76, true
	}
	if pd.bloodied() {
		// a rusty red cast over everything
		k := float32(pd.Blood)
		g *= 1 - 0.28*k
		b *= 1 - 0.3*k
		ok = true
	}
	return r, g, b, ok
}
