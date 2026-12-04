package game

import (
	"bufio"
	"io/fs"
	"strings"

	"github.com/b-neless/7ds/assets"
	e "github.com/b-neless/7ds/engine"
)

// Hand-authored pixel art. Sprites in assets/*.pxl are grids of palette
// classes (skin, hair shade, cloth light, outline...) placed pixel by pixel.
// Each character recolours the classes from their Look, the way handheld
// games palette-swap one drawing into many villagers. Outlines are tinted
// toward the colour they border, so hair gets a deep-brown edge and skin a
// warm one instead of flat black.

type pxlSprite struct {
	w, h int
	px   []byte
}

var pxlSprites map[string]*pxlSprite

func loadPxl() {
	if pxlSprites != nil {
		return
	}
	pxlSprites = map[string]*pxlSprite{}
	files, _ := fs.Glob(assets.FS, "*.pxl")
	for _, f := range files {
		data, err := assets.FS.ReadFile(f)
		if err != nil {
			continue
		}
		var name string
		var rows []string
		flush := func() {
			if name != "" && len(rows) > 0 {
				sp := &pxlSprite{w: len(rows[0]), h: len(rows)}
				for _, r := range rows {
					for i := 0; i < sp.w; i++ {
						c := byte('.')
						if i < len(r) {
							c = r[i]
						}
						sp.px = append(sp.px, c)
					}
				}
				pxlSprites[name] = sp
			}
			name, rows = "", nil
		}
		sc := bufio.NewScanner(strings.NewReader(string(data)))
		for sc.Scan() {
			line := strings.TrimRight(sc.Text(), "\r")
			switch {
			case strings.HasPrefix(line, "#"):
			case strings.HasPrefix(line, "@"):
				flush()
				name = strings.Fields(line[1:])[0]
			case strings.TrimSpace(line) == "":
				flush()
			default:
				if name != "" {
					rows = append(rows, strings.TrimSpace(line))
				}
			}
		}
		flush()
	}
}

func pxl(name string) *pxlSprite {
	loadPxl()
	return pxlSprites[name]
}

// pxlPalette maps classes to colours for one character.
type pxlPalette map[byte]uint32

func lookPalette(l *Look) pxlPalette {
	skin, hair := e.Hex(l.Skin), e.Hex(l.HairC)
	c1, c2 := e.Hex(l.C1), e.Hex(l.C2)
	if l.Top == TopJerkin {
		c1, c2 = c2, c1
	}
	blush := e.Mix(skin, e.Hex(0xc84848), 0.42)
	pants, boots := e.Hex(l.Pants), e.Hex(l.Boots)
	return pxlPalette{
		's': skin, 'S': e.Shade(skin, 0.82), 'q': e.Lighten(skin, 0.14), 'r': blush,
		'h': hair, 'H': e.Shade(hair, 0.74), 'j': e.Lighten(hair, 0.26), 'J': e.Shade(hair, 0.55),
		'e': e.Mix(e.Hex(l.Eye), e.Hex(0x1c1626), 0.6), 'w': e.Hex(0xf8f8f8), 'g': e.Hex(0xffffff),
		'c': c1, 'C': e.Shade(c1, 0.76), 'x': e.Lighten(c1, 0.2), 'X': e.Shade(c1, 0.58),
		'a': c2, 'A': e.Shade(c2, 0.8),
		't': e.Hex(0x7a5232), 'T': e.Hex(0x553820), 'm': e.Hex(0xe2bc4c),
		'p': pants, 'P': e.Shade(pants, 0.76),
		'b': boots, 'B': e.Shade(boots, 0.72),
		'f': e.Hex(0x6e5a46),
	}
}

const pxlInk = 0x1e1620

