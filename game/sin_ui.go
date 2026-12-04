package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The SIN interface. The console key (` or F1, or LB+RB+Back on a
// controller) opens a hidden input; typing SIN unlocks the administration
// interface for this save with an activation sequence. After that the same
// key opens SIN directly: a dashboard, category pages whose rows run the
// same commands as the console, an NPC browser with profiles and actions,
// and the command console with autocomplete and history.

type SinUI struct {
	unlockT  float64
	session  bool // typed this run (for the "require SIN every session" option)
	hist     []string
	out      []string
	cat      int
	sel      int
	scroll   int
	npcSel   *Actor
	filter   string
	focusCon bool
	line     []rune
	histI    int
	padKey   int
}

func (g *Game) openSin() {
	if g.Sin == nil {
		g.Sin = &SinUI{}
	}
	w := g.W
	if g.State != StPlay || w == nil || w.Admin == nil {
		return
	}
	unlocked := w.Admin.Unlocked && (!g.Set.SinEachRun || g.Sin.session)
	if !unlocked {
		g.UI.open(&SinKeyPanel{})
		return
	}
	g.UI.open(&SinPanel{})
}

// ---------------------------------------------------------------------------
// The hidden input: type SIN.

type SinKeyPanel struct {
	typed []rune
	t     float64
	wrong float64
	pad   int
}

func (m *SinKeyPanel) Name() string { return "sinkey" }
func (m *SinKeyPanel) Update(g *Game) bool {
	in := g.In
	m.t += 1.0 / 60
	m.wrong = math.Max(0, m.wrong-1.0/60)
	for _, r := range in.Text {
		switch {
		case r == '\n' || r == '\r':
			if strings.ToUpper(string(m.typed)) == "SIN" {
				g.Sin.session = true
				g.W.Admin.Unlocked = true
				g.W.Sound("sin", nil)
				g.UI.reset()
				g.UI.open(&SinUnlock{})
				return false
			}
			m.typed = nil
			m.wrong = 1
		case r == 27:
			return true
		case r >= 32 && len(m.typed) < 12:
			if r != '`' {
				m.typed = append(m.typed, r)
			}
		}
	}
	in.Text = in.Text[:0]
	for ; in.Backspace > 0; in.Backspace-- {
		if len(m.typed) > 0 {
			m.typed = m.typed[:len(m.typed)-1]
		}
	}
	// controller: pick letters with left/right, A to add, Start to submit
	if in.UsingPad {
		if in.Pressed(e.ALeft) {
			m.pad = (m.pad + 25) % 26
		}
		if in.Pressed(e.ARight) {
			m.pad = (m.pad + 1) % 26
		}
		if in.Pressed(e.AConfirm) && len(m.typed) < 12 {
			m.typed = append(m.typed, rune('A'+m.pad))
		}
		if in.Pressed(e.AMenu) {
			in.Text = append(in.Text, '\n')
		}
	}
	if in.Pressed(e.AMenu) || (in.UsingPad && in.Pressed(e.ACancel)) {
		return true
	}
	return false
}
func (m *SinKeyPanel) Draw(g *Game, fb *Img) {
	y := ScreenH - 64
	fb.BlendRect(0, y-4, ScreenW, 22, 0xd0080408)
	cur := ""
	if int(m.t*2)%2 == 0 {
		cur = "_"
	}
	col := e.Hex(0xc0a8d8)
	if m.wrong > 0 {
		col = e.Hex(0xff6060)
	}
	fb.Text(12, y+2, "> "+string(m.typed)+cur, col, 1)
	if g.In.UsingPad {
		s := ""
		for i := 0; i < 26; i++ {
			c := string(rune('A' + i))
			if i == m.pad {
				c = "[" + c + "]"
			}
			s += c
		}
		fb.Text(12, y+12, s+"  A add · Start enter", e.Hex(0x9080a0), 1)
	}
}

// ---------------------------------------------------------------------------
// The activation sequence.

type SinUnlock struct{ t float64 }

