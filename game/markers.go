package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Map markers and notes. Click the valley map to drop a pin and write a
// note on it; right-click a pin to pull it up. Pins show on the minimap and
// as an arrow at the screen edge for the one you're following.

type MapMark struct {
	Map    string
	TX, TY int
	Note   string
	Col    int
	Follow bool
}

var markColors = []uint32{0xff5050, 0xffd040, 0x50c0ff, 0x70e070, 0xd080ff}

const maxMarks = 40

// AddMark drops a pin. It returns its index, or -1 if there are too many.
func (p *PlayerData) AddMark(mapID string, tx, ty int, note string) int {
	if len(p.Marks) >= maxMarks {
		return -1
	}
	p.Marks = append(p.Marks, MapMark{Map: mapID, TX: tx, TY: ty, Note: note, Col: len(p.Marks) % len(markColors)})
	return len(p.Marks) - 1
}

// MarkNear finds a pin within r tiles.
func (p *PlayerData) MarkNear(mapID string, tx, ty, r int) int {
	best, bd := -1, r*r+1
	for i, m := range p.Marks {
		if m.Map != mapID {
			continue
		}
		d := (m.TX-tx)*(m.TX-tx) + (m.TY-ty)*(m.TY-ty)
		if d < bd {
			best, bd = i, d
		}
	}
	return best
}

func (p *PlayerData) RemoveMark(i int) {
	if i >= 0 && i < len(p.Marks) {
		p.Marks = append(p.Marks[:i], p.Marks[i+1:]...)
	}
}

// FollowMark makes one pin the one the edge arrow points at (toggle).
func (p *PlayerData) FollowMark(i int) {
	for j := range p.Marks {
		if j == i {
			p.Marks[j].Follow = !p.Marks[j].Follow
		} else {
			p.Marks[j].Follow = false
		}
	}
}

func drawPin(fb *Img, x, y int, col uint32, sel bool) {
	c := e.Hex(col)
	fb.FillRect(x, y-6, 1, 6, e.Hex(0x3a2a20))
	fb.FillCircle(x, y-7, 3, e.Hex(0x140e14))
	fb.FillCircle(x, y-7, 2, c)
	fb.Set(x-1, y-8, e.Hex(0xffffff))
	if sel {
		fb.RectLine(x-5, y-12, 11, 13, e.Hex(0xffffff))
	}
}

// markerUpdate handles the pins on the valley map; it returns true when it
// used the input.
func (m *MapMenu) markerUpdate(g *Game, x0, y0, sc int, mp *Map) bool {
	in := g.In
	pd := g.W.Player.P
	if m.editing >= 0 && m.editing < len(pd.Marks) {
		mk := &pd.Marks[m.editing]
		line := []rune(mk.Note)
		for _, r := range in.Text {
			switch {
			case r == '\n' || r == '\r':
				m.editing = -1
			case r >= 32 && len(line) < 40:
				line = append(line, r)
			}
		}
		in.Text = in.Text[:0]
		for ; in.Backspace > 0; in.Backspace-- {
			if len(line) > 0 {
				line = line[:len(line)-1]
			}
		}
		mk.Note = string(line)
		if in.Pressed(e.AMenu) || in.Pressed(e.ACancel) {
			in.Consume(e.AMenu)
			in.Consume(e.ACancel)
			m.editing = -1
		}
		for a := e.Action(0); a < e.NumActions; a++ {
			in.Consume(a) // typing must not walk, open menus or close the map
		}
		if in.MouseClicked(0) || in.MouseClicked(1) {
			// clicking elsewhere finishes the note, then is handled below
			m.editing = -1
		} else {
			return true
		}
	}
	in.Text = in.Text[:0]
	mx, my := in.MouseX, in.MouseY
	tx, ty := (mx-x0)/sc, (my-y0)/sc
	onMap := in.UsingMouse && mx >= x0 && my >= y0 && tx < mp.W && ty < mp.H
	if in.MouseClicked(1) && onMap {
		if i := pd.MarkNear(mp.ID, tx, ty, 2); i >= 0 {
			in.ConsumeMouse(1)
			pd.RemoveMark(i)
			g.W.Toast("Pin removed.", 0xc8c0b0)
			return true
		}
	}
	if in.MouseClicked(0) && onMap {
		in.ConsumeMouse(0)
		if i := pd.MarkNear(mp.ID, tx, ty, 2); i >= 0 {
			if g.In.Held(e.ARun) {
				pd.FollowMark(i)
			} else {
				m.editing = i
			}
			return true
		}
		if i := pd.AddMark(mp.ID, tx, ty, ""); i >= 0 {
			m.editing = i
		} else {
			g.W.Toast("Your map can't take any more pins.", 0xffa080)
		}
		return true
	}
	// keyboard and pad: pin where you stand
	if in.Pressed(e.AInteract) {
		in.Consume(e.AInteract)
		p := g.W.Player
		if p.Map == mp {
			ptx, pty := p.TileXY()
			if i := pd.MarkNear(mp.ID, ptx, pty, 1); i >= 0 {
				pd.FollowMark(i)
			} else if i := pd.AddMark(mp.ID, ptx, pty, ""); i >= 0 {
				m.editing = i
				pd.FollowMark(i)
			}
		}
		return true
	}
	return false
}

