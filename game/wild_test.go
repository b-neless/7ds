package game

import (
	"strings"
	"testing"
)

// Each morning dead sticks turn up under the trees, flints by the water,
// loose stones below the crags, reeds at the margins and nettles at the
// woods' edges, each where it would be and never past what the place
// holds; they lie until picked; nettles sting and die back in winter.
func TestWildFinds(t *testing.T) {
	w := newTestWorld(t)
	m := w.Over
	count := func() map[string]int {
		c := map[string]int{}
		for _, o := range m.Objects {
			if isWildFind(o) && !o.Hidden {
				c[o.Name]++
			}
		}
		return c
	}
	for d := 0; d < 12; d++ {
		w.Clock += 1440
		w.spawnForage()
		w.wildFindsDay()
	}
	c := count()
	for _, f := range wildFinds {
		if c[f.Name] > f.Most {
			t.Fatalf("%d %s, more than the place holds (%d)", c[f.Name], f.Name, f.Most)
		}
	}
	if c["Dead sticks"] == 0 || c["Reeds"] == 0 {
		t.Fatalf("no sticks or reeds turned up: %v", c)
	}
	for _, o := range m.Objects {
		if !isWildFind(o) {
			continue
		}
		for _, f := range wildFinds {
			if f.Name == o.Name && !f.Spot(w, m, o.TX, o.TY) && !f.Sting {
				t.Fatalf("%s in the wrong place at %d,%d", o.Name, o.TX, o.TY)
			}
		}
	}
	// pick nettles: fibre, and a sting
	p := w.Player
	for _, o := range m.Objects {
		if o.Name == "Nettles" && !o.Hidden {
			hp := p.HP
			msg := w.PickForage(p, o)
			if p.Inv.Count(IFibre) == 0 || p.HP >= hp || !strings.Contains(msg, "sting") {
				t.Fatalf("nettles: %q, hp %.0f→%.0f", msg, hp, p.HP)
			}
			break
		}
	}
	atSeason(w, 3)
	w.wildFindsDay()
	if count()["Nettles"] != 0 {
		t.Fatal("nettles standing in winter")
	}
}

// By hand, anywhere: cord from fibre, a flint axe, a reed trap, a rush
// mat, a lean-to; the flint axe fells a tree and blunts three times as
// fast as iron; a lean-to keeps the rain off you and your bedroll; you
// can put more wood on your fire, up to a point.
func TestMakingDoInTheWild(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	cm := &CraftMenu{St: StHand}
	cm.Update(g)
	made := map[ItemID]bool{}
	for _, r := range cm.recs {
		if r.Station != StHand {
			t.Fatal("a station recipe in the hand list")
		}
		made[r.Out] = true
	}
	for _, id := range []ItemID{IRope, IStoneAxe, IFishTrap, IBedroll, ILeanTo, ITorch} {
		if !made[id] {
			t.Fatalf("can't make %s by hand", Items[id].Name)
		}
	}
	p.Inv.Add(IFibre, 5)
	p.Inv.Add(IFlint, 1)
	p.Inv.Add(IStraightBranch, 1)
	p.Inv.Add(IFirewood, 6)
	p.Inv.Add(IReed, 6)
	for _, out := range []ItemID{ICord, IStoneAxe, IRope} {
		made := false
		for _, r := range Recipes {
			if r.Station == StHand && r.Out == out && r.canMake(p) {
				r.TakeMaterials(p)
				w.FinishCraft(p, r, r.Strikes)
				made = true
				break
			}
		}
		if !made {
			t.Fatalf("couldn't make %s", Items[out].Name)
		}
	}
	if p.Inv.Count(IStoneAxe) == 0 || p.Inv.Count(IRope) == 0 || p.Inv.Count(IFlint) != 0 {
		t.Fatal("cord or axe not made, or the flint not used")
	}
	// fell a tree with it
	var tree *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden && treeGrown(o, 1) && o.HP > 0 {
			tree = o
			break
		}
	}
	if tree == nil {
		t.Fatal("no tree")
	}
	p.P.Weapon = IStoneAxe
	wp := w.weaponOf(p)
	for i := 0; i < 400 && !tree.Hidden; i++ {
		w.hitObject(p, tree, wp, false)
		w.wearHit(p, false)
	}
	if !tree.Hidden {
		t.Fatal("the flint axe couldn't fell a tree")
	}
	if p.P.wearOf(IStoneAxe) < 3*wearPerHit*0.99 {
		t.Fatal("the flint axe doesn't blunt fast")
	}
	// a lean-to over a bedroll in the rain
	w.Weather.Rain = 1
	tx, ty := p.TileXY()
	for dy := 0; dy < 20; dy++ {
		if m := w.Over; m.Walkable(tx, ty+dy) && w.objAtTile(m, tx, ty+dy) == nil && m.BldAt(tx, ty+dy) < 0 {
			ty += dy
			break
		}
	}
	x, y := tileCenter(tx, ty)
	w.Teleport(p, w.Over, x, y)
	bare := w.shelterWarmth(p)
	lt := w.makePenPiece(w.Over, ILeanTo, tx, ty)
	if lt == nil || lt.Solid() {
		t.Fatal("no lean-to, or you can't get under it")
	}
	if w.shelterWarmth(p) <= bare {
		t.Fatal("standing under the lean-to doesn't help in the rain")
	}
	p.Inv.Add(IBedroll, 1)
	if msg := w.UnrollBedroll(p); !strings.Contains(msg, "shake out") {
		t.Fatalf("no room under the lean-to: %q", msg)
	}
	o := w.bedrollObj()
	p.P.Needs.Warmth = 100
	if msg := w.wakeOnBedroll(p, o, false); strings.Contains(msg, "damp") || strings.Contains(msg, "chilled") {
		t.Fatalf("woke wet under the lean-to: %q", msg)
	}
	// feed a fire
	fire := w.placeCampfire(w.Over, tx+2, ty, 60)
	before := fire.Life
	if msg := w.FeedFire(p, fire); !strings.Contains(msg, "more wood") || fire.Life <= before {
		t.Fatalf("feeding the fire: %q", msg)
	}
	for i := 0; i < 5; i++ {
		p.Inv.Add(IFirewood, 1)
		w.FeedFire(p, fire)
	}
	if fire.Life > campfireHours*60*2 {
		t.Fatal("a campfire banked past what it can hold")
	}
}
