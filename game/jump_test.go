package game

import (
	"strings"
	"testing"
)

// standAt: the player on a clear patch, facing east.
func standAt(t *testing.T, w *World) (int, int) {
	t.Helper()
	x, y := openPatch(t, w, 9, 5)
	p := w.Player
	cx, cy := tileCenter(x+1, y+2)
	w.Teleport(p, w.Over, cx, cy)
	p.Dir = DirRight
	p.St, p.HP = p.MaxSt, p.MaxHP
	return x, y
}

func finishHop(w *World) {
	for i := 0; i < 240 && w.Player.hopDur > 0; i++ {
		w.Step(tick)
	}
}

// Jumping: over a hurdle and a garden paling, not a palisade; a running
// jump goes further than a standing one; a bad leg stops it; a narrow
// ditch is cleared and a wide one isn't; practice makes you better.
func TestJumping(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	x, y := standAt(t, w)
	p := w.Player
	h := w.makePenPiece(m, IHurdle, x+2, y+2)
	st := p.St
	msg := w.Jump(p, false)
	if p.hopDur <= 0 || !strings.Contains(msg, "hurdle") {
		t.Fatalf("over the hurdle: %q", msg)
	}
	if p.St >= st {
		t.Fatal("a jump cost no breath")
	}
	finishHop(w)
	if tx, _ := p.TileXY(); tx <= h.TX || p.P.Skill("athletics") <= 0 {
		t.Fatalf("landed at %d", tx)
	}
	w.RemoveObject(h)
	// a palisade: no (wherever there's open ground now)
	x, y = standAt(t, w)
	pal := w.makePenPiece(m, IPalisade, x+2, y+2)
	if msg := w.Jump(p, false); p.hopDur > 0 || !strings.Contains(strings.ToLower(msg), "palisade") {
		t.Fatalf("over a palisade: %q", msg)
	}
	w.RemoveObject(pal)
	// standing against running
	standAt(t, w)
	x0 := p.X
	w.Jump(p, false)
	finishHop(w)
	stand := p.X - x0
	standAt(t, w)
	x0 = p.X
	w.Jump(p, true)
	finishHop(w)
	if run := p.X - x0; run <= stand+8 {
		t.Fatalf("a running jump %.0f, standing %.0f", run, stand)
	}
	// a bad leg
	standAt(t, w)
	p.P.Injury.Leg = 20
	if msg := w.Jump(p, true); p.hopDur > 0 || !strings.Contains(msg, "leg") {
		t.Fatalf("on a bad leg: %q", msg)
	}
	p.P.Injury.Leg = 0
	// a ditch a tile wide, then a stream five wide, in front of you
	x, y = standAt(t, w)
	m.Set(x+2, y+2, TWater)
	if w.Jump(p, false); p.hopDur <= 0 {
		t.Fatal("couldn't clear a narrow ditch")
	}
	finishHop(w)
	if tx, _ := p.TileXY(); tx <= x+2 || p.Swimming {
		t.Fatal("fell in the ditch")
	}
	m.Set(x+2, y+2, TGrass)
	x, y = standAt(t, w)
	for k := 2; k <= 6; k++ {
		m.Set(x+k, y+2, TWater)
	}
	if msg := w.Jump(p, true); p.hopDur > 0 && !strings.Contains(msg, "Too wide") {
		finishHop(w)
		if tx, _ := p.TileXY(); tx > x+6 {
			t.Fatal("jumped a stream five tiles wide")
		}
	}
	for k := 2; k <= 6; k++ {
		m.Set(x+k, y+2, TGrass)
	}
	// worn out: no
	standAt(t, w)
	p.St = 2
	if msg := w.Jump(p, false); p.hopDur > 0 || !strings.Contains(msg, "winded") {
		t.Fatalf("jumped with no breath: %q", msg)
	}
}

// Off a crag: you can jump down (and it hurts a little), but not up.
func TestJumpOffACrag(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	p := w.Player
	for y := 2; y < m.H-4; y++ {
		for x := 2; x < m.W-2; x++ {
			if m.At(x, y) != TPlateau || !m.Walkable(x, y) || m.At(x, y+1) != TCliff || !m.Walkable(x, y+2) || m.At(x, y+2) == TCliff {
				continue
			}
			cx, cy := tileCenter(x, y)
			w.Teleport(p, m, cx, cy)
			p.Dir, p.St, p.HP = DirDown, p.MaxSt, p.MaxHP
			hp := p.HP
			msg := w.Jump(p, true)
			if p.hopDur <= 0 {
				continue // (no room to land)
			}
			finishHop(w)
			if p.Y <= cy+TS || p.HP >= hp {
				t.Fatalf("off the crag: %q, hp %.0f→%.0f", msg, hp, p.HP)
			}
			// and back up: no
			p.Dir = DirUp
			p.St = p.MaxSt
			if msg := w.Jump(p, true); p.hopDur > 0 || !strings.Contains(msg, "too high") {
				t.Fatalf("jumped up a crag: %q", msg)
			}
			return
		}
	}
	t.Skip("no crag to jump off")
}