func (m *MapMenu) drawMarkers(g *Game, fb *Img, x0, y0, sc int, mp *Map) {
	pd := g.W.Player.P
	for i, mk := range pd.Marks {
		if mk.Map != mp.ID {
			continue
		}
		x, y := x0+mk.TX*sc+sc/2, y0+mk.TY*sc+sc/2
		drawPin(fb, x, y, markColors[mk.Col%len(markColors)], i == m.editing || mk.Follow)
		if mk.Note != "" || i == m.editing {
			s := mk.Note
			if i == m.editing && int(g.Time*3)%2 == 0 {
				s += "_"
			}
			fb.TextShadow(x+5, y-12, s, e.Hex(0xfff0c0), e.Hex(0x140e14), 1)
		}
	}
}

// drawMarkersMini puts pins on the minimap.
func (g *Game) drawMarkersMini(fb *Img, x, y, w, h, sc, ptx, pty int) {
	pd := g.W.Player.P
	m := g.W.Player.Map
	tw, th := w/sc, h/sc
	for _, mk := range pd.Marks {
		if mk.Map != m.ID {
			continue
		}
		i, j := mk.TX-ptx+tw/2, mk.TY-pty+th/2
		if i < 0 || j < 0 || i >= tw || j >= th {
			continue
		}
		fb.FillRect(x+i*sc-1, y+j*sc-1, 3, 3, e.Hex(0x140e14))
		fb.FillRect(x+i*sc, y+j*sc, 2, 2, e.Hex(markColors[mk.Col%len(markColors)]))
	}
}

// drawFollowArrow points at the pin you're following when it's off screen.
func (g *Game) drawFollowArrow(fb *Img) {
	p := g.W.Player
	for _, mk := range p.P.Marks {
		if !mk.Follow || mk.Map != p.Map.ID {
			continue
		}
		wx, wy := tileCenter(mk.TX, mk.TY)
		sx, sy := g.worldToScreen(wx, wy)
		col := e.Hex(markColors[mk.Col%len(markColors)])
		if sx >= 12 && sy >= 12 && sx < ScreenW-12 && sy < ScreenH-40 {
			drawPin(fb, sx, sy, markColors[mk.Col%len(markColors)], false)
			return
		}
		// the arrow keeps inside a frame clear of the HUD panels
		l, t, r, b := 24.0, 78.0, float64(ScreenW-128), float64(ScreenH-56)
		cx, cy := float64(ScreenW/2), float64(ScreenH/2)
		dx, dy := float64(sx)-cx, float64(sy)-cy
		k := 1e9
		if dx > 0 {
			k = min(k, (r-cx)/dx)
		} else if dx < 0 {
			k = min(k, (l-cx)/dx)
		}
		if dy > 0 {
			k = min(k, (b-cy)/dy)
		} else if dy < 0 {
			k = min(k, (t-cy)/dy)
		}
		ax, ay := int(cx+dx*k), int(cy+dy*k)
		// a little pointer toward the pin
		n := math.Hypot(dx, dy)
		ux, uy := dx/n, dy/n
		for s := 5.0; s < 10; s++ {
			fb.Set(ax+int(ux*s), ay+int(uy*s), col)
			fb.Set(ax+int(ux*s-uy), ay+int(uy*s+ux), col)
		}
		fb.FillCircle(ax, ay, 5, e.Hex(0x140e14))
		fb.FillCircle(ax, ay, 4, col)
		tiles := int(dist(wx, wy, p.X, p.Y) / TS)
		lbl := itoa(tiles) + " steps"
		if mk.Note != "" {
			lbl = mk.Note + " · " + lbl
		}
		lx := min(max(ax-e.TextWidth(lbl)/2, 4), int(r)+8-e.TextWidth(lbl))
		ly := min(max(ay+7, 2), ScreenH-40)
		fb.TextShadow(lx, ly, lbl, e.Hex(0xfff0c0), e.Hex(0x140e14), 1)
		return
	}
}
