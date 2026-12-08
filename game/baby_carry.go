package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// How a little one is carried (BIRTH §50; WORLD BIRTH §18), drawn as their
// carrier's people carry babies (culture.go): in arms on the plains; wrapped
// against the chest in a long cloth in the hot south; held close under a
// cloak in the ashlands; in a sling at the hip on the marsh coasts; in a
// sling on the back in the jungle, bundled in furs on the back in the
// north, and swaddled on a cradleboard on the back in the hills. A toddler
// too big for arms rides on a grown-up's shoulders. The cloth, the furs and
// the board are drawn with the baby, and the straps or the band over the
// carrier's own shoulders, from whichever way they're facing: a baby on the
// back is behind them seen from the front, peeking over a shoulder, and in
// full view from behind.

const (
	carryArms = iota
	carryWrap
	carryCloak
	carryHip
	carryBack
	carryBoard
	carryShoulders
)

// carryStyleOf: how a people carry their babies.
func carryStyleOf(c *Culture) int {
	switch {
	case c == nil:
		return carryArms
	case strings.Contains(c.Carry, "cradleboard"):
		return carryBoard
	case strings.Contains(c.Carry, "on the back"):
		return carryBack
	case strings.Contains(c.Carry, "hip"):
		return carryHip
	case strings.Contains(c.Carry, "long cloth"):
		return carryWrap
	case strings.Contains(c.Carry, "cloak"):
		return carryCloak
	}
	return carryArms
}

// carrierPeople: the kingdom whose ways someone carries a baby by: where
// they grew up.
func (w *World) carrierPeople(a *Actor) string {
	if a.NPC != nil && a.NPC.Region != "" {
		if f := w.folkIdx().byID[a.ID]; f != nil {
			return w.folkBornKingdom(f, w.livePlace(a.NPC.Region))
		}
		return w.kingdomOf(a.NPC.Region)
	}
	if bornInWorld(a) && w.Realm != nil {
		for i := len(w.Realm.Births) - 1; i >= 0; i-- {
			if r := w.Realm.Births[i]; r.Child == a.ID {
				return r.Kingdom
			}
		}
	}
	return "" // the valley's own ways: in arms
}

// carryPose: where a little one sits on their carrier, as seen: the style,
// how far across from the carrier's middle, the row of the carrier's
// sprite their middle is at, and whether the carrier is between them and
// the eye.
type carryPose struct {
	style  int
	dx     int
	row    int
	behind bool
	fur    bool
}

func (w *World) carryPoseOf(a, c *Actor, img *Img) carryPose {
	l := &a.Sheet.Look
	m := lookMetrics(l)
	hipY := m.feet - m.legH
	shoulderY := hipY - m.torsoH
	headTop := shoulderY + 2 - m.headH
	H := a.Sheet.H
	p := carryPose{style: carryArms, row: H - 1 - H*36/100}
	if c == nil || c.Sheet == nil {
		return p
	}
	if c.Sheet.Look.Baby == 3 && !l.Child {
		// a toddler, up on a grown-up's shoulders, legs either side
		p.style, p.row = carryShoulders, headTop+6-img.H/2
		return p
	}
	if c.Sheet.Look.Baby != 1 && c.Sheet.Look.Baby != 2 || l.Child {
		return p // (a child carries a baby as they can: in their arms)
	}
	cul := w.cultureOf(w.carrierPeople(a))
	p.style = carryStyleOf(cul)
	p.fur = strings.Contains(cul.Carry, "furs")
	side := m.torsoW/2 + 1
	switch p.style {
	case carryHip:
		p.row = hipY - 1
		switch a.Dir {
		case DirDown:
			p.dx = side
		case DirUp:
			p.dx = -side
		case DirLeft:
			p.dx = 2
		case DirRight:
			p.dx = -2
		}
	case carryBack, carryBoard:
		switch a.Dir {
		case DirUp:
			p.row = shoulderY + 6 // their back to you: the baby in full view
		case DirDown:
			p.row, p.dx, p.behind = shoulderY+1, 4, true // peeking over a shoulder
		case DirLeft:
			p.row, p.dx, p.behind = shoulderY+5, side+1, true
		case DirRight:
			p.row, p.dx, p.behind = shoulderY+5, -side-1, true
		}
	}
	return p
}