// drawPxl draws a sprite into img at (ox,oy), recoloured, optionally with
// closed eyes, mirrored if flip.
func drawPxl(img *Img, sp *pxlSprite, ox, oy int, pal pxlPalette, blink, flip bool) {
	if sp == nil {
		return
	}
	at := func(x, y int) byte {
		if x < 0 || y < 0 || x >= sp.w || y >= sp.h {
			return '.'
		}
		return sp.px[y*sp.w+x]
	}
	for y := 0; y < sp.h; y++ {
		for x := 0; x < sp.w; x++ {
			c := at(x, y)
			if c == '.' {
				continue
			}
			if blink && c == 'e' && at(x, y+1) == 'e' {
				c = 'S' // the upper half of an eye becomes the closed lid
			}
			var col uint32
			if c == 'k' {
				// outline tinted toward the deepest neighbouring colour
				nb := byte(0)
				for _, d := range [4][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
					if n := at(x+d[0], y+d[1]); n != '.' && n != 'k' {
						nb = n
						break
					}
				}
				col = e.Hex(pxlInk)
				if nb != 0 {
					if b, ok := pal[nb]; ok {
						col = e.Mix(e.Shade(b, 0.45), e.Hex(pxlInk), 0.55)
					}
				}
			} else {
				v, ok := pal[c]
				if !ok {
					continue
				}
				col = v
			}
			dx := x
			if flip {
				dx = sp.w - 1 - x
			}
			img.Set(ox+dx, oy+y, col|0xff000000)
		}
	}
}

// Authored heads and bodies, and which Look styles map onto them.

func headStyle(l *Look) string {
	switch l.Hat {
	case HatHelm, HatHood, HatChef, HatScarf:
		if l.Hair != HairLong && l.Hair != HairBraid && l.Hair != HairPony {
			return "bald"
		}
	}
	switch l.Hair {
	case HairLong, HairBraid, HairPony, HairBob, HairCurly:
		return "long"
	case HairBald:
		return "bald"
	}
	return "short"
}

func bodyStyle(l *Look) string {
	switch l.Top {
	case TopDress, TopRobe:
		return "dress"
	case TopArmor:
		return ""
	case TopApron, TopSmock:
		return "apron"
	}
	return "tunic"
}

func dirName(dir int) string {
	switch dir {
	case DirUp:
		return "up"
	case DirDown:
		return "down"
	}
	return "left"
}

// authoredOK: looks the hand-drawn set covers.
func authoredOK(l *Look) bool {
	if raceBig(l.Race) || l.Child || l.NoArmL || l.NoArmR || l.IronArmL || l.IronArmR {
		return false
	}
	return pxl("head_"+headStyle(l)+"_down") != nil
}

// head overlay geometry matching the authored heads, for hats, beards and
// race features that are still drawn by code
func authoredHeadBox(dir, top int) (x0, x1, y1, eyeY, cx int) {
	cx = 16
	x0, x1 = 9, 22
	if dir == DirLeft {
		x0, x1 = 8, 21
	}
	return x0, x1, top + 11, top + 6, cx
}

// drawAuthoredHead draws the hand-drawn head with its top-left at (7, y)
// plus the hat, beard and race details layered over it. headY is where the
// head sprite's first row lands.
func drawAuthoredHead(img *Img, l *Look, dir int, headY int, blink bool) {
	pal := lookPalette(l)
	name := "head_" + headStyle(l) + "_" + dirName(dir)
	sp := pxl(name)
	if sp == nil {
		sp = pxl("head_short_" + dirName(dir))
	}
	drawPxl(img, sp, 7, headY, pal, blink, false)
	// code-drawn details on their own outlined layer
	over := e.NewImage(img.W, img.H)
	top := headY + 3
	x0, x1, y1, eyeY, cx := authoredHeadBox(dir, top)
	if dir != DirUp {
		chibiBeard(over, l, dir, x0, x1, top, y1, eyeY, cx)
	}
	if l.Race == Duskborn && l.Hat != HatHelm && l.Hat != HatHood {
		hc := e.Hex(0x3a2a3a)
		if dir == DirDown || dir == DirUp {
			over.Set(x0+2, top-3, hc)
			over.Set(x0+1, top-4, hc)
			over.Set(x1-2, top-3, hc)
			over.Set(x1-1, top-4, hc)
		} else {
			over.Set(x0+4, top-3, hc)
			over.Set(x0+5, top-4, hc)
		}
	}
	if l.Race == Sylph {
		sk, sk2 := e.Hex(l.Skin), e.Shade(e.Hex(l.Skin), 0.86)
		ey := eyeY
		if dir == DirDown {
			over.Set(x0-2, ey, sk)
			over.Set(x0-3, ey-1, sk)
			over.Set(x1+2, ey, sk2)
			over.Set(x1+3, ey-1, sk2)
		} else if dir == DirLeft {
			over.Set(x1-3, ey, sk2)
			over.Set(x1-2, ey-1, sk2)
		}
	}
	paintRaceFeatures(over, l, dir, x0, x1, top, y1, eyeY, cx)
	chibiHat(over, l, dir, x0, x1, top-1, y1, eyeY, cx)
	chibiOutline(over)
	img.Draw(over, 0, 0)
}

