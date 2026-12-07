package game

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The magic page (THREADS §68-74): your thread, your power and its three
// moves, your reserve and mastery, what's waking, who could teach you and
// what magic is doing to you now. Reached from the character sheet (M).
// What you don't know about yourself stays hidden: a born life sees only
// what it has found.

type MagicMenu struct {
	sel int
	t   float64
}

func (m *MagicMenu) Name() string { return "magic" }

func (m *MagicMenu) Update(g *Game) bool {
	in := g.In
	a := g.W.Player
	m.t += 1.0 / 60
	if in.Pressed(e.AMenu) || in.Pressed(e.ACancel) || in.Pressed(e.AMap) || in.Pressed(e.ACharacter) {
		in.Consume(e.AMenu)
		in.Consume(e.ACancel)
		in.Consume(e.AMap)
		in.Consume(e.ACharacter)
		return true
	}
	n := 3
	if lawOf(a) != nil {
		n = 6 // and a Law's three abilities below
	}
	if in.Pressed(e.AUp) {
		in.Consume(e.AUp)
		m.sel = (m.sel + n - 1) % n
	}
	if in.Pressed(e.ADown) {
		in.Consume(e.ADown)
		m.sel = (m.sel + 1) % n
	}
	if m.sel >= n {
		m.sel = 0
	}
	_, mv, _ := g.W.hotMoveDef(a, m.sel+1)
	if mv == nil {
		return false
	}
	for i, act := range hotActions {
		if in.Pressed(act) {
			in.Consume(act)
			a.P.Hotbar[i] = moveHot(m.sel + 1)
			g.W.Toast(fmt.Sprintf("%s on the hotbar, slot %d.", mv.Name, (i+1)%10), 0xe0e0e0)
		}
	}
	return false
}

// knownPower: your power, if you know you have one.
func (w *World) knownPower(a *Actor) *PowerDef {
	p := a.P
	if p == nil || p.Gift == giftNone || bornInWorld(a) && !p.MagicKnown || !p.awake() {
		return nil
	}
	return w.powerOf(a)
}

