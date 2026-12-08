package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Panel is one layer of UI (menus, dialogue, shop...).
type Panel interface {
	Update(g *Game) bool // return true to close
	Draw(g *Game, fb *Img)
	Name() string
}

type UI struct {
	g     *Game
	stack []Panel
}

func newUI(g *Game) *UI { return &UI{g: g} }

func (u *UI) reset()       { u.stack = nil }
func (u *UI) open(p Panel) { u.stack = append(u.stack, p); u.g.W.Sound("ui", nil) }
func (u *UI) Modal() bool  { return len(u.stack) > 0 }
func (u *UI) top() Panel {
	if len(u.stack) == 0 {
		return nil
	}
	return u.stack[len(u.stack)-1]
}
func (u *UI) TopIs(n string) bool { t := u.top(); return t != nil && t.Name() == n }
func (u *UI) Paused() bool {
	for _, p := range u.stack {
		switch p.Name() {
		case "pause", "settings", "controls", "load", "inventory", "journal", "map", "credits", "arrest", "sleep", "character", "death", "prison":
			return true
		}
	}
	return false
}

func (u *UI) Update() {
	t := u.top()
	if t == nil {
		return
	}
	if ck, ok := t.(closeKeyed); ok && u.g.In != nil && u.g.In.Pressed(ck.closeKey()) {
		u.g.In.Consume(ck.closeKey())
		u.close(t) // the key that opened it closes it (controls.go)
		return
	}
	if t.Update(u.g) {
		u.close(t)
	}
}

func (u *UI) close(p Panel) {
	for i := len(u.stack) - 1; i >= 0; i-- {
		if u.stack[i] == p {
			u.stack = append(u.stack[:i], u.stack[i+1:]...)
			if c, ok := p.(interface{ OnClose(*Game) }); ok {
				c.OnClose(u.g)
			}
			return
		}
	}
}

func (u *UI) Draw(fb *Img) {
	for _, p := range u.stack {
		p.Draw(u.g, fb)
	}
}

// Say shows a dialogue box (who may be nil for narration).
func (u *UI) Say(who *Actor, name, text string) *Dialogue {
	d := &Dialogue{Who: who, Title: name, Text: text}
	if who != nil && name == "" {
		d.Title = who.Name
		if who.NPC != nil {
			d.Title += " · " + who.NPC.Title
		}
	}
	u.stack = append(u.stack, d)
	return d
}

// ---------------------------------------------------------------------------
// Drawing helpers

// The EVERWOVEN interface (SDV §76-78): warm wooden frames round cream
// pages, dark brown lettering, a deep russet for what's selected or
// important on a soft gold ground. Our own, drawn for this game: no other
// game's art. SIN keeps its own dark purple. High contrast swaps these for
// white on near-black (accessibility.go).
var (
	uiParch  = e.Hex(0xf2dcae) // the page
	uiParch2 = e.Hex(0xe2c088) // raised fill: tabs, chips, input lines
	uiInk    = e.Hex(0x4a2a14) // body text
	uiInk2   = e.Hex(0x86603e) // secondary text
	uiGold   = e.Hex(0xf6c66a) // selected fills behind text
	uiDark   = e.Hex(0x3a1e0e) // outlines
	uiSel    = e.Hex(0xa83a14) // selected and important text
	uiFrame  = e.Hex(0xb46a34) // the frame's wood
	uiFrameD = e.Hex(0x7a4220)
	uiFrameL = e.Hex(0xdc9a52) // the wood's lit edge
	uiShadow = e.Hex(0xd8b478) // the soft shadow under lettering on a page
	// lettering on the HUD's dark walnut frames
	hudInk  = e.Hex(0xf4e6c8)
	hudInk2 = e.Hex(0xc8b490)
	hudDark = e.Hex(0x1e0e06)
	// parchment surfaces
	uiPaperP = e.Hex(0xf2e6c8)
	uiInkP   = e.Hex(0x3a2a1e)
	uiInk2P  = e.Hex(0x7a6048)
	uiSelP   = e.Hex(0x9a3a2a)
)

// panel: a window: a wooden frame, lit along its top and left, round a
// cream page with a faint grain, brass at the corners, a soft shadow.
func panel(fb *Img, x, y, w, h int) {
	fb.BlendRect(x+3, y+4, w, h, 0x58000000)
	fb.FillRect(x, y, w, h, uiDark)
	// the frame: four pixels of wood
	fb.FillRect(x+1, y+1, w-2, h-2, uiFrame)
	fb.FillRect(x+1, y+1, w-2, 1, uiFrameL)
	fb.FillRect(x+1, y+1, 1, h-2, uiFrameL)
	fb.FillRect(x+1, y+h-2, w-2, 1, uiFrameD)
	fb.FillRect(x+w-2, y+1, 1, h-2, uiFrameD)
	for xx := x + 6; xx < x+w-6; xx += 7 {
		fb.Set(xx, y+2+(xx/7)%2, uiFrameD) // grain in the wood
		fb.Set(xx+3, y+h-3-(xx/7)%2, uiFrameD)
	}
	// the page, set in
	fb.FillRect(x+4, y+4, w-8, h-8, uiFrameD)
	fb.FillRect(x+5, y+5, w-10, h-10, uiParch)
	fb.FillRect(x+5, y+5, w-10, 1, e.Mix(uiParch, uiFrameD, 0.25)) // its top edge in the frame's shadow
	for yy := y + 9; yy < y+h-6; yy += 4 {
		for xx := x + 7 + (yy/4)%3*5; xx < x+w-7; xx += 13 {
			fb.Set(xx, yy, e.Mix(uiParch, uiParch2, 0.35)) // the paper's grain
		}
	}
	// brass corners
	for _, c := range [][2]int{{x + 1, y + 1}, {x + w - 6, y + 1}, {x + 1, y + h - 6}, {x + w - 6, y + h - 6}} {
		fb.FillRect(c[0]+1, c[1], 3, 5, e.Hex(0xc8962e))
		fb.FillRect(c[0], c[1]+1, 5, 3, e.Hex(0xc8962e))
		fb.Set(c[0]+2, c[1]+2, e.Hex(0xfff0b0))
		fb.Set(c[0]+1, c[1]+1, e.Hex(0xf0d070))
		fb.Set(c[0]+3, c[1]+3, e.Hex(0x7a5418))
	}
}

// Handheld-style message windows: a white page in a rounded blue-grey frame
// with dark grey lettering and a soft grey drop shadow. Conversations use
// these so speech reads big and clean against the scene.
var (
	dsFill   = e.Hex(0xfaecc8)
	dsInk    = e.Hex(0x4a2a14)
	dsShadow = e.Hex(0xdcc08a)
	dsBand   = e.Hex(0xb46a34)
	dsEdge   = e.Hex(0x3a1e0e)
	dsLight  = e.Hex(0xdc9a52)
	dsAccent = e.Hex(0xb03a1a)
)

func dsBox(fb *Img, x, y, w, h int) {
	fb.BlendRect(x+2, y+3, w, h, 0x60000000)
	// rounded outline: corners cut by two pixels
	fb.FillRect(x+2, y, w-4, h, dsEdge)
	fb.FillRect(x, y+2, w, h-4, dsEdge)
	fb.FillRect(x+1, y+1, w-2, h-2, dsEdge)
	fb.FillRect(x+2, y+1, w-4, h-2, dsBand)
	fb.FillRect(x+1, y+2, w-2, h-4, dsBand)
	fb.FillRect(x+2, y+2, w-4, 1, dsLight)
	fb.FillRect(x+4, y+4, w-8, h-8, dsEdge)
	fb.FillRect(x+5, y+5, w-10, h-10, dsFill)
	// the frame's right end, like a scroll's rolled edge
	fb.FillRect(x+w-12, y+5, 7, h-10, e.Hex(0xf0dcb0))
	fb.FillRect(x+w-12, y+5, 1, h-10, e.Hex(0xd8bc88))
}

func dsText(fb *Img, x, y int, s string, sc int) {
	fb.TextShadow(x, y, s, dsInk, dsShadow, sc)
}

// darkPanel: the light-weight HUD frame: dark walnut, see-through, a
// warm wooden edge (the HUD's lettering stays light on it).
func darkPanel(fb *Img, x, y, w, h int) {
	fb.BlendRect(x, y, w, h, 0xd8301a10)
	fb.RectLine(x-1, y-1, w+2, h+2, e.WithAlpha(0x1e0e06, 210))
	fb.RectLine(x, y, w, h, e.WithAlpha(0xb46a34, 230))
	fb.FillRect(x+1, y+1, w-2, 1, e.WithAlpha(0xdc9a52, 120))
	for _, c := range [][2]int{{x, y}, {x + w - 2, y}, {x, y + h - 2}, {x + w - 2, y + h - 2}} {
		fb.FillRect(c[0], c[1], 2, 2, e.Hex(0xf0d070))
	}
}

// header: a gold title with a rule beneath it.
func header(fb *Img, x, y int, s string) {
	fb.TextShadow(x, y, s, uiSel, uiShadow, 2)
	tw := e.TextWidth(s) * 2
	fb.FillRect(x, y+18, tw, 1, uiFrame)
	fb.FillRect(x+tw, y+17, 3, 3, uiFrame)
}

func mouseIn(g *Game, x, y, w, h int) bool {
	in := g.In
	return in.UsingMouse && in.MouseX >= x && in.MouseX < x+w && in.MouseY >= y && in.MouseY < y+h
}

// list is a keyboard/mouse navigable vertical menu.
type list struct {
	sel   int
	items []string
	off   []bool
	x, y  int
	w     int
	rowH  int
	max   int
	top   int
}

// update returns the chosen index, -1 for none, -2 for cancel.
func (l *list) update(g *Game) int {
	in := g.In
	n := len(l.items)
	if n == 0 {
		if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
			in.Consume(e.ACancel)
			in.Consume(e.AMenu)
			return -2
		}
		return -1
	}
	if l.rowH == 0 {
		l.rowH = 13
	}
	if in.Pressed(e.ADown) {
		l.sel = (l.sel + 1) % n
		g.W.Sound("ui", nil)
	}
	if in.Pressed(e.AUp) {
		l.sel = (l.sel - 1 + n) % n
		g.W.Sound("ui", nil)
	}
	if l.max > 0 {
		if l.sel < l.top {
			l.top = l.sel
		}
		if l.sel >= l.top+l.max {
			l.top = l.sel - l.max + 1
		}
	}
	for i := range l.items {
		ry := l.y + (i-l.top)*l.rowH
		if l.max > 0 && (i < l.top || i >= l.top+l.max) {
			continue
		}
		if mouseIn(g, l.x, ry-2, l.w, l.rowH) {
			if in.MouseMoved {
				l.sel = i
			}
			if in.MouseClicked(0) {
				in.ConsumeMouse(0)
				if l.off == nil || !l.off[i] {
					g.W.Sound("ui2", nil)
					return i
				}
			}
		}
	}
	if in.Wheel != 0 && l.max > 0 {
		l.sel = max(0, min(n-1, l.sel-in.Wheel))
	}
	if in.Pressed(e.AConfirm) {
		in.Consume(e.AConfirm)
		if l.off == nil || !l.off[l.sel] {
			g.W.Sound("ui2", nil)
			return l.sel
		}
	}
	if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		return -2
	}
	return -1
}

func (l *list) draw(fb *Img, ink uint32) {
	if l.rowH == 0 {
		l.rowH = 13
	}
	for i, s := range l.items {
		if l.max > 0 && (i < l.top || i >= l.top+l.max) {
			continue
		}
		y := l.y + (i-l.top)*l.rowH
		c := ink
		if l.off != nil && l.off[i] {
			c = e.Mix(ink, uiParch2, 0.6)
		}
		if i == l.sel {
			fb.FillRect(l.x-4, y-2, l.w, l.rowH-1, uiGold)
			fb.FillRect(l.x-4, y-2, 2, l.rowH-1, uiFrame)
			fb.Text(l.x-1, y, string(e.GlyphArrow), uiSel, 1)
			fb.Text(l.x+6, y, s, uiSel, 1)
		} else {
			fb.Text(l.x+5, y, s, c, 1)
		}
	}
	if l.max > 0 && len(l.items) > l.max {
		fb.Text(l.x+l.w-12, l.y-12, fmt.Sprintf("%d/%d", l.sel+1, len(l.items)), uiInk2, 1)
	}
}

// ---------------------------------------------------------------------------
// Title menu

type TitleMenu struct {
	l       list
	checked bool
	over    bool // the latest save's life has ended: another can begin in that world
	acts    []func()
}

func (m *TitleMenu) Name() string { return "title" }

func (m *TitleMenu) Update(g *Game) bool {
	latest := g.latestSlot()
	if !m.checked {
		m.checked = true
		if latest >= 0 {
			if sd, err := readSave(g.SavePath(latest)); err == nil && sd.Player.PD != nil && sd.Player.PD.Dead {
				m.over = true
			}
		}
	}
	var items []string
	var off []bool
	m.acts = nil
	add := func(s string, disabled bool, f func()) {
		items = append(items, s)
		off = append(off, disabled)
		m.acts = append(m.acts, f)
	}
	// a world, and a life in it (BIRTH §1): never a hero made to order
	add("Begin a New World", false, func() {
		g.State = StCreate
		g.UI.reset()
		g.UI.open(NewWorldMenuFor(g))
	})
	if m.over {
		add("Begin Another Life", false, func() { g.anotherLife(latest) })
	} else {
		add("Continue Your Life", latest < 0, func() {
			if err := g.Load(latest); err != nil {
				g.UI.Say(nil, "", "Could not load: "+err.Error())
			}
		})
	}
	add("Load World", latest < 0, func() { g.UI.open(&LoadMenu{}) })
	if g.Sin != nil && g.Sin.session {
		// SIN keeps the old way: a person made to order, grown, in a new world (BIRTH §5)
		add("[SIN] A new world, as someone made by hand", false, func() {
			g.State = StCreate
			g.UI.reset()
			g.UI.open(NewCreateMenu(g))
		})
	}
	add("Settings", false, func() { g.UI.open(&SettingsMenu{}) })
	add("Controls", false, func() { g.UI.open(&ControlsMenu{}) })
	add("Credits", false, func() { g.UI.open(&CreditsMenu{}) })
	add("Check for updates", false, func() { g.UI.open(&UpdateMenu{}) }) // updater.go
	add("Exit", false, func() { g.Quit = true })
	m.l.items, m.l.off = items, off
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-50, 206, 110, 15
	if c := m.l.update(g); c >= 0 && c < len(m.acts) {
		m.acts[c]()
	}
	return false
}

