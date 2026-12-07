package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Beds and sleeping (FIXES §1-9, §91; ART §25-30). The old bed was two
// flat rectangles and a sleeper was only their head, set on the pillow
// with the blanket over nothing: a head floating in a bedroom. Now a bed
// is drawn in layers, the way a real one is built and slept in:
//
//  1. the frame and the mattress, the headboard, the sheet;
//  2. the pillows;
//  3. whoever sleeps there: head on the pillow, eyes closed, shoulders and
//     arms;
//  4. the blanket, shaped over the body under it (the shoulders, the line
//     of the body, the feet), rising and falling with their breath, the
//     arms resting on the turned-down sheet;
//  5. the footboard and the bed's front, in front of everything.
//
// Every bed has its sleeping places (one, or two side by side in a double)
// with the pillow, the head and the blanket's line set for whoever is in
// it: a grown-up, a child, someone on their side. Getting in, someone sits
// on the edge and lies down; waking, they sit up and stretch before they
// get out (bedPhase). Beds come in kinds by the household: a straw pallet
// on the floor, a plain wooden bed, a sturdy carved one, a canopy bed for
// the rich, a child's small bed, the infirmary's cot.
//
// All painted natively on the 16-pixel grid in the art bible's style:
// coloured outlines, hue-shifted ramps, light from the upper left.

// BedKind: the kinds of bed, by household and use.
const (
	BedPlain = iota
	BedStraw
	BedCarved
	BedCanopy
	BedChild
	BedCot
	NumBedKinds
)

var bedKindNames = [NumBedKinds]string{"plain wooden bed", "straw pallet", "carved bed", "canopy bed", "child's bed", "cot"}

// ramp6: a material's colours from its outline to its highlight, the
// shadows leaning to plum and the lights to warm cream.
type ramp6 [6]uint32

const (
	rOut = iota
	rDark
	rShade
	rBase
	rLight
	rHi
)

func hueRamp(base uint32) ramp6 {
	b := e.Hex(base)
	return ramp6{
		e.Mix(e.Shade(b, 0.32), e.Hex(0x2a1838), 0.45),
		e.Mix(e.Shade(b, 0.58), e.Hex(0x3a2850), 0.25),
		e.Mix(e.Shade(b, 0.8), e.Hex(0x4a3a68), 0.12),
		b,
		e.Mix(e.Lighten(b, 0.2), e.Hex(0xfff0c0), 0.15),
		e.Mix(e.Lighten(b, 0.42), e.Hex(0xfff8e4), 0.3),
	}
}

var (
	woodPlain  = hueRamp(0x9a6436)
	woodDark   = hueRamp(0x6e3e26)
	woodPale   = hueRamp(0xc09464)
	linenRamp  = ramp6{e.Hex(0x5a4658), e.Hex(0x9a8ca4), e.Hex(0xc4bccc), e.Hex(0xe4e0e6), e.Hex(0xf6f2ea), e.Hex(0xffffff)}
	strawRamp  = hueRamp(0xd8b048)
	woolRamp   = hueRamp(0x8a7a66)
	canopyRamp = hueRamp(0x8a2a3a)
)

// bedSize: the sprite's size and the sleeping places' centres, by kind.
func bedSize(kind int, double bool) (w, h int, slots []int) {
	switch {
	case kind == BedStraw && double:
		return 38, 34, []int{10, 28}
	case kind == BedStraw:
		return 24, 34, []int{12}
	case kind == BedChild:
		return 20, 34, []int{10}
	case double:
		return 42, 42, []int{11, 31}
	}
	return 24, 42, []int{12}
}

// bedLayout: rows within the sprite where the pillow, the blanket's top
// and the foot of the mattress fall.
type bedLayout struct {
	w, h       int
	slots      []int
	pillowTop  int
	pillowBot  int
	blanketTop int // the turned-down edge, for an empty bed
	matTop     int
	matBot     int // the mattress's last row
	footTop    int // the footboard (or the pallet's front edge)
}