func (m *MagicMenu) Draw(g *Game, fb *Img) {
	w := g.W
	a := w.Player
	p := a.P
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 16, 16, ScreenW-32, ScreenH-32)
	header(fb, 30, 22, "Magic")
	text := func(x, y int, s string, c uint32, wrap int) int {
		for _, l := range e.Wrap(s, wrap) {
			fb.Text(x, y, l, c, 1)
			y += 10
		}
		return y
	}
	// --- left: what's yours
	y := 46
	switch {
	case p.Gift == giftNone && (!bornInWorld(a) || p.Codex["assessed-none"]):
		y = text(32, y, "You have no gift for magic. Most people don't, and live full lives without it.", uiInk, 190)
	case bornInWorld(a) && !p.MagicKnown:
		known := "None that you know of. Only someone who knows the threads could tell you; Mira at the Archive looks, for a few coins."
		if p.Codex["assessed-none"] {
			known = "Mira looked and could find none in you."
		}
		y = text(32, y, known, uiInk, 190)
	default:
		fb.Text(32, y, "Thread: "+AffNames[p.Aff], AffColor[p.Aff]|0xff000000, 1)
		y = text(32, y+12, AffBlurb[p.Aff], uiInk2, 190) + 4
		fb.Text(32, y, "Gift: "+giftNames[min(max(p.Gift, 0), 3)], uiInk, 1)
		y += 14
		bar(fb, 32, y, 180, 7, a.MP, math.Max(1, a.MaxMP), 0x5a7ae0, fmt.Sprintf("Reserve %.0f / %.0f", a.MP, a.MaxMP))
		y += 12
		lvl := masteryLevel(p.Mastery)
		next := map[int]float64{1: 25, 2: 80, 3: 80}[lvl]
		bar(fb, 32, y, 180, 7, math.Min(p.Mastery, next), next, 0x8a6ae0, fmt.Sprintf("Mastery %d  (%.0f/%.0f)", lvl, p.Mastery, next))
		y += 16
		if !p.awake() {
			y = text(32, y, fmt.Sprintf("It's asleep in you. Lessons to wake it: %d of %d (Mira, at the Archive).", p.WakeLessons, lessonsToWake(p.Gift)), uiSel, 190) + 4
		}
		fb.Text(32, y, "Who could teach you", uiSel, 1)
		y += 11
		for _, t := range w.magicTeachers(a) {
			y = text(38, y, t, uiInk, 184)
		}
		y += 4
	}
	fb.Text(32, y, "At work on you now", uiSel, 1)
	y += 11
	if len(a.Fx) == 0 {
		fb.Text(38, y, "Nothing.", uiInk2, 1)
	}
	for _, k := range fxKeys(a) {
		if y > ScreenH-40 {
			break
		}
		fb.Text(38, y, fmt.Sprintf("%s  %.0fs", fxName(k), a.Fx[k].T), fxColour(k), 1)
		y += 10
	}

	// --- right: the power and its three moves
	pw := w.knownPower(a)
	x0 := 240
	if law := lawOf(a); law != nil {
		m.drawLaw(g, fb, law, x0)
	}
	if pw == nil {
		if p.Gift != giftNone && p.MagicKnown && !p.awake() {
			text(x0, 46, "Your gift hasn't woken, so it hasn't taken a shape yet: nobody can say what your own power will be until it does.", uiInk, 360)
		}
		return
	}
	fb.Text(x0, 46, pw.Name, uiSel, 2)
	yy := text(x0, 66, pw.Class+". Used for "+pw.Uses+". Limited by "+pw.Limits+".", uiInk2, 370) + 4
	if lawOf(a) != nil {
		yy = 46 + 22 // compact, with the Law beneath
	}
	keys := []string{g.keyName(e.ACast3), g.keyName(e.ACast), g.keyName(e.ACast2)}
	stage := w.moveStage(a)
	for i := range pw.Moves {
		mv := &pw.Moves[i]
		h := 62
		if lawOf(a) != nil {
			h = 40
		}
		bg := uiParch2
		if i == m.sel {
			bg = uiGold
		}
		fb.FillRect(x0, yy, 370, h, bg)
		fb.DrawScaled(moveIcon(pw, i), x0+4, yy+4, 2)
		fb.Text(x0+42, yy+3, fmt.Sprintf("%s  ·  Move %s  ·  key %s", mv.Name, []string{"I", "II", "III"}[i], keys[i]), uiSel, 1)
		ly := yy + 14
		for _, l := range e.Wrap(mv.Desc, 320) {
			if ly > yy+h-20 {
				break
			}
			fb.Text(x0+42, ly, l, uiInk, 1)
			ly += 10
		}
		need := "Ready"
		col := e.Hex(0x9ad07a)
		switch {
		case i >= stage:
			need, col = "Locked: needs mastery level 2", e.Hex(0xc08070)
		case a.Cb.MoveCD[i] > 0:
			need, col = fmt.Sprintf("Recovering, %.1fs", a.Cb.MoveCD[i]), uiInk2
		case a.MP < mv.Cost:
			need, col = "Not enough in your reserve", e.Hex(0xc0a070)
		}
		fb.Text(x0+42, yy+h-11, fmt.Sprintf("Cost %.0f  ·  recovery %.1fs  ·  %s", mv.Cost, mv.CD, need), col, 1)
		yy += h + 4
	}
	fb.Text(x0, ScreenH-36, "Up/Down: choose a move  ·  1-0: put it on the hotbar  ·  Esc: back", uiInk2, 1)
}

// keyName: what an action is bound to, for reading.
func (g *Game) keyName(act e.Action) string {
	if g.Set != nil && len(g.Set.Bind[act]) > 0 {
		return KeyName(g.Set.Bind[act][0])
	}
	return "?"
}

// magicTeachers: who in the valley could teach you, as far as you know.
func (w *World) magicTeachers(a *Actor) []string {
	var out []string
	for _, t := range w.Actors {
		if t.NPC == nil || t.NPC.Dead || t.Removed || !t.NPC.Magic.Awake {
			continue
		}
		pw := powerByID[t.NPC.Magic.Power]
		if pw == nil {
			continue
		}
		if t.Name == "Mira Venn" {
			out = append(out, "Mira Venn, at the Archive: lessons in the threads, and she can look for what's in you.")
			continue
		}
		if r := t.NPC.Rel[a.ID]; r != nil && r.Fam >= 30 && t.NPC.Magic.Affinity == int(a.P.Aff) {
			out = append(out, fmt.Sprintf("%s, who has the %s too.", t.Name, AffNames[a.P.Aff]))
		}
	}
	if len(out) == 0 {
		out = append(out, "Nobody you know of.")
	}
	return out
}

