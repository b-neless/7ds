package game

import (
	"fmt"

	e "github.com/b-neless/7ds/engine"
)

// A fish tub at home. A coopered tub of water (a workbench: wood and cord)
// set up in your own house keeps a few small live fish: each one is its
// own fish, with its kind, its weight and the day it came. Put them in
// alive from your keepnet; feed them every day or two (crumbs, paste,
// grubs or worms) or they weaken and die. A tub is no place for a big
// fish: anything over a couple of pounds, or a kind that grows big, pines
// and dies within days. Take one out into your keepnet to let it go in
// the river or a pond.

const tubRoom = 4

func init() {
	Items[IFishTubKit] = &ItemDef{Name: "Fish tub kit", Cat: CatMisc, Price: 14, Desc: "A coopered tub to keep a few small live fish at home. Set it up in your own house."}
	finishItems(IFishTubKit)
	furnitureKits = append(furnitureKits, IFishTubKit)
	Recipes = append(Recipes, Recipe{IFishTubKit, 1, StBench, map[ItemID]int{IWood: 3, IRope: 1}, 2})
}

func paintTubIcon(m *Img, id ItemID) bool {
	if id != IFishTubKit {
		return false
	}
	m.FillEllipse(2, 5, 12, 9, e.Hex(0x9a6a3a))
	m.FillEllipse(3, 4, 10, 4, e.Hex(0x3a6a9a))
	m.HLine(2, 13, 9, e.Hex(0x5a5a60))
	m.Set(7, 5, e.Hex(0xd88a3a))
	return true
}

// PaintFishTub: the tub in a room, with a flash of fish when it has any.
func PaintFishTub(fish int) *Img {
	m := e.NewImage(22, 20)
	m.FillEllipse(1, 6, 20, 13, e.Hex(0x8a5a2e))
	for _, x := range []int{5, 11, 16} {
		m.VLine(x, 9, 18, e.Hex(0x6a4220))
	}
	m.HLine(2, 19, 13, e.Hex(0x5a5a60)) // the hoop
	m.FillEllipse(2, 4, 18, 6, e.Hex(0x2e5a82))
	m.FillEllipse(4, 5, 10, 3, e.Hex(0x3e6e98))
	for i := 0; i < fish && i < tubRoom; i++ {
		x := 5 + i*3
		m.HLine(x, x+2, 6+i%2, e.Hex(0xd8a050))
	}
	m.Outline(cOutline)
	return m
}

// TubFish: one fish living in a tub.
type TubFish struct {
	Map    string
	TX, TY int // the tub it's in
	Fi     int
	Oz     int
	Age    float64
	Since  int // the day it went in
	Fed    int // the day it was last fed
	Weak   int // days it's pined
}

func (t *TubFish) kind() *FishDef { return Fishes[t.Fi] }

// tubFish: the fish in a tub.
func (w *World) tubFish(o *Object) []*TubFish {
	var out []*TubFish
	for _, t := range w.TubFish {
		if t.Map == o.Map.ID && t.TX == o.TX && t.TY == o.TY {
			out = append(out, t)
		}
	}
	return out
}

func (w *World) refreshTub(o *Object) {
	o.Art = single(PaintFishTub(len(w.tubFish(o))), 11, 19)
}

// tooBig: a fish a tub can't keep.
func tooBigForTub(t *TubFish) bool {
	return t.Oz > 32 || t.kind().AvgOz > 40
}

// PutInTub: a live fish from your keepnet into the tub.
func (w *World) PutInTub(a *Actor, o *Object) string {
	if len(w.tubFish(o)) >= tubRoom {
		return "The tub's full: four's as many as it'll keep."
	}
	if a.P == nil {
		return ""
	}
	for i := len(a.P.Live) - 1; i >= 0; i-- {
		l := a.P.Live[i]
		fi := fishOfItem(l.Item)
		if fi < 0 || w.Clock-l.Clock > keepnetTime(a) || a.Inv.Count(l.Item) == 0 {
			continue
		}
		a.P.Live = append(a.P.Live[:i], a.P.Live[i+1:]...)
		a.Inv.Take(l.Item, 1)
		t := &TubFish{Map: o.Map.ID, TX: o.TX, TY: o.TY, Fi: fi, Oz: l.Oz, Age: l.Age, Since: w.Day(), Fed: w.Day()}
		w.TubFish = append(w.TubFish, t)
		w.refreshTub(o)
		msg := fmt.Sprintf("You tip the %s (%s) into the tub. It noses round the edge.", t.kind().Key, weightStr(t.Oz))
		if tooBigForTub(t) {
			msg += " It's a big fish for a tub."
		}
		return msg
	}
	return "You've no live fish with you. Bring one straight from the river in your keepnet."
}