func layoutOf(kind int, double bool) bedLayout {
	w, h, slots := bedSize(kind, double)
	l := bedLayout{w: w, h: h, slots: slots}
	switch kind {
	case BedStraw:
		l.matTop, l.pillowTop, l.pillowBot, l.blanketTop, l.matBot, l.footTop = 3, 5, 10, 15, 29, 30
	case BedChild:
		l.matTop, l.pillowTop, l.pillowBot, l.blanketTop, l.matBot, l.footTop = 7, 9, 14, 17, 27, 27
	default:
		l.matTop, l.pillowTop, l.pillowBot, l.blanketTop, l.matBot, l.footTop = 8, 10, 16, 20, 35, 34
	}
	return l
}

// paintBedBase: the frame, mattress, sheet and pillows (what lies under a
// sleeper).
func paintBedBase(kind int, double bool) *Img {
	l := layoutOf(kind, double)
	m := e.NewImage(l.w, l.h)
	wood := woodPlain
	switch kind {
	case BedCarved, BedCanopy:
		wood = woodDark
	case BedCot, BedChild:
		wood = woodPale
	}
	W := l.w
	// contact shadow on the floor under the bed
	for x := 1; x < W-1; x++ {
		m.Set(x, l.h-1, e.WithAlpha(0x1a1020, 70))
		m.Set(x, l.h-2, e.WithAlpha(0x1a1020, 40))
	}
	if kind == BedStraw {
		// a pallet: straw ticking on the floor, no frame
		mat := strawRamp
		m.FillRect(1, l.matTop, W-2, l.matBot-l.matTop+1, mat[rBase])
		m.HLine(1, W-2, l.matTop, mat[rLight])
		for y := l.matTop + 2; y < l.matBot; y += 3 {
			for x := 2 + (y/3)%3; x < W-2; x += 4 {
				m.Set(x, y, mat[rShade])
				m.Set(x+1, y-1, mat[rLight]) // straw ends poking through
			}
		}
		m.FillRect(1, l.matBot+1, W-2, 2, mat[rShade]) // its thickness, seen from the front
		m.HLine(1, W-2, l.matBot+3, mat[rDark])
		outlineRect(m, 0, l.matTop-1, W, l.matBot-l.matTop+6, mat[rOut])
	} else {
		// the headboard: two posts and a panel, its face toward us
		hb := 0
		if kind == BedCanopy {
			hb = 0
		}
		postW := 3
		if kind == BedCot {
			postW = 2
		}
		for _, px := range []int{0, W - postW} {
			m.FillRect(px, hb, postW, l.matTop+5-hb, wood[rBase])
			m.VLine(px, hb, l.matTop+4, wood[rLight])
			m.VLine(px+postW-1, hb, l.matTop+4, wood[rShade])
			m.HLine(px, px+postW-1, hb, wood[rHi]) // the post's cap
		}
		panelTop := hb + 1
		if kind == BedCarved || kind == BedCanopy {
			// an arched, carved board
			for x := postW; x < W-postW; x++ {
				d := math.Abs(float64(x)-float64(W-1)/2) / (float64(W) / 2)
				top := panelTop + int(d*d*3)
				m.VLine(x, top, l.matTop-1, wood[rBase])
				m.Set(x, top, wood[rLight])
			}
			// a carved knot in its middle
			cx := W / 2
			m.Set(cx-1, panelTop+3, wood[rDark])
			m.Set(cx, panelTop+2, wood[rDark])
			m.Set(cx+1, panelTop+3, wood[rDark])
			m.Set(cx, panelTop+4, wood[rHi])
		} else {
			m.FillRect(postW, panelTop+1, W-2*postW, l.matTop-panelTop-1, wood[rBase])
			m.HLine(postW, W-postW-1, panelTop+1, wood[rLight])
			// planks
			for x := postW + 3; x < W-postW-1; x += 4 {
				m.VLine(x, panelTop+2, l.matTop-1, wood[rShade])
			}
		}
		m.HLine(postW, W-postW-1, l.matTop-1, wood[rDark]) // where the board meets the mattress
		// the mattress and the sheet, seen from above
		sheet := linenRamp
		if kind == BedCot {
			sheet = hueRamp(0xd8d4c8)
		}
		m.FillRect(2, l.matTop, W-4, l.matBot-l.matTop+1, sheet[rBase])
		m.VLine(2, l.matTop, l.matBot, sheet[rLight])
		m.VLine(W-3, l.matTop, l.matBot, sheet[rShade])
		// the side rails
		for _, px := range []int{1, W - 2} {
			m.VLine(px, l.matTop, l.matBot, wood[rShade])
		}
		m.VLine(1, l.matTop, l.matBot, wood[rBase])
		// legs under the foot
		for _, px := range []int{0, W - postW} {
			m.FillRect(px, l.footTop+4, postW, l.h-3-(l.footTop+4), wood[rDark])
		}
		outlineRect(m, 0, 0, W, l.footTop+1, wood[rOut])
	}
	// pillows
	for _, cx := range l.slots {
		pw := 12
		if kind == BedChild {
			pw = 10
		}
		if double && kind != BedStraw {
			pw = 13
		}
		paintPillow(m, cx-pw/2, l.pillowTop, pw, l.pillowBot-l.pillowTop+1)
	}
	return m
}