// fxColour: helpful magic in one colour, harmful in another.
func fxColour(k string) uint32 {
	if fxHarmful(k) {
		return e.Hex(0xe08a7a)
	}
	return e.Hex(0x9ad0e0)
}

// ---------------------------------------------------------------------------
// Moves on the hotbar: a slot can hold a move of your power, not an item.

// moveHot: the hotbar entry for move k (1-3).
func moveHot(k int) ItemID { return ItemID(-k) }

// hotMove: which move a hotbar entry is (0 if it's an item): 1-3 your
// power's, 4-6 a Law's abilities.
func hotMove(id ItemID) int {
	if id <= -1 && id >= -6 {
		return int(-id)
	}
	return 0
}

// hotMoveDef: the power (or Law) and move a hotbar entry stands for.
func (w *World) hotMoveDef(a *Actor, k int) (*PowerDef, *MoveDef, float64) {
	if k >= 4 {
		if law := lawOf(a); law != nil {
			return law, &law.Moves[k-4], a.Cb.LawCD[k-4]
		}
		return nil, nil, 0
	}
	if pw := w.knownPower(a); pw != nil {
		return pw, &pw.Moves[k-1], a.Cb.MoveCD[k-1]
	}
	return nil, nil, 0
}

// castMoveAimed: a move cast as the keys and hotbar cast it, aimed by the
// mouse or the way you face.
func (g *Game) castMoveAimed(k int) {
	w := g.W
	a := w.Player
	in := g.In
	ax, ay := a.AimX, a.AimY
	if in.UsingMouse {
		wx, wy := g.screenToWorld(in.MouseX, in.MouseY)
		ax, ay = wx-a.X, wy+8-a.Y
		if math.Hypot(ax, ay) < 8*TS {
			a.castAt = &[2]float64{wx, wy + 8}
		}
	}
	var msg string
	if k >= 4 {
		msg = w.CastLaw(a, k-3, ax, ay) // a Legendary Law's ability
	} else {
		msg = w.CastMove(a, k, ax, ay)
	}
	if msg != "" {
		w.Toast(msg, 0xb0c0ff)
	}
	a.castAt = nil
}

// ---------------------------------------------------------------------------
// Move icons: each of the 207 its own small picture. The shape says what
// the move does (a flame, a crystal, a bolt, a ward, an eye, a leaf...),
// the colour its thread, the pips how far into the power it is, and a mark
// of the power's own.

var moveIcons = map[[2]int]*Img{}

