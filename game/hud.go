package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

var dayAbbr = []string{"Mnd", "Tid", "Wyn", "Thn", "Fir", "Str", "Rst"}

func bar(fb *Img, x, y, w, h int, v, mx float64, col uint32, label string) {
	fb.FillRect(x-1, y-1, w+2, h+2, e.Hex(0x140e14))
	fb.FillRect(x, y, w, h, e.Hex(0x3a2e36))
	f := int(float64(w) * e.Clamp(v/math.Max(mx, 1), 0, 1))
	fb.FillRect(x, y, f, h, e.Hex(col))
	fb.FillRect(x, y, f, 1, e.Lighten(e.Hex(col), 0.35))
	if label != "" {
		fb.TextShadow(x+3, y+h/2-3, label, cWhite, e.Hex(0x140e14), 1)
	}
}

// needIcon draws a tiny 7x7 symbol for a stat.
func needIcon(fb *Img, x, y int, kind int) {
	switch kind {
	case 0: // heart
		c := e.Hex(0xe84a4a)
		fb.FillRect(x+1, y+1, 2, 2, c)
		fb.FillRect(x+4, y+1, 2, 2, c)
		fb.FillRect(x, y+2, 7, 2, c)
		fb.FillRect(x+1, y+4, 5, 1, c)
		fb.FillRect(x+2, y+5, 3, 1, c)
		fb.Set(x+3, y+6, c)
		fb.Set(x+1, y+2, e.Hex(0xffb0b0))
	case 1: // stamina bolt
		c := e.Hex(0x7ad04a)
		fb.Line(x+4, y, x+1, y+3, c)
		fb.Line(x+1, y+3, x+5, y+3, c)
		fb.Line(x+5, y+3, x+2, y+6, c)
	case 2: // mana star
		c := e.Hex(0x5a9aff)
		fb.VLine(x+3, y, y+6, c)
		fb.HLine(x, x+6, y+3, c)
		fb.FillRect(x+2, y+2, 3, 3, c)
	case 3: // hunger: drumstick
		fb.FillEllipse(x+2, y, 5, 5, e.Hex(0xc87a3a))
		fb.Line(x+2, y+4, x, y+6, e.Hex(0xf0e8d8))
	case 4: // thirst: drop
		c := e.Hex(0x6ac0f0)
		fb.Set(x+3, y, c)
		fb.FillRect(x+2, y+1, 3, 2, c)
		fb.FillRect(x+1, y+3, 5, 3, c)
		fb.Set(x+2, y+3, e.Hex(0xe0f8ff))
	case 5: // energy: moon
		fb.FillCircle(x+3, y+3, 3, e.Hex(0xf0e090))
		fb.FillCircle(x+5, y+2, 2, 0)
	case 6: // hygiene: bubbles
		fb.FillCircle(x+2, y+4, 2, e.Hex(0xc0e8ff))
		fb.FillCircle(x+5, y+2, 1, e.Hex(0xc0e8ff))
	}
}

// coin draws the gold coin icon.
func coin(fb *Img, x, y int) {
	fb.FillCircle(x+4, y+4, 4, e.Hex(0x8a6a10))
	fb.FillCircle(x+4, y+4, 3, e.Hex(0xf0c830))
	fb.FillRect(x+3, y+2, 1, 4, e.Hex(0xc89a18))
	fb.Set(x+2, y+2, e.Hex(0xfff0a0))
}

func miniBar(fb *Img, x, y, w int, v float64, col uint32) {
	fb.FillRect(x-1, y-1, w+2, 5, e.Hex(0x140e14))
	fb.FillRect(x, y, w, 3, e.Hex(0x3a2e36))
	f := int(float64(w) * e.Clamp(v/100, 0, 1))
	c := e.Hex(col)
	if v < 20 {
		c = e.Hex(0xe04040)
	}
	fb.FillRect(x, y, f, 3, c)
	fb.FillRect(x, y, f, 1, e.Lighten(c, 0.35))
}

// drawCaptions shows recent sound captions above the hotbar.
func (g *Game) drawCaptions(fb *Img) {
	w := g.W
	k := tsc()
	y := ScreenH - 62 - len(w.Captions)*11*k
	for _, c := range w.Captions {
		t := "[" + c.Text + "]"
		tw := e.TextWidth(t) * k
		fb.BlendRect(8, y-2, tw+8, 11*k, 0xa0000000)
		fb.Text(12, y, t, cWhite, k)
		y += 11 * k
	}
}

