package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// ---------------------------------------------------------------------------
// Character appearance. Every character sprite in the game is painted from a
// Look at load time: body proportions, face, hair, clothing, hats and held
// items are composed per pose and direction, then outlined.

type Race int

const (
	Human Race = iota
	Sylph
	Stoneborn
	Duskborn
	Lumen
	Wildkin
	Faelorn
	Cinderkin
	Wyrmblood
	Giant
	Hollowborn
	NumRaces
)

var RaceNames = [NumRaces]string{"Human", "Sylph", "Stoneborn", "Duskborn", "Lumen", "Wildkin", "Faelorn", "Cinderkin", "Wyrmblood", "Giant", "Hollowborn"}

var RaceBlurb = [NumRaces]string{
	"Adaptable. Learns every weapon and school of magic a little faster.",
	"Wind-touched folk with gossamer wings. Light on their feet; glide and dash further.",
	"Giant-kin, carved from mountain stock. Huge, tough and strong; mines and lifts with ease.",
	"Shadow-blooded. Regenerate in darkness and wield a corrupting dusk aura.",
	"Light-touched. Heal faster, purify corruption and shine in the dark.",
	"Beastfolk with fox or wolf ears and a tail. Fast, tireless runners with keen senses; trusted by trappers and fishers.",
	"The old woodland people: long-lived, long-eared, slow to trust. Magic comes easily, and the forest heals them.",
	"Horned and ember-skinned, the Cinderkin were born in the Burning of the Weave. Fire-gifted, and blamed for it.",
	"Dragon-blooded, with horns and scales. Natural armour and great strength; children think they're wonderful.",
	"True giants of the northern hills. Enormous, strong and gentle; slow on their feet, hard to knock down.",
	"Rare. Touched by the Hollowing in the womb: pale, violet-veined, unafraid of the blight. Feared by most.",
}

var raceSkins = [NumRaces][]uint32{
	{0xffe0bf, 0xf4c99f, 0xe2ad80, 0xc78c5e, 0xa66d43, 0x7d4e2e, 0x5e3b24},
	{0xeef6e0, 0xf8e2d0, 0xd8ecd6, 0xe9dcf2},
	{0xb7a58f, 0x9a9a8c, 0xc49a7c, 0x8c7f72},
	{0xb7a2c9, 0x8f86a8, 0xc9b6b0, 0x7d6a8c},
	{0xffecd0, 0xf6dcc0, 0xfff4e4, 0xe8cfa8},
	{0xf4c99f, 0xe2ad80, 0xc78c5e, 0xa66d43, 0x7d4e2e},
	{0xf6efe0, 0xe8dcc8, 0xd8c8a8, 0xc8d8c0},
	{0xd07a5a, 0xb85a48, 0x8a4a4a, 0x6a3a3a, 0xc89070},
	{0xb8c8a8, 0x9ab08a, 0xc8b898, 0x8aa0a0},
	{0xe2ad80, 0xc78c5e, 0xa66d43, 0xf4c99f},
	{0xd8d0e8, 0xc0b8d8, 0xe8e0f0},
}

func RaceSkins(r Race) []uint32 { return raceSkins[r] }

const (
	HairShort = iota
	HairMessy
	HairLong
	HairPony
	HairBun
	HairBald
	HairBraid
	HairBob
	HairCurly
	HairMohawk
	HairSwept
	NumHair
)

var HairNames = [NumHair]string{"Short", "Messy", "Long", "Ponytail", "Bun", "Shaved", "Braid", "Bob", "Curly", "Mohawk", "Swept"}

const (
	TopTunic = iota
	TopVest
	TopDress
	TopRobe
	TopApron
	TopArmor
	TopJerkin
	TopCoat
	TopSmock
	NumTops
)

var TopNames = [NumTops]string{"Tunic", "Shirt & vest", "Dress", "Robe", "Apron", "Plate armour", "Leather jerkin", "Long coat", "Smock"}

const (
	HatNone = iota
	HatCap
	HatHood
	HatStraw
	HatChef
	HatHelm
	HatScarf
	HatCirclet
	HatFeather
	HatBandana
	NumHats
)

var HatNames = [NumHats]string{"None", "Cap", "Hood", "Straw hat", "Chef's hat", "Helmet", "Headscarf", "Circlet", "Feathered cap", "Bandana"}

var BeardNames = []string{"None", "Stubble", "Full beard", "Moustache", "Goatee", "Long beard"}
var BuildNames = []string{"Slim", "Average", "Broad", "Stout"}
var HeightNames = []string{"Short", "Average", "Tall"}
var MarkNames = []string{"None", "Scar", "Tattoo", "Freckles", "Race marking"}

type Look struct {
	Race   Race
	Build  int
	Height int
	Child  bool
	Grow   int `json:",omitempty"` // a child's growth: 1 little, 2 middling, 3 nearly grown (0: middling)
	Baby   int `json:",omitempty"` // 1 a swaddled infant, 2 a baby who sits and crawls, 3 a toddler (baby_art.go)
	Elder  bool
	Skin   uint32
	Hair   int
	HairC  uint32
	Eye    uint32
	Beard  int
	Top    int
	C1, C2 uint32
	Pants  uint32
	Boots  uint32
	Hat    int
	HatC   uint32
	Mark   int
	Cape   bool
	CapeC  uint32
	// equipment and condition layers (drawn by the chibi painter)
	Weapon    Held // equipped weapon shown on the hip or back when not in use
	BigWeapon bool // two-handed: carried on the back
	Shield    bool
	ShieldC   uint32
	Bandage   bool
	NoArmL    bool
	NoArmR    bool
	IronArmL  bool
	IronArmR  bool
}

type metrics struct {
	fw, fh, cx, feet                       int
	headW, headH, torsoW, torsoH, legH, aw int
}

func lookMetrics(l *Look) metrics {
	m := metrics{fw: 32, fh: 48, headW: 14, headH: 13, torsoW: 12, torsoH: 10, legH: 9, aw: 3}
	switch l.Build {
	case 0:
		m.torsoW = 10
	case 2:
		m.torsoW = 14
	case 3:
		m.torsoW = 15
		m.legH--
	}
	switch l.Height {
	case 0:
		m.legH -= 2
		m.torsoH--
	case 2:
		m.legH += 2
		m.torsoH++
	}
	if l.Child {
		m.headW, m.headH, m.torsoW, m.torsoH, m.legH = 13, 12, 10, 7, 6
	}
	if l.Race == Stoneborn {
		m.fw, m.fh = 44, 64
		m.headW, m.headH = 17, 15
		m.torsoW += 7
		m.torsoH += 5
		m.legH += 4
		m.aw = 4
	}
	m.cx = m.fw / 2
	m.feet = m.fh - 2
	return m
}

// Held items drawn in a character's hands.
type Held int

const (
	HNone Held = iota
	HHammer
	HSword
	HAxe
	HPick
	HBook
	HMug
	HBread
	HBowl
	HFish
	HLute
	HRod
	HBucket
	HBroom
	HCan
	HBasket
	HStaff
	HTorch
	HDough
	HLetter
	HFlower
	HSpear
	HFists
	HScythe
	HWoodSword
	NumHeld
)

// Pose describes one animation frame.
type Pose struct {
	BodyDY     int
	LegA, LegB int // down/up view: lift in px; side view: forward offset
	HandL      [2]int
	HandR      [2]int
	Eyes       int // 0 open 1 closed 2 happy 3 wide
	Mouth      int // 0 neutral 1 smile 2 open 3 frown
	Brow       int // 0 none 1 angry 2 worried
	Held       Held
	HeldAngle  float64 // for long items, radians in screen space
	HeldInR    bool
	Sit        bool
	Lie        bool
	Bow        int
	Blush      bool
	Glow       bool
	Tears      bool
}

const (
	DirDown = iota
	DirLeft
	DirRight
	DirUp
)