// A Gale-born jumps further on a gust, for mana.
func TestGaleJump(t *testing.T) {
	w := newTestWorld(t)
	standAt(t, w)
	p := w.Player
	x0 := p.X
	w.Jump(p, false)
	finishHop(w)
	plain := p.X - x0
	standAt(t, w)
	p.P.Aff = AffGale
	p.MP = p.MaxMP
	mp := p.MP
	x0 = p.X
	msg := w.Jump(p, false)
	finishHop(w)
	if p.X-x0 <= plain+6 || p.MP >= mp || !strings.Contains(msg, "gust") {
		t.Fatalf("gust jump %.0f vs %.0f: %q", p.X-x0, plain, msg)
	}
}

// Climbing: up a grown tree (not with one arm), the nest in it seen close
// and noted, the birds about seen from up there; no walking about up
// there; down again, or a jump that hurts; a tree felled under you brings
// you down.
func TestClimbingTrees(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	p := w.Player
	var tree *Object
	for _, o := range m.Objects {
		if _, ok := climbable(o); ok && m.Walkable(o.TX, o.TY+1) {
			tree = o
			break
		}
	}
	if tree == nil {
		t.Skip("no tree")
	}
	cx, cy := tileCenter(tree.TX, tree.TY+1)
	w.Teleport(p, m, cx, cy)
	p.Dir, p.St = DirUp, p.MaxSt
	if got := w.objectAction(p, tree); got != "Climb the tree" {
		t.Fatalf("a tree offers %q", got)
	}
	p.P.Injury.LostArmL = true
	if msg := w.ClimbTree(p, tree); p.InTree != 0 || !strings.Contains(msg, "one arm") {
		t.Fatalf("one-armed: %q", msg)
	}
	p.P.Injury.LostArmL = false
	// a nest in it
	ec := w.eco()
	ec.Nests = append(ec.Nests, &Nest{ID: ec.nextNestID(), Sp: uint8(birdIdx("chaffinch")), Site: NestCanopy, TX: int16(tree.TX), TY: int16(tree.TY), Obj: tree.ID, Built: int32(ec.Day), Laid: int32(ec.Day), Eggs: 4, Viable: 4})
	var msg string
	for k := 0; k < 20 && p.InTree == 0; k++ {
		p.St, p.HP = p.MaxSt, p.MaxHP
		w.Teleport(p, m, cx, cy)
		msg = w.ClimbTree(p, tree)
	}
	if p.InTree != tree.ID || p.climbLift() <= 0 {
		t.Fatalf("never got up: %q", msg)
	}
	if !strings.Contains(msg, "chaffinch") || w.birdNote("chaffinch") == nil || w.birdNote("chaffinch").Nests == 0 {
		t.Fatalf("the nest by you: %q", msg)
	}
	if p.P.Skill("climbing") <= 0 {
		t.Fatal("no climbing learnt")
	}
	if it := w.FindInteract(p); it == nil || !it.Tree {
		t.Fatal("no way down offered")
	}
	w.ClimbDown(p)
	if p.InTree != 0 || dist(p.X, p.Y, cx, cy) > 2 {
		t.Fatal("didn't come down where you went up")
	}
	// up again and jump
	for k := 0; k < 20 && p.InTree == 0; k++ {
		p.St = p.MaxSt
		w.ClimbTree(p, tree)
	}
	hp := p.HP
	w.JumpFromTree(p)
	if p.InTree != 0 || p.HP >= hp {
		t.Fatalf("a jump from the branches cost nothing (%.0f→%.0f)", hp, p.HP)
	}
	// felled under you
	for k := 0; k < 20 && p.InTree == 0; k++ {
		p.St = p.MaxSt
		w.ClimbTree(p, tree)
	}
	w.FellTree(tree)
	if p.InTree != 0 {
		t.Fatal("still up a tree that's down")
	}
}