// paintPillow: a plump linen pillow, its corners rounded, its middle
// dented.
func paintPillow(m *Img, x, y, w, h int) {
	p := linenRamp
	m.FillRect(x+1, y, w-2, h, p[rLight])
	m.VLine(x, y+1, y+h-2, p[rLight])
	m.VLine(x+w-1, y+1, y+h-2, p[rBase])
	m.HLine(x+1, x+w-2, y+h-1, p[rShade])
	m.HLine(x+2, x+w-4, y+1, p[rHi])
	// the dent where a head goes
	m.HLine(x+w/2-2, x+w/2+1, y+h/2, p[rBase])
	m.Set(x+w/2-1, y+h/2+1, p[rShade])
	// its outline, softer than wood
	for i := x + 1; i < x+w-1; i++ {
		m.Set(i, y-1, p[rOut]&0xa0ffffff)
		m.Set(i, y+h, p[rDark])
	}
	m.Set(x, y, p[rOut]&0xa0ffffff)
	m.Set(x+w-1, y, p[rOut]&0xa0ffffff)
}

func outlineRect(m *Img, x, y, w, h int, c uint32) {
	// an outline round whatever's been painted inside the box: each empty
	// pixel touching a painted one inside it
	pix := make([]bool, w*h)
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			if m.In(x+i, y+j) && m.At(x+i, y+j)>>24 > 0x80 {
				pix[j*w+i] = true
			}
		}
	}
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			if pix[j*w+i] {
				continue
			}
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				ni, nj := i+d[0], j+d[1]
				if ni >= 0 && nj >= 0 && ni < w && nj < h && pix[nj*w+ni] {
					m.Set(x+i, y+j, c)
					break
				}
			}
		}
	}
}

// sleeperShape: who lies in a sleeping place, as the blanket needs to know
// them: 0 nobody; how wide their shoulders are; how far down their feet
// reach; whether they're on their side (and which way); sitting up.
type sleeperShape struct {
	in       bool
	shoulder int // half-width at the shoulders
	top      int // the blanket's top edge (the chest)
	feet     int // the row of their feet
	side     int // 0 on their back, -1 or 1 curled to that side
	sitting  bool
	arms     uint32 // sleeve colour (0: arms under the covers)
	hands    uint32
}