// paintChar renders one frame. Right-facing frames are mirrored left ones.
func paintChar(l *Look, dir int, p Pose) *Img {
	if dir == DirRight {
		return paintChar(l, DirLeft, p).FlippedX()
	}
	m := lookMetrics(l)
	img := e.NewImage(m.fw, m.fh)
	cx := m.cx
	feet := m.feet
	legH := m.legH
	if p.Sit {
		legH = max(3, legH/2)
	}
	hipY := feet - legH
	if p.Sit {
		hipY -= 1
	}
	shoulderY := hipY - m.torsoH + p.BodyDY
	headBottom := shoulderY + 1 + p.Bow
	headTop := headBottom - m.headH + 1
	tw := m.torsoW
	if dir == DirLeft {
		tw = max(m.torsoW-3, 7)
	}
	skin := e.Hex(l.Skin)
	c1, c2 := e.Hex(l.C1), e.Hex(l.C2)
	pants, boots := e.Hex(l.Pants), e.Hex(l.Boots)
	if l.Top == TopArmor {
		pants = e.Hex(0x8a93a0)
	}
	longSkirt := l.Top == TopDress || l.Top == TopRobe

	// cape behind body (down/side)
	if l.Cape && dir != DirUp {
		cc := e.Hex(l.CapeC)
		img.FillRect(cx-tw/2-2, shoulderY+1, tw+4, hipY-shoulderY+4, e.Shade(cc, 0.75))
	}
	// long items held behind the body in back view
	if dir == DirUp && p.Held != HNone {
		drawHeld(img, p, cx+tw/2, hipY-1, dir)
	}

	// far arm in side view
	if dir == DirLeft {
		sx, sy := cx+1, shoulderY+2
		hx, hy := sx+p.HandL[0], hipY+p.HandL[1]
		img.ThickLine(sx, sy, hx, hy, m.aw, e.Shade(sleeveColor(l), 0.7))
		img.FillRect(hx-1, hy-1, m.aw, m.aw, e.Shade(skin, 0.8))
	}

	// legs
	if !longSkirt || p.Sit {
		drawLegs(img, l, m, dir, p, cx, hipY, feet, pants, boots)
	} else {
		// feet peeking under a skirt
		if dir == DirLeft {
			img.FillRect(cx-3-p.LegA, feet-2, 4, 2, boots)
			img.FillRect(cx-2+p.LegA, feet-2, 4, 2, e.Shade(boots, 0.75))
		} else {
			img.FillRect(cx-tw/2+1, feet-2-p.LegA, tw/2-1, 2, boots)
			img.FillRect(cx+1, feet-2-p.LegB, tw/2-1, 2, boots)
		}
	}

	// torso
	drawTorso(img, l, m, dir, p, cx, tw, shoulderY, hipY, feet, c1, c2, skin)

	// near arms
	sl := sleeveColor(l)
	if dir == DirLeft {
		sx, sy := cx-1, shoulderY+2
		hx, hy := sx+p.HandR[0], hipY+p.HandR[1]
		if p.Held != HNone {
			drawHeldBehind(img, p, hx, hy, dir)
		}
		img.ThickLine(sx, sy, hx, hy, m.aw, sl)
		img.FillRect(hx-1, hy-1, m.aw, m.aw, skin)
		if p.Held != HNone {
			drawHeld(img, p, hx, hy, dir)
		}
	} else {
		lsx := cx - tw/2 - 1
		rsx := cx + tw/2
		sy := shoulderY + 2
		lhx, lhy := lsx+p.HandL[0], hipY+p.HandL[1]
		rhx, rhy := rsx+p.HandR[0], hipY+p.HandR[1]
		if dir == DirDown && p.Held != HNone && !p.HeldInR {
			drawHeldBehind(img, p, lhx, lhy, dir)
		}
		img.ThickLine(lsx, sy, lhx, lhy, m.aw, sl)
		img.ThickLine(rsx, sy, rhx, rhy, m.aw, e.Shade(sl, 0.9))
		img.FillRect(lhx-1, lhy-1, m.aw, m.aw, skin)
		img.FillRect(rhx-1, rhy-1, m.aw, m.aw, e.Shade(skin, 0.92))
		if l.Top == TopArmor {
			// pauldrons
			pc := e.Hex(0xc4ccd6)
			shadedRect(img, lsx-2, shoulderY, 5, 4, pc)
			shadedRect(img, rsx-2, shoulderY, 5, 4, pc)
		}
		if dir == DirDown && p.Held != HNone {
			hx, hy := lhx, lhy
			if p.HeldInR {
				hx, hy = rhx, rhy
			}
			drawHeld(img, p, hx, hy, dir)
		}
	}

	// head
	drawHead(img, l, m, dir, p, cx, headTop, skin)

	// cape over back in back view
	if l.Cape && dir == DirUp {
		cc := e.Hex(l.CapeC)
		img.FillRect(cx-tw/2-1, shoulderY+1, tw+2, hipY-shoulderY+4, cc)
		img.FillRect(cx-tw/2-1, shoulderY+1, tw+2, 1, e.Lighten(cc, 0.2))
		for y := shoulderY + 3; y < hipY+4; y += 3 {
			img.FillRect(cx-1, y, 1, 2, e.Shade(cc, 0.8))
		}
	}

	if l.Race == Sylph || l.Race == Lumen {
		drawWings(img, l, dir, cx, shoulderY, p)
	}

	img.Outline(cOutline)
	if p.Glow {
		for i, c := range img.Pix {
			if c>>24 != 0 {
				img.Pix[i] = e.Mix(c, e.Hex(0xfff0a0), 0.25)
			}
		}
	}
	return img
}

func sleeveColor(l *Look) uint32 {
	switch l.Top {
	case TopVest, TopApron, TopJerkin:
		return e.Hex(l.C2)
	case TopArmor:
		return e.Hex(0xaab2be)
	}
	return e.Hex(l.C1)
}

func drawLegs(img *Img, l *Look, m metrics, dir int, p Pose, cx, hipY, feet int, pants, boots uint32) {
	if dir == DirLeft {
		lw := 4
		if l.Race == Stoneborn {
			lw = 6
		}
		if p.Sit {
			// thighs forward, shins down
			img.FillRect(cx-6, hipY, 7, lw, pants)
			img.FillRect(cx-6, hipY+lw-1, lw, feet-hipY-lw+1, pants)
			img.FillRect(cx-7, feet-2, lw+1, 2, boots)
			return
		}
		back := cx - lw/2 + p.LegA
		front := cx - lw/2 - p.LegA
		h := feet - hipY
		img.FillRect(back, hipY, lw, h-2, e.Shade(pants, 0.75))
		img.FillRect(back-1, feet-3, lw+1, 3, e.Shade(boots, 0.75))
		lift := 0
		if p.LegB > 0 {
			lift = p.LegB
		}
		img.FillRect(front, hipY, lw, h-2-lift, pants)
		img.FillRect(front-1, feet-3-lift, lw+1, 3, boots)
		return
	}
	half := m.torsoW / 2
	lw := half - 1
	lx := cx - half + 1
	rx := cx + 1
	if p.Sit {
		img.FillRect(lx, hipY, lw, feet-hipY-2, pants)
		img.FillRect(rx, hipY, lw, feet-hipY-2, e.Shade(pants, 0.9))
		img.FillRect(lx, feet-3, lw, 3, boots)
		img.FillRect(rx, feet-3, lw, 3, boots)
		return
	}
	hL := feet - hipY - p.LegA
	hR := feet - hipY - p.LegB
	shadedRect(img, lx, hipY, lw, hL-2, pants)
	shadedRect(img, rx, hipY, lw, hR-2, e.Shade(pants, 0.92))
	img.FillRect(lx, hipY+hL-3, lw, 3, boots)
	img.FillRect(rx, hipY+hR-3, lw, 3, e.Shade(boots, 0.9))
	if dir == DirDown {
		img.FillRect(lx, hipY+hL-3, lw, 1, e.Lighten(boots, 0.25))
		img.FillRect(rx, hipY+hR-3, lw, 1, e.Lighten(boots, 0.2))
	}
}

func drawTorso(img *Img, l *Look, m metrics, dir int, p Pose, cx, tw, sy, hipY, feet int, c1, c2, skin uint32) {
	x := cx - tw/2
	h := hipY - sy + 1
	switch l.Top {
	case TopDress, TopRobe:
		hem := feet - 1
		if p.Sit {
			hem = hipY + 3
		}
		shadedRect(img, x, sy, tw, h, c1)
		flare := 2
		if l.Top == TopRobe {
			flare = 1
		}
		for y := hipY - 1; y < hem; y++ {
			t := float64(y-hipY) / float64(max(hem-hipY, 1))
			ext := int(t * float64(flare+1))
			w := tw + ext*2
			img.FillRect(x-ext, y, w, 1, c1)
			img.Set(x-ext+w-1, y, e.Shade(c1, 0.75))
			img.Set(x-ext, y, e.Lighten(c1, 0.1))
		}
		img.FillRect(x-flare, hem-1, tw+flare*2, 1, e.Shade(c2, 0.9))
		if l.Top == TopRobe {
			img.FillRect(x, hipY-2, tw, 2, c2)
			if dir == DirDown {
				img.FillRect(cx-1, sy+1, 2, hem-sy-2, e.Shade(c1, 0.85))
			}
		} else {
			img.FillRect(x, hipY-1, tw, 1, c2)
		}
	case TopArmor:
		metal := e.Hex(0xb8c0cc)
		shadedRect(img, x, sy, tw, h, metal)
		img.FillRect(x+1, sy+1, 2, h-3, e.Lighten(metal, 0.35))
		if dir != DirUp {
			img.FillRect(cx-2, sy+2, 4, h+3, c1)
			img.FillRect(cx-2, sy+2, 1, h+3, e.Lighten(c1, 0.2))
			img.Set(cx-1, sy+4, c2)
			img.Set(cx, sy+4, c2)
			img.Set(cx-1, sy+5, c2)
			img.Set(cx, sy+5, c2)
		} else {
			img.FillRect(x+1, sy+1, tw-2, h-2, e.Shade(c1, 0.9))
		}
		img.FillRect(x, hipY-1, tw, 2, e.Hex(0x5a3d26))
	default:
		shadedRect(img, x, sy, tw, h+1, c1)
		switch l.Top {
		case TopVest:
			if dir == DirDown {
				img.FillRect(cx-1, sy, 3, h, c2)
				img.FillRect(x, sy, 2, h, e.Shade(c1, 0.85))
			}
		case TopApron:
			if dir == DirDown {
				shadedRect(img, x+2, sy+3, tw-4, h+3, c2)
				img.Set(x+2, sy+1, c2)
				img.Set(x+2, sy+2, c2)
				img.Set(x+tw-3, sy+1, c2)
				img.Set(x+tw-3, sy+2, c2)
			} else if dir == DirUp {
				img.FillRect(x, hipY-2, tw, 1, c2)
				img.Set(cx, hipY-1, c2)
				img.Set(cx-1, hipY, c2)
				img.Set(cx+1, hipY, c2)
			} else {
				img.FillRect(x, sy+3, 3, h+3, c2)
			}
		case TopJerkin:
			if dir == DirDown {
				for y := sy + 2; y < hipY-1; y += 2 {
					img.Set(cx-1, y, e.Hex(0xe8d8b0))
					img.Set(cx, y+1, e.Hex(0xe8d8b0))
				}
			}
			img.FillRect(x, sy, tw, 1, e.Lighten(c1, 0.15))
		case TopCoat:
			hem := min(hipY+4, feet-3)
			img.FillRect(x, hipY, tw, hem-hipY, c1)
			img.FillRect(x+tw-1, hipY, 1, hem-hipY, e.Shade(c1, 0.75))
			if dir == DirDown {
				img.FillRect(cx-1, sy, 2, hem-sy, c2)
				img.Set(cx-2, sy+3, e.Hex(0xe0c060))
				img.Set(cx-2, sy+6, e.Hex(0xe0c060))
			}
		case TopSmock:
			if dir == DirDown {
				img.FillRect(cx-2, sy, 4, 2, c2)
			}
		}
		if l.Top != TopCoat && l.Top != TopSmock {
			img.FillRect(x, hipY-2, tw, 2, e.Shade(c2, 0.6))
			if dir == DirDown {
				img.Set(cx, hipY-2, e.Hex(0xe0c060))
				img.Set(cx, hipY-1, e.Hex(0xe0c060))
			}
		}
		if l.Top == TopTunic && !p.Sit {
			img.FillRect(x, hipY, tw, 2, c1)
			img.FillRect(x+tw-1, hipY, 1, 2, e.Shade(c1, 0.78))
		}
		if dir == DirDown && (l.Top == TopTunic || l.Top == TopSmock) {
			img.Set(cx-1, sy, skin)
			img.Set(cx, sy, skin)
			img.Set(cx, sy+1, e.Shade(skin, 0.9))
		}
	}
}

