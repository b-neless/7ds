package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Little happenings: the small troubles of village life.
//
// A lost ring: someone has dropped their engraved ring about the village
// and posts a reward. It glints in the grass somewhere near where they
// go; find it and give it back, or keep it if you're that sort. After a
// few days they give up hope.
//
// A cat up a tree: a child's cat has climbed too high and won't come
// down. The child stands beneath, calling. Coax it down and the family
// won't forget it; leave it and it finds its own way down by evening.

// Happening is today's small trouble, if there is one.
type Happening struct {
	Kind   string // "ring" or "cat"
	Who    int    // the owner (ring) or the child (cat)
	TX, TY int
	Until  float64
	Place  string `json:",omitempty"`
	Done   bool   `json:",omitempty"`
}

func init() {
	Items[ILostRing] = &ItemDef{Name: "Engraved ring", Cat: CatMisc, Price: 25, Desc: "A silver band with initials inside. Someone will be missing this."}
	finishItems(ILostRing)
}

func paintLostRingIcon(m *Img, id ItemID) bool {
	if id != ILostRing {
		return false
	}
	m.FillCircle(8, 9, 5, e.Hex(0xc8d0d8))
	m.FillCircle(8, 9, 3, 0)
	m.Set(6, 6, e.Hex(0xffffff))
	return true
}

func paintCatInTree() *Img {
	m := e.NewImage(14, 12)
	fur, dark := e.Hex(0xd88a3a), e.Hex(0x9a5a22)
	m.FillEllipse(2, 4, 10, 7, fur)
	m.FillRect(3, 1, 2, 3, fur)
	m.FillRect(9, 1, 2, 3, fur)
	m.Set(5, 6, e.Hex(0x1c1626))
	m.Set(8, 6, e.Hex(0x1c1626))
	m.FillRect(11, 8, 3, 1, dark)
	m.Outline(cOutline)
	return m
}

// happeningsDay: perhaps something goes amiss today.
func (w *World) happeningsDay() {
	h := w.Happening
	if h != nil && !h.Done && w.Clock < h.Until {
		return
	}
	w.clearHappening()
	if w.Player == nil || !w.amb().Chance(0.25) {
		return
	}
	if w.amb().Chance(0.5) {
		w.loseRing()
	} else {
		w.catUpTree()
	}
}

func (w *World) clearHappening() {
	for _, o := range append([]*Object(nil), w.Over.Objects...) {
		if o.Kind == OLostRing || o.Kind == OCatTree {
			w.RemoveObject(o)
		}
	}
	w.Happening = nil
}

// loseRing: an adult drops a ring somewhere about the village.
func (w *World) loseRing() {
	var folk []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !a.Removed && !a.NPC.Dead && !isChild(a) && a.NPC.Away == "" && a.NPC.Role != RoleTraveller {
			folk = append(folk, a)
		}
	}
	if len(folk) == 0 {
		return
	}
	a := folk[w.amb().Intn(len(folk))]
	cx, cy := 60, 45
	if b := a.NPC.Work; b != nil && b.Map == w.Over {
		cx, cy = b.X+b.W/2, b.Y+b.H+2
	} else if b := a.NPC.Home; b != nil && b.Map == w.Over {
		cx, cy = b.X+b.W/2, b.Y+b.H+2
	}
	m := w.Over
	for tries := 0; tries < 200; tries++ {
		tx, ty := cx+w.amb().Intn(15)-7, cy+w.amb().Intn(11)-3
		if !m.In(tx, ty) || !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || w.objAt(m, tx, ty) {
			continue
		}
		o := w.put(m, OLostRing, tx, ty, 0, 0, &Art{Frames: []*Img{PaintGlint(0), PaintGlint(1)}, OX: 5, OY: 9})
		o.AnimRate = 3
		place := "the square"
		if b := a.NPC.Work; b != nil {
			place = b.Display()
		}
		w.Happening = &Happening{Kind: "ring", Who: a.ID, TX: tx, TY: ty, Until: w.Clock + 5*1440, Place: place}
		w.PostNotice(fmt.Sprintf("Day %d: LOST: an engraved silver ring, somewhere near %s. %s will give a reward for its return.", w.Day(), place, a.Name))
		return
	}
}

// catUpTree: a child's cat, too high in a tree near the village.
func (w *World) catUpTree() {
	var kids []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && isChild(a) && !a.Removed && !a.NPC.Dead {
			kids = append(kids, a)
		}
	}
	if len(kids) == 0 {
		return
	}
	kid := kids[w.amb().Intn(len(kids))]
	var trees []*Object
	for _, o := range w.Over.Objects {
		if o.Kind == OTree && !o.Hidden && math.Hypot(float64(o.TX)-60, float64(o.TY)-45) < 22 && w.Over.Walkable(o.TX, o.TY+1) && w.Over.BldAt(o.TX, o.TY+1) < 0 {
			trees = append(trees, o)
		}
	}
	if len(trees) == 0 {
		return
	}
	t := trees[w.amb().Intn(len(trees))]
	c := w.put(w.Over, OCatTree, t.TX, t.TY+1, 0, 0, single(paintCatInTree(), 7, 60))
	c.Name = "A cat, stuck"
	// left be, a cat comes down by itself in a few hours
	w.Happening = &Happening{Kind: "cat", Who: kid.ID, TX: c.TX, TY: c.TY, Until: w.Clock + float64(180+w.amb().Intn(150))}
}