func (g *Game) drawHUD(fb *Img) {
	w := g.W
	p := w.Player
	pd := p.P
	if w.infantPlayer() {
		g.drawInfantHUD(fb) // a baby's own (infant_play.go)
		g.drawClockPanel(fb)
		return
	}
	g.drawFollowArrow(fb)
	g.drawRace(fb)
	// ---- vitals panel (top left): portrait, name, the three bars,
	// survival needs, gold and valor
	darkPanel(fb, 4, 4, 184, 66)
	g.drawHUDPortrait(fb, 8, 8)
	fb.TextShadow(46, 8, firstName(p.Name), hudInk, hudDark, 1)
	hp := w.hudPieces(p) // a child's HUD comes piece by piece (BIRTH §160)
	needIcon(fb, 46, 18, 0)
	bar(fb, 56, 18, 126, 6, p.HP, p.MaxHP, 0xd84848, fmt.Sprintf("%d/%d", int(p.HP), int(p.MaxHP)))
	if hp.mana {
		needIcon(fb, 46, 27, 2)
		bar(fb, 56, 28, 126, 3, p.MP, p.MaxMP, 0x4a7ae0, "")
	}
	needIcon(fb, 46, 33, 1)
	bar(fb, 56, 34, 126, 3, p.St, p.MaxSt, 0x6ac04a, "")
	if w.Survival > 0 && !w.Admin.On(CheatNoNeeds) {
		n := pd.Needs
		for i, v := range []float64{n.Hunger, n.Thirst, n.Energy, n.Hygiene} {
			x := 46 + i*35
			needIcon(fb, x, 41, 3+i)
			if g.Set.ColorBlind && v < 20 {
				fb.TextShadow(x+28, 38, "!", cWhite, e.Hex(0x140e14), 1)
			}
			miniBar(fb, x+9, 43, 23, v, []uint32{0xe8a040, 0x60b8f0, 0xe8d870, 0xa0d8f0}[i])
		}
	}
	fb.FillRect(8, 51, 176, 1, e.WithAlpha(0xb8964e, 90))
	if hp.gold {
		coin(fb, 9, 55)
		gold := itoa(p.Coins)
		if w.Admin.On(CheatInfGold) {
			gold = "infinite"
		}
		fb.TextShadow(20, 56, gold+" gold", e.Hex(0xf8d860), e.Hex(0x140e14), 1)
	}
	if hp.valor {
		v := w.ValorOf(p)
		fb.TextShadow(100, 56, fmt.Sprintf("%c Valor %.0f", e.GlyphStar, v), e.Hex(0xffe070), e.Hex(0x140e14), 1)
	}
	y := 74
	// status effects
	var st []string
	if pd.Suppress {
		st = append(st, "suppressed")
	}
	if pd.Injury.Bleed > 0 {
		st = append(st, "bleeding")
	}
	if pd.Injury.Leg > 0 {
		st = append(st, "injured leg")
	}
	if pd.Injury.Head > 0 {
		st = append(st, "head wound")
	}
	if pd.Needs.Energy < 20 && w.Survival > 0 {
		st = append(st, "exhausted")
	}
	if pd.Injury.Arm > 0 {
		st = append(st, "hurt arm")
	}
	if pd.Injury.Burn > 0 {
		st = append(st, "burns")
	}
	if (pd.Injury.LostArmL || pd.Injury.LostArmR) && !pd.Prosthetic {
		st = append(st, "one arm")
	}
	if c := pd.coldStatus(); c != "" && w.Survival > 0 {
		st = append(st, c)
	}
	if c := pd.heatStatus(); c != "" && w.Survival > 0 {
		st = append(st, c)
	}
	if pd.Sick != nil {
		st = append(st, "ill: "+pd.Sick.Name())
	}
	if d := pd.drinkStatus(); d != "" {
		st = append(st, d)
	}
	if r := pd.bodyStatus(); r != "" && w.Survival > 0 {
		st = append(st, r)
	}
	if p.Hauling != nil || p.CarryingActor != nil {
		st = append(st, "carrying")
	}
	if pd.bloodied() {
		st = append(st, "bloodied")
	}
	if k := w.meal(p); k != mealNone {
		st = append(st, "well fed: "+mealNames[k])
	}
	for _, k := range fxKeys(p) {
		st = append(st, fmt.Sprintf("%s %ds", strings.ToLower(fxName(k)), int(math.Ceil(p.Fx[k].T)))) // magic at work on you (threads.go)
	}
	if pd.SpentT > 0 {
		st = append(st, "spent")
	}
	if w.Admin != nil && w.Admin.Unlocked {
		for c := Cheat(0); c < NumCheats; c++ {
			if w.Admin.Cheats[c] {
				st = append(st, CheatNames[c])
			}
		}
	}
	if len(st) > 0 {
		s := strings.Join(st, " · ")
		tw := e.TextWidth(s) + 8
		darkPanel(fb, 4, y, tw, 12)
		fb.Text(8, y+2, s, e.Hex(0xffc0a0), 1)
		y += 14
	}
	// notoriety
	if s := w.Crime.Stars(); s > 0 || w.Crime.Level > 0.05 {
		darkPanel(fb, 4, y, 90, 14)
		for i := 0; i < 5; i++ {
			col := e.Hex(0x4a3a3a)
			if i < s {
				col = e.Hex(0xff4040)
				if w.Crime.Pursuing && int(g.Time*4)%2 == 0 {
					col = e.Hex(0xffa040)
				}
			}
			fb.Text(10+i*9, y+4, string(e.GlyphStar), col, 1)
		}
		fb.Text(56, y+4, "wanted", e.Hex(0xffa0a0), 1)
	}
	mx, my, mw, mh := g.drawClockPanel(fb)
	// quest tracker (only quests you've accepted; the world doesn't revolve around you)
	if q := w.quest("main"); q != nil && q.State == QActive && hp.quests {
		tx := mx - 4
		ty := my + mh + 40
		lines := e.Wrap(q.Title, 104)
		hint := e.Wrap(q.Hint, 104)
		h := 6 + 10*(len(lines)+len(hint))
		darkPanel(fb, tx, ty, mw+8, h)
		for i, l := range lines {
			fb.Text(tx+4, ty+3+i*10, l, e.Hex(0xffd060), 1)
		}
		for i, l := range hint {
			fb.Text(tx+4, ty+3+(len(lines)+i)*10, l, e.Hex(0xc8c0b0), 1)
		}
		cnt := 0
		for _, sq := range w.Quests {
			if !sq.Main && sq.State == QActive {
				cnt++
			}
		}
		if cnt > 0 {
			fb.TextShadow(tx+4, ty+h+2, fmt.Sprintf("+%d request(s)", cnt), e.Hex(0xa0e090), e.Hex(0x140e14), 1)
		}
	}
	// ---- the hotbar: ten numbered slots set in a wooden bar (SDV §78), the
	// selected one raised and ringed in gold
	const sw, gap = 24, 2
	hx := ScreenW/2 - (10*(sw+gap)+2*28+8)/2
	hy := ScreenH - 30
	hotbarWood(fb, hx-4, hy-4, 10*(sw+gap)+6, sw+8)
	for i := 0; i < 10; i++ {
		x := hx + i*(sw+gap)
		yy := hy
		sel := i == pd.HotSel
		if sel {
			yy -= 3
		}
		hotSlot(fb, x, yy, sw, sel)
		id := pd.Hotbar[i]
		if k := hotMove(id); k > 0 {
			if pw, mv, cd := g.W.hotMoveDef(p, k); pw != nil {
				fb.Draw(moveIcon(pw, mv.Index), x+4, yy+4)
				if cd > 0 || p.MP < mv.Cost || k <= 3 && k > g.W.moveStage(p) {
					fb.BlendRect(x+4, yy+4, 16, 16, 0xa0101018) // not ready
				}
			}
		} else if id != INone && id > 0 && Items[id] != nil && p.Inv.Count(id) > 0 {
			fb.Draw(Items[id].Icon, x+4, yy+4)
			if c := p.Inv.Count(id); c > 1 {
				fb.TextShadow(x+sw-1-e.TextWidth(itoa(c)), yy+15, itoa(c), cWhite, e.Hex(0x3a1e0e), 1)
			}
			if id == pd.Weapon || (Items[id].Slot != SlotNone && pd.Equip[Items[id].Slot] == id) {
				fb.FillRect(x+2, yy+sw-3, sw-4, 1, e.Hex(0x80e0ff))
			}
			if wr := pd.wearOf(id); wr > 0 && Items[id].Weapon != nil {
				drawCondition(fb, x+3, yy+sw-6, sw-6, wr) // a tool's wear (wear.go)
			}
		}
		k := itoa((i + 1) % 10)
		fb.Text(x+2, yy+1, k, e.Hex(0x8a6040), 1)
	}
	g.drawBuildButton(fb)
	// tooltip for the selected slot
	if k := hotMove(pd.Hotbar[pd.HotSel]); k > 0 {
		if pw, mv, _ := g.W.hotMoveDef(p, k); pw != nil {
			s := fmt.Sprintf("%s · cost %.0f · %s or %s to cast", mv.Name, mv.Cost, keyOf(e.AUse), keyOf(hotActions[pd.HotSel]))
			fb.TextShadow(ScreenW/2-e.TextWidth(s)/2, hy-14, s, e.Hex(0xf0e8d0), e.Hex(0x140e14), 1)
		}
	} else if id := pd.Hotbar[pd.HotSel]; id > 0 && Items[id] != nil && p.Inv.Count(id) > 0 {
		it := Items[id]
		s := it.Name
		if pd.Treasured[id] != "" {
			s += " · a keepsake" // (keepsakes.go)
		}
		switch {
		case it.Weapon != nil:
			s += fmt.Sprintf(" · %s · dmg %.0f", it.Weapon.Style, it.Weapon.Dmg)
			if wr := pd.wearOf(id); wr > 0 {
				s += " · " + conditionWord(wr)
			}
		case it.Slot != SlotNone:
			s += fmt.Sprintf(" · %s · armour %.0f · press %s to wear", SlotNames[it.Slot], it.Armour, keyOf(hotActions[pd.HotSel]))
		case it.Food > 0 || it.Drink > 0 || it.Heal > 0:
			s += " · " + keyOf(e.AUse) + " or " + keyOf(hotActions[pd.HotSel]) + " to use"
		}
		tw := e.TextWidth(s)
		fb.TextShadow(ScreenW/2-tw/2, hy-14, s, e.Hex(0xf0e8d0), e.Hex(0x140e14), 1)
	}
	for i, sec := range []bool{false, true} {
		x := hx + 10*(sw+gap) + 6 + i*28
		hotbarWood(fb, x-2, hy-2, 28, 28)
		fb.BlendRect(x, hy, 24, 24, 0xe0301a10)
		col := e.Hex(AffColor[pd.Aff])
		locked := sec && masteryLevel(pd.Mastery) < 2
		if locked {
			col = e.Hex(0x4a4450)
		}
		fb.RectLine(x, hy, 24, 24, col)
		fb.FillCircle(x+12, hy+12, 6, e.Mix(col, cWhite, 0.2))
		fb.FillCircle(x+12, hy+12, 3, cWhite)
		cd := p.Cb.CD
		if sec {
			cd = p.Cb.CD2
		}
		if cd > 0 {
			fb.BlendRect(x+1, hy+1, 22, int(22*math.Min(1, cd/2)), 0xa0000000)
		}
		k := "Q"
		if sec {
			k = "F"
		}
		fb.Text(x+2, hy+2, k, e.Hex(0xe0e0e0), 1)
		if locked {
			fb.Text(x+9, hy+14, "-", e.Hex(0xa0a0a0), 1)
		}
	}
	hy -= 14
	if g.gripHint != "" && !g.UI.Modal() {
		tw := e.TextWidth(g.gripHint) + 10
		x := ScreenW/2 - tw/2
		darkPanel(fb, x, hy-46, tw, 14)
		fb.Text(x+5, hy-43, g.gripHint, e.Hex(0xc0e8ff), 1)
	}
	// interaction prompt
	if g.interact != nil && !g.UI.Modal() {
		s := "[" + keyOf(e.AInteract) + "] " + g.interact.Label
		tw := e.TextWidth(s) + 10
		x := ScreenW/2 - tw/2
		darkPanel(fb, x, hy-30, tw, 14)
		fb.Text(x+5, hy-27, s, e.Hex(0xfff0c0), 1)
	}
	// when you've stood a moment with nothing in front of you, what your
	// keys do here and now, as far as your age allows (FIXES §45)
	if g.interact == nil && g.gripHint == "" && !g.UI.Modal() && g.idleT > 2.5 {
		s := g.contextHint()
		fb.TextShadow(ScreenW/2-e.TextWidth(s)/2, hy-27, s, e.WithAlpha(0xd8d0c0, uint8(min(200, (g.idleT-2.5)*200))), uiDark, 1)
	}
	// boss bar
	for _, a := range w.Actors {
		if a.Mon != nil && a.Mon.Boss && !a.Removed && a.Map == p.Map && dist(a.X, a.Y, p.X, p.Y) < 14*TS {
			bw := 300
			darkPanel(fb, ScreenW/2-bw/2-4, 40, bw+8, 22)
			fb.TextCentered(ScreenW/2, 43, a.Name, e.Hex(0xe0a0ff), 1)
			bar(fb, ScreenW/2-bw/2, 53, bw, 6, a.HP, a.MaxHP, 0xa040e0, "")
		}
	}
	// toasts
	tk := tsc()
	for i, t := range w.Messages {
		a := uint8(e.Clamp(t.T*255, 0, 255))
		y := 70 + i*14*tk
		k := tk
		if e.TextWidth(t.Text)*k > ScreenW-250 {
			k = 1 // a very long notice stays on one line
		}
		tw := e.TextWidth(t.Text)*k + 12
		fb.BlendRect(ScreenW/2-tw/2, y-2, tw, 11*k+2, e.WithAlpha(0x140e18, uint8(float64(a)*0.75)))
		fb.TextCentered(ScreenW/2, y, t.Text, e.WithAlpha(t.Col, a), k)
	}
	if g.Set.ShowFPS {
		txt := fmt.Sprintf("%.0f fps", g.FPS)
		if mean, sd, worst, n := g.FrameStats(); n > 30 {
			// the spread of frame times shows judder an average hides
			txt = fmt.Sprintf("%.0f fps  %.1f ms ±%.1f  worst %.1f", g.FPS, mean, sd, worst)
		}
		fb.TextShadow(ScreenW-4-e.TextWidth(txt), ScreenH-10, txt, cWhite, uiDark, 1)
	}
	if g.tutorial > 0 && w.Day() == 1 && w.Hour() < 8 {
		fb.TextShadow(8, ScreenH-12, "Tip: find Marta downstairs, then the Warden Post east of the square. U = journal, M = map.", e.Hex(0xe0d0a0), uiDark, 1)
	}
}

