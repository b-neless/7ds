package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Babies drawn as babies (BIRTH §163-168), not grown-up sprites shrunk: a
// newborn is a swaddled bundle with a round face; an older baby sits up in
// a smock on fat little legs and crawls on hands and knees; a toddler is a
// small round child with a big head on a short body (ds_char.go's toddler
// metrics). Their colouring is their own (skin, hair and eyes from their
// parents), so family likeness shows from the first day. Asleep, the eyes
// close; crying, the face screws up, the mouth opens and a tear runs.

// babyPose: what the baby is doing, from the animation asked for.
type babyPose struct {
	asleep, crying, crawl, sit bool
	frame                      int
}

func babyPoseFor(a Anim, frame int) babyPose {
	p := babyPose{frame: frame}
	switch a {
	case AnSleep, AnKO:
		p.asleep = true
	case AnHurt:
		p.crying = true
	case AnWalk, AnRun, AnCarry:
		p.crawl = true
	case AnSit, AnSitTalk, AnSitEat:
		p.sit = true
	}
	return p
}

// babyFrame: a whole 32x32 frame (the baby on the ground, in a cradle, or
// crawling), with the baby near the bottom, as other sprites stand.
func (s *Sheet) babyFrame(a Anim, dir, frame int) *Img {
	m := e.NewImage(32, 32)
	l := &s.Look
	p := babyPoseFor(a, frame)
	if l.Baby == 1 {
		b := paintSwaddle(l, p)
		m.Draw(b, 16-b.W/2, 30-b.H)
		return m
	}
	if p.crawl {
		b := paintCrawler(l, dir, p)
		m.Draw(b, 16-b.W/2, 30-b.H)
		return m
	}
	b := paintSitter(l, dir, p)
	m.Draw(b, 16-b.W/2, 30-b.H)
	return m
}

// HeldFrame: a baby as they look in someone's arms (small, native size).
func (s *Sheet) HeldFrame(asleep, crying bool) *Img {
	p := babyPose{asleep: asleep, crying: crying}
	if s.Look.Baby == 1 {
		return paintSwaddle(&s.Look, p)
	}
	return paintSitter(&s.Look, DirDown, p)
}

// babyFace: a round face with the child's own colouring.
func babyFace(m *Img, l *Look, cx, cy, r int, p babyPose) {
	skin := e.Hex(l.Skin)
	m.FillCircle(cx, cy, r, skin)
	m.FillCircle(cx-1, cy-1, r-2, e.Lighten(skin, 0.12))
	// a wisp of the family's hair
	hair := e.Hex(l.HairC)
	m.HLine(cx-1, cx+1, cy-r, hair)
	m.Set(cx, cy-r-1, hair)
	eye := e.Hex(l.Eye)
	switch {
	case p.asleep:
		m.HLine(cx-3, cx-2, cy, e.Shade(skin, 0.55))
		m.HLine(cx+2, cx+3, cy, e.Shade(skin, 0.55))
	case p.crying:
		m.Set(cx-3, cy-1, e.Shade(skin, 0.5))
		m.Set(cx-2, cy, e.Shade(skin, 0.5))
		m.Set(cx+3, cy-1, e.Shade(skin, 0.5))
		m.Set(cx+2, cy, e.Shade(skin, 0.5))
		m.FillRect(cx-1, cy+2, 3, 2, e.Hex(0x8a2a2a))
		m.Set(cx-3, cy+1, e.Hex(0x9ad0f0)) // a tear
	default:
		m.Set(cx-2, cy, eye)
		m.Set(cx+2, cy, eye)
		m.Set(cx, cy+2, e.Shade(skin, 0.6))
	}
	m.Set(cx-3, cy+1, e.Mix(skin, e.Hex(0xe87a7a), 0.35)) // round cheeks
	m.Set(cx+3, cy+1, e.Mix(skin, e.Hex(0xe87a7a), 0.35))
}

// paintSwaddle: a newborn swaddled in a cloth, face peeping out.
func paintSwaddle(l *Look, p babyPose) *Img {
	m := e.NewImage(14, 10)
	cloth := e.Mix(e.Hex(0xf0e8d8), e.Hex(l.C1), 0.25)
	m.FillEllipse(1, 2, 12, 7, cloth)
	m.FillEllipse(2, 2, 10, 4, e.Lighten(cloth, 0.12))
	m.HLine(4, 11, 7, e.Shade(cloth, 0.8)) // a fold
	babyFace(m, l, 4, 4, 3, p)
	m.Outline(cOutline)
	return m
}

// paintSitter: a baby sitting up, in a smock, legs out in front.
func paintSitter(l *Look, dir int, p babyPose) *Img {
	m := e.NewImage(16, 17)
	skin := e.Hex(l.Skin)
	smock := e.Hex(l.C1)
	// legs out in front
	m.FillRect(4, 14, 3, 2, skin)
	m.FillRect(9, 14, 3, 2, skin)
	// the round little body
	m.FillEllipse(3, 8, 10, 8, smock)
	m.FillEllipse(4, 9, 7, 4, e.Lighten(smock, 0.15))
	// arms
	m.FillRect(2, 10, 2, 3, skin)
	m.FillRect(12, 10, 2, 3, skin)
	if dir == DirUp {
		m.FillCircle(8, 5, 4, e.Hex(l.HairC))
		m.FillCircle(8, 6, 3, skin)
		m.FillCircle(8, 4, 3, e.Hex(l.HairC))
	} else {
		babyFace(m, l, 8, 5, 4, p)
	}
	m.Outline(cOutline)
	return m
}

// paintCrawler: on hands and knees, facing the way they're going.
func paintCrawler(l *Look, dir int, p babyPose) *Img {
	if dir == DirRight {
		return paintCrawler(l, DirLeft, p).FlippedX()
	}
	m := e.NewImage(18, 13)
	skin := e.Hex(l.Skin)
	smock := e.Hex(l.C1)
	step := p.frame % 2
	if dir == DirLeft {
		// side on: head forward (left), body behind, hands and knees down
		m.FillEllipse(6, 5, 10, 6, smock)
		m.FillRect(5+step, 9, 2, 3, skin)  // hand
		m.FillRect(12-step, 9, 3, 3, skin) // knee
		babyFace(m, l, 5, 5, 4, p)
	} else {
		// towards or away: the body's bulk with the head in front or behind
		m.FillEllipse(4, 4, 10, 7, smock)
		m.FillRect(3, 9+step, 2, 3, skin)
		m.FillRect(13, 9+1-step, 2, 3, skin)
		if dir == DirUp {
			m.FillCircle(9, 4, 4, e.Hex(l.HairC))
		} else {
			babyFace(m, l, 9, 7, 4, p)
		}
	}
	m.Outline(cOutline)
	return m
}

// heldImg: what's drawn in someone's arms: a baby as a baby, anything else
// as before (halved).
func (w *World) heldImg(c *Actor, fallback func() *Img) *Img {
	if c.Sheet != nil && (c.Sheet.Look.Baby == 1 || c.Sheet.Look.Baby == 2) {
		crying := false
		if cc := w.careOf(c); cc != nil {
			crying = cc.Crying
		}
		return c.Sheet.HeldFrame(c.Sleeping, crying)
	}
	return fallback()
}