// happeningTick, each game minute: a cat nobody fetched down climbs down on
// its own when its time is up (the child stops calling then, so the cat
// must not still be up there).
func (w *World) happeningTick() {
	h := w.Happening
	if h == nil || h.Done || h.Kind != "cat" || w.Clock < h.Until {
		return
	}
	for _, o := range append([]*Object(nil), w.Over.Objects...) {
		if o.Kind == OCatTree {
			w.RemoveObject(o)
		}
	}
	h.Done = true
	if kid := w.actorByID(h.Who); kid != nil && kid.NPC != nil && kid.Map == w.Over && dist(kid.X, kid.Y, float64(h.TX*TS), float64(h.TY*TS)) < 4*TS {
		kid.Say(pickAmb(w, "You came down! Silly thing.", "There you are!", "Don't do that again."), 3)
	}
}

// restoreHappening puts a saved trouble back in the world.
func (w *World) restoreHappening(h *Happening) {
	if h == nil || h.Done || w.Clock >= h.Until {
		return
	}
	w.Happening = h
	switch h.Kind {
	case "ring":
		o := w.put(w.Over, OLostRing, h.TX, h.TY, 0, 0, &Art{Frames: []*Img{PaintGlint(0), PaintGlint(1)}, OX: 5, OY: 9})
		o.AnimRate = 3
	case "cat":
		c := w.put(w.Over, OCatTree, h.TX, h.TY, 0, 0, single(paintCatInTree(), 7, 60))
		c.Name = "A cat, stuck"
	}
}

// happeningFor: is this villager caught up in today's trouble?
func (w *World) happeningFor(a *Actor) *Happening {
	h := w.Happening
	if h == nil || h.Done || h.Who != a.ID || w.Clock >= h.Until {
		return nil
	}
	return h
}

// planCatWatch: the child waits under the tree, calling.
func (w *World) planCatWatch(a *Actor, h *Happening) *Activity {
	// stand at the foot of the tree (the cat's tile is clear ground; the
	// one below it may be someone's wall)
	x, y := tileCenter(h.TX, h.TY)
	act := newAct(ActPlay, "calling to a cat in a tree", goTo(w.Over, x+12, y), useTick(AnWave, HNone, 60, func(w *World, a *Actor, dm float64) {
		a.Dir = DirUp
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.08) {
			a.Say(pickAmb(w, "Come down! Please come down!", "Kitty! Kitty, kitty!", "Can somebody help? He's stuck!"), 2.5)
		}
	}, nil))
	act.Until = h.Until
	return act
}

// RescueCat: coax it down.
func (w *World) RescueCat(p *Actor, o *Object) string {
	h := w.Happening
	if h == nil || h.Kind != "cat" || h.Done {
		return ""
	}
	h.Done = true
	w.RemoveObject(o)
	p.PlayAnim(AnWave, HNone, 1.5)
	kid := w.actorByID(h.Who)
	msg := "You climb up, talk soft, and bring the cat down tucked in your arm."
	if kid == nil || kid.NPC == nil {
		return msg
	}
	kid.Say(pickAmb(w, "You got him! Thank you thank you thank you!", "He's not even sorry. Thank you!"), 3)
	w.Emit(kid.Map, PHeart, kid.X, kid.Y-30, 0, 3, 0)
	thank := func(a *Actor, n float64) {
		r := a.NPC.R(p.ID)
		r.Aff = math.Min(100, r.Aff+n)
		a.NPC.Remember(w, MemHelped, p.ID, 0.5, "rescued "+firstName(kid.Name)+"'s cat")
	}
	thank(kid, 8)
	for _, id := range kid.NPC.Parents {
		if par := w.actorByID(id); par != nil && par.NPC != nil && !par.NPC.Dead {
			thank(par, 4)
		}
	}
	if kid.NPC.Act != nil {
		kid.NPC.Act.Done = true
	}
	return msg + " " + firstName(kid.Name) + " is beside themself with relief."
}

// PickUpRing: there it is.
func (w *World) PickUpRing(p *Actor, o *Object) string {
	h := w.Happening
	w.RemoveObject(o)
	p.Inv.Add(ILostRing, 1)
	if h == nil || h.Kind != "ring" {
		return "A silver ring, engraved inside."
	}
	owner := w.actorByID(h.Who)
	if owner == nil {
		return "A silver ring, engraved inside."
	}
	return "A silver ring with initials inside: " + initials(owner.Name) + ". This must be " + firstName(owner.Name) + "'s."
}

func initials(name string) string {
	var out []string
	for _, f := range strings.Fields(name) {
		out = append(out, string([]rune(f)[0])+".")
	}
	return strings.Join(out, " ")
}

// ReturnRing: give it back.
func (w *World) ReturnRing(owner *Actor) string {
	p := w.Player
	h := w.Happening
	if p.Inv.Count(ILostRing) == 0 || h == nil || h.Kind != "ring" || h.Who != owner.ID {
		return ""
	}
	p.Inv.Take(ILostRing, 1)
	h.Done = true
	reward := 15
	owner.Coins = max(0, owner.Coins-reward)
	p.Coins += reward
	r := owner.NPC.R(p.ID)
	r.Aff = math.Min(100, r.Aff+10)
	r.Trust = math.Min(100, r.Trust+10)
	owner.NPC.Remember(w, MemHelped, p.ID, 0.6, "found my ring")
	w.Sound("coin", nil)
	return pickAmb(w, "My ring! Oh, I thought it was gone for good. Here, take this, I insist.", "You found it! My mother's ring. Thank you, truly.") + fmt.Sprintf(" (+%d gold)", reward)
}
