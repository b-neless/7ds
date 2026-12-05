package game

import (
	"strings"
	"testing"
)

// Apple trees fruit from late summer through autumn: red apples among the
// leaves, picked once a day a tree, and the children go scrumping.
func TestApplePicking(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	var tree *Object
	for _, o := range w.appleTreesAll() {
		if isAppleTree(o) && !o.Hidden {
			tree = o
			break
		}
	}
	if tree == nil {
		t.Fatal("no apple trees")
	}
	atSeason(w, 0)
	w.applySeason(true)
	w.syncApples()
	if tree.Over != nil || w.objectAction(p, tree) != "" {
		t.Fatal("apples in spring")
	}
	if msg := w.PickApples(p, tree); !strings.Contains(msg, "No apples yet") {
		t.Fatalf("picked in spring: %q", msg)
	}
	atSeason(w, 2)
	w.applySeason(true)
	w.syncApples()
	ov := tree.Over
	if ov == nil {
		t.Fatal("no apples on the tree in autumn")
	}
	red := 0
	for _, c := range ov.Pix {
		if c == 0xffd8302a || c&0xffffff == 0xd8302a {
			red++
		}
	}
	if red < 4 {
		t.Fatalf("only %d red pixels of apple", red)
	}
	if w.objectAction(p, tree) != "Pick apples" {
		t.Fatalf("label %q", w.objectAction(p, tree))
	}
	n0 := p.Inv.Count(IApple)
	w.Teleport(p, w.Over, tree.X, tree.Y+20)
	p.Dir = DirUp
	msg := w.UseObject(p, tree)
	got := p.Inv.Count(IApple) - n0
	if got < 3 || got > 4 || !strings.Contains(msg, "apple") {
		t.Fatalf("picked %d: %q", got, msg)
	}
	if tree.Over != nil || w.objectAction(p, tree) != "" {
		t.Fatal("the tree still shows apples after picking")
	}
	if msg := w.PickApples(p, tree); !strings.Contains(msg, "today") || p.Inv.Count(IApple)-n0 != got {
		t.Fatalf("picked twice: %q", msg)
	}
	w.Clock += 1440
	w.newDay()
	if tree.Over == nil {
		t.Fatal("no fresh apples next morning")
	}
	kid := aChild(w)
	if kid != nil {
		if act := w.planScrumping(kid); act == nil || act.Label != "scrumping apples" {
			t.Fatal("no scrumping in apple time")
		}
	}
}