func (m *TitleMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x50100818)
	t := "EVERWOVEN"
	w := e.TextWidth(t) * 6
	x := ScreenW/2 - w/2
	y := 52 + int(math.Sin(g.Time*1.2)*2)
	fb.TextOutline(x+2, y+3, t, e.Hex(0x3a1a10), e.Hex(0x3a1a10), 6)
	fb.TextOutline(x, y, t, e.Hex(0xffd870), e.Hex(0x5a2a10), 6)
	for i := 0; i < 3; i++ {
		sx := x + int(math.Mod(g.Time*60+float64(i)*170, float64(w)))
		fb.FillRect(sx, y+4+i*13, 2, 2, e.Hex(0xffffff))
	}
	fb.TextCentered(ScreenW/2, y+52, "Pre-alpha · a living medieval realm, and one life in it", e.Hex(0xf0e0c0), 1)
	panel(fb, ScreenW/2-66, 194, 132, 132)
	m.l.draw(fb, uiInk)
	fb.Text(6, ScreenH-12, "v0.2.0 pre-alpha · "+BuildLabel()+" · original fantasy RPG · single-player", e.Hex(0xc8b898), 1)
}

// ---------------------------------------------------------------------------
// Character creation

type CreateMenu struct {
	newLife bool // a new life in the current world
	sel     int
	name    []rune
	pd      *PlayerData
	idx     map[string]int
	seed    uint64
	rot     float64
	sheet   *Sheet
	dirty   bool
	editing bool
	top     int // the first row shown: the list scrolls to fit the panel
}

// The creation list's layout: a window of rows that scrolls with the
// selection, and the Begin button pinned under it, always on screen.
const (
	createRowY   = 46
	createRowH   = 13
	createRows   = 20                                     // rows shown at once
	createBeginY = createRowY + createRows*createRowH + 8 // the Begin button
	createPanelH = 332
)

// createListLen: the scrolling rows (everything but the Begin button).
func createListLen() int { return len(createFields) - 1 }

// scrollTo keeps the selected row in the window.
func (m *CreateMenu) scrollTo() {
	if m.sel >= createListLen() {
		return // the Begin button, below the list
	}
	if m.sel < m.top {
		m.top = m.sel
	}
	if m.sel >= m.top+createRows {
		m.top = m.sel - createRows + 1
	}
	m.top = max(0, min(m.top, createListLen()-createRows))
}

// beginRect: the Begin button.
func beginRect() (x, y, w, h int) { return 22, createBeginY, 266, 18 }

var createFields = []string{"Name", "Race", "Beginning", "Family", "Background", "Innate magic", "Magical gift", "Body", "Height", "Skin", "Hair", "Hair colour", "Eyes", "Beard", "Outfit", "Outfit colour", "Accent colour", "Headwear", "Marking", "Cloak", "World seed", "History", "Realm size", "Peoples", "Population", "Difficulty", "Magic", "Disasters", "Temper", "Detail", "Randomise", "Begin adventure"}

// histChoices: how long the realm runs before you arrive (longer is slower
// to set up).
var histChoices = []int{30, 100, 300}

func NewCreateMenu(g *Game) *CreateMenu {
	m := &CreateMenu{name: []rune("Ash"), pd: NewPlayerData(), idx: map[string]int{}, seed: uint64(g.Time*1000) + 7}
	m.idx["Hair colour"] = 2
	def := DefaultConditions()
	m.idx["Realm size"], m.idx["Disasters"], m.idx["Temper"] = def.Size, def.Disasters, def.Temper
	m.idx["Population"], m.idx["Difficulty"] = g.Set.Population, g.Set.Survival
	m.idx["Outfit colour"] = 1
	m.idx["Accent colour"] = 7
	m.idx["Body"] = 1
	m.idx["Height"] = 1
	m.idx["Eyes"] = 1
	m.dirty = true
	return m
}

func (m *CreateMenu) Name() string { return "create" }

func (m *CreateMenu) count(f string) int {
	switch f {
	case "Race":
		return int(NumRaces)
	case "Beginning":
		return len(StartNames)
	case "Family":
		return len(BirthKinds)
	case "History":
		return len(histChoices)
	case "Realm size":
		return len(condSizeNames)
	case "Peoples":
		return len(condPeopleNames)
	case "Population":
		return len(PopNames)
	case "Difficulty":
		return len(SurvivalNames)
	case "Magic":
		return len(condMagicNames)
	case "Disasters":
		return len(condDisasterNames)
	case "Temper":
		return len(condTemperNames)
	case "Detail":
		return len(condDetailNames)
	case "Background":
		return len(Backgrounds)
	case "Innate magic":
		return int(NumAff)
	case "Magical gift":
		return len(giftNames)
	case "Body":
		return len(BuildNames)
	case "Height":
		return len(HeightNames)
	case "Skin":
		return len(RaceSkins(Race(m.idx["Race"])))
	case "Hair":
		return NumHair
	case "Hair colour":
		return len(HairColors)
	case "Eyes":
		return len(EyeColors)
	case "Beard":
		return len(BeardNames)
	case "Outfit":
		return NumTops - 1
	case "Outfit colour", "Accent colour":
		return len(ClothColors)
	case "Headwear":
		return NumHats
	case "Marking":
		return len(MarkNames)
	case "Cloak":
		return 2
	}
	return 0
}

func (m *CreateMenu) valueName(f string) string {
	i := m.idx[f]
	switch f {
	case "Name":
		s := string(m.name)
		if m.editing && int(math.Mod(float64(len(s))+0, 1)) == 0 {
			s += "_"
		}
		return s
	case "Race":
		return RaceNames[i]
	case "Beginning":
		return StartNames[i]
	case "History":
		return fmt.Sprintf("%d years lived before you arrive", histChoices[i])
	case "Realm size":
		return condSizeNames[i]
	case "Peoples":
		return condPeopleNames[i]
	case "Population":
		return PopNames[i] + " valley"
	case "Difficulty":
		return SurvivalNames[i] + " survival"
	case "Magic":
		return condMagicNames[i]
	case "Disasters":
		return condDisasterNames[i]
	case "Temper":
		return condTemperNames[i] + " kingdoms"
	case "Detail":
		return condDetailNames[i] + " simulation"
	case "Background":
		return Backgrounds[i]
	case "Family":
		return BirthKinds[i]
	case "Innate magic":
		return AffNames[i]
	case "Magical gift":
		return giftNames[i]
	case "Body":
		return BuildNames[i]
	case "Height":
		return HeightNames[i]
	case "Skin":
		return fmt.Sprintf("Tone %d", i+1)
	case "Hair":
		return HairNames[i]
	case "Hair colour":
		return HairColorNames[i]
	case "Eyes":
		return EyeColorNames[i]
	case "Beard":
		return BeardNames[i]
	case "Outfit":
		return TopNames[i]
	case "Outfit colour", "Accent colour":
		return ClothNames[i]
	case "Headwear":
		return HatNames[i]
	case "Marking":
		return MarkNames[i]
	case "Cloak":
		return []string{"No", "Yes"}[i]
	case "World seed":
		return fmt.Sprint(m.seed % 100000)
	}
	return ""
}

func (m *CreateMenu) look() Look {
	r := Race(m.idx["Race"])
	skins := RaceSkins(r)
	l := Look{Race: r, Build: m.idx["Body"], Height: m.idx["Height"], Skin: skins[m.idx["Skin"]%len(skins)], Hair: m.idx["Hair"], HairC: HairColors[m.idx["Hair colour"]],
		Eye: EyeColors[m.idx["Eyes"]], Beard: m.idx["Beard"], Top: m.idx["Outfit"], C1: ClothColors[m.idx["Outfit colour"]], C2: ClothColors[m.idx["Accent colour"]],
		Hat: m.idx["Headwear"], HatC: ClothColors[(m.idx["Accent colour"]+3)%len(ClothColors)], Mark: m.idx["Marking"], Cape: m.idx["Cloak"] == 1, CapeC: ClothColors[m.idx["Accent colour"]],
		Pants: 0x4a3a2e, Boots: 0x2e2220}
	if l.Top == TopArmor {
		l.Top = TopJerkin
	}
	return l
}

func (m *CreateMenu) Update(g *Game) bool {
	in := g.In
	m.rot += 1.0 / 60
	f := createFields[m.sel]
	if m.editing {
		done := false
		for _, r := range in.Text {
			if r == '\n' {
				done = true
			} else if r >= 32 && r < 127 && len(m.name) < 16 {
				m.name = append(m.name, r)
			}
		}
		for i := 0; i < in.Backspace && len(m.name) > 0; i++ {
			m.name = m.name[:len(m.name)-1]
		}
		if g.In.UsingPad && in.Pressed(e.AConfirm) {
			done = true
		}
		if done || in.Pressed(e.AMenu) {
			in.Consume(e.AConfirm)
			in.Consume(e.ACancel)
			in.Consume(e.AMenu)
			m.editing = false
			if len(m.name) == 0 {
				m.name = []rune("Ash")
			}
		}
		return false
	}
	if in.Pressed(e.ADown) {
		m.sel = (m.sel + 1) % len(createFields)
		m.scrollTo()
	}
	if in.Pressed(e.AUp) {
		m.sel = (m.sel - 1 + len(createFields)) % len(createFields)
		m.scrollTo()
	}
	if in.Wheel != 0 && mouseIn(g, 10, 10, 290, createPanelH) {
		m.top = max(0, min(createListLen()-createRows, m.top-in.Wheel))
	}
	for r := 0; r < createRows && m.top+r < createListLen(); r++ {
		i := m.top + r
		if mouseIn(g, 20, createRowY+r*createRowH-2, 270, 12) {
			if in.MouseMoved {
				m.sel = i
			}
			if in.MouseClicked(0) {
				in.ConsumeMouse(0)
				m.sel = i
				if in.MouseX > 200 {
					m.change(g, 1)
				} else if in.MouseX > 120 {
					m.change(g, -1)
				} else {
					m.activate(g)
				}
			}
		}
	}
	if bx, by, bw, bh := beginRect(); mouseIn(g, bx, by, bw, bh) {
		if in.MouseMoved {
			m.sel = len(createFields) - 1
		}
		if in.MouseClicked(0) {
			in.ConsumeMouse(0)
			m.sel = len(createFields) - 1
			m.activate(g)
			return false
		}
	}
	f = createFields[m.sel]
	if in.Pressed(e.ARight) {
		m.change(g, 1)
	}
	if in.Pressed(e.ALeft) {
		m.change(g, -1)
	}
	if in.Pressed(e.AConfirm) {
		in.Consume(e.AConfirm)
		m.activate(g)
	}
	if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		g.toTitle()
	}
	_ = f
	if m.dirty {
		m.sheet = NewSheet(m.look())
		m.dirty = false
	}
	return false
}

func (m *CreateMenu) change(g *Game, d int) {
	f := createFields[m.sel]
	if f == "World seed" {
		m.seed = uint64(int64(m.seed) + int64(d)*1)
		return
	}
	n := m.count(f)
	if n == 0 {
		return
	}
	m.idx[f] = (m.idx[f] + d + n) % n
	if f == "Race" {
		m.idx["Skin"] = 0
	}
	m.dirty = true
	g.W.Sound("ui", nil)
}

func (m *CreateMenu) activate(g *Game) {
	switch createFields[m.sel] {
	case "Name":
		m.editing = true
	case "Randomise":
		r := e.NewRand(uint64(g.Time*7919) + 3)
		for _, f := range createFields {
			if n := m.count(f); n > 0 && !worldField(f) {
				m.idx[f] = r.Intn(n) // (the character, not the world you've chosen)
			}
		}
		names := []string{"Ash", "Rowan", "Wren", "Kit", "Bryn", "Sable", "Ember", "Juniper", "Corin", "Isolde", "Tamsin", "Hale"}
		m.name = []rune(names[r.Intn(len(names))])
		m.dirty = true
	case "Begin adventure":
		pd := NewPlayerData()
		pd.Race = Race(m.idx["Race"])
		pd.Background = m.idx["Background"]
		pd.Start = m.idx["Beginning"]
		pd.Birth = m.idx["Family"]
		pd.Aff = Affinity(m.idx["Innate magic"])
		pd.Gift = m.idx["Magical gift"]
		pd.Look = m.look()
		g.histYears = histChoices[m.idx["History"]]
		if !m.newLife {
			// the kind of world (worldcond.go), and the settings it comes with
			pendingConditions = WorldConditions{Size: m.idx["Realm size"], Peoples: m.idx["Peoples"], Magic: m.idx["Magic"],
				Disasters: m.idx["Disasters"], Temper: m.idx["Temper"], Detail: m.idx["Detail"], Set: true}
			g.Set.Population = m.idx["Population"]
			g.Set.Survival, g.Set.SurvivalSet = m.idx["Difficulty"], true
			g.Set.Save()
		}
		if m.newLife && g.W != nil {
			g.State = StPlay
			g.NewLifeHere(string(m.name), pd)
			return
		}
		g.StartNew(string(m.name), pd, m.seed)
	default:
		m.change(g, 1)
	}
}