// paintAuthored builds an overworld frame from the hand-drawn set.
// kind: 0 standing, 1 and 2 the two steps; bob lowers the head (breathing).
func paintAuthored(l *Look, dir, kind, bob int, blink bool) *Img {
	if dir == DirRight {
		return paintAuthored(l, DirLeft, kind, bob, blink).FlippedX()
	}
	img := e.NewImage(32, 32)
	body := pxl("body_" + bodyStyle(l) + "_" + dirName(dir) + "_" + string(rune('0'+kind)))
	if body == nil {
		return nil
	}
	p := Pose{}
	cx, hipY, sy := 16, 25, 18
	// behind the body
	back := e.NewImage(32, 32)
	if l.Race == Sylph || l.Race == Lumen {
		chibiWings(back, l, dir, cx, sy, p)
	}
	if dir != DirUp {
		paintTail(back, l, dir, cx, hipY, p)
		if l.Cape {
			cc := e.Shade(e.Hex(l.CapeC), 0.72)
			if dir == DirLeft {
				for y := sy + 1; y <= hipY+2; y++ {
					back.FillRect(19, y, 2+(y-sy)/3, 1, cc)
				}
			} else {
				back.FillRect(9, sy+1, 14, hipY-sy+3, cc)
			}
		}
		chibiSheathed(back, l, dir, cx, 10, 21, sy, hipY, true)
	}
	chibiOutline(back)
	img.Draw(back, 0, 0)
	drawPxl(img, body, 7, 17, lookPalette(l), false, false)
	drawAuthoredHead(img, l, dir, 3+bob, blink)
	// over the back, or the shield in front
	front := e.NewImage(32, 32)
	if dir == DirUp {
		if l.Cape {
			cc := e.Hex(l.CapeC)
			front.FillRect(9, sy+1, 14, hipY-sy+3, cc)
			front.FillRect(9, sy+1, 14, 1, e.Lighten(cc, 0.18))
			front.FillRect(cx, sy+3, 1, hipY-sy, e.Shade(cc, 0.8))
		}
		chibiSheathed(front, l, dir, cx, 10, 21, sy, hipY, false)
		if l.Shield {
			chibiShield(front, cx-3, sy+1, l)
		}
	} else if l.Shield && dir == DirDown {
		chibiShield(front, 7, 21, l)
	}
	chibiOutline(front)
	img.Draw(front, 0, 0)
	if l.Race == Lumen {
		for i, c := range img.Pix {
			if c>>24 != 0 {
				img.Pix[i] = e.Mix(c, e.Hex(0xfff0a0), 0.12)
			}
		}
	}
	return img
}

// authoredFrame returns the hand-drawn frame for the everyday animations
// (standing, walking, running, talking), or nil to fall back.
func authoredFrame(l *Look, a Anim, dir, f int, held Held) *Img {
	if held != HNone || !authoredOK(l) || bodyStyle(l) == "" {
		return nil
	}
	switch a {
	case AnIdle:
		return paintAuthored(l, dir, 0, btoi(f == 1), f == 2)
	case AnTalk:
		return paintAuthored(l, dir, 0, 0, false)
	case AnWalk, AnRun:
		switch f % 4 {
		case 0:
			return paintAuthored(l, dir, 1, 0, false)
		case 2:
			return paintAuthored(l, dir, 2, 0, false)
		}
		return paintAuthored(l, dir, 0, 0, false)
	}
	return nil
}