func (m *SinUnlock) Name() string { return "sinunlock" }
func (m *SinUnlock) Update(g *Game) bool {
	m.t += 1.0 / 60
	if m.t > 3.2 || (m.t > 1 && (g.In.Pressed(e.AConfirm) || g.In.Pressed(e.ACancel))) {
		g.W.Toast("SIN ACCESS GRANTED", 0xd0a0ff)
		g.UI.reset()
		g.UI.open(&SinPanel{})
		return false
	}
	return false
}
func (m *SinUnlock) Draw(g *Game, fb *Img) {
	t := m.t
	dark := uint8(e.Clamp(t*200, 0, 220))
	fb.BlendRect(0, 0, ScreenW, ScreenH, e.WithAlpha(0x06020a, dark))
	cx, cy := ScreenW/2, ScreenH/2-20
	r := e.Clamp(t*60, 0, 70)
	a := uint8(e.Clamp(t*160, 0, 255))
	gold := e.WithAlpha(0xe0c070, a)
	vio := e.WithAlpha(0xa060ff, a)
	// a turning sigil: two rings, a woven triangle and runes
	for i := 0; i < 180; i++ {
		an := float64(i) / 180 * math.Pi * 2
		fb.Blend(cx+int(math.Cos(an)*r), cy+int(math.Sin(an)*r), gold)
		fb.Blend(cx+int(math.Cos(an)*(r-8)), cy+int(math.Sin(an)*(r-8)), vio)
	}
	rot := t * 0.8
	for k := 0; k < 3; k++ {
		a1 := rot + float64(k)*math.Pi*2/3
		a2 := rot + float64(k+1)*math.Pi*2/3
		fb.Line(cx+int(math.Cos(a1)*(r-8)), cy+int(math.Sin(a1)*(r-8)), cx+int(math.Cos(a2)*(r-8)), cy+int(math.Sin(a2)*(r-8)), gold)
		b1 := -rot + float64(k)*math.Pi*2/3 + math.Pi/3
		b2 := -rot + float64(k+1)*math.Pi*2/3 + math.Pi/3
		fb.Line(cx+int(math.Cos(b1)*(r-8)), cy+int(math.Sin(b1)*(r-8)), cx+int(math.Cos(b2)*(r-8)), cy+int(math.Sin(b2)*(r-8)), vio)
	}
	for k := 0; k < 12; k++ {
		an := rot*0.5 + float64(k)*math.Pi/6
		x, y := cx+int(math.Cos(an)*(r+10)), cy+int(math.Sin(an)*(r+10))
		// a small rune: a stave with a hooked branch
		fb.VLine(x, y-3, y+3, gold)
		if k%2 == 0 {
			fb.Line(x, y-3, x+2, y-1, gold)
			fb.Line(x+2, y-1, x, y+1, gold)
		} else {
			fb.Line(x-2, y-2, x+2, y+2, gold)
		}
	}
	// motes drifting inward
	for i := 0; i < 70; i++ {
		ph := math.Mod(t*0.6+e.Rnd01(i, 1, 9), 1)
		an := e.Rnd01(i, 2, 9) * math.Pi * 2
		d := (1 - ph) * 220
		x, y := cx+int(math.Cos(an)*d), cy+int(math.Sin(an)*d*0.7)
		fb.Blend(x, y, e.WithAlpha(0xd8b8ff, uint8(200*ph)))
	}
	if t > 1.2 {
		al := uint8(e.Clamp((t-1.2)*255, 0, 255))
		s := "WORLD AUTHORITY RECOGNISED"
		fb.TextOutline(ScreenW/2-e.TextWidth(s), cy+int(r)+22, s, e.WithAlpha(0xf0d890, al), e.WithAlpha(0x20102a, al), 2)
	}
	if t > 2.1 {
		al := uint8(e.Clamp((t-2.1)*255, 0, 255))
		fb.TextCentered(ScreenW/2, cy+int(r)+46, "SIN ACCESS GRANTED", e.WithAlpha(0xc8a0ff, al), 1)
	}
}

// ---------------------------------------------------------------------------
// The main panel.

type sinRow struct {
	label string
	value string
	run   string // command to run on Enter ("" for none)
	left  string // command for left/right adjust
	right string
	hint  string
}

var sinCats = []string{"Dashboard", "Player", "God mode", "People", "Items", "World & time", "Crime & prison", "Simulation", "History & fate", "Save & reality", "Console help"}

type SinPanel struct{}

func (m *SinPanel) Name() string { return "sin" }

func (g *Game) sinRun(cmd string) {
	s := g.Sin
	out, err := g.SinExec(cmd)
	s.out = append(s.out, "> "+cmd)
	if err != nil {
		s.out = append(s.out, "! "+err.Error())
	} else if out != "" {
		for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
			s.out = append(s.out, l)
		}
	}
	if len(s.out) > 400 {
		s.out = s.out[len(s.out)-400:]
	}
	s.scroll = 0
	if err == nil {
		g.W.Sound("pickup", nil)
	}
}

func onOff(b bool) string {
	if b {
		return "ON"
	}
	return "off"
}