// drawClockPanel: the clock, the date, the weather and the minimap (top
// right), for everyone, a baby too.
// hudParts: which of the grown-up HUD's pieces someone has.
type hudParts struct{ gold, valor, mana, quests bool }

// hudPieces: a child's HUD gains the grown-up pieces as they come to use
// them (BIRTH §160): their coins once they're old enough to buy anything
// (six), the quests they've taken on at eight, their valor at twelve, the
// mana bar once a gift's been found in them; a grown life has it all.
func (w *World) hudPieces(p *Actor) hudParts {
	if p == nil || p.P == nil || !bornInWorld(p) || !w.isMinor(p) {
		return hudParts{true, true, true, true}
	}
	age := w.ageYears(p) / growScale(p)
	return hudParts{gold: age >= 6, valor: age >= 12, mana: p.P.MagicKnown, quests: age >= 8}
}

func (g *Game) drawClockPanel(fb *Img) (int, int, int, int) {
	w := g.W
	p := w.Player
	mx, my, mw, mh := ScreenW-108, 28, 100, 66
	darkPanel(fb, mx-4, 4, mw+8, mh+38)
	clock := fmt.Sprintf("%s %s", dayAbbr[w.WeekDay()], w.TimeString())
	if g.FastMult > 1 {
		clock += fmt.Sprintf("  >>x%d", g.FastMult)
	}
	fb.TextShadow(mx, 7, clock, e.Hex(0xffe0a0), e.Hex(0x140e14), 1)
	seasonCol := []uint32{0xf0a0c8, 0x90e070, 0xf0a040, 0xc0e0ff}[w.Season()]
	fb.TextShadow(mx, 17, fmt.Sprintf("%d %s %d", w.SeasonDay(), MonthNames[w.Season()], w.Year()), e.Hex(seasonCol), e.Hex(0x140e14), 1)
	if w.redMoon() {
		drawMoonLit(fb, mx+mw-6, 13, 4, w.MoonPhase(), 0xb85a3a, 0xd8805a)
	} else {
		drawMoon(fb, mx+mw-6, 13, 4, w.MoonPhase())
	}
	g.drawMinimap(fb, mx, my, mw, mh)
	fb.TextShadow(mx, my+mh+3, w.WeatherLabel()+" · "+w.whereLabel(p), e.Hex(0xc8d0e0), e.Hex(0x140e14), 1)
	return mx, my, mw, mh
}

