package game

import (
	"bufio"
	"encoding/json"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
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
	w, h   int
	px     []byte   // palette class per pixel; '.' transparent, '#' a literal colour
	lit    []uint32 // literal colours where px is '#'
	ax, ay int      // anchor, if the manifest gave one
	anchor bool
	src    string // where it came from, for the art report
}

var pxlSprites map[string]*pxlSprite

func (sp *pxlSprite) empty() bool {
	for _, c := range sp.px {
		if c != '.' {
			return false
		}
	}
	return true
}

// Art is loaded in layers, each replacing sprites of the same name from the
// one before: the .pxl sources, then PNG art compiled in from assets/art,
// then PNG art in an "art" folder beside the exe (or in the working
// folder), so new artwork shows up in the game without rebuilding.
func loadPxl() {
	if pxlSprites != nil {
		return
	}
	pxlSprites = map[string]*pxlSprite{}
	loadKeyPalettes()
	files, _ := fs.Glob(assets.FS, "*.pxl")
	for _, f := range files {
		if data, err := assets.FS.ReadFile(f); err == nil {
			parsePxl(string(data), f)
		}
	}
	if sub, err := fs.Sub(assets.FS, "art"); err == nil {
		loadArtDir(sub, "built-in art/")
	}
	for _, dir := range artDirs() {
		loadArtDir(os.DirFS(dir), dir+string(os.PathSeparator))
	}
	stretchBodies()
}

// stretchBodies: the new figures' bodies, made from the hand-drawn ones:
// two more rows through the middle of the body and two more in the legs
// (the stride's shape kept), so a figure stands two tiles tall under the
// smaller heads (figures.pxl). A body someone has drawn as fig_body_... is
// kept as it is.
func stretchBodies() {
	for name, sp := range pxlSprites {
		if !strings.HasPrefix(name, "body_") {
			continue
		}
		fig := "fig_" + name
		if pxlSprites[fig] != nil {
			continue
		}
		rows := make([][]byte, sp.h)
		for y := range rows {
			rows[y] = sp.px[y*sp.w : (y+1)*sp.w]
		}
		has := func(r []byte, c byte) bool {
			for _, b := range r {
				if b == c {
					return true
				}
			}
			return false
		}
		var out [][]byte
		// the legs: rows with trousers in them, or (under a skirt) the
		// first row below the hem
		legRows := map[int]int{}
		var pRows []int
		for y, r := range rows {
			if has(r, 'p') || has(r, 'P') {
				pRows = append(pRows, y)
			}
		}
		switch {
		case len(pRows) == 1:
			legRows[pRows[0]] = 2
		case len(pRows) >= 2:
			legRows[pRows[0]], legRows[pRows[1]] = 1, 1
		default:
			for y := 1; y < len(rows); y++ {
				if has(rows[y], 'b') || has(rows[y], 'B') {
					legRows[y] = 2 // tall boots under the hem
					break
				}
			}
		}
		for y, r := range rows {
			n := 1
			if y == 3 || y == 4 {
				n = 2 // a longer body
			}
			n += legRows[y]
			for k := 0; k < n; k++ {
				out = append(out, r)
			}
		}
		ns := &pxlSprite{w: sp.w, h: len(out), src: sp.src, lit: sp.lit}
		for _, r := range out {
			ns.px = append(ns.px, r...)
		}
		pxlSprites[fig] = ns
	}
}

// figPrefix: the hand-drawn set in use: the new figures' (fig_) or the
// first set's.
func figPrefix() string {
	if sdvFigures {
		return "fig_"
	}
	return ""
}