func (m *CreateMenu) Draw(g *Game, fb *Img) {
	// backdrop: dusk gradient
	for y := 0; y < ScreenH; y++ {
		fb.FillRect(0, y, ScreenW, 1, e.Mix(e.Hex(0x2a1e3a), e.Hex(0x8a4a3a), float64(y)/ScreenH))
	}
	panel(fb, 10, 10, 290, createPanelH)
	header(fb, 22, 20, "Create your hero")
	m.scrollTo()
	full := ""
	for r := 0; r < createRows && m.top+r < createListLen(); r++ {
		i := m.top + r
		f := createFields[i]
		y := createRowY + r*createRowH
		c := uiInk
		if i == m.sel {
			fb.BlendRect(16, y-2, 278, 12, e.WithAlpha(0x9a3a2a, 50))
			c = uiSel
		}
		fb.Text(22, y, f, c, 1)
		v := m.valueName(f)
		if v != "" {
			if m.count(f) > 0 || f == "World seed" {
				fb.Text(130, y, "<", uiInk2, 1)
				fb.Text(280, y, ">", uiInk2, 1)
			}
			short := v
			for e.TextWidth(short) > 134 && len(short) > 4 {
				short = strings.TrimRight(short[:len(short)-4], " ,") + "..."
			}
			fb.Text(140, y, short, c, 1)
			if i == m.sel && short != v {
				full = f + ": " + v // too long for the row: in full along the bottom
			}
		}
	}
	if full != "" {
		fb.Text(ScreenW-14-e.TextWidth(full), ScreenH-13, full, uiSel, 1)
	}
	// more above or below: say so
	arrow := func(x, y, d int) { // a little triangle, pointing up (-1) or down (1)
		for k := 0; k < 4; k++ {
			fb.HLine(x-3+k, x+3-k, y+d*k, uiInk2)
		}
	}
	if m.top > 0 {
		arrow(284, createRowY-6, -1)
		fb.Text(240, createRowY-11, "more", uiInk2, 1)
	}
	if m.top+createRows < createListLen() {
		arrow(284, createRowY+createRows*createRowH, 1)
		fb.Text(240, createRowY+createRows*createRowH-2, "more", uiInk2, 1)
	}
	// the Begin button, always on screen
	kx, ky, kw, kh := beginRect()
	on := m.sel == len(createFields)-1
	fb.FillRect(kx, ky, kw, kh, e.Hex(map[bool]uint32{true: 0x9a3a2a, false: 0x5a3a2a}[on]))
	fb.RectLine(kx, ky, kw, kh, e.Hex(0xe0c080))
	label := "Begin adventure"
	if m.newLife {
		label = "Begin this life"
	}
	fb.Text(kx+kw/2-e.TextWidth(label)/2, ky+5, label, e.Hex(0xfff0d0), 1)
	// preview
	panel(fb, 310, 10, 320, createPanelH)
	cx, cy := 470, 180
	fb.FillEllipse(cx-60, cy+60, 120, 24, e.WithAlpha(0x000000, 60))
	if m.sheet != nil {
		dir := []int{DirDown, DirLeft, DirUp, DirRight}[int(m.rot/1.6)%4]
		fr := m.sheet.Frame(AnWalk, dir, int(m.rot*8), HNone)
		if int(m.rot/1.6)%8 >= 4 {
			fr = m.sheet.Frame(AnIdle, DirDown, int(m.rot*2), HNone)
		}
		fb.DrawScaled(fr, cx-fr.W*5/2, cy+70-fr.H*5, 5)
		pt := m.sheet.Portrait(false, 1)
		fb.Draw(pt, 322, 22)
	}
	r := Race(m.idx["Race"])
	bx, by := 400, 24
	fb.Text(bx, by, RaceNames[r], uiSel, 2)
	for i, l := range e.Wrap(RaceBlurb[r], 220) {
		fb.Text(bx, by+22+i*10, l, uiInk, 1)
	}
	y := 270
	if createFields[m.sel] == "Family" {
		bk := m.idx["Family"]
		fb.Text(322, y, "Born into: "+BirthKinds[bk], uiSel, 1)
		blurb := BirthBlurb[bk]
		switch m.idx["Beginning"] {
		case StartChild, StartYouth, StartBorn:
		default:
			blurb = "Only for a start as a child, a youth or a newborn: you begin grown otherwise. " + blurb
		}
		for i, l := range e.Wrap(blurb, 296) {
			fb.Text(322, y+14+i*10, l, uiInk, 1)
		}
		fb.Text(14, ScreenH-13, "Arrows/mouse to change · Enter to select · Esc back", e.Hex(0xe0d0b0), 1)
		return
	}
	if createFields[m.sel] == "Beginning" {
		st := m.idx["Beginning"]
		fb.Text(322, y, "Beginning: "+StartNames[st], uiSel, 1)
		for i, l := range e.Wrap(StartBlurb[st], 296) {
			fb.Text(322, y+14+i*10, l, uiInk, 1)
		}
		fb.Text(14, ScreenH-13, "Arrows/mouse to change · Enter to select · Esc back", e.Hex(0xe0d0b0), 1)
		return
	}
	aff := Affinity(m.idx["Innate magic"])
	gift := m.idx["Magical gift"]
	fb.Text(322, y, "Innate magic: "+AffNames[aff]+" ("+giftNames[gift]+" gift)", e.Shade(e.Hex(AffColor[aff]), 0.6), 1)
	blurb := AffBlurb[aff]
	if m.sel < len(createFields) && createFields[m.sel] == "Magical gift" {
		blurb = giftBlurb[gift]
	}
	for i, l := range e.Wrap(blurb, 296) {
		fb.Text(322, y+12+i*10, l, uiInk, 1)
	}
	bg := m.idx["Background"]
	fb.Text(322, y+38, "Background: "+Backgrounds[bg], uiInk2, 1)
	for i, l := range e.Wrap(BackgroundBlurb[bg], 296) {
		fb.Text(322, y+50+i*10, l, uiInk, 1)
	}
	fb.Text(14, ScreenH-10, "Arrows/mouse to change · Enter to select · Esc back", e.Hex(0xe0d0b0), 1)
}

// ---------------------------------------------------------------------------
// Dialogue box with typewriter text

type Dialogue struct {
	Who   *Actor
	Title string
	Text  string
	pages []string
	page  int
	shown float64
	Then  func()
	mood  int
}

func (d *Dialogue) Name() string { return "dialogue" }

func (d *Dialogue) Update(g *Game) bool {
	if d.pages == nil {
		var lines []string
		ww := dlgTextW
		if d.Who != nil && d.Who.Sheet != nil {
			ww -= 88
		}
		lines = append(lines, e.Wrap(d.Text, ww/2)...)
		for i := 0; i < len(lines); i += 3 {
			d.pages = append(d.pages, strings.Join(lines[i:min(i+3, len(lines))], "\n"))
		}
		if len(d.pages) == 0 {
			d.pages = []string{""}
		}
		if d.Who != nil && d.Who.NPC != nil {
			_, d.mood = d.Who.NPC.Mood()
		}
	}
	in := g.In
	speed := 70 * g.Set.TextSpeed
	before := int(d.shown)
	d.shown += speed / 60
	if int(d.shown) != before && int(d.shown)%3 == 0 && int(d.shown) < len(d.pages[d.page]) && d.Who != nil {
		g.W.Sound("talk", nil)
	}
	if in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) || in.MouseClicked(0) || in.Pressed(e.AAttack) {
		in.Consume(e.AConfirm)
		in.Consume(e.AInteract)
		in.Consume(e.AAttack)
		in.ConsumeMouse(0)
		if int(d.shown) < len(d.pages[d.page]) {
			d.shown = 1e9
		} else if d.page < len(d.pages)-1 {
			d.page++
			d.shown = 0
		} else {
			return true
		}
	}
	if in.Pressed(e.ACancel) {
		in.Consume(e.ACancel)
		return true
	}
	return false
}

func (d *Dialogue) OnClose(g *Game) {
	if d.Then != nil {
		d.Then()
	}
}

// dialogue window geometry: wide and low, text at double size
const (
	dlgX     = 16
	dlgH     = 84
	dlgTextW = ScreenW - 2*dlgX - 34
)

func (d *Dialogue) Draw(g *Game, fb *Img) {
	if d.pages == nil {
		return
	}
	x, y, w, h := dlgX, ScreenH-dlgH-8, ScreenW-2*dlgX, dlgH
	tx := x + 16
	if d.Who != nil && d.Who.Sheet != nil {
		// the speaker's portrait stands on the window's left end
		talking := int(d.shown) < len(d.pages[d.page]) && int(g.Time*8)%2 == 0
		pt := actorPortrait(d.Who, talking, d.mood)
		px, py := x+4, y-12
		fb.FillRect(px-1, py-1, 84, 86, dsEdge)
		fb.FillRect(px, py, 82, 84, dsBand)
		fb.FillRect(px+1, py+1, 80, 82, e.Hex(0xcfe0ee))
		fb.FillRect(px+1, py+50, 80, 33, e.Hex(0xb8cce0))
		fb.DrawRegion(pt, 0, 0, 80, 80, px+1, py+3)
		dsBox(fb, x+88, y, w-88, h)
		tx = x + 88 + 14
	} else {
		dsBox(fb, x, y, w, h)
	}
	if d.Title != "" {
		// the speaker's name on a tab above the window
		tw := e.TextWidth(d.Title) + 14
		bx := tx - 6
		fb.FillRect(bx, y-13, tw, 14, dsEdge)
		fb.FillRect(bx+1, y-12, tw-2, 13, dsBand)
		fb.FillRect(bx+2, y-11, tw-4, 11, dsFill)
		fb.TextShadow(bx+7, y-9, d.Title, e.Hex(0x2e5aa8), dsShadow, 1)
	}
	page := d.pages[d.page]
	n := int(math.Min(d.shown, float64(len(page))))
	dsText(fb, tx, y+12, page[:n], 2)
	if n >= len(page) {
		// a bobbing red cursor when the page is done
		bob := int(g.Time*4) % 2
		cx, cy := x+w-26, y+h-18+bob
		for i := 0; i < 4; i++ {
			fb.FillRect(cx+i, cy+i, 7-2*i, 1, dsAccent)
		}
	}
}

// ---------------------------------------------------------------------------
// Interaction wheel

type wheelOpt struct {
	label string
	fn    func() string
}

type Wheel struct {
	NPC  *Actor
	opts []wheelOpt
	sel  int
	top  int // first row shown when there are more choices than fit
	init bool
	sub  bool
}

// wheelMax: how many choices fit on screen at once; the rest scroll.
const wheelMax = 13

func (m *Wheel) Name() string { return "wheel" }

func (m *Wheel) OnClose(g *Game) {
	g.accusing = nil
	if m.NPC.Talking == g.W.Player {
		m.NPC.Talking = nil
	}
}

func (m *Wheel) Update(g *Game) bool {
	w := g.W
	npc := m.NPC
	if !m.init {
		m.init = true
		if !npc.Sleeping {
			npc.Talking = w.Player
			if line := w.reunionLine(npc); line != "" {
				npc.Say(line, 6) // after years apart, what you shared (family_time.go)
				w.Toast(firstName(npc.Name)+": "+line, 0xf0e0c0)
			}
			w.noteMet(npc)
		}
		if !m.sub {
			m.opts = g.talkOptions(npc)
		}
	}
	if npc.Removed || npc.Map != w.Player.Map || dist(npc.X, npc.Y, w.Player.X, w.Player.Y) > 5*TS {
		return true
	}
	in := g.In
	n := len(m.opts)
	if in.Pressed(e.ARight) || in.Pressed(e.ADown) {
		m.sel = (m.sel + 1) % n
		w.Sound("ui", nil)
	}
	if in.Pressed(e.ALeft) || in.Pressed(e.AUp) {
		m.sel = (m.sel - 1 + n) % n
		w.Sound("ui", nil)
	}
	if in.Wheel != 0 && n > 0 {
		m.sel = max(0, min(n-1, m.sel-in.Wheel))
	}
	m.scroll()
	for i := range m.opts {
		if i < m.top || i >= m.top+wheelMax {
			continue
		}
		x, y, w0, h0 := m.rowRect(i)
		if mouseIn(g, x, y, w0, h0) {
			if in.MouseMoved {
				m.sel = i
			}
			if in.MouseClicked(0) {
				in.ConsumeMouse(0)
				return m.choose(g, i)
			}
		}
	}
	if in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) {
		in.Consume(e.AConfirm)
		in.Consume(e.AInteract)
		return m.choose(g, m.sel)
	}
	if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		return true
	}
	return false
}

func (m *Wheel) choose(g *Game, i int) bool {
	o := m.opts[i]
	if o.label == "Goodbye" || o.fn == nil {
		return true
	}
	if m.sub {
		// a choice among a few (threads_talk.go): made, answered, closed
		if reply := o.fn(); reply != "" {
			g.UI.Say(m.NPC, "", reply)
		}
		return true
	}
	g.W.claim(m.NPC, VHonest)
	reply := o.fn()
	if strings.HasPrefix(o.label, "Ask about the theft") || o.label == "About the theft" {
		reply += g.W.senseClaim(m.NPC)
	}
	m.opts = g.talkOptions(m.NPC)
	if m.sel >= len(m.opts) {
		m.sel = 0
	}
	if reply == "#close" {
		return true
	}
	if strings.HasSuffix(reply, "#close") {
		// something starts right now: say it in passing and get out of the way
		m.NPC.Say(strings.TrimSuffix(reply, "#close"), 4)
		return true
	}
	if reply != "" {
		g.UI.Say(m.NPC, "", reply)
	}
	return false
}

// The interaction window: a portrait card for who you're facing (name,
// role, mood, what they're doing, how they feel about you) beside a single
// column of choices, docked at the bottom right so the scene stays visible.
const (
	wheelW    = 230
	wheelRowH = 15
)

// scroll keeps the selected choice in view.
func (m *Wheel) scroll() {
	if m.sel < m.top {
		m.top = m.sel
	}
	if m.sel >= m.top+wheelMax {
		m.top = m.sel - wheelMax + 1
	}
	if m.top > max(0, len(m.opts)-wheelMax) {
		m.top = max(0, len(m.opts)-wheelMax)
	}
}

func (m *Wheel) frame() (x, y, w, h int) {
	rows := min(len(m.opts), wheelMax)
	h = 12 + rows*wheelRowH + 8
	w = wheelW
	x = ScreenW - w - 10
	y = ScreenH - 40 - h
	if y < 84 {
		y = 84
	}
	return
}

func (m *Wheel) rowRect(i int) (int, int, int, int) {
	x, y, w, _ := m.frame()
	return x + 8, y + 10 + (i-m.top)*wheelRowH, w - 16, wheelRowH - 1
}