var iconGlyphs = map[string][]string{
	"flame":     {"....#....", "...##....", "...###...", "..####...", "..#####..", ".###.###.", ".##...##.", ".##...##.", "..#####..", "...###..."},
	"crystal":   {"....#....", "...###...", "..#.#.#..", ".#..#..#.", "####.####", ".#..#..#.", "..#.#.#..", "...###...", "....#....", "........."},
	"bolt":      {".....##..", "....##...", "...##....", "..#####..", "....##...", "...##....", "..##.....", ".##......", ".#.......", "........."},
	"cloud":     {"...###...", "..#####..", ".#######.", "#########", ".#######.", "..#.#.#..", ".#.#.#...", "..#.#.#..", "........."},
	"ring":      {"..#####..", ".#.....#.", "#..###..#", "#.#...#.#", "#.#...#.#", "#.#...#.#", "#..###..#", ".#.....#.", "..#####.."},
	"burst":     {"#...#...#", ".#..#..#.", "..#.#.#..", "...###...", "#########", "...###...", "..#.#.#..", ".#..#..#.", "#...#...#"},
	"beam":      {"........#", ".......##", "......##.", ".....##..", "....##...", "...##....", "..##.....", ".##......", "##......."},
	"cone":      {"#........", "###......", "#####....", "#######..", "#########", "#######..", "#####....", "###......", "#........"},
	"swirl":     {"..####...", ".#....#..", "#..##..#.", "#.#..#.#.", "#.#.##.#.", "#..#...#.", ".#....#..", "..####...", "........."},
	"shield":    {"#########", "#.......#", "#..###..#", "#..###..#", "#.......#", ".#.....#.", "..#...#..", "...#.#...", "....#...."},
	"fist":      {"....#....", "...###...", "...###...", "...###...", "...###...", ".#######.", "....#....", "...###...", "....#...."},
	"heart":     {".##...##.", "####.####", "#########", "#########", ".#######.", "..#####..", "...###...", "....#....", "........."},
	"arrows":    {"....#....", "...###...", "..#####..", "....#....", "....#....", "....#....", "..#####..", "...###...", "....#...."},
	"plus":      {"...###...", "...#.#...", "...#.#...", "####.####", "#.......#", "####.####", "...#.#...", "...#.#...", "...###..."},
	"star":      {"....#....", "....#....", "...###...", "#########", ".#######.", "..#####..", ".###.###.", ".##...##.", "#.......#"},
	"ripple":    {"#.......#", ".#.###.#.", "..#...#..", ".#..#..#.", ".#.###.#.", ".#..#..#.", "..#...#..", ".#.###.#.", "#.......#"},
	"eye":       {".........", "...###...", ".##...##.", "#..###..#", "#.#####.#", "#..###..#", ".##...##.", "...###...", "........."},
	"drop":      {"....#....", "....#....", "...###...", "..#####..", ".###.###.", ".##.#.##.", ".#######.", "..#####..", "...###..."},
	"note":      {"...#####.", "...#...#.", "...#...#.", "...#...#.", "...#...#.", ".###.###.", "####.####", ".##...##.", "........."},
	"sun":       {"#...#...#", ".#.....#.", "...###...", "..#####..", "#.#####.#", "..#####..", "...###...", ".#.....#.", "#...#...#"},
	"paw":       {".#.....#.", "##.#.#.##", ".#.#.#.#.", "...#.#...", "..#####..", ".#######.", ".#######.", "..#####..", "........."},
	"leaf":      {"......###", "....#####", "...###..#", "..###..##", ".###..###", ".#..####.", "#.#####..", "#........", "#........"},
	"rock":      {".........", "...###...", "..#####..", ".###.###.", "####.####", "#########", "#########", ".#######.", "........."},
	"null":      {"..#####..", ".#.....#.", "#.....#.#", "#....#..#", "#...#...#", "#..#....#", "#.#.....#", ".#.....#.", "..#####.."},
	"gem":       {"..#####..", ".#.#.#.#.", "#########", ".#.....#.", "..#...#..", "...#.#...", "....#....", ".........", "........."},
	"hourglass": {"#########", ".#.....#.", "..#...#..", "...#.#...", "....#....", "...#.#...", "..#.#.#..", ".#.###.#.", "#########"},
	"rise":      {"....#....", "...#.#...", "..#.#.#..", "...###...", "....#....", "..#####..", ".#.....#.", "#.......#", "#########"},
	"dots":      {"#...#...#", ".........", "..#...#..", ".........", "#...#...#", ".........", "..#...#..", ".........", "#...#...#"},
	"hand":      {"..#.#.#..", "..#.#.#..", ".##.#.#..", ".#######.", ".#######.", ".######..", "..#####..", "...###...", "........."},
	"slash":     {"#........", ".#.......", "..#..#...", "...#..#..", "....#..#.", ".....#..#", "......#..", ".......#.", "........#"},
	"mask":      {".........", "..#...#..", ".#######.", "##..#..##", "##..#..##", ".#######.", "..#...#..", ".........", "........."},
	"curse":     {"#########", ".#######.", "..#####..", "...###...", "....#....", "..#...#..", "..#...#..", ".........", "..#...#.."},
	"seal":      {"..#####..", ".#.....#.", "#..#.#..#", "#...#...#", "#..###..#", "#...#...#", "#..#.#..#", ".#.....#.", "..#####.."},
	"gavel":     {"..###....", "..###....", "..###....", "...#.....", "....#....", ".....#...", "......#..", "#########", "#########"},
	"chain":     {".###.....", "#...#....", "#..###...", ".###..#..", "...#...#.", "....###.#", ".....#..#", "......###", "........."},
}