// paintBedCover: the blanket, shaped over whoever's in the bed, with the
// footboard in front. breath shifts the chest's line a pixel.
func paintBedCover(kind int, double bool, blanket uint32, who []sleeperShape, breath int) *Img {
	l := layoutOf(kind, double)
	m := e.NewImage(l.w, l.h)
	W := l.w
	bl := hueRamp(blanket)
	if kind == BedStraw {
		bl = woolRamp
	}
	top := l.blanketTop
	for _, s := range who {
		if s.in && s.top > 0 && (top == l.blanketTop || s.top < top) {
			top = s.top
		}
	}
	x0, x1 := 1, W-2
	if kind == BedStraw {
		x0, x1 = 1, W-2
	}
	bot := l.matBot + 1
	// the blanket's flat field, falling over the sides
	m.FillRect(x0, top, x1-x0+1, bot-top+1, bl[rBase])
	m.VLine(x0, top, bot, bl[rShade])
	m.VLine(x1, top, bot, bl[rDark])
	// a woven check, in clusters
	for y := top + 3; y < bot-1; y += 4 {
		for x := x0 + 2 + (y/4)%2*2; x < x1-1; x += 4 {
			m.Set(x, y, bl[rShade])
			m.Set(x+1, y, bl[rShade])
		}
	}
	// each sleeper's body under it: the shoulders, the line of the body,
	// the feet; lit from the upper left
	for i, s := range who {
		if !s.in || i >= len(l.slots) {
			continue
		}
		cx := l.slots[i]
		st := s.top + 2 + breath
		feet := min(s.feet, bot-1)
		for y := st; y <= feet; y++ {
			f := float64(y-st) / float64(max(1, feet-st))
			hw := float64(s.shoulder) * (1 - 0.45*f)
			off := float64(s.side) * 2.5 * math.Sin(f*math.Pi) // a curled body bends
			c0 := int(math.Round(float64(cx) + off - hw))
			c1 := int(math.Round(float64(cx) + off + hw))
			for x := c0; x <= c1; x++ {
				if x <= x0 || x >= x1 {
					continue
				}
				c := bl[rBase]
				switch {
				case x == c0:
					c = bl[rLight]
				case x == c0+1 && hw > 3:
					c = bl[rHi]
				case x == c1:
					c = bl[rShade]
				case x == c1-1 && hw > 3:
					c = bl[rBase]
				default:
					c = bl[rLight]
				}
				m.Set(x, y, c)
			}
			// the dip between the body and the bed's edge
			if c1+1 < x1 {
				m.Set(c1+1, y, bl[rShade])
			}
		}
		// the feet: two little rises at the end
		for _, fx := range []int{cx - 2, cx + 1} {
			m.Set(fx, feet-1, bl[rHi])
			m.Set(fx+1, feet-1, bl[rLight])
			m.Set(fx, feet, bl[rLight])
			m.Set(fx+1, feet, bl[rShade])
		}
	}
	// the turned-down sheet along the top edge
	m.HLine(x0, x1, top, linenRamp[rHi])
	m.HLine(x0, x1, top+1, linenRamp[rLight])
	m.HLine(x0+1, x1, top+2, bl[rDark]) // the blanket's edge in the fold's shadow
	// arms resting on the covers
	for i, s := range who {
		if !s.in || s.arms == 0 || s.sitting || i >= len(l.slots) {
			continue
		}
		cx := l.slots[i]
		for _, side := range []int{-1, 1} {
			ax := cx + side*(s.shoulder+1)
			if side < 0 {
				ax -= 1
			}
			ar := hueRamp(s.arms &^ 0xff000000)
			m.FillRect(ax, top+1, 2, 4, ar[rBase])
			m.VLine(ax+1, top+1, top+4, ar[rShade])
			m.FillRect(ax, top+5, 2, 2, s.hands)
			m.Set(ax+1, top+6, e.Shade(s.hands, 0.8))
		}
	}
	// the footboard (or the pallet's front edge), in front of it all
	if kind != BedStraw {
		wood := woodPlain
		switch kind {
		case BedCarved, BedCanopy:
			wood = woodDark
		case BedCot, BedChild:
			wood = woodPale
		}
		postW := 3
		if kind == BedCot {
			postW = 2
		}
		ft := l.footTop
		m.FillRect(0, ft, W, 4, wood[rBase])
		m.HLine(0, W-1, ft, wood[rHi])
		m.HLine(0, W-1, ft+1, wood[rLight])
		m.HLine(0, W-1, ft+3, wood[rShade])
		for _, px := range []int{0, W - postW} {
			m.FillRect(px, ft-2, postW, 6, wood[rBase])
			m.HLine(px, px+postW-1, ft-2, wood[rHi])
			m.VLine(px+postW-1, ft-1, ft+3, wood[rShade])
		}
		for x := postW + 2; x < W-postW-1; x += 4 {
			m.VLine(x, ft+1, ft+3, wood[rShade])
		}
		outlineRect(m, 0, ft-3, W, 8, wood[rOut])
	} else {
		m.HLine(x0, x1, bot+1, bl[rDark])
	}
	return m
}