func (g *Game) drawMinimap(fb *Img, x, y, w, h int) {
	W := g.W
	p := W.Player
	m := p.Map
	sc := 2
	ptx, pty := p.TileXY()
	tw, th := w/sc, h/sc
	fb.FillRect(x, y, w, h, e.Hex(0x0b0a10))
	// the minimap is drawn from the painted ground itself, so paths,
	// water, cobbles and fields look like they do in the world
	if m.Ground == nil {
		BakeGround(m)
	}
	gr := m.Ground
	// inside a building, its rooms: floor, walls, doors and stairs, for the
	// building you're in only (FIXES §37); every other one shows its roof
	inB := -1
	if bi := m.BldAt(ptx, pty); bi >= 0 && !m.Indoor {
		inB = bi
	}
	if inB >= 0 || m.Indoor {
		sc = 3
		tw, th = w/sc, h/sc
	}
	for j := 0; j < th; j++ {
		for i := 0; i < tw; i++ {
			tx, ty := ptx-tw/2+i, pty-th/2+j
			if !m.In(tx, ty) || !m.Explored[ty*m.W+tx] {
				continue
			}
			bi := m.BldAt(tx, ty)
			for sy := 0; sy < sc; sy++ {
				for sx := 0; sx < sc; sx++ {
					gx := tx*AS + 3 + sx*(AS-6)/max(1, sc-1)
					gy := ty*AS + 3 + sy*(AS-6)/max(1, sc-1)
					c := gr.Pix[gy*gr.W+gx]
					if bi >= 0 && (bi == inB || m.Indoor) {
						c = interiorMiniColour(m, tx, ty, c)
					} else if m.Indoor {
						c = interiorMiniColour(m, tx, ty, c)
					} else if bi >= 0 {
						b := W.Buildings[bi]
						c = e.Hex(b.Style.RoofC)
						if tx == b.X || ty == b.Y || tx == b.X+b.W-1 || ty == b.Y+b.H-1 {
							c = e.Shade(c, 0.7)
						}
					}
					fb.Set(x+i*sc+sx, y+j*sc+sy, c|0xff000000)
				}
			}
		}
	}
	// trees as dark canopy dots
	for _, o := range m.Objects {
		if o.Kind != OTree || o.Hidden {
			continue
		}
		i, j := o.TX-ptx+tw/2, o.TY-pty+th/2
		if i < 0 || j < 0 || i >= tw || j >= th || !m.Explored[o.TY*m.W+o.TX] {
			continue
		}
		fb.FillRect(x+i*sc, y+j*sc-1, sc, sc, e.Hex(0x2a6a3a))
	}
	for _, a := range W.Actors {
		if a.Map != m || a.Removed || a == p {
			continue
		}
		tx, ty := a.TileXY()
		i, j := tx-ptx+tw/2, ty-pty+th/2
		if i < 0 || j < 0 || i >= tw || j >= th {
			continue
		}
		col := uint32(0)
		switch {
		case a.Mon != nil:
			col = 0xff4040
		case a.NPC != nil && a.NPC.Role == RoleWarden && W.Crime.Stars() >= 1:
			col = 0x4080ff
		case a.NPC != nil && a.NPC.Quest != nil && a.NPC.Quest.State == QOffered:
			col = 0xffe040
		}
		if col != 0 && !g.hiddenInside(m, a.X, a.Y) {
			fb.FillRect(x+i*sc, y+j*sc, 2, 2, e.Hex(col))
		}
	}
	if inB >= 0 {
		// its doors, as gaps of light in the walls
		b := W.Buildings[inB]
		for i := range b.Doors {
			dx, dy := b.DoorTile(i)
			if i, j := dx-ptx+tw/2, dy-pty+th/2; i >= 0 && j >= 0 && i < tw && j < th && m.Explored[dy*m.W+dx] {
				fb.FillRect(x+i*sc, y+j*sc, sc, sc, e.Hex(0xe8c070))
			}
		}
	}
	g.drawMarkersMini(fb, x, y, w, h, sc, ptx, pty)
	// you: an arrow pointing the way you face
	pcx, pcy := x+w/2, y+h/2
	arrow := map[int][][2]int{
		DirDown:  {{-2, -1}, {-1, -1}, {0, -1}, {1, -1}, {2, -1}, {-1, 0}, {0, 0}, {1, 0}, {0, 1}},
		DirUp:    {{0, -1}, {-1, 0}, {0, 0}, {1, 0}, {-2, 1}, {-1, 1}, {0, 1}, {1, 1}, {2, 1}},
		DirLeft:  {{-1, 0}, {0, -1}, {0, 0}, {0, 1}, {1, -2}, {1, -1}, {1, 0}, {1, 1}, {1, 2}},
		DirRight: {{1, 0}, {0, -1}, {0, 0}, {0, 1}, {-1, -2}, {-1, -1}, {-1, 0}, {-1, 1}, {-1, 2}},
	}[p.Dir]
	for _, d := range arrow {
		fb.FillRect(pcx+d[0]-1, pcy+d[1], 3, 1, e.Hex(0x140e14))
		fb.FillRect(pcx+d[0], pcy+d[1]-1, 1, 3, e.Hex(0x140e14))
	}
	for _, d := range arrow {
		fb.Set(pcx+d[0], pcy+d[1], e.Hex(0xfff0a0))
	}
	fb.RectLine(x-1, y-1, w+2, h+2, e.WithAlpha(0xb8964e, 220))
}