func drawHead(img *Img, l *Look, m metrics, dir int, p Pose, cx, top int, skin uint32) {
	hw, hh := m.headW, m.headH
	hx := cx - hw/2
	if dir == DirLeft {
		hw--
		hx = cx - hw/2 - 1
	}
	shadedRect(img, hx, top, hw, hh, skin)
	img.FillRect(hx, top+hh-1, hw, 1, e.Shade(skin, 0.85))
	roundCorners(img, hx, top, hw, hh, 2)
	roundCornersBottom(img, hx, top, hw, hh, 1)
	eyeY := top + hh*6/11
	mouthY := eyeY + 3
	if hh >= 15 {
		mouthY++
	}
	darkSkin := e.Shade(skin, 0.62)
	eyeDark := e.Hex(0x221a26)
	iris := e.Hex(l.Eye)
	if l.Race == Duskborn && (l.Eye == 0xd23c3c || l.Eye == 0xf0c040) {
		iris = e.Lighten(iris, 0.2)
	}
	switch dir {
	case DirDown:
		// ears
		earC := e.Shade(skin, 0.88)
		img.FillRect(hx-1, eyeY-1, 1, 3, earC)
		img.FillRect(hx+hw, eyeY-1, 1, 3, earC)
		if l.Race == Sylph {
			img.Set(hx-2, eyeY-2, earC)
			img.Set(hx-3, eyeY-3, earC)
			img.Set(hx+hw+1, eyeY-2, earC)
			img.Set(hx+hw+2, eyeY-3, earC)
		}
		lx, rx := cx-4, cx+2
		if hw <= 13 {
			lx, rx = cx-4, cx+1
		}
		drawEye(img, lx, eyeY, p.Eyes, eyeDark, iris)
		drawEye(img, rx, eyeY, p.Eyes, eyeDark, iris)
		switch p.Brow {
		case 1:
			img.Set(lx, eyeY-2, eyeDark)
			img.Set(lx+1, eyeY-1, eyeDark)
			img.Set(rx+1, eyeY-2, eyeDark)
			img.Set(rx, eyeY-1, eyeDark)
		case 2:
			img.Set(lx+1, eyeY-2, eyeDark)
			img.Set(lx, eyeY-1, eyeDark)
			img.Set(rx, eyeY-2, eyeDark)
			img.Set(rx+1, eyeY-1, eyeDark)
		}
		if p.Blush || l.Mark == 3 {
			bc := e.Mix(skin, e.Hex(0xe8708a), 0.45)
			if l.Mark == 3 && !p.Blush {
				bc = e.Shade(skin, 0.8)
			}
			img.Set(lx-1, eyeY+2, bc)
			img.Set(rx+2, eyeY+2, bc)
			if l.Mark == 3 {
				img.Set(lx, eyeY+3, bc)
				img.Set(rx+1, eyeY+3, bc)
			}
		}
		switch l.Mark {
		case 1:
			sc := e.Mix(skin, e.Hex(0xc05a5a), 0.5)
			img.Set(lx-1, eyeY-2, sc)
			img.Set(lx, eyeY+2, sc)
			img.Set(lx+1, eyeY+3, sc)
		case 2:
			tc := e.Hex(0x3a5a9a)
			img.Set(rx+2, eyeY+1, tc)
			img.Set(rx+2, eyeY+2, tc)
			img.Set(rx+1, eyeY+3, tc)
		case 4:
			mc := raceMarkColor(l.Race)
			img.Set(cx-1, top+2, e.Hex(mc))
			img.Set(cx, top+2, e.Hex(mc))
			img.Set(lx, eyeY+2, e.Hex(mc))
			img.Set(rx+1, eyeY+2, e.Hex(mc))
		}
		// mouth
		switch p.Mouth {
		case 1:
			img.Set(cx-2, mouthY, darkSkin)
			img.Set(cx-1, mouthY+1, darkSkin)
			img.Set(cx, mouthY+1, darkSkin)
			img.Set(cx+1, mouthY, darkSkin)
		case 2:
			img.FillRect(cx-1, mouthY, 2, 2, e.Hex(0x7a2a2a))
		case 3:
			img.Set(cx-2, mouthY+1, darkSkin)
			img.Set(cx-1, mouthY, darkSkin)
			img.Set(cx, mouthY, darkSkin)
			img.Set(cx+1, mouthY+1, darkSkin)
		default:
			img.FillRect(cx-1, mouthY, 2, 1, darkSkin)
		}
		drawBeard(img, l, dir, hx, hw, top, hh, eyeY, mouthY, cx)
	case DirLeft:
		img.Set(hx-1, eyeY+1, skin)
		img.Set(hx-1, eyeY+2, e.Shade(skin, 0.9))
		ex := hx + 2
		switch p.Eyes {
		case 1:
			img.Set(ex, eyeY+1, eyeDark)
			img.Set(ex+1, eyeY+1, eyeDark)
		case 2:
			img.Set(ex, eyeY+1, eyeDark)
			img.Set(ex+1, eyeY, eyeDark)
		default:
			img.Set(ex, eyeY, eyeDark)
			img.Set(ex, eyeY+1, iris)
			img.Set(ex+1, eyeY, eyeDark)
		}
		if p.Brow == 1 {
			img.Set(ex, eyeY-2, eyeDark)
			img.Set(ex+1, eyeY-1, eyeDark)
		}
		earC := e.Shade(skin, 0.85)
		ear := hx + hw/2 + 1
		img.FillRect(ear, eyeY-1, 2, 3, earC)
		if l.Race == Sylph {
			img.Set(ear+2, eyeY-2, earC)
			img.Set(ear+3, eyeY-3, earC)
		}
		if p.Mouth == 2 {
			img.FillRect(hx, mouthY, 2, 2, e.Hex(0x7a2a2a))
		} else {
			img.FillRect(hx, mouthY, 2, 1, darkSkin)
		}
		if p.Blush {
			img.Set(hx+3, eyeY+2, e.Mix(skin, e.Hex(0xe8708a), 0.45))
		}
		drawBeard(img, l, dir, hx, hw, top, hh, eyeY, mouthY, cx)
	case DirUp:
		img.FillRect(hx-1, eyeY-1, 1, 3, e.Shade(skin, 0.85))
		img.FillRect(hx+hw, eyeY-1, 1, 3, e.Shade(skin, 0.85))
		if l.Race == Sylph {
			img.Set(hx-2, eyeY-2, skin)
			img.Set(hx+hw+1, eyeY-2, skin)
		}
	}
	drawHair(img, l, m, dir, hx, hw, top, hh, eyeY)
	drawHat(img, l, dir, hx, hw, top, hh, eyeY, cx)
	if l.Race == Duskborn {
		hc := e.Hex(0x3a2a3a)
		hornY := top - 1
		if l.Hat == HatNone || l.Hat == HatCirclet {
			if dir == DirLeft {
				img.Set(hx+hw/2, hornY, hc)
				img.Set(hx+hw/2-1, hornY-1, hc)
				img.Set(hx+hw/2-1, hornY-2, e.Lighten(hc, 0.3))
			} else {
				img.Set(hx+2, hornY, hc)
				img.Set(hx+1, hornY-1, hc)
				img.Set(hx+1, hornY-2, e.Lighten(hc, 0.3))
				img.Set(hx+hw-3, hornY, hc)
				img.Set(hx+hw-2, hornY-1, hc)
				img.Set(hx+hw-2, hornY-2, e.Lighten(hc, 0.3))
			}
		}
	}
	if l.Race == Lumen && (l.Hat == HatNone || l.Hat == HatCirclet) {
		gc := e.WithAlpha(e.Hex(0xffe680), 200)
		img.HLine(hx+2, hx+hw-3, top-4, gc)
		img.Set(hx+1, top-3, gc)
		img.Set(hx+hw-2, top-3, gc)
	}
}