func parsePxl(data, src string) {
	var name string
	var rows []string
	flush := func() {
		if name != "" && len(rows) > 0 {
			sp := &pxlSprite{w: len(rows[0]), h: len(rows), src: src}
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
	sc := bufio.NewScanner(strings.NewReader(data))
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

// artDirs: the folders searched for replacement art at startup.
func artDirs() []string {
	var out []string
	seen := map[string]bool{}
	add := func(d string) {
		if d == "" {
			return
		}
		if abs, err := filepath.Abs(d); err == nil {
			d = abs
		}
		if st, err := os.Stat(d); err == nil && st.IsDir() && !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	if exe, err := os.Executable(); err == nil {
		add(filepath.Join(filepath.Dir(exe), "art"))
	}
	add("art")
	if d := os.Getenv("EVERWOVEN_ART"); d != "" {
		add(d)
	}
	return out
}

// artManifest describes a sprite sheet: which rectangles are which sprites.
type artManifest struct {
	Image   string `json:"image"`
	Sprites []struct {
		Name       string `json:"name"`
		X, Y, W, H int
		AX         *int `json:"ax"`
		AY         *int `json:"ay"`
	} `json:"sprites"`
}

func loadArtDir(fsys fs.FS, label string) {
	// single sprites: NAME.png
	pngs, _ := fs.Glob(fsys, "*.png")
	sheets := map[string]bool{}
	mans, _ := fs.Glob(fsys, "*.json")
	for _, mf := range mans {
		data, err := fs.ReadFile(fsys, mf)
		if err != nil {
			continue
		}
		var man artManifest
		if json.Unmarshal(data, &man) != nil || man.Image == "" {
			continue
		}
		img := readPNG(fsys, man.Image)
		if img == nil {
			continue
		}
		sheets[man.Image] = true
		for _, s := range man.Sprites {
			sp := spriteFromImage(img, s.Name, s.X, s.Y, s.W, s.H)
			if sp == nil || sp.empty() {
				continue // a blank cell keeps the built-in art
			}
			if s.AX != nil && s.AY != nil {
				sp.ax, sp.ay, sp.anchor = *s.AX, *s.AY, true
			}
			sp.src = label + man.Image
			pxlSprites[s.Name] = sp
		}
	}
	for _, f := range pngs {
		if sheets[f] {
			continue
		}
		img := readPNG(fsys, f)
		if img == nil {
			continue
		}
		name := strings.TrimSuffix(f, ".png")
		if sp := spriteFromImage(img, name, 0, 0, img.Bounds().Dx(), img.Bounds().Dy()); sp != nil && !sp.empty() {
			sp.src = label + f
			pxlSprites[name] = sp
		}
	}
}

func readPNG(fsys fs.FS, name string) image.Image {
	f, err := fsys.Open(name)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

// spriteFromImage turns a rectangle of a PNG into a sprite: key colours of
// the sprite's family become recolourable classes, other colours are kept.
func spriteFromImage(img image.Image, name string, x0, y0, w, h int) *pxlSprite {
	if w <= 0 || h <= 0 {
		return nil
	}
	keys := keyPalFor(name)
	b := img.Bounds()
	sp := &pxlSprite{w: w, h: h, px: make([]byte, w*h), lit: make([]uint32, w*h)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			sp.px[i] = '.'
			X, Y := b.Min.X+x0+x, b.Min.Y+y0+y
			if X >= b.Max.X || Y >= b.Max.Y {
				continue
			}
			r, g, bb, a := img.At(X, Y).RGBA()
			if a < 0x8000 {
				continue
			}
			// un-premultiply
			r, g, bb = r*0xffff/a, g*0xffff/a, bb*0xffff/a
			rgb := [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(bb >> 8)}
			if c, ok := keys[rgb]; ok {
				sp.px[i] = c
				continue
			}
			sp.px[i] = '#'
			sp.lit[i] = 0xff000000 | uint32(rgb[0])<<16 | uint32(rgb[1])<<8 | uint32(rgb[2])
		}
	}
	return sp
}

// key palettes, from assets/palettes.json
var (
	keyPals     map[string]map[[3]uint8]byte
	keyPalRGB   map[string]map[byte]uint32
	keyPrefixes [][2]string
)

func loadKeyPalettes() {
	keyPals = map[string]map[[3]uint8]byte{}
	keyPalRGB = map[string]map[byte]uint32{}
	data, err := assets.FS.ReadFile("palettes.json")
	if err != nil {
		return
	}
	var doc struct {
		Prefixes [][2]string                  `json:"prefixes"`
		Families map[string]map[string][3]int `json:"families"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return
	}
	keyPrefixes = doc.Prefixes
	for fam, cls := range doc.Families {
		m := map[[3]uint8]byte{}
		rgb := map[byte]uint32{}
		for k, v := range cls {
			if len(k) != 1 {
				continue
			}
			m[[3]uint8{uint8(v[0]), uint8(v[1]), uint8(v[2])}] = k[0]
			rgb[k[0]] = 0xff000000 | uint32(v[0])<<16 | uint32(v[1])<<8 | uint32(v[2])
		}
		keyPals[fam] = m
		keyPalRGB[fam] = rgb
	}
}

func artFamily(name string) string {
	for _, p := range keyPrefixes {
		if strings.HasPrefix(name, p[0]) {
			return p[1]
		}
	}
	return ""
}

func keyPalFor(name string) map[[3]uint8]byte { return keyPals[artFamily(name)] }

func pxl(name string) *pxlSprite {
	loadPxl()
	return pxlSprites[name]
}

// artSlug turns a display name into an art slot name: "Marta Hollis" ->
// "marta_hollis".
func artSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteByte('_')
		}
	}
	return strings.Trim(b.String(), "_")
}

// spriteImage renders a sprite in its family's default colours (or as
// painted, for literal art like portraits, icons and props).
func spriteImage(name string) *Img {
	sp := pxl(name)
	if sp == nil {
		return nil
	}
	img := e.NewImage(sp.w, sp.h)
	pal := pxlPalette(keyPalRGB[artFamily(name)])
	drawPxl(img, sp, 0, 0, pal, false, false)
	return img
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
	if l.Top == TopArmor {
		// plate over the tunic shape: steel body and greaves
		c1, pants, boots = e.Hex(0xb4bcc8), e.Hex(0x8a93a0), e.Hex(0x6a7280)
	}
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
	colOf := func(c byte, x, y int) (uint32, bool) {
		if c == '#' {
			return sp.lit[y*sp.w+x], true
		}
		v, ok := pal[c]
		return v, ok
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
				col = e.Hex(pxlInk)
				for _, d := range [4][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
					if n := at(x+d[0], y+d[1]); n != '.' && n != 'k' {
						if b, ok := colOf(n, x+d[0], y+d[1]); ok {
							col = e.Mix(e.Shade(b, 0.45), e.Hex(pxlInk), 0.55)
						}
						break
					}
				}
			} else {
				v, ok := colOf(c, x, y)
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

// hat and beard slots for the Look enums
func hatSlot(h int) string {
	return [...]string{"none", "cap", "hood", "straw", "chef", "helm", "scarf", "circlet", "feather", "bandana", "none", "none"}[h%12]
}

func beardSlot(b int) string {
	return [...]string{"none", "stubble", "full", "moustache", "goatee", "long", "none", "none"}[b%8]
}

func hatPalette(l *Look) pxlPalette {
	hc := e.Hex(l.HatC)
	band := e.Hex(l.C2)
	if l.Hat == HatStraw {
		band = e.Hex(0xc83c32)
	}
	return pxlPalette{'1': e.Shade(hc, 0.55), '2': e.Shade(hc, 0.75), '3': hc, '4': e.Lighten(hc, 0.2),
		'a': band, 'A': e.Shade(band, 0.75), 'u': e.Hex(0xc4ccd8), 'U': e.Hex(0x8c96a6),
		'w': e.Hex(0xf8f8f4), 'W': e.Hex(0xd4d8dc), 'm': e.Hex(0xe8c048), 'M': e.Hex(0xa88a30),
		'r': e.Hex(0xd83040), 'f': e.Hex(0xf0f0e8), 'F': e.Hex(0xc0c0b8)}
}

// Authored heads and bodies, and which Look styles map onto them.

func headStyle(l *Look) string {
	switch l.Hat {
	case HatHelm, HatHood, HatChef, HatScarf:
		if l.Hair != HairLong && l.Hair != HairBraid && l.Hair != HairPony {
			return "bald"
		}
	}
	if sdvFigures {
		// the new figures have a head drawn for each of these
		own := map[int]string{HairPony: "pony", HairBraid: "braid", HairCurly: "curly", HairBob: "bob", HairMohawk: "mohawk"}
		if st, ok := own[l.Hair]; ok && pxl("fig_head_"+st+"_down") != nil {
			return st
		}
	}
	switch l.Hair {
	case HairLong, HairBraid, HairPony, HairBob, HairCurly:
		return "long"
	case HairBald:
		return "bald"
	case HairMessy, HairMohawk:
		return "messy"
	case HairBun:
		return "bun"
	}
	return "short"
}

func bodyStyle(l *Look) string {
	switch l.Top {
	case TopDress, TopRobe:
		return "dress"
	case TopApron, TopSmock:
		return "apron"
	case TopCoat:
		return "" // no hand-drawn coat: the painted one, standing or moving
	}
	return "tunic"
}

func dirName(dir int) string {
	switch dir {
	case DirUp:
		return "up"
	case DirDown:
		return "down"
	case DirRight:
		return "right"
	}
	return "left"
}

// authoredOK: looks the hand-drawn set covers.
func authoredOK(l *Look) bool {
	if raceBig(l.Race) || l.Child || l.NoArmL || l.NoArmR || l.IronArmL || l.IronArmR {
		return false
	}
	return pxl(figPrefix()+"head_"+headStyle(l)+"_down") != nil
}

// authoredHeadOK: a hand-drawn head for the look, on whatever body: the new
// figures' heads go on children's bodies too.
func authoredHeadOK(l *Look) bool {
	if sdvFigures && l.Child && l.Baby == 0 && !raceBig(l.Race) && !l.NoArmL && !l.NoArmR && !l.IronArmL && !l.IronArmR {
		return pxl("fig_head_"+headStyle(l)+"_down") != nil
	}
	return authoredOK(l)
}

// head overlay geometry matching the authored heads, for hats, beards and
// race features that are still drawn by code
func authoredHeadBox(dir, chinY int) (x0, x1, top, y1, eyeY, cx int) {
	cx = 16
	if sdvFigures {
		// the new heads: 14 wide, 15 tall with the hair
		x0, x1 = 10, 22
		if dir == DirLeft {
			x0, x1 = 9, 21
		}
		return x0, x1, chinY - 11, chinY - 1, chinY - 5, cx
	}
	x0, x1 = 9, 22
	if dir == DirLeft {
		x0, x1 = 8, 21
	}
	return x0, x1, chinY - 12, chinY - 1, chinY - 5, cx
}

// Character layout in the 32x32 frame: the head's lowest row (the chin
// outline) stands on row 19 and the body's lowest row (the soles) on row 30,
// both centred on column 16.
const (
	headChinRow = 19
	bodyFootRow = 30
)

func (sp *pxlSprite) lastRow() int {
	for y := sp.h - 1; y >= 0; y-- {
		for x := 0; x < sp.w; x++ {
			if sp.px[y*sp.w+x] != '.' {
				return y
			}
		}
	}
	return sp.h - 1
}

// drawAuthoredHead draws the hand-drawn head with its chin on row chinY,
// plus the hat, beard and race details layered over it.
func drawAuthoredHead(img *Img, l *Look, dir int, chinY int, blink bool) {
	pal := lookPalette(l)
	sp, flip := headSprite(l, dir)
	// taller heads (a bun) grow upward from the same crown line
	drawPxl(img, sp, 16-sp.w/2, chinY-sp.lastRow(), pal, blink, flip)
	// code-drawn details on their own outlined layer
	over := e.NewImage(img.W, img.H)
	x0, x1, top, y1, eyeY, cx := authoredHeadBox(dir, chinY)
	sd := dirName(dir)
	if dir == DirRight {
		sd = "left"
	}
	beard := pxl("beard_" + beardSlot(l.Beard) + "_" + sd)
	hat := pxl("hat_" + hatSlot(l.Hat) + "_" + sd)
	if sdvFigures {
		// the hand-drawn hats and beards fit the first, bigger heads: on the
		// new ones they're drawn to fit
		beard, hat = nil, nil
	}
	if dir != DirUp && l.Beard > 0 {
		if beard != nil {
			drawPxl(img, beard, 8, chinY-4, pal, false, dir == DirRight && pxl("beard_"+beardSlot(l.Beard)+"_right") == nil)
		} else {
			chibiBeard(over, l, dir, x0, x1, top, y1, eyeY, cx)
		}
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
	if hat == nil || l.Hat == HatNone {
		chibiHat(over, l, dir, x0, x1, top-1, y1, eyeY, cx)
	}
	chibiOutline(over)
	img.Draw(over, 0, 0)
	if hat != nil && l.Hat != HatNone {
		drawPxl(img, hat, 6, chinY-17, hatPalette(l), false, dir == DirRight)
	}
}

// paintAuthored builds an overworld frame from the hand-drawn set.
// kind: 0 standing, 1 and 2 the two steps; bob lowers the head (breathing).
func paintAuthored(l *Look, dir, kind, bob int, blink bool) *Img {
	pre := figPrefix()
	if dir == DirRight && pxl(pre+"body_"+bodyStyle(l)+"_right_"+string(rune('0'+kind))) == nil {
		// facing right is facing left mirrored, unless right-facing art was supplied
		return paintAuthored(l, DirLeft, kind, bob, blink).FlippedX()
	}
	img := e.NewImage(32, 32)
	body := pxl(pre + "body_" + bodyStyle(l) + "_" + dirName(dir) + "_" + string(rune('0'+kind)))
	if body == nil {
		return nil
	}
	p := Pose{}
	chin, sy, hipY := figLayout()
	cx := 16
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
	drawPxl(img, body, 16-body.w/2, bodyFootRow-body.lastRow(), lookPalette(l), false, false)
	drawAuthoredHead(img, l, dir, chin+bob, blink)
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
		// on a step the body rises a pixel and the forward foot reaches down
		switch f % 4 {
		case 0:
			return paintAuthored(l, dir, 1, -1, false)
		case 2:
			return paintAuthored(l, dir, 2, -1, false)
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
	full := e.NewImage(sp.w, sp.h)
	drawPxl(full, sp, 0, 0, pal, false, seed%4 >= 2)
	// drop empty rows above the crown (sheet cells are taller than most trees)
	top := 0
	for top < sp.h-1 {
		empty := true
		for x := 0; x < sp.w; x++ {
			if full.At(x, top)>>24 != 0 {
				empty = false
				break
			}
		}
		if !empty {
			break
		}
		top++
	}
	img := e.NewImage(sp.w, sp.h-top)
	img.DrawRegion(full, 0, top, sp.w, sp.h-top, 0, 0)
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
	crown := img.H / 3
	for y := 0; y < crown; y++ {
		for x := img.W - 1; x >= 0; x-- {
			c := uint32(0)
			if x > 0 {
				c = img.At(x-1, y)
			}
			sway.Pix[y*img.W+x] = c
		}
	}
	ax, base := sp.w/2, img.H-2
	for y := img.H - 1; y > 0; y-- {
		if img.At(sp.w/2, y)>>24 != 0 {
			base = y
			break
		}
	}
	if sp.anchor {
		ax, base = sp.ax, sp.ay-top
	}
	return &Art{Frames: []*Img{img, sway}, OX: ax, OY: base, Native: true, Plant: treePlant(kind)}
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
	i := (py%sp.h)*sp.w + px%sp.w
	c := sp.px[i]
	switch c {
	case '#':
		return sp.lit[i], true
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

// ---------------------------------------------------------------------------
// Replacement hooks for art that has no authored sprite yet. Each looks up a
// named slot; if an artist has supplied that slot, it is used everywhere the
// thing is drawn, otherwise the built-in art stays.

var kindSlugs = map[ObjKind]string{
	OFlowers: "flowers", OGrass: "tall_grass", OFence: "fence", OLamp: "lamp", OSack: "sack", OHay: "hay",
	OCart: "cart", OBanner: "banner", OGrave: "grave", ORail: "rail", ORug: "rug", OPlant: "planter",
	OCandle: "candle", ORack: "rack", OBars: "bars", OStage: "stage", ORockWall: "rock_wall", OFire: "fire", ORuin: "ruin",
}

func kindSlug(k ObjKind) string {
	if s, ok := kindSlugs[k]; ok {
		return s
	}
	if n, ok := objNames[k]; ok {
		return artSlug(n)
	}
	return ""
}

var propArtCache = map[string]*Art{}

// propOverride: art for slot prop_<name> (or prop_<name>_0, _1... for
// animation frames). Anchor: the manifest's, else the bottom centre.
func propOverride(slot string) *Art {
	if a, ok := propArtCache[slot]; ok {
		return a
	}
	var frames []*Img
	var sp *pxlSprite
	if s := pxl(slot); s != nil {
		sp = s
		frames = append(frames, spriteImage(slot))
	} else {
		for i := 0; ; i++ {
			n := slot + "_" + itoa(i)
			s := pxl(n)
			if s == nil {
				break
			}
			if sp == nil {
				sp = s
			}
			frames = append(frames, spriteImage(n))
		}
	}
	var a *Art
	if sp != nil {
		ax, ay := sp.w/2, sp.h-1
		if sp.anchor {
			ax, ay = sp.ax, sp.ay
		}
		a = &Art{Frames: frames, OX: ax, OY: ay, Native: true}
	}
	propArtCache[slot] = a
	return a
}

// objOverride: replacement art for an object, by its own name first
// ("prop_fish_stall"), then by its kind ("prop_market_stall").
func objOverride(o *Object) *Art {
	if o.Kind == OTree {
		return nil // trees have their own slots
	}
	if o.Name != "" {
		if a := propOverride("prop_" + artSlug(o.Name)); a != nil {
			return a
		}
	}
	if o.Kind == OFence && o.Var != fenceWorld {
		return nil // hurdles and palisades someone put up: their own look
	}
	if k := kindSlug(o.Kind); k != "" {
		return propOverride("prop_" + k)
	}
	return nil
}

// portraitOverride: portrait_<npc_name> (and _talk while speaking), 80x80.
func portraitOverride(a *Actor, talking bool) *Img {
	if a == nil {
		return nil
	}
	base := "portrait_" + artSlug(a.Name)
	if talking {
		if img := spriteImage(base + "_talk"); img != nil {
			return img
		}
	}
	return spriteImage(base)
}

// actorPortrait is the dialogue portrait for anyone: supplied art if there
// is some, otherwise the built-in one.
func actorPortrait(a *Actor, talking bool, mood int) *Img {
	if img := portraitOverride(a, talking); img != nil {
		return img
	}
	if a == nil || a.Sheet == nil {
		return nil
	}
	return a.Sheet.Portrait(talking, mood)
}

// iconOverride: icon_<item_name>, 16x16.
func iconOverride(id ItemID) *Img {
	if Items[id] == nil {
		return nil
	}
	return spriteImage("icon_" + artSlug(Items[id].Name))
}

// roofOverride: roof_shingle, roof_thatch or roof_slate, recoloured to the
// building's roof colour through the roof key palette.
func roofOverride(st BStyle) *Img {
	name := []string{"roof_shingle", "roof_thatch", "roof_slate"}[st.Roof%3]
	sp := pxl(name)
	if sp == nil {
		return nil
	}
	rc := e.Hex(st.RoofC)
	pal := pxlPalette{'1': e.Shade(rc, 0.52), '2': e.Shade(rc, 0.66), '3': rc, '4': e.Lighten(rc, 0.22),
		'5': e.Lighten(rc, 0.08), '6': e.Shade(rc, 0.88)}
	img := e.NewImage(sp.w, sp.h)
	drawPxl(img, sp, 0, 0, pal, false, false)
	return img
}

// resetArt forgets loaded art so the next lookup reloads every layer (used by
// tests; the game loads art once at startup).
func resetArt() {
	pxlSprites = nil
	petFrameCache = map[string]*Img{}
	boatCache = map[string]*Img{}
	cartCache = map[string]*Img{}
	wildCache = map[string]*Img{}
	propArtCache = map[string]*Art{}
	modelCache = map[string]*mesh3{}
}

// drawAuthoredExpression: the hand-drawn heads have one face; the feelings
// are painted onto it, found from the head's own eyes and mouth: brows
// drawn down in anger or up in worry, eyes creased in a smile or wide in
// fright, a smile, an open mouth or a frown, tears, a flush.
func drawAuthoredExpression(img *Img, l *Look, dir, chinY int, p Pose) {
	if dir == DirUp || p.Eyes == 0 && p.Mouth == 0 && p.Brow == 0 && !p.Blush && !p.Tears {
		return
	}
	sp, flip := headSprite(l, dir)
	if sp == nil {
		return
	}
	ox, oy := 16-sp.w/2, chinY-sp.lastRow()
	pos := func(x, y int) (int, int) {
		if flip {
			x = sp.w - 1 - x
		}
		return ox + x, oy + y
	}
	// the eyes ('e') and the mouth (the 'r' nearest the middle, below the eyes)
	type box struct{ x0, y0, x1, y1 int }
	var eyes []box
	mid := sp.w / 2
	for y := 0; y < sp.h; y++ {
		for x := 0; x < sp.w; x++ {
			if sp.px[y*sp.w+x] != 'e' {
				continue
			}
			placed := false
			for i := range eyes {
				b := &eyes[i]
				if x >= b.x0-1 && x <= b.x1+1 && y <= b.y1+1 {
					b.x0, b.x1, b.y1 = min(b.x0, x), max(b.x1, x), max(b.y1, y)
					placed = true
				}
			}
			if !placed {
				eyes = append(eyes, box{x, y, x, y})
			}
		}
	}
	if len(eyes) == 0 {
		return
	}
	eyeBot := 0
	for _, b := range eyes {
		eyeBot = max(eyeBot, b.y1)
	}
	mx, my, best := -1, -1, 99
	for y := eyeBot + 1; y < sp.h; y++ {
		for x := 0; x < sp.w; x++ {
			if sp.px[y*sp.w+x] == 'r' {
				if d := abs(x - mid); d < best || d == best && y > my {
					mx, my, best = x, y, d
				}
			}
		}
	}
	pal := lookPalette(l)
	skin := pal['s']
	ink := e.Hex(0x2a1c24)
	lip := e.Mix(skin, e.Hex(0x8a2a2a), 0.55)
	set := func(x, y int, c uint32) {
		if x < 0 || y < 0 || x >= sp.w || y >= sp.h || sp.px[y*sp.w+x] == '.' || sp.px[y*sp.w+x] == 'k' {
			return // only on the face itself
		}
		ix, iy := pos(x, y)
		img.Set(ix, iy, c|0xff000000)
	}
	for _, b := range eyes {
		inner := b.x1 // the side toward the nose
		outer := b.x0
		if b.x0 >= mid {
			inner, outer = b.x0, b.x1
		}
		switch p.Brow {
		case 1: // drawn down to the nose: anger
			set(outer, b.y0-2, ink)
			set(inner, b.y0-1, ink)
		case 2: // raised in the middle: worry, grief, fear
			set(inner, b.y0-2, ink)
			set(outer, b.y0-1, ink)
		}
		switch p.Eyes {
		case 2: // creased in a smile
			for y := b.y0; y <= b.y1; y++ {
				for x := b.x0; x <= b.x1; x++ {
					set(x, y, skin)
				}
			}
			for x := b.x0; x <= b.x1; x++ {
				set(x, b.y1-1, ink)
			}
			set(b.x0-1, b.y1, ink)
			set(b.x1+1, b.y1, ink)
		case 3: // wide
			set(outer, b.y0-1, pal['w'])
		}
		if p.Tears {
			set(outer, b.y1+1, e.Hex(0x8cc8ff))
			set(outer, b.y1+2, e.Hex(0x6aa8e8))
		}
	}
	if p.Blush || p.Brow == 1 {
		flush := e.Mix(skin, e.Hex(0xd84a4a), 0.45)
		for _, b := range eyes {
			set(b.x0, b.y1+1, flush)
			set(b.x1, b.y1+1, flush)
		}
	}
	if mx >= 0 {
		l0, l1 := mx, mx
		if mx+1 < sp.w && sp.px[my*sp.w+mx+1] == 'r' {
			l1 = mx + 1
		} else if mx > 0 && sp.px[my*sp.w+mx-1] == 'r' {
			l0 = mx - 1
		}
		switch p.Mouth {
		case 1: // a smile: the corners up
			set(l0-1, my-1, lip)
			set(l1+1, my-1, lip)
		case 2: // open
			for x := l0; x <= l1; x++ {
				set(x, my, e.Hex(0x5a1820))
				set(x, my-1, lip)
			}
		case 3: // a frown: the corners down
			for x := l0; x <= l1; x++ {
				set(x, my, skin)
				set(x, my-1, lip)
			}
			set(l0-1, my, lip)
			set(l1+1, my, lip)
		}
	}
}

// headSprite: the hand-drawn head for a look and a direction (facing right:
// the left one mirrored, unless one was drawn), falling back to the short
// hair.
func headSprite(l *Look, dir int) (*pxlSprite, bool) {
	if sdvFigures {
		// a head someone has drawn and supplied themselves comes first
		if sp := pxl("head_" + headStyle(l) + "_" + dirName(dir)); sp != nil && strings.HasSuffix(sp.src, ".png") {
			return sp, false
		}
	}
	pre := figPrefix() + "head_"
	sp := pxl(pre + headStyle(l) + "_" + dirName(dir))
	flip := false
	if sp == nil && dir == DirRight {
		sp, flip = pxl(pre+headStyle(l)+"_left"), true
	}
	if sp == nil {
		sp, flip = pxl(pre+"short_"+dirName(dir)), false
	}
	if sp == nil {
		sp, flip = pxl(pre+"short_left"), dir == DirRight
	}
	return sp, flip
}

// figLayout: where the hand-drawn figure stands in its frame: the chin's
// row, the shoulders' and the belt's.
func figLayout() (chin, shoulder, hip int) {
	if sdvFigures {
		return 15, 16, 25
	}
	return headChinRow, 20, 27
}