// FeedTub: crumbs for the fish.
func (w *World) FeedTub(a *Actor, o *Object) string {
	fish := w.tubFish(o)
	if len(fish) == 0 {
		return "There's nothing in the tub to feed."
	}
	for _, id := range []ItemID{IBreadPaste, IGrub, IWorm, IBread} {
		if a.Inv.Take(id, 1) {
			for _, t := range fish {
				t.Fed = w.Day()
			}
			return "You drop in some " + lower(Items[id].Name) + ". The fish rise to it."
		}
	}
	return "You've nothing to feed them: paste, grubs, worms or bread."
}

// TakeFromTub: the newest fish back into your keepnet, alive.
func (w *World) TakeFromTub(a *Actor, o *Object) string {
	fish := w.tubFish(o)
	if len(fish) == 0 || a.P == nil {
		return "The tub's empty."
	}
	t := fish[len(fish)-1]
	w.removeTubFish(t)
	id := t.kind().Item
	a.Inv.Add(id, 1)
	a.P.Live = append(a.P.Live, LiveFish{Item: id, Clock: w.Clock, Oz: t.Oz, Age: t.Age})
	w.refreshTub(o)
	return fmt.Sprintf("You scoop the %s out into your keepnet. Take it to the water to let it go.", t.kind().Key)
}

func (w *World) removeTubFish(t *TubFish) {
	for i, x := range w.TubFish {
		if x == t {
			w.TubFish = append(w.TubFish[:i], w.TubFish[i+1:]...)
			return
		}
	}
}

// tubsDay: hungry or cramped fish weaken; weak fish die.
func (w *World) tubsDay() {
	day := w.Day()
	var dead []*TubFish
	for _, t := range w.TubFish {
		switch {
		case tooBigForTub(t):
			t.Weak += 2
		case day-t.Fed >= 2:
			t.Weak++
		default:
			if t.Weak > 0 {
				t.Weak--
			}
		}
		if t.Weak >= 4 {
			dead = append(dead, t)
		}
	}
	for _, t := range dead {
		w.removeTubFish(t)
		why := "it hadn't been fed"
		if tooBigForTub(t) {
			why = "it was too big for a tub"
		}
		w.Toast(fmt.Sprintf("The %s in your fish tub has died: %s.", t.kind().Key, why), 0xd0b0a0)
		for _, m := range w.MapList {
			for _, o := range m.Objects {
				if o.Kind == OFishTub && m.ID == t.Map && o.TX == t.TX && o.TY == t.TY {
					w.refreshTub(o)
				}
			}
		}
	}
}

// tubLines: what's in the tub.
func (w *World) tubLines(o *Object) []string {
	fish := w.tubFish(o)
	if len(fish) == 0 {
		return []string{"An empty fish tub. Bring live fish home in your keepnet."}
	}
	lines := []string{fmt.Sprintf("Your fish tub: %d %s.", len(fish), plural(len(fish), "fish", "fish"))}
	for _, t := range fish {
		state := "lively"
		switch {
		case t.Weak >= 3:
			state = "barely moving"
		case t.Weak >= 1:
			state = "listless"
		}
		fed := "fed today"
		if d := w.Day() - t.Fed; d == 1 {
			fed = "fed yesterday"
		} else if d > 1 {
			fed = fmt.Sprintf("not fed for %d days", d)
		}
		lines = append(lines, fmt.Sprintf("A %s of %s, here since day %d: %s, %s.", t.kind().Key, weightStr(t.Oz), t.Since, state, fed))
	}
	return lines
}

// TubMenu: look, put one in, feed, take one out.
type TubMenu struct {
	Tub *Object
	l   list
	msg string
}

func (m *TubMenu) Name() string { return "tub" }

func (m *TubMenu) Update(g *Game) bool {
	w := g.W
	a := w.Player
	m.l.items = []string{"Put in a fish from your keepnet", "Feed them", "Take one out", "Done"}
	n := len(w.tubFish(m.Tub))
	m.l.off = []bool{n >= tubRoom, n == 0, n == 0, false}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-112, 236, 224, 13
	switch m.l.update(g) {
	case 0:
		m.msg = w.PutInTub(a, m.Tub)
	case 1:
		m.msg = w.FeedTub(a, m.Tub)
	case 2:
		m.msg = w.TakeFromTub(a, m.Tub)
	case 3, -2:
		return true
	}
	return false
}

func (m *TubMenu) Draw(g *Game, fb *Img) {
	w := g.W
	x0, y0, W, H := ScreenW/2-140, 92, 280, 210
	panel(fb, x0, y0, W, H)
	y := y0 + 12
	lines := w.tubLines(m.Tub)
	if m.msg != "" {
		lines = append(lines, "", m.msg)
	}
	for _, para := range lines {
		for _, l := range e.Wrap(para, W-24) {
			fb.Text(x0+12, y, l, uiInk, 1)
			y += 10
		}
	}
	m.l.draw(fb, uiInk)
}