func drawEye(img *Img, x, y, state int, dark, iris uint32) {
	switch state {
	case 1:
		img.Set(x, y+1, dark)
		img.Set(x+1, y+1, dark)
	case 2:
		img.Set(x, y+1, dark)
		img.Set(x+1, y, dark)
	case 3:
		img.Set(x, y, dark)
		img.Set(x+1, y, dark)
		img.Set(x, y+1, iris)
		img.Set(x+1, y+1, cWhite)
		img.Set(x, y-1, dark)
	default:
		img.Set(x, y, dark)
		img.Set(x+1, y, dark)
		img.Set(x, y+1, iris)
		img.Set(x+1, y+1, dark)
	}
}

func drawBeard(img *Img, l *Look, dir, hx, hw, top, hh, eyeY, mouthY, cx int) {
	if l.Beard == 0 {
		return
	}
	hc := e.Hex(l.HairC)
	if l.Elder {
		hc = e.Mix(hc, e.Hex(0xe8e8e8), 0.6)
	}
	bottom := top + hh
	switch dir {
	case DirDown:
		switch l.Beard {
		case 1:
			for x := hx + 2; x < hx+hw-2; x += 2 {
				img.Set(x, bottom-2, e.Shade(e.Hex(l.Skin), 0.75))
			}
		case 2, 5:
			img.FillRect(hx+1, eyeY+2, hw-2, bottom-eyeY-1, hc)
			img.FillRect(hx+1, eyeY+2, 1, bottom-eyeY-1, e.Shade(hc, 0.85))
			ext := 1
			if l.Beard == 5 {
				ext = 5
			}
			img.FillRect(hx+3, bottom, hw-6, ext, hc)
			img.FillRect(cx-2, mouthY, 4, 1, e.Shade(hc, 0.55))
		case 3:
			img.FillRect(cx-3, mouthY-1, 6, 1, hc)
			img.Set(cx-3, mouthY, hc)
			img.Set(cx+2, mouthY, hc)
		case 4:
			img.FillRect(cx-1, mouthY+1, 2, bottom-mouthY, hc)
			img.FillRect(cx-2, mouthY-1, 4, 1, hc)
		}
	case DirLeft:
		switch l.Beard {
		case 2, 5:
			img.FillRect(hx, eyeY+2, hw/2+2, bottom-eyeY-1, hc)
			if l.Beard == 5 {
				img.FillRect(hx+1, bottom, 4, 4, hc)
			}
		case 3:
			img.FillRect(hx-1, mouthY-1, 3, 1, hc)
		case 4:
			img.FillRect(hx, mouthY+1, 2, bottom-mouthY, hc)
		}
	}
}

func drawHair(img *Img, l *Look, m metrics, dir, hx, hw, top, hh, eyeY int) {
	if l.Hair == HairBald {
		if dir != DirLeft {
			img.Set(hx+3, top+1, e.Lighten(e.Hex(l.Skin), 0.3))
		}
		return
	}
	if l.Hat == HatHood || l.Hat == HatHelm || l.Hat == HatScarf {
		if l.Hair == HairLong || l.Hair == HairBraid {
			// still show hair falling out of the hood
		} else {
			return
		}
	}
	hc := e.Hex(l.HairC)
	if l.Elder {
		hc = e.Mix(hc, e.Hex(0xe0e0e4), 0.65)
	}
	hl := e.Lighten(hc, 0.22)
	hd := e.Shade(hc, 0.75)
	sh := top + hh + 2 // just below shoulders
	switch dir {
	case DirDown:
		capBottom := top + 3
		switch l.Hair {
		case HairCurly:
			img.FillEllipse(hx-2, top-4, hw+4, 11, hc)
			img.FillRect(hx-2, top+2, 3, 6, hc)
			img.FillRect(hx+hw-1, top+2, 3, 6, hc)
			for i := 0; i < 8; i++ {
				img.Set(hx+(i*5)%hw, top-2+(i*3)%6, hl)
			}
			return
		case HairMohawk:
			img.FillRect(hx+hw/2-2, top-4, 4, 6, hc)
			img.FillRect(hx+hw/2-2, top-4, 1, 6, hl)
			img.FillRect(hx+1, top, hw-2, 2, e.Mix(hd, e.Hex(l.Skin), 0.5))
			return
		}
		img.FillRect(hx, top-1, hw, 4, hc)
		img.FillRect(hx+1, top-2, hw-2, 1, hc)
		img.FillRect(hx-1, top+1, 1, 5, hc)
		img.FillRect(hx+hw, top+1, 1, 5, hc)
		img.FillRect(hx+2, top-1, hw/2, 1, hl)
		// fringe
		for x := hx; x < hx+hw; x++ {
			if (x+top)%3 != 0 {
				img.Set(x, capBottom, hc)
			}
		}
		switch l.Hair {
		case HairMessy:
			for i, x := range []int{hx + 1, hx + 4, hx + 8, hx + hw - 3} {
				img.Set(x, top-3-i%2, hc)
				img.Set(x+1, top-2, hc)
			}
		case HairLong:
			img.FillRect(hx-2, top+1, 3, sh-top+4, hc)
			img.FillRect(hx+hw-1, top+1, 3, sh-top+4, hc)
			img.FillRect(hx-2, top+1, 1, sh-top+4, hd)
		case HairBun:
			img.FillEllipse(hx+hw/2-3, top-6, 7, 6, hc)
			img.Set(hx+hw/2-1, top-5, hl)
		case HairBraid:
			for y := top + 4; y < sh+6; y++ {
				c := hc
				if y%2 == 0 {
					c = hd
				}
				img.FillRect(hx+hw-1, y, 3, 1, c)
			}
		case HairBob:
			img.FillRect(hx-1, top+1, 2, hh-3, hc)
			img.FillRect(hx+hw-1, top+1, 2, hh-3, hc)
		case HairSwept:
			img.FillRect(hx, capBottom, hw/2, 2, hc)
			img.Set(hx, capBottom+2, hc)
		case HairPony:
			img.FillRect(hx+hw-1, top+2, 2, 4, hc)
		}
	case DirUp:
		bottom := top + hh - 3
		switch l.Hair {
		case HairMohawk:
			img.FillRect(hx+hw/2-2, top-4, 4, hh, hc)
			return
		case HairCurly:
			img.FillEllipse(hx-2, top-4, hw+4, hh+4, hc)
			return
		}
		img.FillRect(hx, top-1, hw, bottom-top+1, hc)
		img.FillRect(hx+1, top-2, hw-2, 1, hc)
		img.FillRect(hx+2, top-1, hw/2, 1, hl)
		img.FillRect(hx+hw-2, top, 1, bottom-top, hd)
		switch l.Hair {
		case HairLong:
			img.FillRect(hx-1, top+2, hw+2, sh-top+5, hc)
			img.FillRect(hx+hw-1, top+2, 2, sh-top+5, hd)
		case HairPony:
			img.FillRect(hx+hw/2-1, bottom, 3, 8, hc)
			img.Set(hx+hw/2, bottom, e.Hex(0xc03a3a))
		case HairBun:
			img.FillEllipse(hx+hw/2-3, top-6, 7, 6, hc)
		case HairBraid:
			for y := bottom; y < sh+6; y++ {
				c := hc
				if y%2 == 0 {
					c = hd
				}
				img.FillRect(hx+hw/2-1, y, 3, 1, c)
			}
		case HairBob:
			img.FillRect(hx-1, top+1, hw+2, hh-2, hc)
		}
	case DirLeft:
		mid := hx + hw/2 - 1
		switch l.Hair {
		case HairMohawk:
			img.FillRect(hx+2, top-4, hw-3, 5, hc)
			return
		case HairCurly:
			img.FillEllipse(hx-1, top-4, hw+4, 12, hc)
			img.FillRect(mid, top+2, hw/2+3, 7, hc)
			return
		}
		img.FillRect(hx, top-1, hw+1, 4, hc)
		img.FillRect(hx+1, top-2, hw-1, 1, hc)
		img.FillRect(mid, top, hw-mid+hx+1, hh-4, hc)
		img.FillRect(hx+1, top-1, hw/2, 1, hl)
		img.Set(hx, top+3, hc)
		img.Set(hx+1, top+4, hc)
		switch l.Hair {
		case HairLong:
			img.FillRect(mid+1, top+2, hw-mid+hx+1, sh-top+5, hc)
			img.FillRect(hx+hw, top+2, 1, sh-top+5, hd)
		case HairPony:
			img.FillRect(hx+hw, top+2, 3, 2, hc)
			img.FillRect(hx+hw+1, top+4, 2, 6, hc)
		case HairBun:
			img.FillEllipse(hx+hw-3, top-3, 6, 6, hc)
		case HairBraid:
			for y := top + 4; y < sh+6; y++ {
				c := hc
				if y%2 == 0 {
					c = hd
				}
				img.FillRect(hx+hw-2, y, 3, 1, c)
			}
		case HairBob:
			img.FillRect(mid, top, hw-mid+hx+2, hh-2, hc)
		case HairMessy:
			img.Set(hx+2, top-3, hc)
			img.Set(hx+6, top-3, hc)
			img.Set(hx+hw, top-2, hc)
		}
	}
}