func (m *Wheel) Draw(g *Game, fb *Img) {
	if g.UI.top() != Panel(m) {
		return
	}
	npc := m.NPC
	n := npc.NPC
	// the card: portrait, name, role and mood, relationship
	cx0, cy0 := 10, ScreenH-44-108
	dsBox(fb, cx0, cy0, 300, 104)
	if npc.Sheet != nil {
		mood := 0
		if n != nil {
			_, mood = n.Mood()
		}
		pt := actorPortrait(npc, false, mood)
		fb.FillRect(cx0+8, cy0+10, 82, 84, dsBand)
		fb.FillRect(cx0+9, cy0+11, 80, 82, e.Hex(0xcfe0ee))
		fb.FillRect(cx0+9, cy0+60, 80, 33, e.Hex(0xb8cce0))
		fb.DrawRegion(pt, 0, 0, 80, 80, cx0+9, cy0+13)
	}
	tx := cx0 + 98
	fb.TextShadow(tx, cy0+11, npc.Name, e.Hex(0x2e5aa8), dsShadow, 1)
	if n != nil {
		mood, _ := n.Mood()
		r := n.R(g.W.Player.ID)
		dsText(fb, tx, cy0+25, n.Title, 1)
		act := n.Act.labelOr("idle")
		dsText(fb, tx, cy0+37, "Feeling "+mood+", "+act, 1)
		// how they regard you, as words and a gauge rather than a number
		feel := "a stranger to them"
		switch {
		case r.Aff > 60:
			feel = "a dear friend"
		case r.Aff > 30:
			feel = "a friend"
		case r.Aff > 8:
			feel = "on good terms"
		case r.Aff < -40:
			feel = "disliked"
		case r.Aff < -10:
			feel = "not trusted"
		case r.Fam > 10:
			feel = "an acquaintance"
		}
		dsText(fb, tx, cy0+60, "You are "+feel+".", 1)
		gx, gy := tx, cy0+76
		fb.FillRect(gx-1, gy-1, 182, 7, dsEdge)
		fb.FillRect(gx, gy, 180, 5, e.Hex(0xe0e4ea))
		mid := gx + 90
		v := int(e.Clamp(r.Aff, -100, 100) * 0.9)
		if v < 0 {
			fb.FillRect(mid+v, gy, -v, 5, e.Hex(0xd85050))
		} else {
			fb.FillRect(mid, gy, v, 5, e.Hex(0x4cb860))
		}
		fb.FillRect(mid, gy-2, 1, 9, dsEdge)
	}
	// the choices, with a pointing cursor
	x, y, w, h := m.frame()
	dsBox(fb, x, y, w, h)
	if m.top > 0 {
		_, ry, _, _ := m.rowRect(m.top)
		dsText(fb, x+w-30, ry+4, "↑", 1)
	}
	if m.top+wheelMax < len(m.opts) {
		_, ry, _, _ := m.rowRect(m.top + wheelMax - 1)
		dsText(fb, x+w-34, ry+4, "more", 1)
	}
	for i, o := range m.opts {
		if i < m.top || i >= m.top+wheelMax {
			continue
		}
		rx, ry, rw, rh := m.rowRect(i)
		sel := i == m.sel
		if sel {
			fb.FillRect(rx+2, ry, rw-12, rh, e.Hex(0xe2ecf8))
		}
		lbl := o.label
		for e.TextWidth(lbl) > rw-30 && len(lbl) > 4 {
			lbl = lbl[:len(lbl)-2]
		}
		if lbl != o.label {
			lbl += ".."
		}
		if sel {
			ax, ay := rx+5, ry+3
			for k := 0; k < 4; k++ {
				fb.FillRect(ax+k, ay+k, 1, 8-2*k, dsEdge)
			}
		}
		dsText(fb, rx+14, ry+4, lbl, 1)
	}
	fb.Text(cx0+98, cy0+89, "Up/Down choose, E or click to say, Esc leave", e.Hex(0x8a8e98), 1)
}

func (a *Activity) labelOr(def string) string {
	if a == nil {
		return def
	}
	return a.Label
}

// ---------------------------------------------------------------------------
// Pause, settings, controls, load, credits

type PauseMenu struct{ l list }

func (m *PauseMenu) Name() string { return "pause" }
func (m *PauseMenu) Update(g *Game) bool {
	m.l.items = []string{"Resume", "Save game", "Load game", "Settings", "Controls", "Quit to title", "Exit to desktop"}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-60, 130, 130, 16
	switch m.l.update(g) {
	case -2, 0:
		return true
	case 1:
		g.UI.open(&LoadMenu{Save: true})
	case 2:
		g.UI.open(&LoadMenu{})
	case 3:
		g.UI.open(&SettingsMenu{})
	case 4:
		g.UI.open(&ControlsMenu{})
	case 5:
		g.toTitle()
	case 6:
		g.Quit = true
	}
	return false
}
func (m *PauseMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x80000000)
	panel(fb, ScreenW/2-80, 96, 160, 156)
	header(fb, ScreenW/2-30, 106, "Paused")
	m.l.draw(fb, uiInk)
}

type LoadMenu struct {
	l    list
	Save bool
}

func (m *LoadMenu) Name() string { return "load" }
func (m *LoadMenu) Update(g *Game) bool {
	m.l.items = nil
	for i := 0; i < 3; i++ {
		m.l.items = append(m.l.items, fmt.Sprintf("Slot %d: %s", i+1, g.slotInfo(i)))
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH = 150, 130, 340, 18
	c := m.l.update(g)
	switch {
	case c == -2:
		return true
	case c >= 0 && m.Save:
		if err := g.Save(c); err != nil {
			g.UI.Say(nil, "", "Save failed: "+err.Error())
		} else {
			g.W.Toast("Game saved to slot "+itoa(c+1)+".", 0xa0ffa0)
		}
		return true
	case c >= 0:
		if err := g.Load(c); err != nil {
			g.UI.Say(nil, "", "Could not load slot "+itoa(c+1)+": "+err.Error())
		}
		return false
	}
	return false
}
func (m *LoadMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x80000000)
	panel(fb, 130, 90, 380, 110)
	t := "Load game"
	if m.Save {
		t = "Save game"
	}
	header(fb, 146, 100, t)
	m.l.draw(fb, uiInk)
}

type SettingsMenu struct {
	l      list
	cat    int
	vals   []string // the value text of every setting, by global row
	labels []string
	gsel   int // global row of the selection
}

// settingCats groups the settings rows (global indices) into tabs.
var settingCats = []struct {
	name string
	rows []int
}{
	{"Display", []int{0, 1, 2, 3, 14}},
	{"Graphics", []int{29, 30, 16, 9, 8, 23}},
	{"Audio", []int{4, 5, 6, 7, 17}},
	{"Interface", []int{10, 11, 21, 18, 26, 28}},
	{"Gameplay", []int{13, 19, 20, 24, 27}},
	{"Survival", []int{15, 25}},
	{"Simulation", []int{12, 22}},
}

var settingDesc = map[int]string{
	29: "How finely the world itself is drawn (the art stays the same size). Higher is steadier in motion and costs more; Fine and Finest draw it larger and average it down.",
	30: "Smoothed: where one art pixel meets the next, a screen pixel takes a share of each, so edges glide instead of jumping as the camera moves. Hard: each screen pixel shows one art pixel.",
	0:  "Windowed, or borderless fullscreen on the current monitor.",
	1:  "How many screen pixels each game pixel uses. Auto fits the window.",
	2:  "Waits for the monitor's refresh, which avoids tearing.",
	3:  "Caps the frame rate to save power.",
	4:  "Everything you hear.",
	5:  "The music.",
	6:  "Footsteps, blows, doors and the like.",
	7:  "Wind, rain, the tavern's murmur, birdsong.",
	8:  "How much the screen shakes for blows and thunder.",
	9:  "Softens lightning, spell flashes and the like.",
	10: "Names over people's heads.",
	11: "How fast speech appears in conversation.",
	12: "How many real minutes one day lasts.",
	13: "Whether fire can spread to wooden things nearby.",
	14: "Show frames per second in the corner.",
	15: "Hunger, thirst, sleep, hygiene and cold. Off, Gentle, Normal or Harsh.",
	16: "The handheld-style perspective camera. Off draws the old flat view.",
	17: "Written captions for sounds, with where they come from.",
	18: "Shapes as well as colours on markers and warnings.",
	19: "Whether you can finish off someone who's down. Off by default.",
	20: "Ask for the administrator word every time the game starts.",
	21: "Large text for speech, conversation, books, captions and notices.",
	22: "How full the valley tends to be: settlers arrive or people move away.",
	23: "Low-poly 3D trees instead of painted ones.",
	25: "How often you need a privy: off, gentle, normal or frequent. Off never asks it of you; villagers follow the same pace.",
	26: "Brighter text and plainer, darker panels, for reading more easily.",
	27: "Forgiving: wider windows to strike in at the workbench, the anvil, the stove and on the stage.",
	28: "Short tips the first time you meet something new: a stove, rain, the dark, a quarrel. Off: none.",
	24: "Strike and reel: strike when the float goes under, then reel and ease off as the fish runs. Simple: bites are struck and fish played for you, by the odds.",
}

func (m *SettingsMenu) Name() string { return "settings" }

func (m *SettingsMenu) Update(g *Game) bool {
	s := g.Set
	onoff := func(b bool) string {
		if b {
			return "On"
		}
		return "Off"
	}
	pct := func(v float64) string { return fmt.Sprintf("%d%%", int(math.Round(v*100))) }
	scale := "Auto"
	if s.Scale > 0 {
		scale = fmt.Sprintf("%dx", s.Scale)
	}
	fps := "Unlimited"
	if s.FPSCap > 0 {
		fps = itoa(s.FPSCap)
	}
	m.l.items = []string{
		"Display: " + map[bool]string{true: "Borderless fullscreen", false: "Windowed"}[s.Fullscreen],
		"Window scale: " + scale,
		"VSync: " + onoff(s.VSync),
		"Frame limit: " + fps,
		"Master volume: " + pct(s.Master),
		"Music volume: " + pct(s.Music),
		"Effects volume: " + pct(s.Sfx),
		"Ambience volume: " + pct(s.Amb),
		"Screen shake: " + pct(s.Shake),
		"Reduce flashing: " + onoff(s.ReduceFlash),
		"Name tags: " + onoff(s.NameTags),
		"Text speed: " + pct(s.TextSpeed),
		fmt.Sprintf("Day length: %d real minutes", int(s.DayLen)),
		"Fire spreads: " + onoff(s.FireSpread),
		"Show FPS: " + onoff(s.ShowFPS),
		"Survival needs: " + SurvivalNames[min(max(s.Survival, 0), 3)],
		"Handheld camera lens: " + onoff(!s.FlatCamera),
		"Sound captions: " + onoff(s.Captions),
		"Colour-blind markers: " + onoff(s.ColorBlind),
		"Allow finishing the downed: " + onoff(s.AllowFinish),
		"Ask for SIN every launch: " + onoff(s.SinEachRun),
		"Text size: " + map[bool]string{true: "Large", false: "Standard"}[s.TextScale >= 2],
		"Village population: " + PopNames[min(max(s.Population, 0), 2)],
		"3D trees: " + onoff(s.Trees3D),
		"Fishing: " + map[bool]string{true: "Simple (struck and reeled for you)", false: "Strike and reel"}[s.SimpleFishing],
		"Bodily needs: " + BodyPaceNames[bodyPaceSetting(s)],
		"High contrast: " + onoff(s.HighContrast),
		"Timing games: " + map[bool]string{true: "Forgiving", false: "Standard"}[s.SimpleTiming],
		"First-time tips: " + onoff(!s.NoTips),
		"World resolution: " + worldResNames[g.worldK()],
		"Texel edges: " + map[bool]string{true: "Hard (nearest pixel)", false: "Smoothed (steady in motion)"}[s.HardTexels],
		"Back",
	}
	// split "Label: value" for the designed rows; show only this tab's rows
	all := m.l.items
	m.labels, m.vals = make([]string, len(all)), make([]string, len(all))
	for i, it := range all {
		if k := strings.Index(it, ": "); k >= 0 {
			m.labels[i], m.vals[i] = it[:k], it[k+2:]
		} else {
			m.labels[i] = it
		}
	}
	in0 := g.In
	if in0.Pressed(e.AInventory) || in0.Pressed(e.ACast2) {
		in0.Consume(e.AInventory)
		in0.Consume(e.ACast2)
		m.cat = (m.cat + 1) % len(settingCats)
		m.l.sel = 0
	}
	if in0.MouseClicked(0) {
		for i := range settingCats {
			if mouseIn(g, 92, 66+i*22, 96, 18) {
				in0.ConsumeMouse(0)
				m.cat, m.l.sel = i, 0
			}
		}
	}
	rows := settingCats[m.cat].rows
	vis := make([]string, 0, len(rows)+1)
	for _, r := range rows {
		vis = append(vis, m.labels[r])
	}
	vis = append(vis, "Back")
	m.l.items = vis
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 206, 70, 330, 18, 0
	in := g.In
	d := 0
	if in.Pressed(e.ARight) {
		d = 1
	}
	if in.Pressed(e.ALeft) {
		d = -1
	}
	c := m.l.update(g)
	if c == -2 || c == len(m.l.items)-1 {
		g.Set.Save()
		return true
	}
	if c >= 0 {
		d = 1
		m.l.sel = c
	}
	if m.l.sel < len(rows) {
		m.gsel = rows[m.l.sel]
	} else {
		m.gsel = -1
		d = 0
	}
	if d != 0 {
		step := func(v *float64, st, lo, hi float64) {
			*v = math.Max(lo, math.Min(hi, math.Round((*v+st*float64(d))*100)/100))
		}
		switch m.gsel {
		case 0:
			s.Fullscreen = !s.Fullscreen
			g.Applied = false
		case 1:
			s.Scale = (s.Scale + d + 7) % 7
			g.Applied = false
		case 2:
			s.VSync = !s.VSync
		case 3:
			caps := []int{30, 60, 120, 144, 0}
			i := 0
			for j, v := range caps {
				if v == s.FPSCap {
					i = j
				}
			}
			s.FPSCap = caps[(i+d+len(caps))%len(caps)]
		case 4:
			step(&s.Master, 0.1, 0, 1)
		case 5:
			step(&s.Music, 0.1, 0, 1)
		case 6:
			step(&s.Sfx, 0.1, 0, 1)
		case 7:
			step(&s.Amb, 0.1, 0, 1)
		case 8:
			step(&s.Shake, 0.25, 0, 1.5)
		case 9:
			s.ReduceFlash = !s.ReduceFlash
		case 10:
			s.NameTags = !s.NameTags
		case 11:
			step(&s.TextSpeed, 0.25, 0.5, 3)
		case 12:
			step(&s.DayLen, 12, 12, 72)
			if g.State == StPlay {
				g.W.DayLen = s.DayLen * 60
			}
		case 13:
			s.FireSpread = !s.FireSpread
		case 14:
			s.ShowFPS = !s.ShowFPS
		case 15:
			s.Survival = (s.Survival + d + 4) % 4
			s.SurvivalSet = true
			if g.State == StPlay {
				g.W.Survival = s.Survival
			}
		case 16:
			s.FlatCamera = !s.FlatCamera
		case 17:
			s.Captions = !s.Captions
		case 18:
			s.ColorBlind = !s.ColorBlind
		case 19:
			s.AllowFinish = !s.AllowFinish
		case 20:
			s.SinEachRun = !s.SinEachRun
		case 21:
			if s.TextScale >= 2 {
				s.TextScale = 1
			} else {
				s.TextScale = 2
			}
		case 23:
			s.Trees3D = !s.Trees3D
		case 24:
			s.SimpleFishing = !s.SimpleFishing
		case 25:
			s.BodyPace = (bodyPaceSetting(s) + d + 4) % 4
			s.BodyPaceSet = true
			if g.State == StPlay {
				g.W.BodyPace = s.BodyPace
			}
		case 26:
			s.HighContrast = !s.HighContrast
			applyContrast(s.HighContrast)
		case 27:
			s.SimpleTiming = !s.SimpleTiming
		case 28:
			s.NoTips = !s.NoTips
		case 29:
			if d == 0 {
				d = 1
			}
			s.WorldRes = (g.worldK()-1+d+4)%4 + 1 // 1..4
			s.WorldResSet = true
		case 30:
			s.HardTexels = !s.HardTexels
		case 22:
			// cycle Quiet <- Normal -> Bustling
			order := []int{2, 0, 1}
			i := 1
			for j, v := range order {
				if v == s.Population {
					i = j
				}
			}
			s.Population = order[(i+d+3)%3]
			if g.State == StPlay {
				g.W.Density = densityFor(s.Population)
			}
		}
		g.applyAudioSettings()
	}
	return false
}
func (m *SettingsMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x90000000)
	panel(fb, 76, 20, 488, 322)
	header(fb, 94, 30, "Settings")
	// category tabs down the left
	for i, c := range settingCats {
		y := 66 + i*22
		sel := i == m.cat
		bg := uiParch2
		if sel {
			bg = uiGold
		}
		fb.FillRect(92, y, 96, 18, bg)
		if sel {
			fb.FillRect(92, y, 2, 18, uiFrame)
		}
		col := uiInk2
		if sel {
			col = uiSel
		}
		fb.Text(100, y+5, c.name, col, 1)
	}
	fb.FillRect(196, 64, 1, 250, uiFrameD)
	// rows: the label on the left, a control on the right
	rows := settingCats[m.cat].rows
	for i := range m.l.items {
		y := m.l.y + i*m.l.rowH
		sel := i == m.l.sel
		if sel {
			fb.BlendRect(204, y-4, 346, m.l.rowH-2, e.WithAlpha(0x5a4a26, 150))
			fb.FillRect(204, y-4, 2, m.l.rowH-2, uiFrame)
		}
		label := m.l.items[i]
		col := uiInk
		if sel {
			col = uiSel
		}
		fb.Text(212, y, label, col, 1)
		if i >= len(rows) {
			continue
		}
		g.drawControl(fb, 400, y-2, m.vals[rows[i]], sel)
	}
	// what the selected setting does
	if m.gsel >= 0 {
		for i, ln := range e.Wrap(settingDesc[m.gsel], 330) {
			fb.Text(212, 284+i*10, ln, uiInk2, 1)
		}
	}
	fb.Text(94, 324, "Up/Down choose  Left/Right change  F next section  Esc close", uiInk2, 1)
}

