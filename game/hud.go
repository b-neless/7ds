package game

import (
	"fmt"
	"math"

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

func (g *Game) drawHUD(fb *Img) {
	w := g.W
	p := w.Player
	pd := p.P
	// bars
	darkPanel(fb, 4, 4, 150, 54)
	bar(fb, 10, 9, 138, 9, p.HP, p.MaxHP, 0xc83c3c, fmt.Sprintf("HP %d/%d", int(p.HP), int(p.MaxHP)))
	bar(fb, 10, 21, 138, 6, p.St, p.MaxSt, 0x5ab04a, "")
	bar(fb, 10, 30, 138, 6, p.MP, p.MaxMP, 0x4a7ad8, "")
	v := w.ValorOf(p)
	fb.TextShadow(10, 41, fmt.Sprintf("%c Valor %.0f", e.GlyphStar, v), e.Hex(0xffe070), e.Hex(0x140e14), 1)
	fb.TextShadow(90, 41, fmt.Sprintf("%c%d", e.GlyphCoin, p.Coins), e.Hex(0xf0d060), e.Hex(0x140e14), 1)
	if pd.Suppress {
		fb.TextShadow(10, 50, "(suppressed)", e.Hex(0xa0a0c0), e.Hex(0x140e14), 1)
	}
	// notoriety
	if s := w.Crime.Stars(); s > 0 || w.Crime.Level > 0.05 {
		x := 6
		darkPanel(fb, 4, 60, 90, 14)
		for i := 0; i < 5; i++ {
			col := e.Hex(0x4a3a3a)
			if i < s {
				col = e.Hex(0xff4040)
				if w.Crime.Pursuing && int(g.Time*4)%2 == 0 {
					col = e.Hex(0xffa040)
				}
			}
			fb.Text(x+4+i*9, 64, string(e.GlyphStar), col, 1)
		}
		fb.Text(56, 64, "wanted", e.Hex(0xffa0a0), 1)
	}
	// clock, weather and minimap
	mx, my, mw, mh := ScreenW-108, 18, 100, 76
	darkPanel(fb, mx-4, 4, mw+8, mh+18+30)
	fb.TextShadow(mx, 7, fmt.Sprintf("%s %s · Day %d", dayAbbr[w.WeekDay()], w.TimeString(), w.Day()), e.Hex(0xffe0a0), e.Hex(0x140e14), 1)
	g.drawMinimap(fb, mx, my, mw, mh)
	fb.TextShadow(mx, my+mh+3, WeatherNames[w.Weather.Kind]+" · "+p.Map.Name, e.Hex(0xc8d0e0), e.Hex(0x140e14), 1)
	// quest tracker
	if q := w.quest("main"); q != nil {
		tx := mx - 4
		ty := my + mh + 30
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
	// hotbar + spells
	hx := ScreenW/2 - (5*26+60)/2
	hy := ScreenH - 30
	for i := 0; i < 5; i++ {
		x := hx + i*26
		fb.BlendRect(x, hy, 24, 24, 0xc0140e18)
		fb.RectLine(x, hy, 24, 24, e.WithAlpha(0xc8a040, 200))
		id := pd.Hotbar[i]
		if id != INone && p.Inv.Count(id) > 0 {
			fb.Draw(Items[id].Icon, x+4, hy+4)
			if c := p.Inv.Count(id); c > 1 {
				fb.TextShadow(x+23-e.TextWidth(itoa(c)), hy+16, itoa(c), cWhite, e.Hex(0x140e14), 1)
			}
		}
		fb.Text(x+2, hy+2, itoa(i+1), e.Hex(0xa09080), 1)
	}
	for i, sec := range []bool{false, true} {
		x := hx + 5*26 + 6 + i*28
		fb.BlendRect(x, hy, 24, 24, 0xc0140e18)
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
	wp := w.weaponOf(p)
	fb.TextShadow(hx, hy-11, wp.Style+" · "+spellName(pd.Aff, false), e.Hex(0xd8d0c0), e.Hex(0x140e14), 1)
	// interaction prompt
	if g.interact != nil && !g.UI.Modal() {
		s := "[E] " + g.interact.Label
		tw := e.TextWidth(s) + 10
		x := ScreenW/2 - tw/2
		darkPanel(fb, x, hy-30, tw, 14)
		fb.Text(x+5, hy-27, s, e.Hex(0xfff0c0), 1)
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
	for i, t := range w.Messages {
		a := uint8(e.Clamp(t.T*255, 0, 255))
		y := 70 + i*14
		tw := e.TextWidth(t.Text) + 12
		fb.BlendRect(ScreenW/2-tw/2, y-2, tw, 13, e.WithAlpha(0x140e18, uint8(float64(a)*0.75)))
		fb.TextCentered(ScreenW/2, y, t.Text, e.WithAlpha(t.Col, a), 1)
	}
	if g.Set.ShowFPS {
		fb.TextShadow(ScreenW-40, ScreenH-10, fmt.Sprintf("%.0f fps", g.FPS), cWhite, uiDark, 1)
	}
	if g.tutorial > 0 && w.Day() == 1 && w.Hour() < 8 {
		fb.TextShadow(8, ScreenH-12, "Tip: find Marta downstairs, then the Warden Post east of the square. U = journal, M = map.", e.Hex(0xe0d0a0), uiDark, 1)
	}
}

func (g *Game) drawMinimap(fb *Img, x, y, w, h int) {
	W := g.W
	p := W.Player
	m := p.Map
	sc := 2
	ptx, pty := p.TileXY()
	tw, th := w/sc, h/sc
	fb.FillRect(x, y, w, h, e.Hex(0x0b0a10))
	for j := 0; j < th; j++ {
		for i := 0; i < tw; i++ {
			tx, ty := ptx-tw/2+i, pty-th/2+j
			if !m.In(tx, ty) || !m.Explored[ty*m.W+tx] {
				continue
			}
			c := e.Hex(tileMapColor(m.At(tx, ty)))
			if bi := m.BldAt(tx, ty); bi >= 0 && !m.Indoor {
				c = e.Hex(W.Buildings[bi].Style.RoofC)
			}
			fb.FillRect(x+i*sc, y+j*sc, sc, sc, c)
		}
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
	fb.FillRect(x+w/2-1, y+h/2-1, 3, 3, e.Hex(0xffffff))
	fb.RectLine(x-1, y-1, w+2, h+2, e.WithAlpha(0xc8a040, 200))
}

// drawOverlays draws world-anchored UI: speech bubbles, damage numbers,
// name tags and Insight readings.
func (g *Game) drawOverlays(fb *Img, m *Map, vx, vy, zoom float64) {
	w := g.W
	p := w.Player
	toS := func(x, y float64) (int, int) { return int((x - vx) * zoom), int((y - vy) * zoom) }
	for _, a := range w.Actors {
		if a.Map != m || a.Removed || (a.Sheet == nil && a.Wolf == nil) || g.hiddenInside(m, a.X, a.Y) {
			continue
		}
		h := 46.0
		if a.Sheet != nil {
			h = float64(a.Sheet.H) - 2
		}
		if a.Seat != nil {
			h -= 6
		}
		sx, sy := toS(a.X, a.Y-h)
		if sx < -60 || sx > ScreenW+60 || sy < -40 || sy > ScreenH+40 {
			continue
		}
		if a.BubbleT > 0 && a.Bubble != "" && dist(a.X, a.Y, p.X, p.Y) < 16*TS {
			g.drawBubble(fb, sx, sy-4, a.Bubble, math.Min(1, a.BubbleT*3))
		}
		if p.P != nil && p.P.Insight && a != p && a.Name != "" {
			real := w.realValor(a)
			shown := w.ValorOf(a)
			acc := e.Clamp(1-p.P.Arcana/120, 0.05, 0.5)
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
		if g.Set.NameTags && a.NPC != nil && a != p && dist(a.X, a.Y, p.X, p.Y) < 4*TS && a.BubbleT <= 0 {
			name := firstName(a.Name)
			fb.TextOutline(sx-e.TextWidth(name)/2, sy-10, name, e.Hex(0xf0e8d0), e.Hex(0x140e14), 1)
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
		if a.Sleeping && int(g.Time*1.5+float64(a.ID))%3 == 0 {
			fb.TextOutline(sx+6, sy+4-int(math.Mod(g.Time*8, 8)), "z", e.Hex(0xe0e8ff), e.Hex(0x303048), 1)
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
	lines := e.Wrap(text, 130)
	tw := 0
	for _, l := range lines {
		tw = max(tw, e.TextWidth(l))
	}
	bw, bh := tw+10, len(lines)*10+6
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
		fb.Text(bx+5, by+3+i*10, l, e.WithAlpha(0x2a2030, a), 1)
	}
}