func drawHat(img *Img, l *Look, dir, hx, hw, top, hh, eyeY, cx int) {
	if l.Hat == HatNone {
		return
	}
	c := e.Hex(l.HatC)
	switch l.Hat {
	case HatCap:
		img.FillRect(hx, top-2, hw, 4, c)
		img.FillRect(hx+1, top-3, hw-2, 1, c)
		img.FillRect(hx+2, top-2, hw/2, 1, e.Lighten(c, 0.2))
		switch dir {
		case DirDown:
			img.FillRect(hx-1, top+2, hw+2, 1, e.Shade(c, 0.7))
		case DirLeft:
			img.FillRect(hx-3, top+1, 5, 2, e.Shade(c, 0.8))
		}
	case HatFeather:
		img.FillRect(hx-1, top-2, hw+2, 4, c)
		img.FillRect(hx, top-3, hw-2, 1, c)
		fc := e.Hex(0xf0e0a0)
		for i := 0; i < 6; i++ {
			img.Set(hx+hw-1+i/2, top-3-i, fc)
		}
	case HatHood:
		img.FillRect(hx-2, top-2, hw+4, 6, c)
		switch dir {
		case DirDown:
			img.FillRect(hx-2, top+4, 3, hh-2, c)
			img.FillRect(hx+hw-1, top+4, 3, hh-2, c)
			img.FillRect(hx-1, top+hh, hw+2, 3, c)
		case DirUp:
			img.FillRect(hx-2, top-2, hw+4, hh+4, c)
			img.FillRect(cx-1, top+hh-2, 2, 4, e.Shade(c, 0.8))
		case DirLeft:
			img.FillRect(hx+hw/2-1, top-2, hw/2+4, hh+3, c)
			img.FillRect(hx-1, top-2, 3, 3, c)
		}
		img.FillRect(hx-1, top-2, hw+2, 1, e.Lighten(c, 0.15))
	case HatStraw:
		sc := e.Hex(0xe2c070)
		img.FillEllipse(hx-5, top, hw+10, 5, sc)
		img.FillRect(hx+1, top-4, hw-2, 5, sc)
		img.FillRect(hx+1, top-1, hw-2, 1, c)
		img.HLine(hx-4, hx+hw+3, top+3, e.Shade(sc, 0.8))
	case HatChef:
		wc := e.Hex(0xf4f4f0)
		img.FillRect(hx+1, top-2, hw-2, 3, wc)
		img.FillEllipse(hx-1, top-9, hw+2, 9, wc)
		img.FillRect(hx+1, top, hw-2, 1, e.Hex(0xd0d0c8))
	case HatHelm:
		mc := e.Hex(0xb8c0cc)
		img.FillRect(hx-1, top-3, hw+2, 7, mc)
		img.FillRect(hx, top-4, hw, 1, mc)
		img.FillRect(hx+1, top-3, 3, 4, e.Lighten(mc, 0.35))
		switch dir {
		case DirDown:
			img.FillRect(cx-1, top+3, 2, 4, e.Shade(mc, 0.8))
			img.FillRect(hx-1, top+3, 2, hh-5, mc)
			img.FillRect(hx+hw-1, top+3, 2, hh-5, mc)
		case DirLeft:
			img.FillRect(hx+hw/2, top+3, hw/2+2, hh-5, mc)
		case DirUp:
			img.FillRect(hx-1, top-3, hw+2, hh, mc)
		}
		img.Set(cx, top-5, c)
		img.Set(cx, top-6, c)
	case HatScarf:
		img.FillRect(hx-1, top-2, hw+2, 5, c)
		img.FillRect(hx, top-3, hw, 1, c)
		for x := hx; x < hx+hw; x += 3 {
			img.Set(x, top, e.Lighten(c, 0.3))
		}
		if dir != DirDown {
			img.FillRect(hx+hw-2, top+3, 3, 4, c)
		}
	case HatCirclet:
		gc := e.Hex(0xe8c040)
		img.HLine(hx, hx+hw-1, top+2, gc)
		if dir == DirDown {
			img.Set(cx-1, top+2, c)
			img.Set(cx, top+2, c)
		}
	case HatBandana:
		img.FillRect(hx-1, top, hw+2, 3, c)
		img.Set(hx+2, top+1, e.Lighten(c, 0.4))
		if dir != DirDown {
			img.FillRect(hx+hw, top+2, 3, 2, c)
		}
	}
}

func drawWings(img *Img, l *Look, dir, cx, sy int, p Pose) {
	var wc uint32
	if l.Race == Sylph {
		wc = e.WithAlpha(e.Hex(0xbff0e8), 150)
	} else {
		wc = e.WithAlpha(e.Hex(0xfff4d8), 190)
	}
	flap := p.BodyDY
	switch dir {
	case DirUp:
		for i := 0; i < 7; i++ {
			img.Blend(cx-2-i, sy+1+i/2-flap, wc)
			img.Blend(cx-2-i, sy+2+i/2-flap, wc)
			img.Blend(cx+1+i, sy+1+i/2-flap, wc)
			img.Blend(cx+1+i, sy+2+i/2-flap, wc)
		}
	case DirDown:
		for i := 0; i < 4; i++ {
			img.Blend(cx-8-i, sy-1+i-flap, wc)
			img.Blend(cx+7+i, sy-1+i-flap, wc)
		}
	case DirLeft:
		for i := 0; i < 6; i++ {
			img.Blend(cx+3+i, sy+i/2-flap, wc)
			img.Blend(cx+3+i, sy+1+i/2-flap, wc)
		}
	}
}

// ---------------------------------------------------------------------------
// Held items.

var woodC = e.Hex(0x8a5a32)
var steelC = e.Hex(0xc8d0dc)

func longItem(h Held) bool {
	switch h {
	case HHammer, HSword, HAxe, HPick, HRod, HBroom, HStaff, HTorch, HSpear, HScythe, HWoodSword:
		return true
	}
	return false
}

func drawHeldBehind(img *Img, p Pose, hx, hy, dir int) {}

func drawHeld(img *Img, p Pose, hx, hy, dir int) {
	if longItem(p.Held) {
		drawLong(img, p.Held, hx, hy, p.HeldAngle)
		return
	}
	switch p.Held {
	case HBook:
		img.FillRect(hx-3, hy-4, 7, 6, e.Hex(0x7a2a2a))
		img.FillRect(hx-2, hy-3, 5, 4, e.Hex(0xf2ead2))
		img.Set(hx, hy-3, e.Hex(0xb0a890))
		img.Set(hx, hy-2, e.Hex(0xb0a890))
	case HMug:
		img.FillRect(hx-2, hy-4, 4, 5, e.Hex(0x9a7048))
		img.FillRect(hx-2, hy-5, 4, 1, e.Hex(0xfff8e0))
		img.Set(hx+2, hy-3, e.Hex(0x9a7048))
		img.Set(hx+2, hy-2, e.Hex(0x9a7048))
	case HBread:
		img.FillEllipse(hx-3, hy-3, 7, 4, e.Hex(0xc8883a))
		img.Set(hx-1, hy-3, e.Hex(0xe8b060))
		img.Set(hx+1, hy-3, e.Hex(0xe8b060))
	case HBowl:
		img.FillRect(hx-3, hy-2, 7, 3, e.Hex(0x8a6a4a))
		img.FillRect(hx-2, hy-3, 5, 1, e.Hex(0xc0703a))
	case HFish:
		img.FillRect(hx-3, hy-2, 6, 3, e.Hex(0x8aa8c8))
		img.Set(hx+3, hy-3, e.Hex(0x8aa8c8))
		img.Set(hx+3, hy+1, e.Hex(0x8aa8c8))
		img.Set(hx-2, hy-2, cOutline)
	case HLute:
		img.FillEllipse(hx-4, hy-4, 8, 8, e.Hex(0xb07a40))
		img.FillCircle(hx, hy, 1, e.Hex(0x3a2418))
		img.ThickLine(hx+2, hy-2, hx+8, hy-8, 2, e.Hex(0x6a4428))
	case HBucket:
		img.FillRect(hx-2, hy, 5, 5, e.Hex(0x8a6a4a))
		img.HLine(hx-2, hx+2, hy+2, e.Hex(0x5a5a62))
		img.Set(hx-2, hy-1, e.Hex(0x5a5a62))
		img.Set(hx+2, hy-1, e.Hex(0x5a5a62))
	case HCan:
		img.FillRect(hx-2, hy-1, 5, 4, e.Hex(0x6a8a9a))
		img.Line(hx+3, hy, hx+5, hy-2, e.Hex(0x6a8a9a))
	case HBasket:
		img.FillRect(hx-3, hy-1, 7, 4, e.Hex(0xc49a54))
		img.HLine(hx-3, hx+3, hy, e.Hex(0x9a7038))
		img.Set(hx-1, hy-2, e.Hex(0xd0402a))
		img.Set(hx+1, hy-2, e.Hex(0xe8c040))
	case HDough:
		img.FillEllipse(hx-3, hy-2, 7, 4, e.Hex(0xf0dcb0))
	case HLetter:
		img.FillRect(hx-2, hy-3, 5, 4, e.Hex(0xf4f0e4))
		img.Set(hx, hy-2, e.Hex(0xb83c3c))
	case HFlower:
		img.VLine(hx, hy-5, hy, e.Hex(0x3a8a3a))
		img.FillCircle(hx, hy-6, 1, e.Hex(0xe86a9a))
	}
}