// carriedImg: the baby as carried: wrapped, under the cloak, in the sling
// or the furs, or laced to the board.
func carriedImg(baby *Img, pose carryPose, cloth uint32) *Img {
	switch pose.style {
	case carryArms, carryShoulders:
		return baby
	}
	pad := 2
	m := e.NewImage(baby.W+2*pad, baby.H+2*pad)
	if pose.style == carryBoard {
		wood := e.Hex(0x8a6238)
		m.FillRect(pad, 0, baby.W, baby.H+pad+1, wood)
		m.VLine(pad+1, 1, baby.H+pad-1, e.Lighten(wood, 0.15))
		m.HLine(pad+2, pad+baby.W-3, 0, e.Lighten(wood, 0.2))
	}
	m.Draw(baby, pad, pad)
	c := e.Hex(cloth)
	top := pad + baby.H*45/100
	switch pose.style {
	case carryBoard:
		for _, y := range []int{top, top + 3} {
			m.HLine(pad+1, pad+baby.W-2, y, c) // the lacing
		}
	case carryCloak:
		m.FillEllipse(pad-1, top, baby.W+2, baby.H-top+pad+1, c)
		m.HLine(pad+1, pad+baby.W-2, top, e.Lighten(c, 0.15)) // the cloak's edge
	default:
		if pose.fur {
			c = e.Hex(0x7a5c40)
		}
		m.FillEllipse(pad-1, top, baby.W+2, baby.H-top+pad, c)
		m.HLine(pad+1, pad+baby.W-2, top+1, e.Lighten(c, 0.18)) // the cloth's fold
		if pose.fur {
			for x := pad; x < pad+baby.W; x += 2 {
				m.Set(x, top, e.Hex(0xd8c8a8)) // pale tips of the fur
			}
		}
	}
	m.Outline(cOutline)
	return m
}

var strapCache = map[string]*Img{}

// carryStraps: the band or straps over the carrier, the size of their
// sprite, as they show from this way (nil where none show).
func carryStraps(l *Look, dir int, pose carryPose, cloth uint32) *Img {
	switch pose.style {
	case carryArms, carryShoulders, carryCloak:
		return nil
	}
	if (pose.style == carryBack || pose.style == carryBoard) && dir == DirUp {
		return nil // under the baby
	}
	if pose.fur {
		cloth = 0x6a4c34
	}
	if pose.style == carryBoard {
		cloth = 0x6a4a2a // leather
	}
	key := fmt.Sprint(l.Build, l.Height, l.Race, l.Child, dir, pose.style, pose.dx > 0, cloth)
	if s, ok := strapCache[key]; ok {
		return s
	}
	if len(strapCache) > 256 {
		strapCache = map[string]*Img{}
	}
	if dir == DirRight {
		s := carryStraps(l, DirLeft, carryPose{style: pose.style, dx: -pose.dx, fur: pose.fur}, cloth)
		if s != nil {
			s = s.FlippedX()
		}
		strapCache[key] = s
		return s
	}
	m := lookMetrics(l)
	hipY := m.feet - m.legH
	shoulderY := hipY - m.torsoH
	cx, tw := m.cx, m.torsoW
	img := e.NewImage(m.fw, m.fh)
	c := e.Hex(cloth)
	band := func(x0, y0, x1, y1 int) {
		n := max(abs(x1-x0), abs(y1-y0))
		for i := 0; i <= n; i++ {
			x := x0 + (x1-x0)*i/max(n, 1)
			y := y0 + (y1-y0)*i/max(n, 1)
			img.Set(x, y, c)
			img.Set(x+1, y, e.Shade(c, 0.82))
		}
	}
	switch {
	case dir == DirLeft:
		band(cx+1, shoulderY+1, cx-tw/2+2, hipY-2)
	case pose.style == carryBack || pose.style == carryBoard:
		// from the front: the straps over both shoulders, joined across the chest
		l, r := cx-tw/2+2, cx+tw/2-3
		band(l, shoulderY+1, l, shoulderY+5)
		band(r, shoulderY+1, r, shoulderY+5)
		img.HLine(l, r+1, shoulderY+4, e.Shade(c, 0.9))
	case pose.style == carryHip && pose.dx < 0:
		band(cx+tw/2-2, shoulderY+1, cx-tw/2, hipY-1)
	default:
		// the band from one shoulder down across to the other side
		band(cx-tw/2+1, shoulderY+1, cx+tw/2-1, hipY-1)
	}
	strapCache[key] = img
	return img
}

// carryCloth: what a carrier's wrap or sling is made of: their own cloth.
func carryCloth(a *Actor) uint32 {
	if a.Sheet == nil {
		return 0xd8c8a0
	}
	if a.Sheet.Look.C2 != 0 {
		return a.Sheet.Look.C2
	}
	return a.Sheet.Look.C1
}

// carriedLittle: the little one someone carries willingly, as drawn, and
// how (nil when there's none to draw).
func (g *Game) carriedLittle(a *Actor) (*Img, carryPose) {
	c := a.CarryingActor
	if c == nil || !c.Cuddled {
		return nil, carryPose{}
	}
	var img *Img
	if c.Sheet != nil {
		img = g.W.heldImg(c, func() *Img { return halfImg(c.Sheet.Frame(AnIdle, DirDown, 0, HNone), false) })
	} else if f := g.actorFrame(c); f != nil {
		img = halfImg(f, false)
	}
	if img == nil {
		return nil, carryPose{}
	}
	pose := g.W.carryPoseOf(a, c, img)
	return carriedImg(img, pose, carryCloth(a)), pose
}