func (g *Game) sinRows() []sinRow {
	w := g.W
	s := g.Sin
	p := w.Player
	ad := w.Admin
	switch sinCats[s.cat] {
	case "Dashboard":
		return nil
	case "Player":
		return []sinRow{
			{label: "Heal completely", run: "player heal"},
			{label: "Gold", value: itoa(p.Coins), left: "player money " + itoa(max(0, p.Coins-1000)), right: "player money " + itoa(p.Coins+1000), hint: "left/right: ±1000"},
			{label: "Race", value: RaceNames[p.P.Race], left: "player race " + RaceNames[(int(p.P.Race)+4)%5], right: "player race " + RaceNames[(int(p.P.Race)+1)%5]},
			{label: "Innate magic", value: AffNames[p.P.Aff], left: "player magic " + []string{"fire", "ice", "wind", "earth", "lightning", "light"}[(int(p.P.Aff)+5)%6], right: "player magic " + []string{"fire", "ice", "wind", "earth", "lightning", "light"}[(int(p.P.Aff)+1)%6]},
			{label: "Master your magic", run: "player magic unlock-all"},
			{label: "Arcana", value: fmt.Sprintf("%.0f", p.P.Arcana), left: fmt.Sprintf("player stat arcana %.0f", math.Max(0, p.P.Arcana-10)), right: fmt.Sprintf("player stat arcana %.0f", p.P.Arcana+10)},
			{label: "Vigor", value: fmt.Sprintf("%.0f", p.P.Vigor), left: fmt.Sprintf("player stat vigor %.0f", math.Max(0, p.P.Vigor-10)), right: fmt.Sprintf("player stat vigor %.0f", p.P.Vigor+10)},
			{label: "Resolve", value: fmt.Sprintf("%.0f", p.P.Resolve), left: fmt.Sprintf("player stat resolve %.0f", math.Max(0, p.P.Resolve-10)), right: fmt.Sprintf("player stat resolve %.0f", p.P.Resolve+10)},
			{label: "Max health", value: fmt.Sprintf("%.0f", p.MaxHP), left: fmt.Sprintf("player stat maxhp %.0f", math.Max(10, p.MaxHP-50)), right: fmt.Sprintf("player stat maxhp %.0f", p.MaxHP+50)},
			{label: "Age", value: fmt.Sprintf("%.0f", p.P.Age), left: fmt.Sprintf("player age %.0f", math.Max(0, p.P.Age-1)), right: fmt.Sprintf("player age %.0f", p.P.Age+1)},
			{label: "Hairstyle", value: HairNames[p.P.Look.Hair], left: "player look hair " + itoa((p.P.Look.Hair+int(NumHair)-1)%int(NumHair)), right: "player look hair " + itoa((p.P.Look.Hair+1)%int(NumHair))},
			{label: "Hair colour", value: fmt.Sprintf("#%06x", p.P.Look.HairC), left: fmt.Sprintf("player look haircolor %06x", HairColors[(idxOf(HairColors, p.P.Look.HairC)+len(HairColors)-1)%len(HairColors)]), right: fmt.Sprintf("player look haircolor %06x", HairColors[(idxOf(HairColors, p.P.Look.HairC)+1)%len(HairColors)])},
			{label: "Outfit", value: TopNames[p.P.Look.Top], left: "player look top " + itoa((p.P.Look.Top+int(NumTops)-1)%int(NumTops)), right: "player look top " + itoa((p.P.Look.Top+1)%int(NumTops))},
			{label: "Build", value: BuildNames[p.P.Look.Build], left: "player look build " + itoa((p.P.Look.Build+3)%4), right: "player look build " + itoa((p.P.Look.Build+1)%4)},
			{label: "Facial hair", value: BeardNames[p.P.Look.Beard], left: "player look beard " + itoa((p.P.Look.Beard+5)%6), right: "player look beard " + itoa((p.P.Look.Beard+1)%6)},
			{label: "Speed", value: fmt.Sprintf("x%.1f", math.Max(1, ad.SpeedMul)), left: fmt.Sprintf("player speed %.1f", math.Max(0.5, math.Max(1, ad.SpeedMul)-0.5)), right: fmt.Sprintf("player speed %.1f", math.Max(1, ad.SpeedMul)+0.5)},
			{label: "Satisfy all needs", run: "player needs all 100"},
			{label: "Inflict a bleeding wound", run: "player injure bleed"},
			{label: "Lose left arm", run: "player injure lose-left-arm"},
			{label: "Restore limbs and scars", run: "player restore-limbs"},
		}
	case "God mode":
		var rows []sinRow
		for c := Cheat(0); c < NumCheats; c++ {
			rows = append(rows, sinRow{label: CheatNames[c], value: onOff(ad.Cheats[c]), run: CheatNames[c], hint: CheatDescs[c]})
		}
		return rows
	case "People":
		return nil
	case "Items":
		var rows []sinRow
		for id, it := range Items {
			if it == nil {
				continue
			}
			rows = append(rows, sinRow{label: it.Name, value: "have " + itoa(p.Inv.Count(ItemID(id))), run: "give \"" + it.Name + "\" 1", right: "give \"" + it.Name + "\" 10", left: "item remove \"" + it.Name + "\" 1", hint: it.Desc})
		}
		return rows
	case "World & time":
		return []sinRow{
			{label: "Weather: clear", run: "weather clear"}, {label: "Weather: rain", run: "weather rain"}, {label: "Weather: thunderstorm", run: "weather storm"},
			{label: "Weather: fog", run: "weather fog"}, {label: "Weather: snow", run: "weather snow"}, {label: "Weather: blizzard", run: "weather blizzard"},
			{label: "Time: dawn", run: "time dawn"}, {label: "Time: noon", run: "time noon"}, {label: "Time: evening", run: "time evening"}, {label: "Time: midnight", run: "time midnight"},
			{label: "Freeze time", value: onOff(ad.TimeFrozen), run: map[bool]string{true: "time unfreeze", false: "time freeze"}[ad.TimeFrozen]},
			{label: "Season: spring", run: "season spring"}, {label: "Season: summer", run: "season summer"}, {label: "Season: autumn", run: "season autumn"}, {label: "Season: winter", run: "season winter"},
			{label: "Skip one day", run: "skip 1 days"}, {label: "Skip one year (abstract)", run: "skip 1 years"},
			{label: "Reveal the map", run: "reveal map"},
			{label: "Teleport: square", run: "tp square"}, {label: "Teleport: chapel", run: "tp chapel"}, {label: "Teleport: Warden Post", run: "tp warden post"}, {label: "Teleport: old mine", run: "tp mine"},
			{label: "Spawn a wolf", run: "spawn wolf"}, {label: "Spawn a Hollow wolf", run: "spawn corrupt"}, {label: "Spawn the Alpha", run: "spawn alpha"}, {label: "Spawn an outlaw", run: "spawn outlaw"},
		}
	case "Crime & prison":
		rows := []sinRow{
			{label: "Clear your record", run: "crime clear-wanted"},
			{label: "Wanted level", value: fmt.Sprintf("%.0f", w.Crime.Level), left: fmt.Sprintf("crime set-wanted %.0f", math.Max(0, math.Floor(w.Crime.Level)-1)), right: fmt.Sprintf("crime set-wanted %.0f", math.Min(5, math.Floor(w.Crime.Level)+1))},
			{label: "Release every prisoner", run: "prison release-all"},
			{label: "List prisoners", run: "prison list"},
		}
		return rows
	case "Simulation":
		return []sinRow{
			{label: "Freeze everyone", value: onOff(ad.FreezeNPCs), run: map[bool]string{true: "unfreeze npcs", false: "freeze npcs"}[ad.FreezeNPCs]},
			{label: "Simulation speed", value: fmt.Sprintf("x%.0f", math.Max(1, ad.SimSpeed)), left: "sim speed " + fmt.Sprint(prevSpeed(ad.SimSpeed)), right: "sim speed " + fmt.Sprint(nextSpeed(ad.SimSpeed))},
			{label: "Hide admin evidence", value: onOff(ad.HideAdmin), run: "hide-admin"},
			{label: "Spawn 5 villagers", run: "npc spawn 5"},
			{label: "Spawn a fairy family", run: "npc spawn sylph 3"},
			{label: "Random destinies (x3)", run: "fate random 3"},
			{label: "Stop observing / possession", run: "observe-stop"},
		}
	case "History & fate":
		var rows []sinRow
		for i := len(w.History) - 1; i >= 0 && len(rows) < 60; i-- {
			h := w.History[i]
			rows = append(rows, sinRow{label: h.DateString(), value: h.Text, run: "history list 1 " + firstWord(h.Text)})
		}
		return rows
	case "Save & reality":
		return []sinRow{
			{label: "Undo last change", value: itoa(len(g.undo)) + " steps", run: "undo"},
			{label: "Redo", value: itoa(len(g.redo)) + " steps", run: "redo"},
			{label: "Rewind one hour", value: itoa(len(g.timeline)) + " points", run: "rewind 1 hours"},
			{label: "Rewind six hours", run: "rewind 6 hours"},
			{label: "Save (current slot)", run: "save"},
			{label: "Make a backup", run: "backup"},
			{label: "List backups", run: "backups"},
			{label: "Branch an alternate reality", run: "reality new branch"},
			{label: "List realities", run: "reality list"},
			{label: "Admin action log", run: "log"},
		}
	}
	return nil
}