func drawLong(img *Img, h Held, hx, hy int, ang float64) {
	dx, dy := math.Cos(ang), math.Sin(ang)
	pt := func(d float64) (int, int) { return hx + int(math.Round(dx*d)), hy + int(math.Round(dy*d)) }
	switch h {
	case HSword:
		gx, gy := pt(2)
		tx, ty := pt(14)
		img.ThickLine(gx, gy, tx, ty, 2, steelC)
		img.Line(gx, gy, tx, ty, e.Lighten(steelC, 0.4))
		px, py := -dy, dx
		img.Line(gx-int(math.Round(px*3)), gy-int(math.Round(py*3)), gx+int(math.Round(px*3)), gy+int(math.Round(py*3)), e.Hex(0xb08a3a))
		bx, by := pt(-2)
		img.Line(hx, hy, bx, by, e.Hex(0x5a3a22))
	case HWoodSword:
		gx, gy := pt(2)
		tx, ty := pt(13)
		img.ThickLine(gx, gy, tx, ty, 2, e.Hex(0xb08a5a))
		img.Line(gx, gy, tx, ty, e.Hex(0xd0aa78))
		px, py := -dy, dx
		img.Line(gx-int(math.Round(px*2)), gy-int(math.Round(py*2)), gx+int(math.Round(px*2)), gy+int(math.Round(py*2)), e.Hex(0x6a4428))
		bx, by := pt(-2)
		img.Line(hx, hy, bx, by, e.Hex(0x4a3020))
	case HSpear:
		bx, by := pt(-6)
		tx, ty := pt(16)
		img.Line(bx, by, tx, ty, woodC)
		sx, sy := pt(13)
		img.ThickLine(sx, sy, tx, ty, 2, steelC)
	case HHammer, HAxe, HPick:
		bx, by := pt(-1)
		tx, ty := pt(10)
		img.ThickLine(bx, by, tx, ty, 2, woodC)
		px, py := -dy, dx
		hc := e.Hex(0x7a7f8a)
		switch h {
		case HHammer:
			img.ThickLine(tx-int(px*3), ty-int(py*3), tx+int(px*3), ty+int(py*3), 3, hc)
		case HAxe:
			img.ThickLine(tx, ty, tx+int(math.Round(px*4)), ty+int(math.Round(py*4)), 3, steelC)
			img.ThickLine(tx-int(dx*2), ty-int(dy*2), tx+int(math.Round(px*4)), ty+int(math.Round(py*4)), 2, steelC)
		case HPick:
			img.Line(tx-int(math.Round(px*5)), ty-int(math.Round(py*5))+1, tx+int(math.Round(px*5)), ty+int(math.Round(py*5))+1, hc)
			img.Line(tx-int(math.Round(px*4)), ty-int(math.Round(py*4)), tx+int(math.Round(px*4)), ty+int(math.Round(py*4)), hc)
		}
	case HRod:
		tx, ty := pt(16)
		img.Line(hx, hy, tx, ty, woodC)
		img.Line(tx, ty, tx+1, ty+12, e.WithAlpha(cWhite, 140))
	case HBroom:
		tx, ty := pt(12)
		img.Line(hx-int(dx*4), hy-int(dy*4), tx, ty, woodC)
		img.ThickLine(tx, ty, tx+int(dx*3), ty+int(dy*3), 4, e.Hex(0xd0b060))
	case HScythe:
		// a long snath with the blade hung across its end
		bx, by := pt(-6)
		tx, ty := pt(16)
		img.Line(bx, by, tx, ty, woodC)
		gx, gy := pt(4)
		px, py := -dy, dx
		img.Line(gx, gy, gx+int(math.Round(px*2)), gy+int(math.Round(py*2)), woodC) // the grip
		for i := 0; i <= 9; i++ {
			// the blade curves back along the snath
			bxx := float64(tx) + px*float64(i) - dx*float64(i*i)/18
			byy := float64(ty) + py*float64(i) - dy*float64(i*i)/18
			img.Set(int(math.Round(bxx)), int(math.Round(byy)), steelC)
			if i < 7 {
				img.Set(int(math.Round(bxx-dx)), int(math.Round(byy-dy)), e.Shade(steelC, 0.7))
			}
		}
	case HStaff:
		bx, by := pt(-8)
		tx, ty := pt(12)
		img.Line(bx, by, tx, ty, e.Hex(0x6a4428))
		img.FillCircle(tx, ty, 2, e.Hex(0x7ad0f0))
		img.Set(tx-1, ty-1, cWhite)
	case HTorch:
		tx, ty := pt(7)
		img.ThickLine(hx, hy, tx, ty, 2, woodC)
		img.FillCircle(tx, ty-1, 2, e.Hex(0xffb030))
		img.Set(tx, ty-3, e.Hex(0xfff0a0))
	}
}

// ---------------------------------------------------------------------------
// Animation sets.

type Anim int

const (
	AnIdle Anim = iota
	AnWalk
	AnRun
	AnSit
	AnSleep
	AnWork
	AnEat
	AnDrink
	AnRead
	AnPray
	AnTalk
	AnWave
	AnAttack
	AnCast
	AnHurt
	AnDodge
	AnKO
	AnDance
	AnPlay
	AnFish
	AnCarry
	AnSweep
	AnFarm
	AnHeavy
	AnBlock
	AnSitTalk
	AnSitEat
	AnSitDrink
	AnSitRead
	AnNod
	AnShakeHead
	AnShrug
	AnSalute
	AnClap
	AnBeckon
	AnPoint
	AnCheer
	AnSigh
	AnGasp
	AnCoverFace
	AnFacepalm
	AnCrossArms
	AnConfused
	AnCry
	AnSad
	AnAngry
	AnFear
	AnNervous
	AnShy
	AnProud
	AnHug
	AnHandshake
	AnHighFive
	AnHoldHands
	AnPat
	AnYawn
	AnStretch
	AnShiver
	AnWipeBrow
	AnSmile
	AnLaugh
	AnExcited
	AnSurprise
	AnAffection
	AnGrieve
	AnJig
	AnCourtly
	AnRound
	AnStamp
	AnSwim  // strokes, low in the water
	AnRide  // in the saddle, moving with the horse
	AnJump  // crouch and spring
	AnClimb // hands over hands in the branches
	AnCook  // stirring the pot
	NumAnims
)

var animFrames = [NumAnims]int{
	AnIdle: 3, AnWalk: 4, AnRun: 4, AnSit: 2, AnSleep: 1, AnWork: 3, AnEat: 2, AnDrink: 2, AnRead: 2,
	AnPray: 2, AnTalk: 2, AnWave: 2, AnAttack: 4, AnCast: 2, AnHurt: 1, AnDodge: 4, AnKO: 1, AnDance: 4,
	AnPlay: 2, AnFish: 2, AnCarry: 4, AnSweep: 2, AnFarm: 2, AnHeavy: 3, AnBlock: 1,
	AnSitTalk: 2, AnSitEat: 2, AnSitDrink: 2, AnSitRead: 2,
	AnSwim: 4, AnRide: 4, AnJump: 2, AnClimb: 4, AnCook: 4,
}

// AnimFPS is the playback rate per animation.
var AnimFPS = [NumAnims]float64{
	AnIdle: 1.6, AnWalk: 8, AnRun: 12, AnSit: 0.8, AnSleep: 1, AnWork: 4, AnEat: 2.5, AnDrink: 1.5, AnRead: 0.5,
	AnPray: 0.6, AnTalk: 5, AnWave: 4, AnAttack: 16, AnCast: 6, AnHurt: 1, AnDodge: 14, AnKO: 1, AnDance: 5,
	AnPlay: 5, AnFish: 0.7, AnCarry: 8, AnSweep: 3, AnFarm: 2.5, AnHeavy: 10, AnBlock: 1,
	AnSitTalk: 5, AnSitEat: 2.5, AnSitDrink: 1.5, AnSitRead: 0.5,
	AnSwim: 3, AnRide: 8, AnJump: 6, AnClimb: 1.2, AnCook: 3,
}

