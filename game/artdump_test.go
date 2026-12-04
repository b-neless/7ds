package game

import (
	"os"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

func TestArtDumpChars(t *testing.T) {
	if os.Getenv("ARTDUMP") == "" {
		t.Skip("set ARTDUMP=1")
	}
	looks := []Look{
		{Race: Human, Build: 1, Height: 1, Skin: 0xf4c99f, Hair: HairMessy, HairC: 0xd0692e, Eye: 0x3a7bd5, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x5a4a3a, Boots: 0x3a2a22},
		{Race: Human, Build: 2, Height: 2, Skin: 0xc78c5e, Hair: HairShort, HairC: 0x2b2424, Eye: 0x5a3a22, Beard: 2, Top: TopApron, C1: 0x8a5a36, C2: 0xe8e0cc, Pants: 0x3a3a44, Boots: 0x2a2020},
		{Race: Human, Build: 0, Height: 1, Skin: 0xffe0bf, Hair: HairLong, HairC: 0xe8c46a, Eye: 0x3a9a55, Top: TopDress, C1: 0xb83c3c, C2: 0xe8e0cc, Pants: 0x5a4a3a, Boots: 0x5a3a2a},
		{Race: Stoneborn, Build: 2, Height: 1, Skin: 0xb7a58f, Hair: HairBun, HairC: 0x4a3222, Eye: 0xd0901e, Top: TopArmor, C1: 0x3c6eb8, C2: 0xe0c060, Pants: 0x5a4a3a, Boots: 0x3a2a22, Hat: HatNone},
		{Race: Sylph, Build: 0, Height: 1, Skin: 0xeef6e0, Hair: HairBob, HairC: 0x4fa36a, Eye: 0x3a9a55, Top: TopRobe, C1: 0x3aa0a8, C2: 0xe0c060, Pants: 0x5a4a3a, Boots: 0x3a2a22, Hat: HatCirclet, HatC: 0x3a7bd5},
		{Race: Duskborn, Build: 1, Height: 2, Skin: 0xb7a2c9, Hair: HairSwept, HairC: 0xc7cfd8, Eye: 0xd23c3c, Top: TopCoat, C1: 0x1f2a44, C2: 0xb83c3c, Pants: 0x2a2a34, Boots: 0x1a1a22, Mark: 4, Cape: true, CapeC: 0x7a2a3a},
		{Race: Lumen, Build: 1, Height: 0, Skin: 0xffecd0, Hair: HairBraid, HairC: 0xf2ead2, Eye: 0xf0c040, Top: TopVest, C1: 0xd9a23a, C2: 0xe8e0cc, Pants: 0x6a5a4a, Boots: 0x4a3a2a},
		{Race: Human, Build: 3, Height: 0, Elder: true, Skin: 0xe2ad80, Hair: HairBun, HairC: 0x7a4e2d, Eye: 0x7d8a96, Top: TopDress, C1: 0x7a4ab0, C2: 0xe8e0cc, Pants: 0x5a4a3a, Boots: 0x3a2a22, Hat: HatScarf, HatC: 0xd06a9a},
		{Race: Human, Child: true, Build: 1, Height: 1, Skin: 0xf4c99f, Hair: HairPony, HairC: 0x9c4a2a, Eye: 0x3a7bd5, Top: TopSmock, C1: 0x3c9a5a, C2: 0xe8e0cc, Pants: 0x5a4a3a, Boots: 0x5a3a2a, Mark: 3},
		{Race: Human, Build: 1, Height: 1, Skin: 0xa66d43, Hair: HairCurly, HairC: 0x2b2424, Eye: 0x5a3a22, Beard: 3, Top: TopJerkin, C1: 0x8a5a36, C2: 0xe8e0cc, Pants: 0x3a4a3a, Boots: 0x2a2020, Hat: HatFeather, HatC: 0x3aa0a8},
	}
	anims := []struct {
		a Anim
		h Held
	}{{AnIdle, 0}, {AnWalk, 0}, {AnWork, HHammer}, {AnSitEat, HBread}, {AnRead, 0}, {AnAttack, HSword}, {AnTalk, 0}, {AnPlay, 0}}
	img := e.NewImage(16+len(anims)*4*4*46, len(looks)*70+10)
	img.Clear(e.Hex(0x6aaa50))
	for li, l := range looks {
		s := NewSheet(l)
		x := 4
		for _, an := range anims {
			for d := 0; d < 4; d++ {
				for f := 0; f < min(4, animFrames[an.a]); f++ {
					fr := s.Frame(an.a, d, f, an.h)
					img.Draw(fr, x, 6+li*70)
					x += fr.W + 2
				}
			}
			x += 8
		}
	}
	e.SavePNG(img, "../out/chars.png")
	big := e.NewImage(img.W/3, img.H)
	big.CopyRegion(img, 0, 0, 0, 0, big.W, big.H, 0)
	z := e.NewImage(big.W*2, big.H*2)
	z.DrawScaled(big, 0, 0, 2)
	e.SavePNG(z, "../out/chars_zoom.png")
	p := e.NewImage(84*len(looks), 84*3)
	p.Clear(e.Hex(0x2a3a52))
	for i, l := range looks {
		for k, mood := range []int{0, 1, 2} {
			p.Draw(NewSheet(l).Portrait(k == 2, mood), i*84, k*84)
		}
	}
	e.SavePNG(p, "../out/portraits.png")
	w := NewWolfSheet(0x8a8a92, 0x5a5a62, 0xf0c040, false)
	wi := e.NewImage(4*6*42, 32)
	wi.Clear(e.Hex(0x6aaa50))
	for d := 0; d < 4; d++ {
		for f := 0; f < 6; f++ {
			wi.Draw(w.frames[d][f], (d*6+f)*42, 0)
		}
	}
	e.SavePNG(wi, "../out/wolves.png")
}

// Rowan, the master character, frame by frame for the art study.
func TestArtDumpRowan(t *testing.T) {
	if os.Getenv("ARTDUMP") == "" {
		t.Skip("set ARTDUMP=1")
	}
	l := Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
	s := NewSheet(l)
	os.MkdirAll("../out/study", 0o755)
	for d, dn := range []string{"down", "left", "right", "up"} {
		dir := []int{DirDown, DirLeft, DirRight, DirUp}[d]
		for f := 0; f < 4; f++ {
			e.SavePNG(s.Frame(AnWalk, dir, f, HNone), "../out/study/rowan_"+dn+"_walk"+itoa(f)+".png")
		}
		e.SavePNG(s.Frame(AnIdle, dir, 0, HNone), "../out/study/rowan_"+dn+"_idle.png")
	}
}
