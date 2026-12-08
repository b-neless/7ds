package game

import (
	"fmt"
	"math"
)

// Territorial disputes, shown (FIXES §65). A robin keeps its patch the year
// round; a blackbird and a cock chaffinch theirs through spring and
// summer. When one of them comes down close by another of its kind that
// lives in the next patch over, the one whose ground it is (the nearer its
// own home) flies at it with a sharp scolding call, and the other gives way and
// flies off back to its own; the owner lands where the intruder was. Each
// bird lets a while pass before it squabbles again. Only birds settled
// (sitting or on the ground, not just put up) quarrel, most of it in the
// early morning; the sound is placed where it happens.

// territorial: a kind that keeps its patch against its own kind, and when.
func (w *World) territorial(sp int) bool {
	switch Birds[sp].Key {
	case "robin":
		return true
	case "blackbird", "chaffinch":
		return w.Season() == 0 || w.Season() == 1
	}
	return false
}

// birdDisputes: each second, the settled birds of a territorial kind near
// you that have come down too close to a neighbour.
func (w *World) birdDisputes(dt float64) {
	w.disputeT -= dt
	if w.disputeT > 0 {
		return
	}
	w.disputeT = 1
	bs := w.LiveBirds
	for i, a := range bs {
		if a.ID == 0 || a.Roost || a.Leaving || a.scared > 0 && w.Clock-a.scared < 2 || a.State != lbPerch && a.State != lbGround || !w.territorial(a.Sp) || w.Clock < a.disputeAt {
			continue
		}
		for _, b := range bs[i+1:] {
			if b.ID == 0 || b.Sp != a.Sp || b.Roost || b.Leaving || b.scared > 0 && w.Clock-b.scared < 2 || b.State != lbPerch && b.State != lbGround || w.Clock < b.disputeAt {
				continue
			}
			if math.Hypot(a.X-b.X, a.Y-b.Y) > 3*TS || math.Hypot(a.HomeX-b.HomeX, a.HomeY-b.HomeY) < 2*TS {
				continue // not close; or the same pair's patch
			}
			// most of it in the early morning, when they're singing their
			// patches out; now and then later in the day
			odds := 0.1
			if h := w.Hour(); h >= 4.5 && h < 9 {
				odds = 0.5
			}
			if hash01(fmt.Sprintf("squabble:%d:%d:%d", a.ID, b.ID, int(w.Clock))) > odds {
				continue
			}
			// whose ground it is
			owner, in := a, b
			if math.Hypot(b.X-b.HomeX, b.Y-b.HomeY) < math.Hypot(a.X-a.HomeX, a.Y-a.HomeY) {
				owner, in = b, a
			}
			w.birdDispute(owner, in)
			break
		}
	}
}

// birdDispute: the owner flies at the intruder, which gives way.
func (w *World) birdDispute(owner, in *LiveBird) {
	x, y, h, perch, next := in.X, in.Y, in.H, in.Perch, in.State
	w.lbFlyOff(in, owner.X, owner.Y)
	in.scared = w.Clock
	w.lbFlyTo(owner, owner.X, owner.Y, owner.H, x, y, h, next)
	owner.Perch = perch
	owner.Look = 1.5
	owner.disputeAt = w.Clock + 90 // a while before it squabbles again
	in.disputeAt = w.Clock + 90
	w.Disputes++
	w.soundAt("bird", w.Over, owner.X, owner.Y) // a sharp scolding call
	if p := w.Player; p != nil && w.Disputes <= 3 && dist(p.X, p.Y, owner.X, owner.Y) < 10*TS {
		w.Toast(fmt.Sprintf("Two %s squabble: one drives the other off its patch.", Birds[owner.Sp].Plural), 0xd0e0b0)
	}
}