// drawOverlays draws world-anchored UI: speech bubbles, damage numbers,
// name tags and Insight readings.
func (g *Game) drawOverlays(fb *Img, m *Map, vx, vy, zoom float64) {
	w := g.W
	p := w.Player
	toS := func(x, y float64) (int, int) { return g.worldToScreen(x, y) }
	toUp := func(x, y, up float64) (int, int) { return g.worldToScreenUp(x, y, up) }
	for _, a := range w.Actors {
		if a.Map != m || a.Removed || (a.Sheet == nil && a.Wolf == nil) {
			continue
		}
		if g.hiddenInside(m, a.X, a.Y) {
			// Presence: felt through the roof, not seen
			if g.presence && a != p && dist(a.X, a.Y, p.X, p.Y) < 15*TS {
				sx, sy := toUp(a.X, a.Y, 30)
				what := "someone"
				if a.NPC == nil {
					what = "a beast"
				}
				fb.TextOutline(sx-2, sy, "o", e.Hex(0xc8a0ff), e.Hex(0x2a1a3a), 1)
				fb.TextOutline(sx-e.TextWidth(what)/2, sy-10, what, e.Hex(0xc8a0ff), e.Hex(0x2a1a3a), 1)
			}
			continue
		}
		h := 46.0
		if a.Sheet != nil {
			h = float64(a.Sheet.H*RS) - 6
		}
		if a.Seat != nil {
			h -= 6
		}
		sx, sy := toUp(a.X, a.Y, h)
		if sx < -60 || sx > ScreenW+60 || sy < -40 || sy > ScreenH+40 {
			continue
		}
		talking := false
		if tp, ok := g.UI.top().(*TalkPanel); ok && tp.NPC == a {
			talking = true // the conversation window already shows what they say
		}
		if a.BubbleT > 0 && a.Bubble != "" && !talking && !a.Sleeping && dist(a.X, a.Y, p.X, p.Y) < 16*TS {
			text := a.Bubble
			if a.NPC != nil {
				text = w.heardBy(a, text) // in their tongue, as you hear it (languages_realm.go)
			}
			g.drawBubble(fb, sx, sy-4, text, math.Min(1, a.BubbleT*3))
		}
		if p.P != nil && p.P.Insight && p.P.hasGift("beastspeech") && a != p {
			if f := w.beastFeeling(a); f != "" {
				fb.TextOutline(sx-e.TextWidth(f)/2, sy-22, f, e.Hex(0xb8e0a0), e.Hex(0x142014), 1)
			}
		}
		if p.P != nil && p.P.Insight && a != p && a.Name != "" {
			real := w.realValor(a)
			shown := w.ValorOf(a)
			acc := e.Clamp(1-p.P.Arcana/120, 0.05, 0.5)
			if p.P.Equip[SlotNeck] == IRelicEye {
				acc = 0
			}
			n := shown * (1 + (e.Rnd01(a.ID, int(g.Time/2), 3)-0.5)*acc)
			s := fmt.Sprintf("~%.0f", n)
			if real > shown*2 && p.P.Arcana > 40 {
				s += "?"
			}
			col := e.Hex(0xa0ffa0)
			if n > w.ValorOf(p)*1.5 {
				col = e.Hex(0xff8080)
			} else if n > w.ValorOf(p)*0.8 {
				col = e.Hex(0xffe080)
			}
			fb.TextOutline(sx-e.TextWidth(s)/2, sy-12, s, col, e.Hex(0x140e14), 1)
		}
		if side, ok := w.meleeSide(a); ok {
			fb.FillRect(sx-4, sy-18, 8, 4, e.Hex(meleeColours[side])) // their side's ribbon (melee.go)
		}
		// names over heads, at any age; your family marked as yours (Mum,
		// Dad, your sister...) and shown from further off
		kin := ""
		if a.NPC != nil && !a.NPC.Dead {
			kin = w.kinWord(p, a)
		}
		reach := 4.0 * TS
		if closeKin(kin) {
			reach = 9 * TS
		}
		if g.Set.NameTags && a.NPC != nil && a != p && dist(a.X, a.Y, p.X, p.Y) < reach && a.BubbleT <= 0 {
			name := firstName(a.Name)
			col := e.Hex(0xf0e8d0)
			if kin != "" {
				name += " · " + kin
				col = e.Hex(0xffd890)
			}
			nx := sx - e.TextWidth(name)/2
			if closeKin(kin) {
				familyMark(fb, nx-9, sy-10)
			}
			fb.TextOutline(nx, sy-10, name, col, e.Hex(0x140e14), 1)
		}
		if a.NPC != nil && a.NPC.Quest != nil && a.NPC.Quest.State == QOffered && a.BubbleT <= 0 {
			by := sy - 12 + int(math.Sin(g.Time*4)*2)
			fb.TextOutline(sx-2, by, "!", e.Hex(0xffe040), e.Hex(0x140e14), 1)
		}
		if a.Mon != nil && a.Mon.State == MWindup {
			fb.TextOutline(sx-2, sy-8, "!", e.Hex(0xff3030), e.Hex(0xffffff), 2)
		}
		if a.Mon != nil && a.HP < a.MaxHP && !a.Mon.Boss {
			bar(fb, sx-12, sy-4, 24, 2, a.HP, a.MaxHP, 0xd04040, "")
		}
		if a.Sleeping && !w.inBedDrawn(a) && int(g.Time*1.5+float64(a.ID))%3 == 0 {
			fb.TextOutline(sx+6, sy+4-int(math.Mod(g.Time*8, 8)), "z", e.Hex(0xe0e8ff), e.Hex(0x303048), 1)
		}
	}
	// Earthsense: what's under the ground near you
	for _, mk := range w.earthsenseMarks(p) {
		sx, sy := toS(mk[0], mk[1])
		lbl := "something buried"
		if mk[2] == 1 {
			lbl = "soft ground"
		}
		fb.TextOutline(sx-2, sy-4, "*", e.Hex(0xd0b070), e.Hex(0x2a1a0a), 1)
		if mk[2] == 0 {
			fb.TextOutline(sx-e.TextWidth(lbl)/2, sy-14, lbl, e.Hex(0xd0b070), e.Hex(0x2a1a0a), 1)
		}
	}
	for _, f := range w.Floaters {
		if f.Map != m {
			continue
		}
		sx, sy := toS(f.X, f.Y)
		a := uint8(e.Clamp(f.Life*255, 0, 255))
		fb.TextOutline(sx-e.TextWidth(f.Text)/2, sy, f.Text, e.WithAlpha(f.Col, a), e.WithAlpha(0x140e14, a), 1)
	}
}

