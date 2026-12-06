package game

import (
	e "github.com/b-neless/7ds/engine"
)

// Apples. The village's apple trees, pink with blossom in spring, bear
// fruit from late summer (the sixth of Highsun) through the autumn: red
// apples show among the leaves. Face one and pick a few (two or three in
// summer, three or four in autumn), once a day a tree; the tree is picked
// bare for the day and fruits again by morning. The children go
// scrumping for them too.

const appleFrom = 6 // the summer day the apples ripen

// applesOn: apple time.
func (w *World) applesOn() bool {
	s := w.Season()
	if w.Small != nil && w.Small.AppleSet < 0.15 && w.Small.AppleYear == w.Year() {
		return false // the blossom wasn't set: too few bees in the spring (smallfauna.go)
	}
	return s == 2 || s == 1 && w.SeasonDay() >= appleFrom
}

// isAppleTree: one of the apple trees.
func isAppleTree(o *Object) bool {
	return o.Kind == OTree && o.Var%5 == 3 && o.Art != nil && o.Art.Plant == plantApple
}

// appleTreesAll: the apple trees of the valley (cached with the blossom's).
func (w *World) appleTreesAll() []*Object {
	if w.appleTrees == nil {
		w.appleTrees = []*Object{}
		for _, o := range w.Over.Objects {
			if o.Kind == OTree && o.Var%5 == 3 {
				w.appleTrees = append(w.appleTrees, o)
			}
		}
	}
	return w.appleTrees
}

// picked: has this tree been picked today?
func (w *World) picked(o *Object) bool {
	return w.applePicked != nil && w.applePicked[o.ID] == w.today1()
}

// PickApples: a few apples from the tree, once a day.
func (w *World) PickApples(a *Actor, o *Object) string {
	if !isAppleTree(o) || o.Hidden {
		return ""
	}
	if !w.applesOn() {
		return "No apples yet. They'll ripen at the end of summer."
	}
	if w.picked(o) {
		return "You've had this tree's ripe ones today. More will colour by morning."
	}
	n := 2 + w.Rng.Intn(2)
	if w.Season() == 2 {
		n++
	}
	if w.Small != nil && w.Small.AppleSet < 0.5 && w.Small.AppleYear == w.Year() && n > 1 {
		n-- // a thin crop: the blossom was poorly set
	}
	if w.applePicked == nil {
		w.applePicked = map[int]int{}
	}
	w.applePicked[o.ID] = w.today1()
	a.Inv.Add(IApple, n)
	a.FaceToward(o.X, o.Y)
	a.PlayAnim(AnWave, HNone, 0.8)
	o.HitT = 0.1
	w.EmitAmb(o.Map, PLeaf, o.X, o.Y-40, 30, 3, 0x7a9a3a)
	w.Sound("pickup", a)
	w.syncApples()
	return "You reach up and twist off " + pluralName("apple") + " (" + itoa(n) + "), crisp and cold."
}

// syncApples hangs fruit on the trees that have it.
func (w *World) syncApples() {
	on := w.applesOn()
	for _, o := range w.appleTreesAll() {
		if !isAppleTree(o) {
			continue
		}
		if on && !o.Hidden && !w.picked(o) {
			o.Over = w.appleOverlay(o)
		} else if o.Over != nil {
			o.Over = nil
		}
	}
}

var appleOverlays = map[*Art]*Img{}

// appleOverlay: red apples among the leaves of this tree as it looks this
// season (painted at the 2x scale overlays are drawn from).
func (w *World) appleOverlay(o *Object) *Img {
	art := o.Art.seasonal()
	if img, ok := appleOverlays[art]; ok {
		return img
	}
	f := art.Frames[0]
	out := e.NewImage(f.W*2, f.H*2)
	red, hi := e.Hex(0xd8302a), e.Hex(0xff8a6a)
	solid := func(x, y int) bool {
		return x >= 0 && y >= 0 && x < f.W && y < f.H && f.Pix[y*f.W+x]>>24 != 0
	}
	for y := 1; y < f.H*7/10; y += 2 {
		for x := 1; x < f.W-2; x += 2 {
			if !solid(x, y) || !solid(x-1, y) || !solid(x+2, y) || !solid(x, y-1) || !solid(x, y+2) {
				continue // among the leaves, not on the edge
			}
			if e.Rnd01(x, y, uint32(art.OX*31+f.W)) < 0.84 {
				continue
			}
			// an apple: two native pixels across, a glint on top
			out.FillRect(x*2, y*2, 4, 4, red)
			out.FillRect(x*2, y*2, 2, 2, hi)
		}
	}
	appleOverlays[art] = out
	return out
}

// planScrumping: in apple time a child slips off to pick (or pinch) some.
func (w *World) planScrumping(a *Actor) *Activity {
	var best *Object
	bd := 1e18
	for _, o := range w.appleTreesAll() {
		if isAppleTree(o) && !o.Hidden {
			if d := dist(a.X, a.Y, o.X, o.Y); d < bd && d < 40*TS {
				best, bd = o, d
			}
		}
	}
	if best == nil {
		return nil
	}
	t := best
	return newAct(ActPlay, "scrumping apples", goTo(t.Map, t.X+14, t.Y+10), &Step{Kind: SFace, X: t.X, Y: t.Y - 30},
		useTick(AnWave, HNone, 6, func(w *World, a *Actor, dm float64) {
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.1) {
				a.Say(pickAmb(w, "Got one!", "Shh! Don't tell.", "The red ones are the sweetest.", "Catch!"), 2)
			}
		}, func(w *World, a *Actor) bool {
			a.Inv.Add(IApple, 1+w.Rng.Intn(2))
			t.HitT = 0.1
			return true
		}))
}