// kitGlyph: which picture a move's effect gets.
func kitGlyph(mv *MoveDef, aff Affinity) string {
	switch mv.Kit {
	case "ignite":
		return "flame"
	case "freeze":
		return "crystal"
	case "bolt", "fan":
		switch {
		case mv.has("ignite") || mv.St == "burn" || aff == AffEmber:
			return "flame"
		case aff == AffFrost:
			return "crystal"
		case aff == AffSpark:
			return "bolt"
		}
		return "beam"
	case "storm":
		return "bolt"
	case "weather":
		return "cloud"
	case "nova", "orbit":
		return "ring"
	case "blast", "cloud":
		if aff == AffSpark {
			return "bolt"
		}
		return "burst"
	case "beam":
		return "beam"
	case "cone":
		return "cone"
	case "pull", "push", "air":
		return "swirl"
	case "buff", "allybuff", "absorb":
		switch mv.St {
		case "aegis_all", "aegis_magic", "aegis_phys", "skin", "reflect", "spiral", "counter":
			return "shield"
		case "crisis", "crisis2", "crisis3", "undying":
			return "heart"
		case "might", "edge", "combo", "burst":
			return "fist"
		case "haste", "quick", "featherstep", "skywalk":
			return "arrows"
		case "invis", "fade", "disguise":
			return "mask"
		case "truth", "truth2", "antivenom":
			return "eye"
		case "breath", "gills", "waterform":
			return "drop"
		case "sunshine", "highnoon":
			return "sun"
		case "absorb":
			return "null"
		}
		return "star"
	case "heal", "regen":
		return "plus"
	case "blink", "dash", "leap", "passage":
		return "ripple"
	case "debuff":
		switch mv.St {
		case "root", "slow", "heavy":
			return "chain"
		case "silence":
			return "null"
		}
		return "curse"
	case "drain":
		return "drop"
	case "mark":
		return "ring"
	case "mind", "assess":
		return "eye"
	case "sound":
		return "note"
	case "light":
		return "sun"
	case "command", "transform":
		return "paw"
	case "swarm", "detect":
		return "dots"
	case "grow":
		return "leaf"
	case "dig":
		return "rock"
	case "water":
		return "drop"
	case "null":
		return "null"
	case "enchant":
		return "gem"
	case "extend":
		return "hourglass"
	case "awaken":
		return "rise"
	case "snatch":
		return "hand"
	case "flurry", "touch":
		return "slash"
	case "legacy", "legacy2":
		switch aff {
		case AffEmber:
			return "flame"
		case AffFrost:
			return "crystal"
		case AffGale:
			return "swirl"
		case AffStone:
			return "rock"
		case AffSpark:
			return "bolt"
		}
		if mv.Kit == "legacy2" {
			return "star"
		}
		return "sun"
	}
	return "star"
}