func (g *Game) drawBubble(fb *Img, x, y int, text string, alpha float64) {
	k := tsc()
	lines := e.Wrap(text, 130-10*(k-1))
	tw := 0
	for _, l := range lines {
		tw = max(tw, e.TextWidth(l)*k)
	}
	bw, bh := tw+10, len(lines)*10*k+6
	bx := x - bw/2
	by := y - bh - 4
	bx = max(2, min(ScreenW-bw-2, bx))
	by = max(2, by)
	a := uint8(e.Clamp(alpha*245, 0, 245))
	fb.BlendRect(bx+1, by, bw-2, bh, e.WithAlpha(0xfffdf4, a))
	fb.BlendRect(bx, by+1, bw, bh-2, e.WithAlpha(0xfffdf4, a))
	oc := e.WithAlpha(0x2a2030, a)
	fb.HLine(bx+1, bx+bw-2, by-1, oc)
	fb.HLine(bx+1, bx+bw-2, by+bh, oc)
	fb.VLine(bx-1, by+1, by+bh-2, oc)
	fb.VLine(bx+bw, by+1, by+bh-2, oc)
	tx := max(bx+4, min(bx+bw-6, x))
	fb.BlendRect(tx-2, by+bh, 5, 1, e.WithAlpha(0xfffdf4, a))
	fb.BlendRect(tx-1, by+bh+1, 3, 1, e.WithAlpha(0xfffdf4, a))
	fb.Blend(tx, by+bh+2, e.WithAlpha(0xfffdf4, a))
	fb.Blend(tx-3, by+bh, oc)
	fb.Blend(tx+3, by+bh, oc)
	fb.Blend(tx-2, by+bh+1, oc)
	fb.Blend(tx+2, by+bh+1, oc)
	fb.Blend(tx-1, by+bh+2, oc)
	fb.Blend(tx+1, by+bh+2, oc)
	fb.Blend(tx, by+bh+3, oc)
	for i, l := range lines {
		fb.Text(bx+5, by+3+i*10*k, l, e.WithAlpha(0x2a2030, a), k)
	}
}