func animPose(a Anim, f, dir int, held Held) Pose {
	if p, ok := emotePose(a, f, dir); ok {
		return p
	}
	p := Pose{HandL: [2]int{0, 1}, HandR: [2]int{0, 1}}
	side := dir == DirLeft || dir == DirRight
	switch a {
	case AnIdle:
		if f == 1 {
			p.BodyDY = 1
		}
		if f == 2 {
			p.Eyes = 1
		}
	case AnWalk, AnRun, AnCarry:
		amp := 1
		if a == AnRun {
			amp = 2
		}
		switch f {
		case 0:
			p.LegA, p.LegB = 0, 2*amp
			if side {
				p.LegA, p.LegB = 2*amp, 0
			}
			p.HandL = [2]int{0, -amp}
			p.HandR = [2]int{0, 1 + amp}
			if side {
				p.HandR = [2]int{-2 * amp, 0}
				p.HandL = [2]int{2 * amp, 0}
			}
		case 1, 3:
			p.BodyDY = -1
			if side {
				p.LegB = 1
			}
		case 2:
			p.LegA, p.LegB = 2*amp, 0
			if side {
				p.LegA, p.LegB = -2*amp, 1
			}
			p.HandL = [2]int{0, 1 + amp}
			p.HandR = [2]int{0, -amp}
			if side {
				p.HandR = [2]int{2 * amp, 0}
				p.HandL = [2]int{-2 * amp, 0}
			}
		}
		if a == AnCarry {
			p.HandL = [2]int{3, -4}
			p.HandR = [2]int{-3, -4}
			if side {
				p.HandR = [2]int{-3, -4}
			}
			p.Held = held
			p.HeldInR = false
		}
	case AnSit, AnSitTalk, AnSitEat, AnSitDrink, AnSitRead:
		p.Sit = true
		p.HandL = [2]int{1, -1}
		p.HandR = [2]int{-1, -1}
		switch a {
		case AnSit:
			if f == 1 {
				p.Eyes = 1
			}
		case AnSitTalk:
			p.Mouth = 2 * f
			if f == 1 {
				p.HandR = [2]int{1, -4}
			}
		case AnSitEat:
			p.Held = HBread
			if held != HNone {
				p.Held = held
			}
			p.HeldInR = true
			if f == 0 {
				p.HandR = [2]int{-3, -7}
				p.Mouth = 2
			} else {
				p.HandR = [2]int{-2, -2}
			}
		case AnSitDrink:
			p.Held = HMug
			p.HeldInR = true
			if f == 0 {
				p.HandR = [2]int{-3, -8}
				p.Eyes = 1
			} else {
				p.HandR = [2]int{-1, -3}
			}
		case AnSitRead:
			p.Held = HBook
			p.HandL = [2]int{4, -4}
			p.Bow = 1
			if f == 1 {
				p.Eyes = 1
			}
		}
	case AnSleep:
		p.Lie = true
		p.Eyes = 1
	case AnWork, AnSweep, AnFarm, AnHeavy:
		p.Held = held
		p.HeldInR = true
		if side {
			p.HeldInR = false
		}
		raise := []float64{-math.Pi / 2, -math.Pi / 4, math.Pi / 2}
		hand := [][2]int{{0, -10}, {-2, -6}, {-3, -1}}
		if side {
			raise = []float64{-math.Pi/2 + 0.4, -math.Pi * 0.75, math.Pi}
			hand = [][2]int{{2, -10}, {-2, -8}, {-5, -2}}
		}
		if a == AnSweep || a == AnFarm {
			raise = []float64{math.Pi * 0.6, math.Pi * 0.4}
			hand = [][2]int{{-2, -2}, {2, -1}}
			if side {
				raise = []float64{math.Pi * 0.8, math.Pi * 0.6}
				hand = [][2]int{{-3, -2}, {1, -1}}
			}
		}
		i := min(f, len(raise)-1)
		p.HeldAngle = raise[i]
		if side {
			p.HandR = hand[i]
		} else {
			p.HandR = hand[i]
			p.HandL = [2]int{1, 0}
		}
		if f == len(raise)-1 && a != AnSweep && a != AnFarm {
			p.BodyDY = 1
			p.Mouth = 3
		}
		p.Brow = 1
	case AnEat:
		p.Held = HBread
		if held != HNone {
			p.Held = held
		}
		p.HeldInR = true
		if f == 0 {
			p.HandR = [2]int{-3, -7}
			if side {
				p.HandR = [2]int{-4, -7}
			}
			p.Mouth = 2
		} else {
			p.HandR = [2]int{-2, -3}
		}
	case AnDrink:
		p.Held = HMug
		p.HeldInR = true
		if f == 0 {
			p.HandR = [2]int{-3, -8}
			p.Eyes = 1
		} else {
			p.HandR = [2]int{-1, -3}
		}
	case AnRead:
		p.Held = HBook
		p.HandL = [2]int{4, -5}
		p.HandR = [2]int{-4, -5}
		if side {
			p.HandR = [2]int{-4, -5}
		}
		p.Bow = 1
		if f == 1 {
			p.Eyes = 1
		}
	case AnPray:
		p.HandL = [2]int{4, -5}
		p.HandR = [2]int{-4, -5}
		if side {
			p.HandR = [2]int{-3, -5}
		}
		p.Eyes = 1
		p.Bow = 1
		if f == 1 {
			p.BodyDY = 1
		}
	case AnTalk:
		p.Mouth = 2 * f
		if f == 1 {
			p.HandR = [2]int{2, -5}
			if side {
				p.HandR = [2]int{-4, -4}
			}
		}
	case AnWave:
		p.Mouth = 1
		p.Eyes = 2
		p.HandR = [2]int{2, -16 + f*2}
		if side {
			p.HandR = [2]int{-2, -16 + f*2}
		}
	case AnAttack:
		p.Held = held
		p.HeldInR = true
		p.Brow = 1
		p.Mouth = 2
		angs := []float64{-0.4, math.Pi / 2, math.Pi + 0.3, math.Pi * 0.6}
		hand := [][2]int{{3, -7}, {0, 2}, {-5, -2}, {-2, 0}}
		if side {
			angs = []float64{-math.Pi / 2, -math.Pi * 0.9, math.Pi * 0.85, math.Pi * 0.7}
			hand = [][2]int{{3, -10}, {-3, -6}, {-6, -1}, {-3, 0}}
		}
		if dir == DirUp {
			angs = []float64{math.Pi * 0.3, -math.Pi / 2, -math.Pi + 0.3, -math.Pi * 0.6}
			hand = [][2]int{{3, -4}, {0, -10}, {-5, -6}, {-2, -3}}
		}
		p.HeldAngle = angs[f]
		p.HandR = hand[f]
		if f == 1 || f == 2 {
			p.LegA = 1
		}
	case AnCast:
		p.Brow = 1
		p.Mouth = 2
		p.HandL = [2]int{3, -6 - f}
		p.HandR = [2]int{-3, -6 - f}
		if side {
			p.HandR = [2]int{-7, -6}
		}
		p.Glow = f == 1
		if held == HStaff {
			p.Held = HStaff
			p.HeldAngle = -math.Pi / 2
			p.HeldInR = true
		}
	case AnHurt:
		p.Eyes = 1
		p.Mouth = 2
		p.Brow = 2
		p.BodyDY = 1
		p.HandL = [2]int{-1, -3}
		p.HandR = [2]int{1, -3}
	case AnBlock:
		p.Held = held
		p.HeldInR = true
		p.Brow = 1
		p.HeldAngle = 0
		p.HandR = [2]int{-4, -7}
		if side {
			p.HeldAngle = -math.Pi / 2
			p.HandR = [2]int{-5, -6}
		}
		p.HandL = [2]int{4, -6}
	case AnDance:
		p.Mouth = 1
		p.Eyes = 2
		switch f {
		case 0:
			p.HandL = [2]int{-2, -12}
			p.LegA = 2
		case 1:
			p.BodyDY = -1
		case 2:
			p.HandR = [2]int{2, -12}
			p.LegB = 2
		case 3:
			p.BodyDY = -1
		}
	case AnPlay:
		p.Held = HLute
		p.HandL = [2]int{4, -4}
		p.HandR = [2]int{-3, -4 + f}
		p.Mouth = f
		p.Eyes = 2 * f
	case AnFish:
		p.Held = HRod
		p.HeldInR = true
		p.HandR = [2]int{-3, -4}
		p.HeldAngle = -math.Pi*0.35 + float64(f)*0.1
		if side {
			p.HeldAngle = -math.Pi*0.8 + float64(f)*0.1
		}
		if dir == DirUp {
			p.HeldAngle = -math.Pi / 2
		}
	case AnKO:
		p.Eyes = 1
		p.Lie = true
	case AnSwim:
		// arm over arm, the head kept up (the water hides the rest)
		p.BodyDY = 1 + f%2
		strokes := [][2][2]int{{{-2, -18}, {2, 2}}, {{-4, -8}, {4, -8}}, {{-2, 2}, {2, -18}}, {{4, -8}, {-4, -8}}}
		if side {
			strokes = [][2][2]int{{{8, -12}, {-6, 0}}, {{2, -6}, {2, -6}}, {{-6, 0}, {8, -12}}, {{2, -6}, {2, -6}}}
		}
		p.HandL, p.HandR = strokes[f%4][0], strokes[f%4][1]
		p.Mouth = 2 * (f % 2)
	case AnRide:
		// sat astride, hands forward on the reins, rising and falling
		// with the horse's stride
		p.Sit = true
		p.HandL = [2]int{4, -6}
		p.HandR = [2]int{-4, -6}
		if side {
			p.HandL, p.HandR = [2]int{-8, -6}, [2]int{-7, -6}
		}
		p.BodyDY = []int{0, -1, 0, 1}[f%4]
	case AnJump:
		if f == 0 {
			// the crouch before the spring
			p.BodyDY = 2
			p.LegA, p.LegB = 1, 1
			p.HandL, p.HandR = [2]int{-1, 2}, [2]int{1, 2}
		} else {
			// in the air: knees up, arms flung up
			p.BodyDY = -1
			p.LegA, p.LegB = 3, 3
			p.HandL, p.HandR = [2]int{-4, -22}, [2]int{4, -22}
			p.Mouth = 2
			if side {
				p.LegA, p.LegB = 3, -3
				p.HandL, p.HandR = [2]int{6, -20}, [2]int{3, -22}
			}
		}
	case AnClimb:
		// hands over hands, one foot then the other finding a hold
		up := [][2][2]int{{{2, -26}, {-2, -14}}, {{2, -20}, {-2, -20}}, {{2, -14}, {-2, -26}}, {{2, -20}, {-2, -20}}}
		p.HandL, p.HandR = up[f%4][0], up[f%4][1]
		p.LegA, p.LegB = []int{2, 1, 0, 1}[f%4], []int{0, 1, 2, 1}[f%4]
		p.Brow = 2
	case AnCook:
		// stirring the pot: the spoon goes round
		p.Bow = 1
		p.HeldInR = true
		round := [][2]int{{-6, -6}, {-2, -3}, {2, -6}, {-2, -9}}
		if side {
			round = [][2]int{{-8, -6}, {-5, -3}, {-2, -6}, {-5, -9}}
		}
		p.HandR = round[f%4]
		p.HandL = [2]int{1, -1}
		if f%4 == 2 {
			p.Mouth = 1
		}
	}
	return p
}

// Sheet caches painted frames for one Look.
type Sheet struct {
	Look      Look
	frames    map[int][]*Img
	W, H      int
	head      *Img
	faceImg   *Img
	portraits map[int]*Img
	portraitS *Img
	lying     map[int]*Img // lying in bed: on the back, or either side (beds.go)
}

func NewSheet(l Look) *Sheet {
	m := chibiMetrics(&l)
	return &Sheet{Look: l, frames: map[int][]*Img{}, W: m.fw, H: m.fh}
}