// moveIcon: a move's 16x16 icon.
func moveIcon(pw *PowerDef, i int) *Img {
	key := [2]int{pw.ID, i}
	if pw.Tier < 0 {
		key[0] += 10000 // a Law, not a power
	}
	if im := moveIcons[key]; im != nil {
		return im
	}
	mv := &pw.Moves[i]
	aff := pw.Aff[0]
	col := AffColor[aff]
	if pw.Tier < 0 {
		col = 0xf2c45a // a Law's seal is gold
	}
	h := fnv.New32a()
	h.Write([]byte(pw.Name + mv.Name))
	hv := h.Sum32()
	im := e.NewImage(16, 16)
	// a dark tile with the thread's colour in its border; a second thread
	// shows as a corner
	im.FillRect(0, 0, 16, 16, e.Hex(0x161a24))
	im.RectLine(0, 0, 16, 16, e.WithAlpha(col, 200))
	if len(pw.Aff) > 1 {
		c2 := e.Hex(AffColor[pw.Aff[1]])
		im.Set(1, 1, c2)
		im.Set(2, 1, c2)
		im.Set(1, 2, c2)
	}
	// the move's own mark: a faint pattern behind the picture, and a
	// stitched inner edge read from its name, so no two moves look alike
	mark := e.WithAlpha(col, 40)
	for y := 1; y < 15; y++ {
		for x := 1; x < 15; x++ {
			if (uint32(x*7+y*13)+hv)%uint32(5+hv%4) == 0 {
				im.Blend(x, y, mark)
			}
		}
	}
	stitch := e.WithAlpha(col, 110)
	for b := 0; b < 32; b++ {
		if hv>>uint(b)&1 == 0 {
			continue
		}
		switch q := b / 8; q {
		case 0:
			im.Set(2+b%8+(b%8)/2, 1, stitch)
		case 1:
			im.Set(14, 2+b%8+(b%8)/2, stitch)
		case 2:
			im.Set(2+b%8+(b%8)/2, 14, stitch)
		default:
			im.Set(1, 2+b%8+(b%8)/2, stitch)
		}
	}
	g := iconGlyphs[kitGlyph(mv, aff)]
	if pw.Tier < 0 {
		g = iconGlyphs[[]string{"seal", "gavel", "ring"}[i]]
	}
	if g == nil {
		g = iconGlyphs["star"]
	}
	fill := e.Hex(col)
	light := e.Hex(blendCol(col, 0xffffff, 0.45))
	for y, row := range g {
		for x, c := range row {
			if c == '#' {
				px, py := 3+x, 2+y
				if y < 3 {
					im.Set(px, py, light)
				} else {
					im.Set(px, py, fill)
				}
			}
		}
	}
	// which of the three it is: the second sparkles, the mastery is
	// haloed and framed in gold; pips count them too
	switch i {
	case 1:
		for _, p := range [][2]int{{2, 3}, {13, 3}, {2, 12}} {
			im.Set(p[0], p[1], light)
		}
	case 2:
		halo := e.WithAlpha(blendCol(col, 0xffffff, 0.6), 90)
		for y, row := range g {
			for x, c := range row {
				if c != '#' {
					continue
				}
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := x+d[0], y+d[1]
					if ny < 0 || ny >= len(g) || nx < 0 || nx >= len(g[ny]) || g[ny][nx] != '#' {
						im.Blend(3+nx, 2+ny, halo)
					}
				}
			}
		}
		im.RectLine(0, 0, 16, 16, e.Hex(0xf2c45a))
	}
	for k := 0; k <= i; k++ {
		im.Set(13-k*2, 13, e.Hex(0xf2c45a))
	}
	moveIcons[key] = im
	return im
}

// blendCol: two colours mixed.
func blendCol(a, b uint32, t float64) uint32 {
	mix := func(sh uint) uint32 {
		x, y := float64(a>>sh&255), float64(b>>sh&255)
		return uint32(x+(y-x)*t) << sh
	}
	return mix(16) | mix(8) | mix(0)
}

// iconDistinct: how many moves share their exact picture with another
// (for the catalogue's own check).
func iconsShared() int {
	seen := map[string]int{}
	for _, pw := range Powers {
		for i := range pw.Moves {
			im := moveIcon(pw, i)
			var b strings.Builder
			for _, px := range im.Pix {
				fmt.Fprintf(&b, "%x,", px)
			}
			seen[b.String()]++
		}
	}
	n := 0
	for _, c := range seen {
		if c > 1 {
			n += c
		}
	}
	return n
}

// drawLaw: a held Law's three abilities, under your power's moves (or
// alone, if you have no power).
func (m *MagicMenu) drawLaw(g *Game, fb *Img, law *PowerDef, x0 int) {
	w := g.W
	a := w.Player
	y := 46 + 22 + 3*44 + 6
	if w.knownPower(a) == nil {
		y = 46
	}
	fb.Text(x0, y, law.Name+": a Legendary Law, by the keeper's hand", e.Hex(0xf2c45a), 1)
	y += 12
	for i := range law.Moves {
		mv := &law.Moves[i]
		bg := uiParch2
		if m.sel == 3+i {
			bg = uiGold
		}
		fb.FillRect(x0, y, 370, 30, bg)
		fb.Draw(moveIcon(law, i), x0+4, y+7)
		fb.Text(x0+24, y+3, fmt.Sprintf("%s  ·  cost %.0f  ·  hotbar only", mv.Name, mv.Cost), uiSel, 1)
		desc := mv.Desc
		if len(e.Wrap(desc, 340)) > 1 {
			desc = e.Wrap(desc, 340)[0] + "..."
		}
		fb.Text(x0+24, y+15, desc, uiInk, 1)
		y += 32
	}
}
