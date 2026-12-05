package game

import "testing"

// Trees differ: in size, girth and lean, with the odd ancient giant and
// ailing tree. A felled tree leaves a stump, a sapling comes up in its
// place a season later and grows up over the next year and a half; young
// it gives little wood, holds no nests and is hardly woodland to the
// birds; a felled wood is less woodland to the valley at once.
func TestTreesDifferAndRegrow(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	sizes := map[int]bool{}
	ancient, ailing, leaning := 0, 0, 0
	var trees []*Object
	for _, o := range m.Objects {
		if o.Kind == OTree && !o.Hidden && o.Art != nil {
			trees = append(trees, o)
			sh := shapeOf(o)
			sizes[int(sh.Size*20)] = true
			if sh.Ancient {
				ancient++
			}
			if sh.Ailing {
				ailing++
			}
			if sh.Lean > 0.03 || sh.Lean < -0.03 {
				leaning++
			}
		}
	}
	if len(sizes) < 5 || ancient == 0 || ailing == 0 || leaning == 0 {
		t.Fatalf("%d sizes, %d ancient, %d ailing, %d leaning among %d trees", len(sizes), ancient, ailing, leaning, len(trees))
	}
	// felled: a stump, then a sapling, then a tree
	var tree *Object
	for _, o := range trees {
		if _, ok := climbable(o); ok && o.TY*TS < 22*TS {
			tree = o
			break
		}
	}
	if tree == nil {
		t.Skip("no grown tree")
	}
	grownWood, _ := timberOf(tree)
	ri := w.ecoRegionAt(m, tree.X, tree.Y)
	ec := w.eco()
	before := ec.Regions[ri].Forest
	w.FellTree(tree)
	ec.Regions[ri].measure(m, treesOfMap(m))
	if ec.Regions[ri].Forest >= before {
		t.Fatal("felling took nothing from the woodland")
	}
	if !tree.Hidden || tree.Respawn <= 0 {
		t.Fatal("no stump time")
	}
	for d := 0; d < stumpDays+2 && tree.Hidden; d++ {
		runUntil(w, 12, w.Day()+1)
	}
	if tree.Hidden || treeGrowth(tree) > 0.3 {
		t.Fatalf("after %d days: hidden %v growth %.2f", stumpDays+2, tree.Hidden, treeGrowth(tree))
	}
	if wood, _ := timberOf(tree); wood >= grownWood {
		t.Fatal("a sapling gives as much timber as a tree")
	}
	if _, ok := climbable(tree); ok {
		t.Fatal("climbed a sapling")
	}
	for _, s := range w.valleyNestSites(ri, NestCanopy) {
		if s.Obj == tree.ID {
			t.Fatal("a nest site in a sapling")
		}
	}
	for d := 0; d < growUpDays+2; d++ {
		w.treesDay()
	}
	if treeGrowth(tree) < 1 {
		t.Fatalf("still growing after %d days: %.2f", growUpDays+2, treeGrowth(tree))
	}
	if wood, _ := timberOf(tree); wood != grownWood {
		t.Fatalf("grown again but %d timber, was %d", wood, grownWood)
	}
}