// bedCanopy: a canopy bed's posts, valance and tied-back curtains, drawn
// in front of the rest (they stand at the bed's corners).
func paintCanopy(double bool) *Img {
	l := layoutOf(BedCanopy, double)
	m := e.NewImage(l.w, l.h+22)
	wood := woodDark
	cl := canopyRamp
	W := l.w
	for _, px := range []int{0, W - 3} {
		m.FillRect(px, 0, 3, l.matTop+24, wood[rBase])
		m.VLine(px, 0, l.matTop+23, wood[rLight])
		m.VLine(px+2, 0, l.matTop+23, wood[rShade])
		// the curtain, gathered and tied at the post
		m.FillRect(px-1+boolInt(px > 0)*1, 6, 3, 12, cl[rBase])
		m.VLine(px, 6, 17, cl[rLight])
		m.HLine(px-1, px+2, 12, e.Hex(0xe8c060)) // the tie
	}
	// the valance across the head
	m.FillRect(0, 0, W, 5, cl[rBase])
	m.HLine(0, W-1, 0, cl[rHi])
	m.HLine(0, W-1, 1, cl[rLight])
	for x := 1; x < W; x += 3 {
		m.Set(x, 5, cl[rShade]) // its scalloped hem
		m.Set(x+1, 5, cl[rBase])
	}
	outlineRect(m, 0, 0, W, 20, cl[rOut])
	return m
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ---------------------------------------------------------------------------
// Which bed is which, and who's in it.

// bedKindOf: what kind of bed this is, by its house and household.
func (w *World) bedKindOf(o *Object) int {
	if o.bedKind > 0 {
		return int(o.bedKind) - 1
	}
	if o.Infirmary || o.Name == "Cot" {
		return BedCot
	}
	if ow := o.Owner; ow != nil && (ow.P != nil && w.isMinor(ow) || ow.NPC != nil && isChild(ow)) {
		return BedChild
	}
	if o.Bld >= 0 && o.Bld < len(w.Buildings) {
		b := w.Buildings[o.Bld]
		if b.Kind == BTavern {
			return BedPlain
		}
		coin := 0
		for _, r := range b.Residents {
			coin += r.Coins
		}
		if b.Owner != nil {
			coin += b.Owner.Coins
		}
		switch {
		case coin >= 1500:
			return BedCanopy
		case coin >= 400:
			return BedCarved
		case coin < 15 && len(b.Residents) > 0:
			return BedStraw
		}
	}
	return BedPlain
}

// bedDouble: a bed for two (by its footprint).
func bedDouble(o *Object) bool { return o.TW >= 2 }

// bedBlanket: the blanket's colour (kept in the bed's own art).
func bedBlanket(o *Object) uint32 {
	if o.Over != nil {
		// the old blanket's middle pixel
		c := o.Over.At(o.Over.W/2, o.Over.H*2/3)
		if c>>24 > 0 {
			return c & 0xffffff
		}
	}
	return 0x3c6eb8
}

var bedArtCache = map[string]*Img{}

func cachedBed(key string, paint func() *Img) *Img {
	if img := bedArtCache[key]; img != nil {
		return img
	}
	if len(bedArtCache) > 4000 {
		bedArtCache = map[string]*Img{}
	}
	img := paint()
	bedArtCache[key] = img
	return img
}

// sleeperIn: who is in a sleeping place now, and how (asleep, getting in,
// sitting up to wake, or sitting up in bed awake).
func (w *World) sleeperIn(o *Object, spot int) *Actor {
	if spot >= len(o.Spots) {
		return nil
	}
	a := o.Spots[spot].Res
	if a == nil || a.Removed || a.Seat != o || a.SeatSpot != spot || a.Map != o.Map {
		return nil
	}
	return a
}

// bedPhase: where someone is in getting into or out of bed, by the clock:
// sitting on the edge, lying down, lying, sitting up, stretching.
const (
	phLying = iota
	phSitEdge
	phLieDown
	phSitUp
	phStretch
)

// bedTransition: how long each step of getting in and out takes (game
// minutes; a minute of the world's clock is about a second of play).
const (
	bedSitT   = 0.45
	bedLieT   = 0.45
	bedRiseT  = 0.6
	bedStretT = 0.8
)

func (w *World) bedPhase(a *Actor) (int, float64) {
	if a.bedIn > 0 {
		since := w.Clock - a.bedIn
		switch {
		case since < 0:
		case since < bedSitT:
			return phSitEdge, since / bedSitT
		case since < bedSitT+bedLieT:
			return phLieDown, (since - bedSitT) / bedLieT
		}
	}
	if a.Seat != nil && !a.Sleeping && a.Seat.Kind == OBed {
		return phSitUp, 1 // awake in bed: sitting up against the headboard
	}
	return phLying, 1
}

// shapeOf: a sleeper as the blanket sees them.
func (w *World) shapeOf(a *Actor, l bedLayout, slot int, phase int) sleeperShape {
	if a == nil || a.Sheet == nil {
		return sleeperShape{}
	}
	m := chibiMetrics(&a.Sheet.Look)
	s := sleeperShape{in: true, shoulder: max(3, m.torsoW/2), side: w.sleepSide(a)}
	headTop := l.pillowTop - 3
	s.top = headTop + m.headH + 1
	s.feet = s.top + m.torsoH + m.legH + 6
	if s.feet > l.matBot-1 {
		s.feet = l.matBot - 1
	}
	if phase == phSitUp {
		s.sitting = true
		s.top = l.blanketTop + 4
		s.feet = l.matBot - 1
	}
	if s.side == 0 {
		lk := &a.Sheet.Look
		s.arms = e.Hex(lk.C1)
		s.hands = e.Hex(lk.Skin)
	}
	return s
}

// sleepSide: on their back, or curled to one side; each sleeper their own
// habit, turning over now and then in the night.
func (w *World) sleepSide(a *Actor) int {
	h := hash01(fmt.Sprintf("sleepside:%d:%d", a.ID, int(w.Clock/90)))
	switch {
	case h < 0.55:
		return 0
	case h < 0.78:
		return -1
	}
	return 1
}

// lyingFrame: a sleeper's head and shoulders as they lie: the front view
// with closed eyes, or the side view, their cheek on the pillow.
func lyingFrame(s *Sheet, side int) *Img {
	if s.lying == nil {
		s.lying = map[int]*Img{}
	}
	if img := s.lying[side]; img != nil {
		return img
	}
	lk := s.Look
	lk.Hat = 0 // nobody sleeps in their hat
	l := &lk
	m := chibiMetrics(l)
	dir := DirDown
	switch side {
	case -1:
		dir = DirLeft
	case 1:
		dir = DirRight
	}
	full := paintChibi(l, dir, Pose{Eyes: 1, HandL: [2]int{0, 1}, HandR: [2]int{0, 1}})
	hipY := m.feet - m.legH
	sy := hipY - m.torsoH + 1
	top := max(0, sy-m.headH-4)
	img := full.Sub(0, top, m.fw, sy+3-top)
	s.lying[side] = img
	return img
}

// bedDraw: one bed, drawn in its layers with whoever's in it.
func (g *Game) bedDraw(view *Img, o *Object, vx0, vy0 int) {
	img, ox, oy := g.bedComposite(o)
	view.Draw(img, ap(o.X)-ox-vx0, ap(o.Y)-oy-vy0)
}

// bedComposite: the bed and its sleepers as one picture, and the point in
// it that stands on the bed's own ground position (both renderers draw it).
func (g *Game) bedComposite(o *Object) (*Img, int, int) {
	w := g.W
	kind := w.bedKindOf(o)
	double := bedDouble(o)
	l := layoutOf(kind, double)
	extra := 0
	if kind == BedCanopy {
		extra = 22
	}
	out := e.NewImage(l.w, l.h+extra)
	bx, by := 0, extra
	view := out
	base := cachedBed(fmt.Sprintf("base:%d:%v", kind, double), func() *Img { return paintBedBase(kind, double) })
	view.Draw(base, bx, by)
	who := make([]sleeperShape, len(l.slots))
	var sleepers []*Actor
	breath := 0
	for i := range l.slots {
		var a *Actor
		if i < len(o.Spots) {
			a = w.sleeperIn(o, i)
		}
		if a == nil || a.Sheet == nil || a.Sheet.Look.Baby == 1 || a.Sheet.Look.Baby == 2 {
			sleepers = append(sleepers, nil)
			continue
		}
		ph, _ := w.bedPhase(a)
		if ph == phSitEdge {
			sleepers = append(sleepers, nil) // still sitting on the edge: drawn as sitting
			continue
		}
		who[i] = w.shapeOf(a, l, i, ph)
		sleepers = append(sleepers, a)
		if a.Sleeping && int((g.Time+float64(a.ID%7))/1.6)%2 == 0 {
			breath = 1
		}
	}
	// the sleepers' heads and shoulders on the pillows
	for i, a := range sleepers {
		if a == nil {
			continue
		}
		s := who[i]
		ph, _ := w.bedPhase(a)
		var img *Img
		var y int
		if ph == phSitUp {
			// sitting up against the headboard, awake (or waking): the hips
			// under the covers, the rest above them
			img = a.Sheet.Frame(AnSit, DirDown, 0, HNone)
			cm := chibiMetrics(&a.Sheet.Look)
			hip := cm.feet - max(2, cm.legH-2)
			y = by + s.top + 3 - hip
		} else {
			img = lyingFrame(a.Sheet, s.side)
			y = by + l.pillowTop - 4
		}
		view.Draw(img, bx+l.slots[i]-img.W/2, y)
	}
	cover := cachedBed(fmt.Sprintf("cover:%d:%v:%x:%v:%d", kind, double, bedBlanket(o), who, breath), func() *Img {
		return paintBedCover(kind, double, bedBlanket(o), who, breath)
	})
	view.Draw(cover, bx, by)
	if kind == BedCanopy {
		can := cachedBed(fmt.Sprintf("canopy:%v", double), func() *Img { return paintCanopy(double) })
		view.Draw(can, bx, by-22)
	}
	// a sleeper's quiet: an occasional small z, never the only sign
	for i, a := range sleepers {
		if a == nil || !a.Sleeping {
			continue
		}
		if ph := int(g.Time*0.5+float64(a.ID%5)) % 6; ph == 0 {
			zx, zy := bx+l.slots[i]+5, by+l.pillowTop-6-int(math.Mod(g.Time*0.5, 1)*5)
			for _, d := range [][2]int{{0, 0}, {1, 0}, {1, -1}, {0, -2}, {1, -2}} {
				if out.In(zx+d[0], zy+d[1]) {
					view.Set(zx+d[0], zy+d[1], e.WithAlpha(0xf0f0ff, 170))
				}
			}
		}
	}
	return out, l.w / 2, l.h - 1 + extra
}

// inBedDrawn: drawn by their bed, not on their own.
func (w *World) inBedDrawn(a *Actor) bool {
	o := a.Seat
	if o == nil || o.Kind != OBed || a.Sheet == nil || a.Sheet.Look.Baby == 1 || a.Sheet.Look.Baby == 2 {
		return false
	}
	ph, _ := w.bedPhase(a)
	return ph != phSitEdge
}

// ---------------------------------------------------------------------------
// The cradle (FIXES §3, §5, §29): a hooded wooden cradle on rockers, a
// small mattress and blanket, and the baby in it, head on the little
// pillow, eyes closed, the blanket tucked round them.

func paintCradleBase() *Img {
	m := e.NewImage(18, 17)
	wood := woodPlain
	// rockers under it, curved, seen at the front
	for x := 1; x < 17; x++ {
		d := math.Abs(float64(x)-8.5) / 8.5
		y := 14 + int(d*d*2)
		m.Set(x, y, wood[rDark])
		m.Set(x, y-1, wood[rShade])
	}
	for x := 1; x < 17; x++ {
		m.Set(x, 16, e.WithAlpha(0x1a1020, 60))
	}
	// the box: sides seen from above, the hood at the head
	m.FillRect(2, 3, 14, 10, wood[rBase])
	m.VLine(2, 3, 12, wood[rLight])
	m.VLine(15, 3, 12, wood[rShade])
	// the hood: an arch of wood over the head end
	m.FillRect(2, 0, 14, 3, wood[rShade])
	m.HLine(3, 14, 0, wood[rLight])
	m.HLine(2, 15, 2, wood[rDark])
	// inside: the mattress
	m.FillRect(4, 3, 10, 9, linenRamp[rBase])
	m.HLine(4, 13, 3, linenRamp[rShade])
	paintPillow(m, 5, 4, 8, 4)
	outlineRect(m, 0, 0, 18, 16, wood[rOut])
	return m
}

func paintCradleCover(occupied bool, blanket uint32) *Img {
	m := e.NewImage(18, 17)
	wood := woodPlain
	bl := hueRamp(blanket)
	top := 9
	m.FillRect(4, top, 10, 12-top, bl[rBase])
	m.HLine(4, 13, top, linenRamp[rHi])
	m.HLine(4, 13, top+1, bl[rLight])
	if occupied {
		// the little body under it
		for y := top + 2; y < 12; y++ {
			m.HLine(7, 10, y, bl[rLight])
			m.Set(11, y, bl[rShade])
		}
	}
	// the front rim, in front of it all
	m.FillRect(2, 12, 14, 2, wood[rBase])
	m.HLine(2, 15, 12, wood[rLight])
	outlineRect(m, 0, 11, 18, 4, wood[rOut])
	return m
}

// cradleDraw: the cradle with whoever sleeps in it.
func (g *Game) cradleDraw(view *Img, o *Object, vx0, vy0 int) {
	img, ox, oy := g.cradleComposite(o)
	view.Draw(img, ap(o.X)-ox-vx0, ap(o.Y)-oy-vy0)
}

func (g *Game) cradleComposite(o *Object) (*Img, int, int) {
	out := e.NewImage(18, 17)
	base := cachedBed("cradle:base", paintCradleBase)
	out.Draw(base, 0, 0)
	var baby *Actor
	if len(o.Spots) > 0 {
		if a := o.Spots[0].Res; a != nil && a.Seat == o && !a.Removed && a.Map == o.Map && a.CarriedBy == nil {
			baby = a
		}
	}
	if baby != nil && baby.Sheet != nil {
		// the head on the little pillow; the rest under the blanket
		lk := &baby.Sheet.Look
		face := cachedBed(fmt.Sprintf("cradleface:%x:%x:%x:%v", lk.Skin, lk.HairC, lk.Eye, baby.Sleeping), func() *Img {
			f := e.NewImage(9, 9)
			babyFace(f, lk, 4, 4, 3, babyPose{asleep: baby.Sleeping})
			f.Outline(e.Hex(0x5a3a3a))
			return f
		})
		out.Draw(face, 5, 2)
	}
	cover := cachedBed(fmt.Sprintf("cradle:cover:%v", baby != nil), func() *Img { return paintCradleCover(baby != nil, 0x8ab0d0) })
	out.Draw(cover, 0, 0)
	return out, 9, 16
}

// inCradleDrawn: a little one drawn as lying in their cradle.
func inCradleDrawn(a *Actor) bool {
	return a.Seat != nil && a.Seat.Kind == OCradle && a.CarriedBy == nil
}