// drawHUDPortrait: the player's face in a gold-rimmed frame.
func (g *Game) drawHUDPortrait(fb *Img, x, y int) {
	p := g.W.Player
	fb.FillRect(x-1, y-1, 36, 36, e.Hex(0x0e1016))
	fb.FillRect(x, y, 34, 34, e.Hex(0xb8964e))
	fb.FillRect(x+1, y+1, 32, 32, e.Hex(0x2a3a52))
	fb.FillRect(x+1, y+17, 32, 16, e.Hex(0x24304a))
	if p.Sheet == nil {
		return
	}
	face := p.Sheet.PortraitSmall()
	fb.DrawRegion(face, 4, 4, 32, 32, x+1, y+1)
}

// interiorMiniColour: a room's tile on the minimap: walls dark, stairs and
// doorways marked, floors as their own floor.
func interiorMiniColour(m *Map, tx, ty int, ground uint32) uint32 {
	switch m.At(tx, ty) {
	case TWall:
		return e.Hex(0x3a2c24)
	case TStairs:
		return e.Hex(0xc8b088)
	case TDoorway:
		return e.Hex(0xe8c070)
	case TFloorWood:
		return e.Hex(0x9a6a3e)
	case TFloorStone:
		return e.Hex(0x8a8478)
	}
	if !m.Walkable(tx, ty) {
		return e.Hex(0x3a2c24)
	}
	return ground
}