// drawControl draws a setting's value as a toggle, a slider or a choice.
func (g *Game) drawControl(fb *Img, x, y int, v string, sel bool) {
	switch {
	case v == "On" || v == "Off":
		on := v == "On"
		bg := e.Hex(0x3a4252)
		if on {
			bg = e.Hex(0x4a7a4a)
		}
		fb.FillRect(x, y+1, 26, 11, e.Hex(0x0e1016))
		fb.FillRect(x+1, y+2, 24, 9, bg)
		kx := x + 2
		if on {
			kx = x + 14
		}
		fb.FillRect(kx, y+3, 10, 7, e.Hex(0xe8dcc0))
		fb.FillRect(kx, y+3, 10, 1, e.Hex(0xffffff))
		fb.Text(x+32, y+3, v, uiInk2, 1)
	case strings.HasSuffix(v, "%"):
		pc := 0
		fmt.Sscanf(v, "%d%%", &pc)
		w := 110
		fill := int(float64(w) * math.Min(1, float64(pc)/150*1.5))
		if pc <= 100 {
			fill = w * pc / 100
		}
		fb.FillRect(x, y+5, w, 3, e.Hex(0x0e1016))
		fb.FillRect(x, y+5, fill, 3, uiFrame)
		fb.FillRect(x+min(fill, w-4), y+2, 4, 9, e.Hex(0xe8dcc0))
		fb.Text(x+w+8, y+3, v, uiInk2, 1)
	default:
		c := uiInk
		if sel {
			c = uiSel
		}
		fb.Text(x, y+3, "<", uiFrame, 1)
		fb.Text(x+10, y+3, v, c, 1)
		fb.Text(x+16+e.TextWidth(v), y+3, ">", uiFrame, 1)
	}
}

type ControlsMenu struct {
	l       list
	waiting bool
	rows    []e.Action // the action on each row (-1: a heading or a fixed line)
	msg     string
}

// controlGroups: the controls page, by what the keys are for (FIXES §43).
// Every row reads the keys as they're bound now; nothing here is a
// separate list to fall out of date. The secret way in to SIN isn't shown.
var controlGroups = []struct {
	Name string
	Acts []e.Action
}{
	{"Moving", []e.Action{e.AUp, e.ADown, e.ALeft, e.ARight, e.ARun, e.ASneak, e.AJump, e.ADodge}},
	{"Doing", []e.Action{e.AInteract, e.AGrip, e.AUse, e.AGesture, e.AWhistle}},
	{"Fighting and magic", []e.Action{e.AAttack, e.ABlock, e.ACast3, e.ACast, e.ACast2, e.ARacePower, e.AInsight}},
	{"Hotbar", []e.Action{e.AHot1, e.AHot2, e.AHot3, e.AHot4, e.AHot5, e.AHot6, e.AHot7, e.AHot8, e.AHot9, e.AHot10}},
	{"Menus (at any age)", []e.Action{e.AMenu, e.AJournal, e.AMap, e.ATime, e.AInventory, e.ACharacter, e.ABuild}},
	{"Camera", []e.Action{e.AZoom, e.APhoto}},
	{"In menus", []e.Action{e.AConfirm, e.ACancel}},
}

func (m *ControlsMenu) Name() string { return "controls" }
func (m *ControlsMenu) Update(g *Game) bool {
	in := g.In
	if m.waiting {
		if in.LastKey != 0 {
			a := m.rows[m.l.sel]
			if in.LastKey == VKEsc && a != e.AMenu && a != e.ACancel {
				m.msg = "Left as it was."
			} else {
				m.msg = g.Set.rebind(a, in.LastKey)
				g.Set.Save()
			}
			m.waiting = false
			in.ReleaseAll()
			g.spendKeys()
		}
		return false
	}
	m.l.items, m.l.off, m.rows = nil, nil, nil
	row := func(label string, a e.Action, off bool) {
		m.l.items = append(m.l.items, label)
		m.l.off = append(m.l.off, off)
		m.rows = append(m.rows, a)
	}
	for _, grp := range controlGroups {
		row("- "+grp.Name+" -", -1, true)
		for _, a := range grp.Acts {
			var keys []string
			for _, k := range g.Set.Bind[a] {
				keys = append(keys, KeyName(k))
			}
			if len(keys) == 0 {
				keys = []string{"(no key)"}
			}
			label := fmt.Sprintf("  %-30s %s", e.ActionNames[a], strings.Join(keys, ", "))
			if a == e.AHot1 {
				label += "   (as a baby: Cry, Look, Reach, Babble, Rest on 1-5)"
			}
			row(label, a, false)
		}
	}
	row("- Talking -", -1, true)
	row("  Speak aloud, in your own words    Enter or /", -1, true)
	row("  Louder or quieter as you speak    Tab", -1, true)
	row("- Mouse -", -1, true)
	row("  Attack, block, zoom               Left, right, Shift+wheel", -1, true)
	row("Reset to defaults", -1, false)
	row("Back", -1, false)
	if m.l.off[m.l.sel] {
		m.l.sel++ // never rest on a heading
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 120, 52, 400, 12, 22
	c := m.l.update(g)
	switch {
	case c == -2 || c == len(m.l.items)-1:
		return true
	case c == len(m.l.items)-2:
		g.Set.Bind = DefaultBindings()
		g.Set.BindVer = bindVersion
		g.Set.Save()
		m.msg = "All keys back as they came."
	case c >= 0 && m.rows[c] >= 0:
		m.waiting = true
		m.msg = ""
		in.ReleaseAll()
	}
	return false
}
func (m *ControlsMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x90000000)
	panel(fb, 100, 20, 440, 330)
	header(fb, 116, 28, "Controls")
	m.l.draw(fb, uiInk)
	msg := "Enter: change a key · Esc: back · Gamepad supported"
	if m.waiting {
		msg = "Press a key for: " + e.ActionNames[m.rows[m.l.sel]] + " (Esc: leave it)"
	} else if m.msg != "" {
		msg = m.msg
	}
	for i, l := range e.Wrap(msg, 410) {
		fb.Text(116, 320+i*10, l, uiSel, 1)
	}
}

type CreditsMenu struct{}

func (m *CreditsMenu) Name() string { return "credits" }
func (m *CreditsMenu) Update(g *Game) bool {
	in := g.In
	if in.Pressed(e.AConfirm) || in.Pressed(e.ACancel) || in.Pressed(e.AMenu) || in.MouseClicked(0) {
		in.Consume(e.AConfirm)
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		in.ConsumeMouse(0)
		return true
	}
	return false
}
func (m *CreditsMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0xa0000000)
	panel(fb, 120, 50, 400, 260)
	header(fb, 136, 60, "Credits")
	lines := []string{
		"Everwoven — an original fantasy life RPG.",
		"",
		"All code, pixel art, music and sound effects are original",
		"and generated by the game itself at startup.",
		"No third-party assets, libraries or fonts are used.",
		"",
		"Engine: custom software renderer written in Go.",
		"Music: original compositions for the built-in sequencer.",
		"",
		"Thank you for visiting Thistledown.",
	}
	for i, l := range lines {
		fb.Text(136, 90+i*12, l, uiInk, 1)
	}
}

// ---------------------------------------------------------------------------
// Inventory

type InventoryMenu struct {
	cat int
	sel int
	msg string
}

func (m *InventoryMenu) Name() string { return "inventory" }
func (m *InventoryMenu) Update(g *Game) bool {
	in := g.In
	a := g.W.Player
	ids := a.Inv.Sorted(m.cat - 1)
	if in.Pressed(e.AInventory) || in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
		in.Consume(e.AInventory)
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		return true
	}
	if g.W.infantPlayer() {
		// a baby's things: there to see, not to use (FIXES §41)
		for _, act := range append([]e.Action{e.AConfirm, e.AInteract, e.ABuild, e.ABlock}, hotActions...) {
			if in.Pressed(act) {
				in.Consume(act)
				m.msg = "These are yours, but your hands can't do anything with them yet."
			}
		}
		if in.MouseClicked(0) {
			in.ConsumeMouse(0)
			m.msg = "These are yours, but your hands can't do anything with them yet."
		}
		in.Text = in.Text[:0]
	}
	cols := 8
	if in.Pressed(e.ARight) {
		m.sel++
	}
	if in.Pressed(e.ALeft) {
		m.sel--
	}
	if in.Pressed(e.ADown) {
		m.sel += cols
	}
	if in.Pressed(e.AUp) {
		m.sel -= cols
	}
	if in.Pressed(e.ACast2) || in.Pressed(e.ARun) {
		m.cat = (m.cat + 1) % (len(CatNames) + 1)
		m.sel = 0
	}
	if in.Pressed(e.ABuild) || (mouseIn(g, 380, 26, 84, 14) && in.MouseClicked(0)) {
		in.Consume(e.ABuild)
		in.ConsumeMouse(0)
		g.UI.close(m)
		g.UI.open(&CraftMenu{St: StHand})
		return false
	}
	for i := range ids {
		x, y := 40+(i%cols)*36, 70+(i/cols)*36
		if mouseIn(g, x, y, 32, 32) {
			if in.MouseMoved {
				m.sel = i
			}
			if in.MouseClicked(0) {
				in.ConsumeMouse(0)
				m.sel = i
				g.UseItem(ids[i])
			}
		}
	}
	for c := 0; c <= len(CatNames); c++ {
		if mouseIn(g, 40+c*54, 46, 52, 14) && in.MouseClicked(0) {
			in.ConsumeMouse(0)
			m.cat = c
			m.sel = 0
		}
	}
	if len(ids) == 0 {
		m.sel = 0
		return false
	}
	m.sel = max(0, min(len(ids)-1, m.sel))
	id := ids[m.sel]
	if in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) {
		in.Consume(e.AConfirm)
		in.Consume(e.AInteract)
		g.UseItem(id)
	}
	for _, r := range in.Text {
		if r == 'x' || r == 'X' {
			if msg := g.W.DropItem(a, id); msg != "" {
				g.W.Toast(msg, 0xe0e0d0)
			}
		}
	}
	if in.Pressed(e.ABlock) {
		in.Consume(e.ABlock)
		switch {
		case g.W.canRelease(a, id):
			g.W.Toast(g.W.ReleaseFish(a, id), 0x9ad0f0)
		case isBait(id):
			g.W.Toast(g.W.SetBait(a, id), 0xd0e0c0)
		}
	}
	for i, act := range []e.Action{e.AHot1, e.AHot2, e.AHot3, e.AHot4, e.AHot5, e.AHot6, e.AHot7, e.AHot8, e.AHot9, e.AHot10} {
		if in.Pressed(act) {
			a.P.Hotbar[i] = id
			g.W.Toast(Items[id].Name+" assigned to hotbar "+itoa(i+1), 0xe0e0e0)
		}
	}
	return false
}
func (m *InventoryMenu) Draw(g *Game, fb *Img) {
	a := g.W.Player
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 24, 16, 592, 328)
	header(fb, 40, 24, "Inventory")
	fb.Text(470, 28, fmt.Sprintf("%c %d coins", e.GlyphCoin, a.Coins), uiInk, 1)
	if g.W.infantPlayer() {
		msg := m.msg
		if msg == "" {
			msg = "What's yours. You can look; you can't use things yet."
		}
		fb.Text(40, 330, msg, uiInk2, 1)
	} else {
		fb.BlendRect(380, 26, 84, 13, e.WithAlpha(0x9a3a2a, 40))
		fb.Text(384, 29, "Make by hand ("+keyOf(e.ABuild)+")", uiSel, 1)
		fb.Text(470, 40, "X: put down", uiInk2, 1)
	}
	cats := append([]string{"All"}, CatNames...)
	for i, c := range cats {
		col := uiInk2
		if i == m.cat {
			col = uiSel
			fb.BlendRect(40+i*54, 46, 52, 13, e.WithAlpha(0x9a3a2a, 40))
		}
		fb.Text(44+i*54, 49, c, col, 1)
	}
	ids := a.Inv.Sorted(m.cat - 1)
	cols := 8
	// the bag's slots: a full grid of wells, filled or not (SDV §76)
	rows := max(6, (len(ids)+cols-1)/cols)
	for i := 0; i < rows*cols && 70+(i/cols)*36 < 300; i++ {
		x, y := 40+(i%cols)*36, 70+(i/cols)*36
		invSlot(fb, x, y, i == m.sel && i < len(ids))
	}
	for i, id := range ids {
		x, y := 40+(i%cols)*36, 70+(i/cols)*36
		if y >= 300 {
			break
		}
		fb.DrawScaled(Items[id].Icon, x, y, 2)
		if c := a.Inv.Count(id); c > 1 {
			fb.TextShadow(x+31-e.TextWidth(itoa(c)), y+23, itoa(c), cWhite, uiDark, 1)
		}
		if id == a.P.Weapon {
			fb.Text(x+2, y+2, "E", uiSel, 1)
		}
	}
	// details
	dx := 340
	if m.sel < len(ids) {
		it := Items[ids[m.sel]]
		fb.DrawScaled(it.Icon, dx, 70, 3)
		fb.Text(dx+56, 72, it.Name, uiSel, 1)
		fb.Text(dx+56, 84, CatNames[it.Cat]+fmt.Sprintf(" · worth ~%d", it.Price), uiInk2, 1)
		for i, l := range e.Wrap(it.Desc, 250) {
			fb.Text(dx, 124+i*10, l, uiInk, 1)
		}
		y := 160
		if ks := a.P.Treasured[ids[m.sel]]; ks != "" {
			fb.Text(dx, 114, "A keepsake: "+ks+".", e.Hex(0xd8b060), 1) // (keepsakes.go)
		}
		if ap := g.W.appraise(a.P, ids[m.sel]); ap != "" {
			fb.Text(dx, 104, ap, e.Hex(0x9a70d0), 1)
		}
		if wp := it.Weapon; wp != nil {
			cur := g.W.weaponOf(a)
			fb.Text(dx, y, fmt.Sprintf("Damage %.0f (equipped %.0f)", wp.Dmg, cur.Dmg), uiInk, 1)
			fb.Text(dx, y+10, fmt.Sprintf("Reach %.0f · Speed %.2f", wp.Reach, wp.Speed), uiInk, 1)
			wr := a.P.wearOf(ids[m.sel])
			cc := uiInk
			if wr >= 0.5 {
				cc = e.Hex(0xe0a080)
			}
			fb.Text(dx, y+20, fmt.Sprintf("Condition: %s (%.0f%% worn)", conditionWord(wr), wr*100), cc, 1)
			y += 34
		}
		if it.Food > 0 {
			fb.Text(dx, y, fmt.Sprintf("Restores %.0f stamina, %.0f health", it.Food, it.Heal+it.Food*0.3), uiInk, 1)
			y += 10
		}
		if l := keepsLine(ids[m.sel], g.W.Survival); l != "" {
			fb.Text(dx, y, l, e.Hex(0xc8b890), 1)
			y += 10
		}
		if g.W.canRelease(a, ids[m.sel]) {
			fb.Text(dx, y, "Still alive in your keepnet: L to let it go.", e.Hex(0x9ad0f0), 1)
		} else if l := g.W.baitLine(a, ids[m.sel]); l != "" {
			fb.Text(dx, y, "Bait. "+l, e.Hex(0xd0e0c0), 1)
		}
	}
	// stats
	b, eq, tmp := g.W.PlayerValor(a)
	p := a.P
	sy := 220
	fb.Text(dx, sy, "Valor", uiSel, 2)
	fb.Text(dx, sy+22, fmt.Sprintf("Base %.0f  ·  Equipped +%.0f  ·  Temporary +%.0f", b, eq, tmp), uiInk, 1)
	fb.Text(dx, sy+34, fmt.Sprintf("Arcana %.1f   Vigor %.1f   Resolve %.1f", p.Arcana, p.Vigor, p.Resolve), uiInk, 1)
	fb.Text(dx, sy+46, fmt.Sprintf("%s mastery %d (%.0f)   Rank: %s", AffNames[p.Aff], masteryLevel(p.Mastery), p.Mastery, RankNames[p.Rank]), uiInk, 1)
	fb.Text(dx, sy+58, RaceNames[p.Race]+" · "+Backgrounds[p.Background], uiInk2, 1)
	fb.Text(40, 330, "Enter/click: use or equip · 1-5: assign hotbar · F/Shift: next category · K: make by hand · Esc: close", uiInk2, 1)
}

