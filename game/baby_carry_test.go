package game

import (
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// Babies carried as their carrier's people carry them (BIRTH §50; WORLD
// BIRTH §18): in arms, wrapped in a long cloth, under a cloak, in a sling
// at the hip, in a sling or furs on the back, on a cradleboard; a toddler
// on the shoulders. Each drawn with its cloth, furs or board and its straps
// over the carrier, placed by the way they face, in both views.
func TestBabiesCarriedTheirPeoplesWay(t *testing.T) {
	want := map[string]int{
		"in arms": carryArms, "wrapped against the mother in a long cloth": carryWrap, "held close under a cloak": carryCloak,
		"in a sling at the hip": carryHip, "in a sling on the back": carryBack, "bundled in furs on the back": carryBack,
		"swaddled on a cradleboard": carryBoard,
	}
	for s, st := range want {
		if got := carryStyleOf(&Culture{Carry: s}); got != st {
			t.Fatalf("%q carried as style %d, not %d", s, got, st)
		}
	}
	g := newTestGame(t)
	w := g.W
	p := w.Player
	var mo *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Sheet != nil && !a.Sheet.Look.Child && a.NPC.Role != RoleChild && !a.Removed && a.Map == w.Over {
			mo = a
			break
		}
	}
	if mo == nil {
		t.Fatal("no grown-up to carry the baby")
	}
	baby := &Actor{ID: 9999991, Name: "Wren Test", Map: mo.Map, X: mo.X, Y: mo.Y, Sheet: NewSheet(Look{Race: Human, Skin: 0xc89870, HairC: 0x3a2a1a, Eye: 0x3a2a1a, C1: 0xd8c0a0, Baby: 1})}
	mo.CarryingActor, baby.CarriedBy, baby.Cuddled = baby, mo, true
	w.Teleport(p, mo.Map, mo.X, mo.Y+2*TS)
	fb := e.NewImage(ScreenW, ScreenH)
	seen := map[int]bool{}
	for _, k := range w.Realm.Kingdoms {
		var s *Settlement
		for _, x := range w.Realm.Settlements {
			if x.Kingdom == k.Name {
				s = x
				break
			}
		}
		if s == nil {
			continue
		}
		mo.NPC.Region = s.Name
		style := carryStyleOf(w.cultureOf(k.Name))
		seen[style] = true
		for _, dir := range []int{DirDown, DirUp, DirLeft, DirRight} {
			mo.Dir = dir
			img, pose := g.carriedLittle(mo)
			if img == nil || pose.style != style {
				t.Fatalf("a baby of %s carried as %d, not their people's %d", k.Name, pose.style, style)
			}
			back := style == carryBack || style == carryBoard
			if back && pose.behind != (dir != DirUp) || !back && pose.behind {
				t.Fatalf("style %d facing %d: behind %v", style, dir, pose.behind)
			}
			if style == carryHip && dir == DirDown && pose.dx <= 0 {
				t.Fatal("a baby at the hip isn't at the side")
			}
			plain := w.heldImg(baby, nil)
			if style != carryArms && opaque(img) <= opaque(plain) {
				t.Fatalf("style %d: no cloth, furs or board drawn with the baby", style)
			}
			st := carryStraps(&mo.Sheet.Look, dir, pose, carryCloth(mo))
			if (style == carryWrap || style == carryHip || back && dir == DirDown) && (st == nil || opaque(st) == 0) {
				t.Fatalf("style %d facing %d: no straps on the carrier", style, dir)
			}
			for _, flat := range []bool{false, true} {
				g.Set.Classic2D = flat
				g.Draw(fb)
			}
		}
	}
	if len(seen) < 2 {
		t.Fatalf("the realm's peoples all carry their babies one way: %v", seen)
	}
	// a toddler rides on the shoulders
	mo.NPC.Region = ""
	baby.Sheet = NewSheet(Look{Race: Human, Skin: 0xc89870, HairC: 0x3a2a1a, Eye: 0x3a2a1a, C1: 0xd8c0a0, Baby: 3})
	mo.Dir = DirDown
	img, pose := g.carriedLittle(mo)
	m := lookMetrics(&mo.Sheet.Look)
	if img == nil || pose.style != carryShoulders || pose.row+img.H/2 > m.feet-m.legH-m.torsoH {
		t.Fatalf("a toddler isn't up on the shoulders: style %d, row %d", pose.style, pose.row)
	}
	g.Set.Classic2D = false
	g.Draw(fb)
	mo.CarryingActor = nil
}

func opaque(m *Img) int {
	n := 0
	for _, c := range m.Pix {
		if c>>24 > 40 {
			n++
		}
	}
	return n
}