// Frame returns one animation frame in art pixels (see AS/RS).
func (s *Sheet) Frame(a Anim, dir int, frame int, held Held) *Img {
	key := (int(a)*int(NumHeld)+int(held))*4 + dir
	if s.Look.Baby == 1 || s.Look.Baby == 2 {
		// a baby is drawn as a baby (baby_art.go)
		if fr := s.frames[key]; len(fr) > 0 {
			return fr[((frame%len(fr))+len(fr))%len(fr)]
		}
		fr := []*Img{s.babyFrame(a, dir, 0), s.babyFrame(a, dir, 1)}
		s.frames[key] = fr
		return fr[((frame%2)+2)%2]
	}
	fr := s.frames[key]
	if fr == nil {
		n := animFrames[a]
		fr = make([]*Img, n)
		for i := 0; i < n; i++ {
			p := animPose(a, i, dir, held)
			if a == AnWork || a == AnAttack || a == AnHeavy || a == AnSweep || a == AnFarm || a == AnBlock || a == AnRide && held != HNone {
				p.Held = held
			}
			switch {
			case a == AnSleep:
				fr[i] = s.lyingHead()
			case a == AnKO:
				fr[i] = rotate90(paintChibi(&s.Look, DirDown, p))
			case a == AnDodge:
				base := paintChibi(&s.Look, dir, Pose{Sit: true, HandL: [2]int{2, -3}, HandR: [2]int{-2, -3}})
				fr[i] = rotateN(base, i)
			default:
				if img := authoredFrame(&s.Look, a, dir, i, held); img != nil {
					fr[i] = img
				} else {
					fr[i] = paintChibi(&s.Look, dir, p)
				}
			}
		}
		s.frames[key] = fr
	}
	if len(fr) == 0 {
		return nil
	}
	return fr[((frame%len(fr))+len(fr))%len(fr)]
}

func (s *Sheet) lyingHead() *Img {
	if s.head == nil {
		s.head = chibiLyingHead(&s.Look)
	}
	return s.head
}

// Portrait returns an enlarged head-and-shoulders crop for dialogue boxes.
func (s *Sheet) Portrait(mouthOpen bool, mood int) *Img {
	p := Pose{HandL: [2]int{0, 1}, HandR: [2]int{0, 1}}
	switch mood {
	case 1:
		p.Mouth, p.Eyes = 1, 2
	case 2:
		p.Mouth, p.Brow = 3, 1
	case 3:
		p.Mouth, p.Brow = 3, 2
	case 4:
		p.Eyes, p.Brow = 3, 2
	}
	if mouthOpen {
		p.Mouth = 2
	}
	key := mood * 2
	if mouthOpen {
		key++
	}
	if s.portraits == nil {
		s.portraits = map[int]*Img{}
	}
	if img := s.portraits[key]; img != nil {
		return img
	}
	small := paintPortrait(&s.Look, p)
	img := e.NewImage(small.W*2, small.H*2)
	img.DrawScaled(small, 0, 0, 2)
	s.portraits[key] = img
	return img
}

// PortraitSmall is the bust at 1x, for the HUD.
func (s *Sheet) PortraitSmall() *Img {
	if s.portraitS == nil {
		s.portraitS = paintPortrait(&s.Look, Pose{})
	}
	return s.portraitS
}

func rotate90(m *Img) *Img {
	out := e.NewImage(m.H, m.W)
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			out.Pix[x*out.W+(m.H-1-y)] = m.Pix[y*m.W+x]
		}
	}
	return out
}

func rotateN(m *Img, n int) *Img {
	n = n % 4
	// keep frame size constant by rotating inside a square canvas
	s := max(m.W, m.H)
	sq := e.NewImage(s, s)
	sq.Draw(m, (s-m.W)/2, s-m.H)
	for i := 0; i < n; i++ {
		sq = rotate90(sq)
	}
	out := e.NewImage(m.W, m.H)
	out.Draw(sq, (m.W-s)/2, m.H-s+4)
	return out
}

// ---------------------------------------------------------------------------
// Wolves (and corrupted wolves).

type WolfSheet struct {
	frames [4][6]*Img // dir x frame: 0-3 run, 4 lunge, 5 hurt
	Native bool
}

func (ws *WolfSheet) frame(dir, f int) *Img { return halfImg(ws.frames[dir][f], ws.Native) }

func NewWolfSheet(fur, dark uint32, eye uint32, corrupt bool) *WolfSheet {
	ws := &WolfSheet{}
	for f := 0; f < 6; f++ {
		side := paintWolfSide(fur, dark, eye, f, corrupt)
		ws.frames[DirLeft][f] = side
		ws.frames[DirRight][f] = side.FlippedX()
		ws.frames[DirDown][f] = paintWolfFront(fur, dark, eye, f, false, corrupt)
		ws.frames[DirUp][f] = paintWolfFront(fur, dark, eye, f, true, corrupt)
	}
	return ws
}

func paintWolfSide(fur, dark, eye uint32, f int, corrupt bool) *Img {
	img := e.NewImage(40, 30)
	fc, dc := e.Hex(fur), e.Hex(dark)
	by := 12
	if f == 4 {
		by = 10
	}
	if f == 1 || f == 3 {
		by--
	}
	// tail
	img.ThickLine(32, by+2, 37, by-2+f%2, 3, dc)
	// legs
	legs := [][2]int{{10, 0}, {14, 0}, {26, 0}, {30, 0}}
	off := [][]int{{-2, 2, 2, -2}, {0, 0, 0, 0}, {2, -2, -2, 2}, {0, 0, 0, 0}, {-4, -3, 4, 4}, {0, 0, 0, 0}}[f]
	for i, l := range legs {
		c := fc
		if i%2 == 1 {
			c = e.Shade(fc, 0.75)
		}
		img.ThickLine(l[0], by+6, l[0]+off[i], 26, 3, c)
	}
	// body
	img.FillEllipse(8, by, 26, 11, fc)
	img.FillEllipse(9, by+5, 24, 6, e.Lighten(fc, 0.18))
	img.FillRect(12, by, 18, 2, dc)
	// head
	hy := by - 5
	if f == 4 {
		hy = by - 2
	}
	img.FillEllipse(1, hy, 13, 10, fc)
	img.FillRect(0, hy+5, 6, 4, e.Lighten(fc, 0.12))
	img.Set(0, hy+5, cOutline)
	img.FillRect(8, hy-3, 3, 4, dc)
	img.FillRect(11, hy-2, 2, 3, dc)
	img.Set(4, hy+3, e.Hex(eye))
	img.Set(5, hy+3, e.Hex(eye))
	if f == 4 {
		img.FillRect(1, hy+8, 5, 2, e.Hex(0x7a2a2a))
		img.Set(2, hy+8, cWhite)
		img.Set(4, hy+8, cWhite)
	}
	if corrupt {
		for i := 0; i < 10; i++ {
			x, y := 8+(i*7)%24, by+(i*5)%9
			img.Set(x, y, e.Hex(0x9a4ad0))
		}
	}
	img.Outline(cOutline)
	if f == 5 {
		for i, c := range img.Pix {
			if c>>24 != 0 {
				img.Pix[i] = e.Mix(c, cWhite, 0.5)
			}
		}
	}
	return img
}

func paintWolfFront(fur, dark, eye uint32, f int, back, corrupt bool) *Img {
	img := e.NewImage(40, 30)
	fc, dc := e.Hex(fur), e.Hex(dark)
	bob := 0
	if f == 1 || f == 3 {
		bob = -1
	}
	lo := []int{2, 0, -2, 0, 0, 0}[f]
	img.ThickLine(14, 18, 14, 27+lo/2, 3, e.Shade(fc, 0.8))
	img.ThickLine(25, 18, 25, 27-lo/2, 3, e.Shade(fc, 0.8))
	img.FillEllipse(11, 9+bob, 18, 15, fc)
	if back {
		img.ThickLine(20, 14, 20+lo, 5, 4, dc)
		img.FillRect(15, 9+bob, 10, 3, dc)
	} else {
		img.FillEllipse(12, 4+bob, 16, 13, fc)
		img.FillRect(12, 1+bob, 4, 5, dc)
		img.FillRect(24, 1+bob, 4, 5, dc)
		img.FillRect(16, 12+bob, 8, 5, e.Lighten(fc, 0.2))
		img.FillRect(19, 12+bob, 2, 2, cOutline)
		img.Set(16, 9+bob, e.Hex(eye))
		img.Set(23, 9+bob, e.Hex(eye))
		if f == 4 {
			img.FillRect(17, 16+bob, 6, 2, e.Hex(0x7a2a2a))
		}
	}
	if corrupt {
		for i := 0; i < 6; i++ {
			img.Set(13+(i*5)%14, 12+(i*3)%8, e.Hex(0x9a4ad0))
		}
	}
	img.Outline(cOutline)
	if f == 5 {
		for i, c := range img.Pix {
			if c>>24 != 0 {
				img.Pix[i] = e.Mix(c, cWhite, 0.5)
			}
		}
	}
	return img
}

// face: head and shoulders from the front, for the HUD.
func (s *Sheet) face() *Img {
	if s.faceImg != nil {
		return s.faceImg
	}
	l := s.Look
	m := chibiMetrics(&l)
	full := paintChibi(&l, DirDown, Pose{})
	hipY := m.feet - m.legH
	sy := hipY - m.torsoH + 1
	top := max(0, sy-m.headH-5)
	cw := 16
	s.faceImg = full.Sub(m.cx-cw/2, top, cw, min(sy+4, full.H)-top)
	return s.faceImg
}