// drawCondition: a tool's condition as a little bar under its icon: full
// and green when sound, shorter and turning amber, then red, as it wears.
func drawCondition(fb *Img, x, y, w int, wear float64) {
	left := int(math.Round(float64(w) * (1 - math.Min(1, wear))))
	col := e.Hex(0x6ac04a)
	switch {
	case wear >= 0.85:
		col = e.Hex(0xd84a3a)
	case wear >= 0.5:
		col = e.Hex(0xe0a83a)
	}
	fb.FillRect(x, y, w, 2, e.Hex(0x2a1e14))
	if left > 0 {
		fb.FillRect(x, y, left, 1, col)
	}
}

// hotbarWood: the wooden bar the hotbar's slots sit in.
func hotbarWood(fb *Img, x, y, w, h int) {
	fb.BlendRect(x+2, y+3, w, h, 0x50000000)
	fb.FillRect(x, y, w, h, uiDark)
	fb.FillRect(x+1, y+1, w-2, h-2, e.Hex(0xb46a34))
	fb.FillRect(x+1, y+1, w-2, 1, e.Hex(0xdc9a52))
	fb.FillRect(x+1, y+h-2, w-2, 1, e.Hex(0x7a4220))
	for xx := x + 5; xx < x+w-5; xx += 9 {
		fb.Set(xx, y+2, e.Hex(0x9a5428))
	}
}

// hotSlot: one hotbar slot: a cream well, set into the wood; the chosen one
// gold-ringed.
func hotSlot(fb *Img, x, y, s int, sel bool) {
	fb.FillRect(x, y, s, s, e.Hex(0x7a4220))
	fb.FillRect(x+1, y+1, s-2, s-2, e.Hex(0xf2dcae))
	fb.FillRect(x+1, y+1, s-2, 1, e.Hex(0xc8a470)) // the well's shadowed lip
	fb.FillRect(x+1, y+1, 1, s-2, e.Hex(0xd8b884))
	if sel {
		fb.RectLine(x-1, y-1, s+2, s+2, e.Hex(0xffd860))
		fb.RectLine(x-2, y-2, s+4, s+4, e.Hex(0x7a4a10))
	}
}

// familyMark: a little house over the name of one of your own family.
func familyMark(fb *Img, x, y int) {
	ink := e.Hex(0x140e14)
	roof, wall := e.Hex(0xe0603a), e.Hex(0xffe0a0)
	fb.FillRect(x+1, y+3, 6, 4, ink)
	fb.FillRect(x+2, y+4, 4, 3, wall)
	for i := 0; i < 4; i++ {
		fb.HLine(x+3-i, x+4+i, y+i, ink)
		if i > 0 {
			fb.HLine(x+4-i, x+3+i, y+i, roof)
		}
	}
	fb.Set(x+3, y+5, ink) // the door
	fb.Set(x+3, y+6, ink)
}