func idxOf(l []uint32, v uint32) int {
	for i, x := range l {
		if x == v {
			return i
		}
	}
	return 0
}

var speeds = []float64{1, 2, 5, 10, 50, 100}

func nextSpeed(v float64) float64 {
	for _, s := range speeds {
		if s > math.Max(1, v) {
			return s
		}
	}
	return 100
}
func prevSpeed(v float64) float64 {
	for i := len(speeds) - 1; i >= 0; i-- {
		if speeds[i] < math.Max(1, v) {
			return speeds[i]
		}
	}
	return 1
}

func firstWord(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

func (g *Game) sinPeople() []*Actor {
	s := g.Sin
	var out []*Actor
	for _, a := range g.W.Actors {
		if a.NPC == nil {
			continue
		}
		if s.filter != "" && !strings.Contains(norm(a.Name+" "+a.NPC.Title), norm(s.filter)) {
			continue
		}
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].NPC.Dead != out[j].NPC.Dead {
			return !out[i].NPC.Dead
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (m *SinPanel) Update(g *Game) bool {
	in := g.In
	s := g.Sin
	if s == nil {
		g.Sin = &SinUI{}
		s = g.Sin
	}
	// typing goes to the console (or the people filter)
	typing := s.focusCon || sinCats[s.cat] == "Console help"
	for _, r := range in.Text {
		switch {
		case r == '\t':
			s.focusCon = !s.focusCon
		case r == '\n' || r == '\r':
			if s.focusCon || sinCats[s.cat] == "Console help" {
				line := strings.TrimSpace(string(s.line))
				if line != "" {
					s.hist = append(s.hist, line)
					s.histI = len(s.hist)
					g.sinRun(line)
					s.line = nil
					if g.W == nil || g.State != StPlay {
						return true
					}
				}
			}
		case r == 27:
			return true
		case r == '`':
		case r >= 32:
			if s.focusCon || sinCats[s.cat] == "Console help" {
				s.line = append(s.line, r)
			} else if sinCats[s.cat] == "People" {
				s.filter += string(r)
				s.sel = 0
			} else if r == '/' {
				s.focusCon = true
				s.line = append(s.line[:0], '/')
			}
		}
	}
	in.Text = in.Text[:0]
	for ; in.Backspace > 0; in.Backspace-- {
		if typing && len(s.line) > 0 {
			s.line = s.line[:len(s.line)-1]
		} else if sinCats[s.cat] == "People" && len(s.filter) > 0 {
			s.filter = s.filter[:len(s.filter)-1]
		}
	}
	if in.Pressed(e.AConsole) {
		in.Consume(e.AConsole)
		return true
	}
	if typing {
		// history and autocomplete
		if in.Pressed(e.AUp) && len(s.hist) > 0 {
			s.histI = max(0, s.histI-1)
			s.line = []rune(s.hist[s.histI])
		}
		if in.Pressed(e.ADown) && len(s.hist) > 0 {
			s.histI = min(len(s.hist), s.histI+1)
			if s.histI < len(s.hist) {
				s.line = []rune(s.hist[s.histI])
			} else {
				s.line = nil
			}
		}
		if in.Pressed(e.ARight) {
			if sug := sinSuggest(string(s.line), 1); len(sug) > 0 {
				s.line = []rune("/" + sug[0] + " ")
			}
		}
		if in.Wheel != 0 {
			s.scroll = max(0, s.scroll+in.Wheel*3)
		}
		if in.Pressed(e.AMenu) {
			if s.focusCon && sinCats[s.cat] != "Console help" {
				s.focusCon = false
			} else {
				return true
			}
		}
		return false
	}
	if in.Pressed(e.AMenu) || in.Pressed(e.ACancel) {
		if s.npcSel != nil {
			s.npcSel = nil
			return false
		}
		return true
	}
	// category navigation: Q/E or page keys via left/right on the category column
	if in.Pressed(e.AJournal) || in.Pressed(e.ACast) {
		s.cat = (s.cat + len(sinCats) - 1) % len(sinCats)
		s.sel, s.npcSel = 0, nil
	}
	if in.Pressed(e.AInventory) || in.Pressed(e.ACast2) {
		s.cat = (s.cat + 1) % len(sinCats)
		s.sel, s.npcSel = 0, nil
	}
	// mouse: category column
	if in.MouseClicked(0) {
		mx, my := in.MouseX, in.MouseY
		if mx < 118 && my > 34 {
			i := (my - 40) / 14
			if i >= 0 && i < len(sinCats) {
				s.cat, s.sel, s.npcSel = i, 0, nil
				in.ConsumeMouse(0)
			}
		}
	}
	rows := g.sinRows()
	if sinCats[s.cat] == "People" {
		ppl := g.sinPeople()
		if s.npcSel != nil {
			acts := g.npcActions(s.npcSel)
			nav(in, &s.sel, len(acts))
			if in.Pressed(e.AConfirm) && s.sel < len(acts) {
				g.sinRun(acts[s.sel].run)
			}
			return false
		}
		nav(in, &s.sel, len(ppl))
		if in.Pressed(e.AConfirm) && s.sel < len(ppl) {
			s.npcSel = ppl[s.sel]
			s.sel = 0
		}
		return false
	}
	nav(in, &s.sel, len(rows))
	if s.sel < len(rows) {
		r := rows[s.sel]
		if in.Pressed(e.AConfirm) && r.run != "" {
			g.sinRun(r.run)
		}
		if in.Pressed(e.ALeft) && r.left != "" {
			g.sinRun(r.left)
		}
		if in.Pressed(e.ARight) && r.right != "" {
			g.sinRun(r.right)
		}
	}
	return false
}

func nav(in *e.Input, sel *int, n int) {
	if n == 0 {
		*sel = 0
		return
	}
	if in.Pressed(e.AUp) {
		*sel = (*sel + n - 1) % n
	}
	if in.Pressed(e.ADown) {
		*sel = (*sel + 1) % n
	}
	if in.Wheel != 0 {
		*sel = max(0, min(n-1, *sel-in.Wheel))
	}
}

func (g *Game) npcActions(a *Actor) []sinRow {
	q := "\"" + a.Name + "\""
	if a.NPC.Dead {
		return []sinRow{{label: "Revive", run: "npc revive " + q}, {label: "Life story", run: "npc life " + q}}
	}
	rows := []sinRow{
		{label: "Profile", run: "npc inspect " + q},
		{label: "Life story (timeline)", run: "npc life " + q},
		{label: "Memories", run: "npc memories " + q},
		{label: "Summon to me", run: "npc summon " + q},
		{label: "Teleport me to them", run: "tp " + q},
		{label: "Send home", run: "npc send-home " + q},
		{label: "Heal", run: "npc heal " + q},
		{label: map[bool]string{true: "Unfreeze", false: "Freeze"}[a.NPC.Frozen], run: map[bool]string{true: "npc unfreeze ", false: "npc freeze "}[a.NPC.Frozen] + q},
		{label: "Follow me", run: "npc follow " + q},
		{label: "Make them like me", run: "npc friendly " + q},
		{label: "Make them hate me", run: "npc hostile " + q},
		{label: "Make famous", run: "npc make-famous " + q},
		{label: map[bool]string{true: "Release from the cells", false: "Imprison (3 days)"}[a.NPC.Jailed], run: map[bool]string{true: "npc release ", false: "npc imprison "}[a.NPC.Jailed] + q},
		{label: "Immortal witness", value: onOff(a.NPC.Immortal), run: "npc immortal " + q},
		{label: "Give them a family", run: "npc family " + q},
		{label: "Destiny: become famous", run: "npc fate " + q + " famous 3"},
		{label: "Destiny: become Reeve", run: "npc fate " + q + " ruler 5"},
		{label: "Implant: you saved their life", run: "npc remember " + q + " player rescued 1 the day you saved my life"},
		{label: "Forget you", run: "npc forget " + q + " player"},
		{label: "Observe (camera follows)", run: "observe " + q},
		{label: "Possess", run: "npc possess " + q},
		{label: "Kill", run: "npc kill " + q},
	}
	return rows
}

func (m *SinPanel) Draw(g *Game, fb *Img) {
	s := g.Sin
	t := g.Time
	// dark fantasy frame
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0xe8070410)
	for i := 0; i < 40; i++ {
		x := int(e.Rnd01(i, 1, 3)*ScreenW + math.Sin(t*0.3+float64(i))*8)
		y := int(math.Mod(e.Rnd01(i, 2, 3)*ScreenH-t*6*e.Rnd01(i, 3, 3), ScreenH))
		if y < 0 {
			y += ScreenH
		}
		fb.Blend(x, y, e.WithAlpha(0x9070d0, 80))
	}
	gold := e.Hex(0xd8b868)
	fb.RectLine(2, 2, ScreenW-4, ScreenH-4, gold)
	fb.RectLine(4, 4, ScreenW-8, ScreenH-8, e.Hex(0x5a4070))
	fb.TextOutline(12, 10, "S I N", gold, e.Hex(0x20102a), 2)
	fb.Text(70, 15, "· world authority ·  ` closes · Tab: console · Q/E or click: categories", e.Hex(0x9080a8), 1)
	// categories
	for i, c := range sinCats {
		y := 40 + i*14
		col := e.Hex(0xb0a0c8)
		if i == s.cat {
			fb.BlendRect(8, y-2, 108, 13, 0x605a3a80)
			col = gold
		}
		fb.Text(12, y, c, col, 1)
	}
	x0, y0 := 124, 34
	pw := ScreenW - x0 - 10
	cat := sinCats[s.cat]
	switch cat {
	case "Dashboard":
		g.drawSinDashboard(fb, x0, y0)
	case "People":
		g.drawSinPeople(fb, x0, y0, pw)
	case "Console help":
		lines := []string{
			"Type commands below (the leading / is optional). Right arrow completes, Up/Down recall history.",
			"Examples:",
			"  /godmode on    /give gold 100000    /player race fairy    /player magic lightning",
			"  /npc spawn sylph 5    /npc rename \"Marta Hollis\" Marta Goldvoice    /npc set-job Lark blacksmith",
			"  /npc set-relationship Lark \"Pip Hollis\" best-friend    /npc remember Tobin player rescued",
			"  /npc fate Oswin ruler 10    /legend \"Ysolde the Unbowed\" held the Hollow Gate alone for nine days",
			"  /tp chapel    /weather blizzard    /time midnight    /season winter    /skip 2 years",
			"  /npc possess Bea    /observe Kael    /freeze npcs    /sim speed 10    /undo    /rewind 2 hours",
			"  /backup before-war    /reality new where-the-mine-never-closed    /help    /search memory",
		}
		for i, l := range lines {
			fb.Text(x0, y0+i*11, l, e.Hex(0xd0c8e0), 1)
		}
	default:
		rows := g.sinRows()
		start := max(0, s.sel-14)
		for i := start; i < len(rows) && i < start+18; i++ {
			r := rows[i]
			y := y0 + (i-start)*13
			col := e.Hex(0xd8d0e8)
			if i == s.sel {
				fb.BlendRect(x0-4, y-2, pw, 13, 0x60503080)
				col = gold
			}
			lbl := r.label
			if cat == "History & fate" {
				lbl = r.label + "  " + r.value
				if e.TextWidth(lbl) > pw-10 {
					for e.TextWidth(lbl+"..") > pw-10 && len(lbl) > 4 {
						lbl = lbl[:len(lbl)-1]
					}
					lbl += ".."
				}
				fb.Text(x0, y, lbl, col, 1)
				continue
			}
			fb.Text(x0, y, lbl, col, 1)
			if r.value != "" {
				v := r.value
				if r.left != "" {
					v = "< " + v + " >"
				}
				fb.Text(x0+220, y, v, e.Hex(0xa8d0ff), 1)
			}
		}
		if s.sel < len(rows) && rows[s.sel].hint != "" {
			fb.Text(x0, y0+18*13+2, rows[s.sel].hint, e.Hex(0x9080a8), 1)
		}
	}
	// output and console
	oy := ScreenH - 96
	fb.BlendRect(8, oy, ScreenW-16, 70, 0xc0000000)
	fb.RectLine(8, oy, ScreenW-16, 70, e.Hex(0x5a4070))
	n := len(s.out)
	for i := 0; i < 6; i++ {
		k := n - 6 + i - s.scroll
		if k < 0 || k >= n {
			continue
		}
		l := s.out[k]
		col := e.Hex(0xd0c8e0)
		if strings.HasPrefix(l, "!") {
			col = e.Hex(0xff8080)
		} else if strings.HasPrefix(l, ">") {
			col = e.Hex(0x9080a8)
		}
		if e.TextWidth(l) > ScreenW-30 {
			for e.TextWidth(l+"..") > ScreenW-30 && len(l) > 4 {
				l = l[:len(l)-1]
			}
			l += ".."
		}
		fb.Text(14, oy+4+i*11, l, col, 1)
	}
	cy := ScreenH - 22
	focus := s.focusCon || cat == "Console help"
	bc := e.Hex(0x5a4070)
	if focus {
		bc = gold
	}
	fb.BlendRect(8, cy, ScreenW-16, 14, 0xe0100818)
	fb.RectLine(8, cy, ScreenW-16, 14, bc)
	cur := ""
	if focus && int(t*2)%2 == 0 {
		cur = "_"
	}
	line := string(s.line)
	if !focus && line == "" {
		line = "press Tab or / to type a command"
	}
	fb.Text(14, cy+3, line+cur, e.Hex(0xf0e8ff), 1)
	if focus {
		sug := sinSuggest(string(s.line), 5)
		if len(sug) > 0 && len(s.line) > 0 {
			var parts []string
			for _, sg := range sug {
				if c := sinIndex[sg]; c != nil {
					parts = append(parts, "/"+c.Usage)
				}
			}
			tip := strings.Join(parts, "   ")
			if e.TextWidth(tip) > ScreenW-30 {
				tip = "/" + sinIndex[sug[0]].Usage + " — " + sinIndex[sug[0]].Desc
			}
			fb.Text(14, cy-11, tip, e.Hex(0xa898c0), 1)
		}
	}
}

func (g *Game) drawSinDashboard(fb *Img, x, y int) {
	w := g.W
	p := w.Player
	alive, dead, jailed, extra := 0, 0, 0, 0
	for _, a := range w.Actors {
		if a.NPC == nil {
			continue
		}
		switch {
		case a.NPC.Dead:
			dead++
		default:
			alive++
			if a.NPC.Jailed {
				jailed++
			}
			if a.NPC.Extra {
				extra++
			}
		}
	}
	mons := 0
	for _, a := range w.Actors {
		if a.Mon != nil && !a.Removed {
			mons++
		}
	}
	quests := 0
	for _, q := range w.Quests {
		if q.State == QActive {
			quests++
		}
	}
	place := p.Map.Name
	if b := w.BuildingAt(p.Map, p.X, p.Y); b != nil {
		place = b.Name
	}
	tx, ty := p.TileXY()
	saved := "unsaved this session"
	if g.Slot >= 0 {
		saved = "slot " + itoa(g.Slot+1)
	}
	rows := [][2]string{
		{"Location", fmt.Sprintf("%s (%d, %d)", place, tx, ty)},
		{"Date", w.DateString() + " · " + SeasonNames[w.Season()]},
		{"Time", w.TimeString() + map[bool]string{true: " (frozen)", false: ""}[w.Admin.TimeFrozen]},
		{"Weather", WeatherNames[w.Weather.Kind]},
		{"You", fmt.Sprintf("%s · %s · age %.0f · Valor %.0f", p.Name, RaceNames[p.P.Race], p.P.Age, w.ValorOf(p))},
		{"Magic", AffNames[p.P.Aff] + fmt.Sprintf(" · mastery %.0f", p.P.Mastery)},
		{"Gold", itoa(p.Coins)},
		{"Living people", fmt.Sprintf("%d (%d born or arrived since the start)", alive, extra)},
		{"Dead", itoa(dead)},
		{"Imprisoned", itoa(jailed)},
		{"Settlements", "1 (Thistledown)"},
		{"Active quests", itoa(quests)},
		{"Factions", "Wardens, villagers, outlaws"},
		{"Creatures", itoa(mons)},
		{"Chronicle", itoa(len(w.History)) + " entries"},
		{"Performance", fmt.Sprintf("%.0f fps", g.FPS)},
		{"Save", saved + map[bool]string{true: " · reality: " + g.reality, false: ""}[g.reality != ""]},
		{"Undo", fmt.Sprintf("%d steps · %d rewind points", len(g.undo), len(g.timeline))},
	}
	for i, r := range rows {
		fb.Text(x, y+i*12, r[0], e.Hex(0x9080a8), 1)
		fb.Text(x+110, y+i*12, r[1], e.Hex(0xe8e0f8), 1)
	}
}

func (g *Game) drawSinPeople(fb *Img, x, y, pw int) {
	s := g.Sin
	gold := e.Hex(0xd8b868)
	if s.npcSel != nil {
		a := s.npcSel
		if a.Sheet != nil {
			pt := actorPortrait(a, false, 0)
			fb.Draw(pt, x+pw-pt.W-4, y)
		}
		lines := strings.Split(g.W.Profile(a), "\n")
		yy := y
		for _, l := range lines {
			for _, wl := range e.Wrap(l, pw-90) {
				fb.Text(x, yy, wl, e.Hex(0xe0d8f0), 1)
				yy += 10
			}
		}
		acts := g.npcActions(a)
		yy += 4
		cols := 3
		cw := pw / cols
		for i, r := range acts {
			cx := x + (i%cols)*cw
			cy := yy + (i/cols)*12
			col := e.Hex(0xb8b0d0)
			if i == s.sel {
				fb.BlendRect(cx-2, cy-2, cw-4, 12, 0x60503080)
				col = gold
			}
			lbl := r.label
			if r.value != "" {
				lbl += " (" + r.value + ")"
			}
			fb.Text(cx, cy, lbl, col, 1)
		}
		return
	}
	fb.Text(x, y, "Search: "+s.filter+"_   (type to filter · Enter opens a person)", e.Hex(0x9080a8), 1)
	ppl := g.sinPeople()
	start := max(0, s.sel-15)
	for i := start; i < len(ppl) && i < start+18; i++ {
		a := ppl[i]
		yy := y + 14 + (i-start)*12
		col := e.Hex(0xd8d0e8)
		if a.NPC.Dead {
			col = e.Hex(0x807890)
		}
		if i == s.sel {
			fb.BlendRect(x-4, yy-2, pw, 12, 0x60503080)
			col = gold
		}
		status := a.NPC.Title
		switch {
		case a.NPC.Dead:
			status = "dead"
		case a.NPC.Jailed:
			status += " · jailed"
		case a.KO:
			status += " · unconscious"
		}
		fb.Text(x, yy, fmt.Sprintf("#%d %s", a.ID, a.Name), col, 1)
		fb.Text(x+170, yy, fmt.Sprintf("%s · %d · %s", RaceNames[raceOf(a)], a.NPC.Age, status), e.Hex(0xa898c0), 1)
	}
}

// updatePossessed drives a possessed person with the player's controls.
func (g *Game) updatePossessed(dt float64) {
	w := g.W
	a := w.Possessed
	in := g.In
	if a == nil || a.Removed || a.NPC == nil || a.NPC.Dead {
		w.Possessed = nil
		return
	}
	mx, my := in.MoveVector()
	a.Moving = false
	if mx != 0 || my != 0 {
		l := math.Hypot(mx, my)
		if l > 1 {
			mx, my = mx/l, my/l
		}
		sp := a.Speed * 1.3
		if in.Held(e.ARun) {
			sp *= 1.5
		}
		w.moveBy(a, mx*sp*dt, my*sp*dt)
		a.Dir = dirFromVec(mx, my)
		a.Moving = true
		a.SetAnim(AnWalk, HNone)
	} else if a.AnimLock <= 0 {
		a.SetAnim(AnIdle, HNone)
	}
	a.AnimT += dt
	if a.AnimLock > 0 {
		a.AnimLock -= dt
	}
	if in.Pressed(e.AAttack) {
		a.PlayAnim(AnAttack, HFists, 0.3)
		fx, fy := dirVec(a.Dir)
		for _, t := range w.Actors {
			if t != a && t.Map == a.Map && !t.Removed && dist(a.X+fx*16, a.Y+fy*12, t.X, t.Y) < 26 {
				w.Damage(a, t, 8, fx, fy, 120, false)
			}
		}
	}
	if in.Pressed(e.AInteract) {
		a.Say(pickStr(w, "Hello there!", "Fine day.", "Hm.", "Have you heard the news?"), 3)
	}
	if in.Pressed(e.AMenu) {
		in.Consume(e.AMenu)
		w.Possessed = nil
		w.Toast("You return to your own body.", 0xd0a0ff)
	}
}