// ---------------------------------------------------------------------------
// Containers and shops

type ContainerMenu struct {
	Obj  *Object
	side int
	l    [2]list
}

func (m *ContainerMenu) Name() string { return "container" }
func (m *ContainerMenu) Update(g *Game) bool {
	in := g.In
	w := g.W
	a := w.Player
	var cids []ItemID
	for id, n := range m.Obj.Items {
		if n > 0 {
			cids = append(cids, id)
		}
	}
	sort.Slice(cids, func(i, j int) bool { return cids[i] < cids[j] })
	pids := a.Inv.Sorted(-1)
	m.l[0].items, m.l[1].items = nil, nil
	for _, id := range cids {
		m.l[0].items = append(m.l[0].items, fmt.Sprintf("%s x%d", Items[id].Name, m.Obj.Items[id]))
	}
	for _, id := range pids {
		m.l[1].items = append(m.l[1].items, fmt.Sprintf("%s x%d", Items[id].Name, a.Inv.Count(id)))
	}
	m.l[0].x, m.l[0].y, m.l[0].w = 60, 80, 240
	m.l[1].x, m.l[1].y, m.l[1].w = 340, 80, 240
	if in.Pressed(e.ALeft) {
		m.side = 0
	}
	if in.Pressed(e.ARight) {
		m.side = 1
	}
	for s := 0; s < 2; s++ {
		if s != m.side && !(in.UsingMouse && mouseIn(g, m.l[s].x, 70, 260, 240)) {
			continue
		}
		m.side = s
		c := m.l[s].update(g)
		if c == -2 {
			return true
		}
		if c >= 0 {
			if s == 0 && c < len(cids) {
				w.TakeFrom(a, m.Obj, cids[c])
			} else if s == 1 && c < len(pids) {
				w.PutInto(a, m.Obj, pids[c])
			}
		}
		break
	}
	return false
}
func (m *ContainerMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x60000000)
	panel(fb, 40, 40, 560, 280)
	header(fb, 56, 48, m.Obj.Label())
	fb.Text(340, 54, "Your bag", uiInk2, 1)
	owned := g.W.ownsContainer(g.W.Player, m.Obj)
	if !owned {
		fb.Text(56, 300, "This isn't yours. Taking anything is theft if someone sees.", uiSel, 1)
	}
	for s := 0; s < 2; s++ {
		ink := uiInk
		if s != m.side {
			ink = uiInk2
		}
		m.l[s].draw(fb, ink)
	}
}

type ShopMenu struct {
	B      *Building
	Keeper *Actor
	sell   bool
	l      list
	msg    string
}