// authoredTree returns the hand-drawn tree for a kind, or nil. The leaf
// classes map onto the kind's colour ramp so the seasonal recolouring that
// turns oaks gold in autumn and white in winter keeps working.
func authoredTree(kind int, seed uint32) *Art {
	var name string
	ramp := oakRamp
	switch kind {
	case 1:
		name, ramp = "tree_pine_", pineRamp
	case 2:
		name, ramp = "tree_birch_", birchRamp
	case 4:
		name, ramp = "tree_round_", autumnRamp
	default:
		name = "tree_round_"
	}
	sp := pxl(name + string(rune('0'+seed%2)))
	if sp == nil {
		return nil
	}
	pal := pxlPalette{'1': ramp[0], '2': ramp[1], '3': ramp[2], '4': ramp[3],
		't': e.Hex(0x8a5a34), 'T': e.Hex(0x5e3c24), 'a': e.Hex(0xece8dc), 'A': e.Hex(0xb8b4a8), 'n': e.Hex(0x3c3c42)}
	img := e.NewImage(sp.w, sp.h)
	drawPxl(img, sp, 0, 0, pal, false, seed%4 >= 2)
	if kind == 3 {
		// apples among the leaves
		for i, pt := range [][2]int{{9, 12}, {19, 10}, {14, 18}, {23, 20}, {7, 22}, {17, 25}, {11, 28}, {21, 29}} {
			if img.At(pt[0], pt[1])>>24 != 0 && img.At(pt[0]+1, pt[1])>>24 != 0 {
				c := e.Hex(0xd8342a)
				if i%3 == 0 {
					c = e.Hex(0xe8a030)
				}
				img.Set(pt[0], pt[1], c)
				img.Set(pt[0]+1, pt[1], e.Shade(c, 0.75))
				img.Set(pt[0], pt[1]-1, e.Lighten(c, 0.35))
			}
		}
	}
	// a second frame with the crown leaning a pixel in the wind
	sway := e.NewImage(img.W, img.H)
	sway.Draw(img, 0, 0)
	top := img.H / 3
	for y := 0; y < top; y++ {
		for x := img.W - 1; x >= 0; x-- {
			c := uint32(0)
			if x > 0 {
				c = img.At(x-1, y)
			}
			sway.Pix[y*img.W+x] = c
		}
	}
	base := sp.h - 2
	for y := sp.h - 1; y > 0; y-- {
		if img.At(sp.w/2, y)>>24 != 0 {
			base = y
			break
		}
	}
	return &Art{Frames: []*Img{img, sway}, OX: sp.w / 2, OY: base, Native: true, Plant: treePlant(kind)}
}

// pxl2x renders an authored sprite at double size, so it can stand in for
// any prop painted for the old 2x pipeline: the halving step picks each 2x2
// block's colour, giving back the authored pixels exactly.
func pxl2x(name string, pal pxlPalette, flip bool) *Img {
	sp := pxl(name)
	if sp == nil {
		return nil
	}
	n := e.NewImage(sp.w, sp.h)
	drawPxl(n, sp, 0, 0, pal, false, flip)
	out := e.NewImage(sp.w*2, sp.h*2)
	out.DrawScaled(n, 0, 0, 2)
	return out
}

func leafPal(ramp [4]uint32) pxlPalette {
	return pxlPalette{'1': ramp[0], '2': ramp[1], '3': ramp[2], '4': ramp[3],
		't': e.Hex(0x8a5a34), 'T': e.Hex(0x5e3c24), 'a': e.Hex(0xece8dc), 'A': e.Hex(0xb8b4a8), 'n': e.Hex(0x3c3c42)}
}

// tilePx samples an authored 16x16 ground tile at a world pixel, mapping
// its classes 1-4 onto the given ramp; ok is false if there is no tile.
func tilePx(name string, px, py int, r1, r2, r3, r4 uint32) (uint32, bool) {
	sp := pxl(name)
	if sp == nil {
		return 0, false
	}
	c := sp.px[(py%sp.h)*sp.w+px%sp.w]
	switch c {
	case '1':
		return r1, true
	case '2':
		return r2, true
	case '3':
		return r3, true
	case '4':
		return r4, true
	}
	return 0, false
}