func (m *ShopMenu) Name() string { return "shop" }
func (m *ShopMenu) Update(g *Game) bool {
	w := g.W
	a := w.Player
	in := g.In
	var ids []ItemID
	if m.sell {
		ids = a.Inv.Sorted(-1)
	} else {
		for id := range m.B.StockTarget {
			if m.B.Stock[id] > 0 {
				ids = append(ids, id)
			}
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	}
	m.l.items = nil
	for _, id := range ids {
		pr := w.PlayerPrice(m.B, m.Keeper, id, !m.sell)
		n := m.B.Stock[id]
		if m.sell {
			n = a.Inv.Count(id)
		}
		m.l.items = append(m.l.items, fmt.Sprintf("%-20s x%-3d %4d %c", Items[id].Name, n, pr, e.GlyphCoin))
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 70, 84, 300, 13, 16
	if in.Pressed(e.ALeft) || in.Pressed(e.ARight) || in.Pressed(e.ACast2) {
		m.sell = !m.sell
		m.l.sel = 0
	}
	if mouseIn(g, 400, 270, 120, 14) && in.MouseClicked(0) {
		in.ConsumeMouse(0)
		m.sell = !m.sell
	}
	c := m.l.update(g)
	if c == -2 {
		return true
	}
	if c >= 0 && c < len(ids) {
		id := ids[c]
		pr := w.PlayerPrice(m.B, m.Keeper, id, !m.sell)
		if m.sell {
			if Items[id].Cat == CatQuest {
				m.msg = "I can't buy that."
			} else if a.Inv.Take(id, 1) {
				a.Coins += pr
				m.B.Stock[id]++
				if m.B.StockTarget[id] == 0 {
					m.B.StockTarget[id] = 0
				}
				if m.Keeper != nil && m.Keeper.Coins >= pr {
					m.Keeper.Coins -= pr
				}
				m.msg = "Sold " + Items[id].Name + "."
				w.Sound("coin", a)
				w.questEvent("sell", "")
			}
		} else if _, strong := drinkStrength[id]; strong && w.ageCan(a, "ale") != "" {
			m.msg = w.ageCan(a, "ale")
		} else if a.Coins < pr {
			m.msg = "You can't afford that."
		} else {
			a.Coins -= pr
			m.B.Stock[id]--
			a.Inv.Add(id, 1)
			w.payOwner(m.B, pr)
			m.msg = "Bought " + Items[id].Name + "."
			w.Sound("coin", a)
			if m.Keeper != nil && m.Keeper.NPC != nil {
				r := m.Keeper.NPC.R(a.ID)
				r.Aff = math.Min(100, r.Aff+0.5)
				r.Fam = math.Min(100, r.Fam+1)
			}
		}
	}
	return false
}
func (m *ShopMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x60000000)
	panel(fb, 50, 40, 540, 270)
	header(fb, 66, 48, m.B.Name)
	mode := "Buying"
	if m.sell {
		mode = "Selling"
	}
	fb.Text(400, 54, fmt.Sprintf("%c %d", e.GlyphCoin, g.W.Player.Coins), uiInk, 1)
	fb.Text(70, 70, mode+"   (Left/Right to switch)", uiSel, 1)
	m.l.draw(fb, uiInk)
	if m.l.sel < len(m.l.items) {
		var id ItemID
		if m.sell {
			ids := g.W.Player.Inv.Sorted(-1)
			if m.l.sel < len(ids) {
				id = ids[m.l.sel]
			}
		} else {
			var ids []ItemID
			for i := range m.B.StockTarget {
				if m.B.Stock[i] > 0 {
					ids = append(ids, i)
				}
			}
			sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
			if m.l.sel < len(ids) {
				id = ids[m.l.sel]
			}
		}
		if id != INone {
			fb.DrawScaled(Items[id].Icon, 420, 90, 3)
			for i, l := range e.Wrap(Items[id].Desc, 150) {
				fb.Text(400, 146+i*10, l, uiInk, 1)
			}
		}
	}
	fb.Text(400, 272, "[Switch buy/sell]", uiInk2, 1)
	fb.Text(70, 292, m.msg, uiSel, 1)
}

// ---------------------------------------------------------------------------
// Journal, map, notices, sleep, arrest

type JournalMenu struct {
	tab       int
	l         list
	chron     []*HistEntry
	codexKeys []string
	beasts    []int
	letters   []int
	checked   bool
}

var journalTabs = []string{"Quests", "People", "Calendar", "Cases", "Codex", "Bestiary", "Chronicle", "Rumours", "Family", "Deeds", "Letters", "Arts", "Memories", "Places", "Skills", "Money", "Notes", "Inventions"}

// journal tab indices
const (
	jtQuests = iota
	jtPeople
	jtCalendar
	jtCases
	jtCodex
	jtBestiary
	jtChronicle
	jtRumours
	jtFamily
	jtDeeds
	jtLetters
	jtArts
	jtMemories
	jtPlaces
	jtSkills
	jtMoney
	jtNotes
	jtInventions
)

const jtabW = 62

// journalTabsFor: the journal's tabs someone has: all of them, grown; a
// child's journal starts with their family, memories, the places they know
// and the people they've met, and gains the rest as they grow and can use
// them: skills, the calendar, the creatures they've seen and notes at six;
// their errands, letters, what they've learnt and their arts at eight;
// rumours, the chronicle, money, deeds, cases and inventions at twelve
// (FIXES §40).
func (w *World) journalTabsFor(p *Actor) []int {
	all := make([]int, len(journalTabs))
	for i := range all {
		all[i] = i
	}
	if p == nil || p.P == nil || !bornInWorld(p) {
		return all
	}
	age := w.ageYears(p) / growScale(p)
	if age >= 12 {
		return all
	}
	out := []int{jtFamily, jtMemories, jtPlaces, jtPeople}
	if age >= 6 {
		out = append(out, jtSkills, jtCalendar, jtBestiary, jtNotes)
	}
	if age >= 8 {
		out = append(out, jtQuests, jtLetters, jtCodex, jtArts)
	}
	return out
}

// tabIndex: where a tab is among those shown (-1: not shown).
func tabIndex(vis []int, t int) int {
	for i, v := range vis {
		if v == t {
			return i
		}
	}
	return -1
}

// jtabAt: where a journal tab sits (two rows of them).
func jtabAt(i int) (int, int) { return 48 + (i%9)*jtabW, 44 + (i/9)*13 }

func (m *JournalMenu) Name() string { return "journal" }
func (m *JournalMenu) Update(g *Game) bool {
	in := g.In
	if in.Pressed(e.AJournal) {
		in.Consume(e.AJournal)
		return true
	}
	if !m.checked {
		m.checked = true
		g.W.checkDeeds()
	}
	vis := g.W.journalTabsFor(g.W.Player) // (they come one by one as a child grows: FIXES §40)
	at := tabIndex(vis, m.tab)
	if at < 0 {
		m.tab, at = vis[0], 0
	}
	if in.Pressed(e.ARight) {
		m.tab = vis[(at+1)%len(vis)]
		m.l.sel = 0
	}
	if in.Pressed(e.ALeft) {
		m.tab = vis[(at+len(vis)-1)%len(vis)]
		m.l.sel = 0
	}
	for i, t := range vis {
		if tx, ty := jtabAt(i); mouseIn(g, tx, ty, jtabW-4, 12) && in.MouseClicked(0) {
			in.ConsumeMouse(0)
			m.tab = t
			m.l.sel = 0
		}
	}
	m.l.items = m.rows(g)
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 50, 74, 230, 12, 20
	if m.tab == jtNotes {
		for _, r := range in.Text {
			if r == 'n' || r == 'N' {
				g.UI.open(&NoteMenu{})
				return false
			}
		}
	}
	switch r := m.l.update(g); {
	case r == -2:
		return true
	case r >= 0 && m.tab == jtNotes:
		g.UI.open(&JournalReader{books: g.W.heldJournals(g.W.Player)})
	case r >= 0 && m.tab == jtInventions:
		_, cs, _ := g.W.inventionRows()
		if r == 0 {
			g.UI.open(&IdeaMenu{St: -1})
		} else if r < len(cs) {
			g.UI.open(&InventionView{C: cs[r]})
		}
	case r >= 0 && m.tab == jtFamily:
		g.UI.open(&FamilyTreeMenu{})
	case r >= 0 && m.tab == jtArts:
		if s := g.W.chooseStyle(r); s != "" {
			g.W.Toast(s, 0xffe0a0)
		}
	}
	return false
}

func (m *JournalMenu) people(g *Game) []*Actor {
	var out []*Actor
	for _, a := range g.W.Actors {
		if a.NPC != nil && a.Kind == KNPC && (g.W.Player.P.Codex["npc:"+a.Name] || a.NPC.R(g.W.Player.ID).Fam > 0) {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (m *JournalMenu) rows(g *Game) []string {
	w := g.W
	var r []string
	switch m.tab {
	case jtInventions:
		r, _, _ = w.inventionRows()
	case jtCalendar:
		for _, c := range w.calendarRows() {
			lbl := fmt.Sprintf("%2d %s", c.day, MonthNames[w.Season()])
			if c.day == w.SeasonDay() {
				lbl += "  (today)"
			}
			if len(c.notes) > 0 {
				lbl += "  *"
			}
			r = append(r, lbl)
		}
	case jtCases:
		for _, cs := range w.PlayerCases() {
			st := ""
			switch {
			case cs.State == CaseSolved:
				st = " (solved)"
			case cs.State == CaseCold:
				st = " (cold)"
			case cs.Dropped:
				st = " (off the case)"
			}
			r = append(r, "Theft at "+cs.Place+st)
		}
		if len(r) == 0 {
			r = append(r, "(ask a Warden for a case)")
		}
	case jtQuests:
		for _, q := range w.Quests {
			if q.State == QActive || q.State == QDone && q.Main {
				st := ""
				if q.State == QDone {
					st = " (done)"
				}
				r = append(r, q.Title+st)
			}
		}
		for _, q := range w.Quests {
			if (q.State == QDone || q.State == QFailed) && !q.Main {
				r = append(r, map[QState]string{QDone: "[done] ", QFailed: "[failed] "}[q.State]+q.Title)
			}
		}
	case jtPeople:
		for _, a := range m.people(g) {
			r = append(r, a.Name)
		}
	case jtCodex:
		r, m.codexKeys = codexEntries(w.Player.P.Codex)
	case jtBestiary:
		r, m.beasts = w.bestiaryRows()
	case jtRumours:
		rs := w.Player.P.Rumours
		for i := len(rs) - 1; i >= 0; i-- {
			t := rs[i].Text
			if len(t) > 30 {
				t = t[:28] + ".."
			}
			r = append(r, fmt.Sprintf("Day %d: %s", rs[i].Day, t))
		}
		if len(r) == 0 {
			r = append(r, "(nothing yet: ask about, or keep your ears open)")
		}
	case jtChronicle:
		// the world chronicle as you know it: history you have learned,
		// news that has reached you, and your own deeds
		m.chron = m.chron[:0]
		pd := w.Player.P
		for i := len(w.History) - 1; i >= 0; i-- {
			h := w.History[i]
			mine := false
			for _, id := range h.Who {
				if id == w.Player.ID {
					mine = true
				}
			}
			if h.Remote && !h.Known {
				continue // that news hasn't reached you
			}
			if h.Ancient && pd.Lore[h.Text] || !h.Ancient && (h.Importance >= 2 || mine) {
				m.chron = append(m.chron, h)
			}
		}
		for _, h := range m.chron {
			t := h.Text
			if len(t) > 30 {
				t = t[:28] + ".."
			}
			r = append(r, h.DateString()+": "+t)
		}
		if len(r) == 0 {
			r = append(r, "(read books or ask around)")
		}
	case jtFamily:
		for _, f := range w.familyRows() {
			r = append(r, f.label)
		}
	case jtDeeds:
		r = m.deedRows(w)
	case jtArts:
		r = w.artsRows()
	case jtMemories:
		r = w.memoryRows()
	case jtPlaces:
		r = w.placeRows()
	case jtSkills:
		r = w.skillRows()
	case jtMoney:
		r = w.moneyRows()
	case jtNotes:
		r = w.noteRows()
	case jtLetters:
		m.letters = m.letters[:0]
		pd := w.Player.P
		for i := len(pd.Post) - 1; i >= 0; i-- {
			if pd.Post[i].Opened {
				m.letters = append(m.letters, i)
				lbl := pd.Post[i].Sign + ": " + pd.Post[i].Subject
				if pd.Post[i].Sign == "" {
					lbl = pd.Post[i].From + ": " + pd.Post[i].Subject
				}
				if len(lbl) > 34 {
					lbl = lbl[:32] + ".."
				}
				r = append(r, lbl)
			}
		}
		if len(r) == 0 {
			r = append(r, "(no letters yet)")
		}
	}
	return r
}

func (m *JournalMenu) Draw(g *Game, fb *Img) {
	w := g.W
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 30, 16, 580, 328)
	header(fb, 46, 22, "Journal")
	for i, ti := range w.journalTabsFor(w.Player) {
		t := journalTabs[ti]
		c := uiInk2
		tx, ty := jtabAt(i)
		if ti == m.tab {
			c = uiSel
			fb.BlendRect(tx, ty, jtabW-4, 12, e.WithAlpha(0x9a3a2a, 40))
		}
		fb.Text(tx+(jtabW-4-e.TextWidth(t))/2, ty+2, t, c, 1)
	}
	m.l.draw(fb, uiInk)
	dx := 300
	switch m.tab {
	case jtInventions:
		_, cs, _ := w.inventionRows()
		y := 72
		if m.l.sel == 0 {
			for _, l := range e.Wrap("Work out something of your own: a bake, a dish, a drink, a remedy, a garment, furniture, a tool, a building plan, a weave, a song, a dance or a board game. Recipes, garments, furniture and tools are worked out at the stove, oven, loom, workbench or anvil; songs and games anywhere. Fighting techniques come at the training post.", 290) {
				fb.Text(dx, y, l, uiInk, 1)
				y += 10
			}
		} else if m.l.sel < len(cs) && cs[m.l.sel] != nil {
			for _, ln := range w.recordLines(cs[m.l.sel]) {
				for _, l := range e.Wrap(ln, 290) {
					if y < 330 {
						fb.Text(dx, y, l, uiInk, 1)
						y += 10
					}
				}
			}
		}
	case jtCalendar:
		m.drawCalendar(g, fb, dx)
	case jtCases:
		m.drawCases(g, fb, dx)
	case jtQuests:
		var qs []*Quest
		for _, q := range w.Quests {
			if q.State == QActive || q.State == QDone && q.Main {
				qs = append(qs, q)
			}
		}
		for _, q := range w.Quests {
			if (q.State == QDone || q.State == QFailed) && !q.Main {
				qs = append(qs, q)
			}
		}
		if m.l.sel < len(qs) {
			q := qs[m.l.sel]
			fb.Text(dx, 72, q.Title, uiSel, 1)
			if q.Giver != "" {
				fb.Text(dx, 84, "From: "+q.Giver, uiInk2, 1)
			}
			for i, l := range e.Wrap(q.Desc, 290) {
				fb.Text(dx, 100+i*10, l, uiInk, 1)
			}
			if q.Hint != "" {
				fb.Text(dx, 200, "Where: "+q.Hint, uiInk2, 1)
			}
			if !q.Main && q.State == QActive {
				fb.Text(dx, 212, fmt.Sprintf("Reward: %d coins · expires day %d", q.Reward, int(q.Expire/1440)+1), uiInk2, 1)
			}
		}
	case jtPeople:
		ps := m.people(g)
		if m.l.sel < len(ps) {
			a := ps[m.l.sel]
			n := a.NPC
			r := n.R(w.Player.ID)
			pt := actorPortrait(a, false, 0)
			fb.FillRect(dx-1, 65, pt.W+2, pt.H+2, uiFrame)
			fb.FillRect(dx, 66, pt.W, pt.H, e.Hex(0x2a3a52))
			fb.Draw(pt, dx, 66)
			fb.Text(dx+90, 70, a.Name, uiSel, 1)
			fb.Text(dx+90, 82, fmt.Sprintf("%s · %s · age %d", n.Title, RaceNames[a.Sheet.Look.Race], n.Age), uiInk2, 1)
			mood, _ := n.Mood()
			fb.Text(dx+90, 94, "Mood: "+mood, uiInk, 1)
			fb.Text(dx+90, 106, fmt.Sprintf("Opinion of you: %+.0f  Trust %.0f  Respect %.0f", r.Aff, r.Trust, r.Respect), uiInk, 1)
			if got, of := bondProgress(a); of > 0 {
				fb.Text(dx+90, 118, fmt.Sprintf("Shared moments: %d of %d", got, of), uiInk2, 1)
			}
			bioY := 66 + pt.H + 8
			bio := e.Wrap(n.Bio, 290)
			for i, l := range bio {
				fb.Text(dx, bioY+i*10, l, uiInk, 1)
			}
			y := bioY + len(bio)*10 + 8
			fb.Text(dx, y, "Remembers about you:", uiInk2, 1)
			cnt := 0
			for _, mm := range n.Mem {
				if mm.Who == w.Player.ID && mm.Kind != MemMet && cnt < 4 {
					fb.Text(dx+6, y+12+cnt*10, "- "+mm.Note, uiInk, 1)
					cnt++
				}
			}
			if cnt == 0 {
				fb.Text(dx+6, y+12, "- nothing in particular yet", uiInk2, 1)
			}
			y += 56
			fb.Text(dx, y, "Close to:", uiInk2, 1)
			type kv struct {
				id  int
				aff float64
				tag string
			}
			var rel []kv
			for id, x := range n.Rel {
				if id != w.Player.ID && (x.Aff > 35 || x.Aff < -15) {
					rel = append(rel, kv{id, x.Aff, x.Tag})
				}
			}
			sort.Slice(rel, func(i, j int) bool { return rel[i].aff > rel[j].aff })
			for i, k := range rel {
				if i >= 4 {
					break
				}
				tag := k.tag
				if tag == "" {
					tag = "acquaintance"
				}
				fb.Text(dx+6, y+12+i*10, fmt.Sprintf("%s (%s, %+.0f)", w.nameOf(k.id), tag, k.aff), uiInk, 1)
			}
		}
	case jtCodex:
		fb.Text(dx, 72, "Places, people and lore you have discovered.", uiInk2, 1)
		// the catch log in two columns: water and woods, then game and insects
		col, row := 0, 0
		for _, l := range logRows(w.Player) {
			c := uiInk
			if l[0] != ' ' {
				c = uiSel
				if l == "Hunting" {
					col, row = 1, 0
				}
			}
			fb.Text(dx+col*150, 150+row*10, l, c, 1)
			row++
		}
		about := "The Hollowing: a violet blight older than the kingdom of Hearthmoor. It twists beasts and stone alike. The Wardens of Kingsbridge keep watch over the valley villages."
		if m.l.sel < len(m.codexKeys) {
			if t := codexText(m.codexKeys[m.l.sel]); t != "" {
				about = t
			}
		}
		for i, l := range e.Wrap(about, 290) {
			fb.Text(dx, 96+i*10, l, uiInk, 1)
		}
	case jtBestiary:
		fb.Text(dx, 72, "The creatures of the country and its waters, as you've met them.", uiInk2, 1)
		if m.l.sel < len(m.beasts) {
			title, lines := w.bestiaryPage(m.beasts[m.l.sel])
			fb.Text(dx, 88, title, uiSel, 1)
			y := 100
			for _, para := range lines {
				for _, l := range e.Wrap(para, 290) {
					if y > 330 {
						break
					}
					fb.Text(dx, y, l, uiInk, 1)
					y += 10
				}
				y += 3
			}
		}
	case jtRumours:
		fb.Text(dx, 72, "What you've heard, and how.", uiInk2, 1)
		rs := w.Player.P.Rumours
		if i := len(rs) - 1 - m.l.sel; i >= 0 && i < len(rs) {
			rn := rs[i]
			fb.Text(dx, 88, fmt.Sprintf("Day %d. %s.", rn.Day, rn.How), uiSel, 1)
			y := 100
			for _, l := range e.Wrap("\""+rn.Text+"\"", 290) {
				fb.Text(dx, y, l, uiInk, 1)
				y += 10
			}
			fb.Text(dx, y+6, "Gossip grows in the telling. It may not be quite so.", uiInk2, 1)
		}
	case jtChronicle:
		fb.Text(dx, 72, "The chronicle as you know it.", uiInk2, 1)
		if m.l.sel < len(m.chron) {
			h := m.chron[m.l.sel]
			fb.Text(dx, 88, h.DateString(), uiSel, 1)
			y := 100
			for _, l := range e.Wrap(h.Text, 290) {
				fb.Text(dx, y, l, uiInk, 1)
				y += 10
			}
			if h.Disputed {
				fb.Text(dx, y+4, "(Accounts of this disagree.)", uiInk2, 1)
			}
		}
	case jtFamily:
		m.drawFamily(g, fb, dx)
	case jtArts:
		w.drawArts(fb, m.l.sel, dx)
	case jtLetters:
		if n := len(w.postWaiting()); n > 0 {
			fb.Text(dx, 72, fmt.Sprintf("%d unopened, waiting %s.", n, w.postWhere()), uiSel, 1)
		} else {
			fb.Text(dx, 72, "Letters you have opened.", uiInk2, 1)
		}
		if m.l.sel < len(m.letters) {
			drawLetterPage(fb, dx-6, 86, w, w.Player.P.Post[m.letters[m.l.sel]], firstName(w.Player.Name))
		}
	case jtDeeds:
		if m.l.sel < len(deeds) {
			d := deeds[m.l.sel]
			fb.Text(dx, 72, d.title, uiSel, 1)
			fb.Text(dx, 86, d.desc, uiInk, 1)
			if day, ok := w.Player.P.Deeds[d.id]; ok {
				fb.Text(dx, 102, fmt.Sprintf("Done on day %d.", day), uiInk2, 1)
			} else {
				fb.Text(dx, 102, "Not yet.", uiInk2, 1)
			}
			done := len(w.Player.P.Deeds)
			fb.Text(dx, 300, fmt.Sprintf("%d of %d deeds", done, len(deeds)), uiInk2, 1)
		}
	}
}

type MapMenu struct {
	img     *Img
	realm   bool
	editing int // index of the pin whose note is being written, or -1
	opened  bool
}

func (m *MapMenu) Name() string { return "map" }
func (m *MapMenu) Update(g *Game) bool {
	in := g.In
	if !m.opened {
		m.opened = true
		m.editing = -1
	}
	if !m.realm {
		mp, x0, y0, sc := m.valleyLayout(g)
		if m.markerUpdate(g, x0, y0, sc, mp) {
			return false
		}
	}
	if in.Pressed(e.AMap) || in.Pressed(e.ACancel) || in.Pressed(e.AMenu) || in.MouseClicked(1) {
		in.Consume(e.AMap)
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		return true
	}
	if g.W.Realm != nil && (in.Pressed(e.ALeft) || in.Pressed(e.ARight) || in.Pressed(e.AInventory) || in.Pressed(e.ACast2)) {
		in.Consume(e.AInventory)
		m.realm = !m.realm
	}
	if in.MouseClicked(0) {
		for i := 0; i < 2; i++ {
			if mouseIn(g, 20+i*70, 6, 66, 14) {
				in.ConsumeMouse(0)
				m.realm = i == 1
			}
		}
	}
	return false
}

func (m *MapMenu) tabs(fb *Img) {
	for i, t := range []string{"Here", "Realm"} {
		bg := uiParch2
		if (i == 1) == m.realm {
			bg = uiGold
		}
		fb.FillRect(20+i*70, 6, 66, 14, uiDark)
		fb.FillRect(21+i*70, 7, 64, 12, bg)
		fb.TextCentered(20+i*70+33, 9, t, uiInk, 1)
	}
}

func tileMapColor(t Tile) uint32 {
	switch t {
	case TGrass:
		return 0x5aa548
	case TPlateau:
		return 0x6cb456
	case TDirt, TDoorway:
		return 0xcaa06a
	case TCobble:
		return 0xa8a39c
	case TSand:
		return 0xe3cf94
	case TWater:
		return 0x4a9ad8
	case TDeep:
		return 0x3576be
	case TFarm:
		return 0x7a4e30
	case TFloorWood, TFloorStone, TWall:
		return 0x8a5a3a
	case TCliff:
		return 0x7a6e62
	case TStairs:
		return 0xb0a594
	case TBridge:
		return 0xa8743f
	case TCave:
		return 0x5e544c
	case TRock:
		return 0x2e2824
	case TBurnt:
		return 0x3e342c
	case TIce:
		return 0xcfeaf7
	}
	return 0x0b0a10
}

func (m *MapMenu) Draw(g *Game, fb *Img) {
	if m.realm && g.W.Realm != nil {
		fb.BlendRect(0, 0, ScreenW, ScreenH, 0xa0000000)
		g.W.drawRealmMap(g, fb)
		m.tabs(fb)
		return
	}
	defer m.tabs(fb)
	w := g.W
	p := w.Player
	mp, x0, y0, sc := m.valleyLayout(g)
	W, H := mp.W*sc, mp.H*sc
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0xa0000000)
	panel(fb, x0-10, y0-22, W+20, H+32)
	fb.Text(x0, y0-14, w.whereLabel(p)+" — "+w.TimeString()+", day "+itoa(w.Day()), uiInk, 1)
	for ty := 0; ty < mp.H; ty++ {
		for tx := 0; tx < mp.W; tx++ {
			c := e.Hex(tileMapColor(mp.At(tx, ty)))
			if !mp.Explored[ty*mp.W+tx] {
				c = e.Mix(e.Hex(0xc8b898), c, 0.12)
			}
			fb.FillRect(x0+tx*sc, y0+ty*sc, sc, sc, c)
		}
	}
	for _, o := range mp.Objects {
		if o.Kind == OTree && !o.Hidden && mp.Explored[(int(o.Y-1)/TS)*mp.W+int(o.X)/TS] {
			fb.FillRect(x0+int(o.X)/TS*sc, y0+(int(o.Y)-1)/TS*sc, sc, sc, e.Hex(0x2a6a34))
		}
	}
	for _, b := range w.bldsFor(mp) {
		if b.Map != mp {
			continue
		}
		bx, by := x0+b.X*sc, y0+b.Y*sc
		fb.FillRect(bx, by, b.W*sc, b.H*sc, e.Hex(b.Style.RoofC))
		fb.RectLine(bx, by, b.W*sc, b.H*sc, uiDark)
		if mp.Explored[(b.Y+b.H-1)*mp.W+b.X] || p.P.Codex["place:"+b.Name] {
			lbl := b.Display()
			fb.TextShadow(bx+b.W*sc/2-e.TextWidth(lbl)/2, by+b.H*sc+1, lbl, cWhite, uiDark, 1)
		}
	}
	if p.Map == mp {
		px, py := x0+int(p.X)/TS*sc, y0+int(p.Y)/TS*sc
		if int(g.Time*4)%2 == 0 {
			fb.FillRect(px-2, py-2, 5, 5, e.Hex(0xff3030))
		}
		fb.RectLine(px-3, py-3, 7, 7, cWhite)
	}
	m.drawMarkers(g, fb, x0, y0, sc, mp)
	help := "Click: pin a note  Right-click: remove  Shift+click: follow  E: pin here  M: close"
	if m.editing >= 0 {
		help = "Type a note for the pin, Enter when done"
	}
	fb.Text(x0, y0+H+2, help, uiInk2, 1)
}

// valleyLayout is where the valley map sits on screen.
func (m *MapMenu) valleyLayout(g *Game) (*Map, int, int, int) {
	mp := g.W.Player.Map
	if mp.Indoor {
		mp = g.W.Over
	}
	sc := 4
	if mp.W*4 > 600 || mp.H*4 > 320 {
		sc = 3
	}
	W, H := mp.W*sc, mp.H*sc
	return mp, ScreenW/2 - W/2, ScreenH/2 - H/2 + 6, sc
}

type NoticeMenu struct{}

func (m *NoticeMenu) Name() string { return "notices" }
func (m *NoticeMenu) Update(g *Game) bool {
	in := g.In
	if in.Pressed(e.ALeft) || (in.MouseClicked(0) && mouseIn(g, 126, 288, 140, 16)) {
		in.Consume(e.ALeft)
		in.ConsumeMouse(0)
		g.UI.close(m)
		g.UI.open(&WorksMenu{})
		return false
	}
	if in.Pressed(e.AUp) || (in.MouseClicked(0) && mouseIn(g, 276, 288, 94, 16)) {
		in.Consume(e.AUp)
		in.ConsumeMouse(0)
		g.UI.close(m)
		g.UI.open(&TourneyMenu{})
		return false
	}
	if in.Pressed(e.ADown) || (in.MouseClicked(0) && mouseIn(g, 276, 270, 94, 16)) {
		in.Consume(e.ADown)
		in.ConsumeMouse(0)
		g.UI.close(m)
		g.UI.open(&VillageMenu{})
		return false
	}
	if g.W.Realm != nil && (in.Pressed(e.ARight) || (in.MouseClicked(0) && mouseIn(g, 380, 288, 140, 16))) {
		in.Consume(e.ARight)
		in.ConsumeMouse(0)
		g.UI.close(m)
		g.UI.open(&GuildMenu{})
		return false
	}
	if in.Pressed(e.AConfirm) || in.Pressed(e.ACancel) || in.Pressed(e.AInteract) || in.MouseClicked(0) {
		in.Consume(e.AConfirm)
		in.Consume(e.ACancel)
		in.Consume(e.AInteract)
		in.ConsumeMouse(0)
		return true
	}
	return false
}
func (m *NoticeMenu) Draw(g *Game, fb *Img) {
	w := g.W
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 110, 40, 420, 270)
	header(fb, 126, 48, "Notice board")
	lines := []string{
		"- WARDEN NOTICE: Wolves sighted in the north woods. Travel in daylight.",
		"- The Kingsbridge caravan calls every third day around ten o'clock.",
		"- Restday festival in the square from five bells. All welcome!",
		"- Hettie's Ovens: fresh bread from seven. Pies when I feel like it.",
		"- The Old Mine is CLOSED by order of the Wardens. (Someone has scratched this out.)",
		"- Rooms to let at the Gilded Kettle. Ask Marta.",
	}
	for _, q := range w.Quests {
		if q.State == QOffered {
			lines = append(lines, "- "+q.Giver+" is looking for help: "+q.Title+".")
		}
	}
	for _, n := range w.Notices {
		lines = append(lines, "- "+n)
	}
	y := 76
	for _, l := range lines {
		for _, ll := range e.Wrap(l, 390) {
			fb.Text(126, y, ll, uiInk, 1)
			y += 10
		}
		y += 3
		if y > 280 {
			break
		}
	}
	fb.FillRect(126, 288, 140, 16, uiGold)
	fb.RectLine(126, 288, 140, 16, uiDark)
	fb.TextCentered(196, 292, "< Village works", uiInk, 1)
	fb.FillRect(276, 288, 94, 16, uiGold)
	fb.RectLine(276, 288, 94, 16, uiDark)
	fb.TextCentered(323, 292, "^ Competitions", uiInk, 1)
	fb.FillRect(276, 270, 94, 16, uiGold)
	fb.RectLine(276, 270, 94, 16, uiDark)
	fb.TextCentered(323, 274, "v Village affairs", uiInk, 1)
	if w.Realm != nil {
		fb.FillRect(380, 288, 140, 16, uiGold)
		fb.RectLine(380, 288, 140, 16, uiDark)
		fb.TextCentered(450, 292, "Guilds and companies >", uiInk, 1)
	}
}

type SleepMenu struct {
	Bed *Object
	l   list
}

func (m *SleepMenu) Name() string { return "sleep" }
func (m *SleepMenu) Update(g *Game) bool {
	m.l.items = []string{"Sleep until morning", "Nap for 2 hours", "Never mind"}
	roll := m.Bed.Kind == OBedroll
	ground := roll && m.Bed.Var == groundBedVar
	guest := roll && m.Bed.Var == guestBedVar && g.W.Player.P.Guest != nil
	if guest {
		roll = false // theirs, not yours to roll up
	}
	if roll {
		m.l.items = []string{"Sleep until morning", "Nap for 2 hours", "Roll up the bedroll", "Never mind"}
	}
	if ground {
		m.l.items = []string{"Sleep rough until morning", "Rest for 2 hours", "Get up", "Never mind"}
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-80, 160, 180, 16
	c := m.l.update(g)
	w := g.W
	a := w.Player
	if roll && c == 2 {
		w.Toast(w.RollUp(a, m.Bed), 0xd0e0c0)
		return true
	}
	if roll && c == 3 {
		c = 2
	}
	if ground && (c == 2 || c == -2) {
		w.RollUp(a, m.Bed) // got up again
	}
	if roll && (c == 0 || c == 1) {
		if why := w.campDanger(a); why != "" {
			w.Toast(why, 0xffc0a0)
			return true
		}
	}
	switch c {
	case 0, 1:
		target := w.Clock + 120
		if c == 0 {
			day := math.Floor(w.Clock / 1440)
			wake := 6.0
			if guest {
				wake = a.P.Guest.wakeHour() // when your host wakes you
			}
			target = day*1440 + wake*60
			if target <= w.Clock+60 {
				target += 1440
			}
		}
		if i := m.Bed.FreeSpot(SpSleep, a); i >= 0 {
			w.SitOn(a, m.Bed, i)
		}
		var summary []string
		ended := WeekDays[w.WeekDay()] + ", " + w.DateString()
		if c == 0 {
			summary = w.daySummary()
		}
		g.SkipTime(target, "You sleep...", func() {
			if c == 0 {
				if l := w.spoiledNote(); l != "" {
					summary = append(summary, l)
				}
				if d := w.dreamLine(); d != "" {
					summary = append(summary, d)
				}
				if len(summary) > 0 {
					g.UI.open(&DaySummaryMenu{Date: ended, Lines: summary})
				}
				w.snapDay()
			}
			w.StandUp(a)
			a.HP, a.St, a.MP = a.MaxHP, a.MaxSt, a.MaxMP
			a.P.Needs.Energy = 100
			if m.Bed.Name == "Healing cot" {
				// Brother Aldo sees to your wounds
				inj := &a.P.Injury
				inj.Bleed, inj.Head, inj.Arm, inj.Leg, inj.Burn = 0, 0, 0, 0, 0
				w.RefreshLook(a)
			}
			if s := a.P.Sick; s != nil {
				// a night in bed is the best medicine
				s.Days--
				s.Sev = math.Max(0, s.Sev-0.1)
			}
			if guest && c == 0 {
				w.Toast(w.wakeAsGuest(a, m.Bed)+" "+WeekDays[w.WeekDay()]+", "+w.DateString()+".", 0xffe0a0)
			} else if roll {
				w.Toast(w.wakeOnBedroll(a, m.Bed, c == 0)+" "+WeekDays[w.WeekDay()]+", "+w.DateString()+".", 0xffe0a0)
				if m.Bed.Var == groundBedVar {
					w.RollUp(a, m.Bed) // and up off the ground
				}
			} else {
				a.P.relievedAll() // the chamber pot under the bed
				w.Toast("You wake up rested. "+WeekDays[w.WeekDay()]+", "+w.DateString()+".", 0xffe0a0)
			}
			if a.P.RentDays > 0 && c == 0 {
				a.P.RentDays--
			}
		})
		return true
	case 2, -2:
		return true
	}
	return false
}
func (m *SleepMenu) Draw(g *Game, fb *Img) {
	if m.Bed.Kind == OBedroll {
		panel(fb, ScreenW/2-96, 130, 200, 100)
		fb.Text(ScreenW/2-84, 140, "Bed down here for the night?", uiInk, 1)
		m.l.draw(fb, uiInk)
		return
	}
	panel(fb, ScreenW/2-96, 130, 200, 84)
	fb.Text(ScreenW/2-84, 140, "Rest in your bed?", uiInk, 1)
	m.l.draw(fb, uiInk)
}

type ArrestMenu struct{ l list }

func (m *ArrestMenu) Name() string { return "arrest" }
func (m *ArrestMenu) Update(g *Game) bool {
	w := g.W
	fine := w.Fine()
	m.l.items = []string{fmt.Sprintf("Pay the fine (%d coins)", fine), "Go quietly to the cells", "Resist!"}
	m.l.off = []bool{w.Player.Coins < fine, false, false}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-100, 170, 220, 16
	c := m.l.update(g)
	if c >= 0 {
		w.ResolveArrest(c)
		return true
	}
	return false
}
func (m *ArrestMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x60000000)
	panel(fb, ScreenW/2-120, 120, 250, 110)
	wd := g.W.Crime.Arrest
	name := "A Warden"
	if wd != nil {
		name = firstName(wd.Name)
	}
	fb.Text(ScreenW/2-108, 132, name+": \"You're under arrest.\"", uiSel, 1)
	fb.Text(ScreenW/2-108, 148, "Crimes: "+itoa(g.W.Crime.Offences)+" · Bounty "+itoa(g.W.Crime.Bounty), uiInk2, 1)
	m.l.draw(fb, uiInk)
}

// invSlot: one slot of a bag or a chest: a well set into the page, its top
// and left edges in shadow, ringed in gold when chosen.
func invSlot(fb *Img, x, y int, sel bool) {
	fb.FillRect(x, y, 32, 32, uiFrameD)
	fb.FillRect(x+1, y+1, 30, 30, e.Mix(uiParch, uiParch2, 0.55))
	fb.FillRect(x+1, y+1, 30, 2, e.Mix(uiParch2, uiFrameD, 0.35))
	fb.FillRect(x+1, y+1, 2, 30, e.Mix(uiParch2, uiFrameD, 0.25))
	fb.FillRect(x+1, y+30, 30, 1, e.Mix(uiParch, 0xffffff, 0.3))
	if sel {
		fb.RectLine(x-1, y-1, 34, 34, e.Hex(0xffd860))
		fb.RectLine(x-2, y-2, 36, 36, uiSel)
	}
}
