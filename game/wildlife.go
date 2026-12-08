package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Wildlife. Rabbits graze the meadows and deer the forest edges, away from
// the village. They bolt when you come close (deer from much further off)
// and run until they feel safe. Boars root in the deep woods and don't
// run: get too close and one lowers its head and charges, gores you, backs
// off and comes again, until it's badly hurt and breaks away. All can be
// hunted, with a bow from range or by getting close enough to strike: a
// rabbit gives meat, a deer venison and a hide, a boar meat and a tusk.
// The valley's numbers recover a little each day.

type WildKind int

const (
	WildRabbit WildKind = iota
	WildDeer
	WildBoar
	WildDuck
	WildHedgehog
	NumWildKinds
)

type wildSpecies struct {
	Noun        string
	HP          float64
	Walk, Run   float64
	Flee        float64 // how close you can get before it bolts
	Cap         int     // how many the valley holds
	Loot        []ItemID
	Coat        [7]uint32
	NeedsTrees  bool
	MinFromHome float64 // tiles from the square
	Charge      float64 // how close you can get before it charges (0: it never does)
	Gore        float64 // the damage of a charge
	Valor       float64
}

var wildSpeciesList = [NumWildKinds]wildSpecies{
	WildRabbit: {Noun: "rabbit", HP: 8, Walk: 22, Run: 118, Flee: 70, Cap: 8, Loot: []ItemID{IRabbitMeat},
		Coat: [7]uint32{0x6a5440, 0x8a7258, 0xb09878, 0xd0bc9c, 0xf0e8dc, 0xc8beb0, 0x4a3a2a}, MinFromHome: 14},
	WildDeer: {Noun: "deer", HP: 36, Walk: 26, Run: 132, Flee: 130, Cap: 4, Loot: []ItemID{IVenison, IVenison, IDeerHide},
		Coat: [7]uint32{0x5a3418, 0x8a5a2e, 0xb07a42, 0xd8a868, 0xf2e6d0, 0xc8b898, 0x4a3424}, NeedsTrees: true, MinFromHome: 20},
	WildBoar: {Noun: "boar", HP: 55, Walk: 20, Run: 126, Flee: 0, Cap: 3, Loot: []ItemID{IBoarMeat, IBoarMeat, ITusk},
		Coat: [7]uint32{0x3a2c24, 0x5e4a3a, 0x8a735c, 0xa89078, 0xf4ecd6, 0xc8b8a0, 0x221a18}, NeedsTrees: true, MinFromHome: 24,
		Charge: 84, Gore: 12, Valor: 70},
	// ducks keep to the water and aren't hunted; ducks.go places them
	WildDuck: {Noun: "duck", HP: 4, Walk: 12, Run: 0, Flee: 58, Cap: 0,
		Coat: [7]uint32{0x5a4a3a, 0x7a6a5a, 0x9a8a78, 0xb8aa98, 0xc88a6a, 0x9a6a50, 0x2a2a2a}},
	// hedgehogs come out in the gardens at dusk; hedgehogs.go places them
	WildHedgehog: {Noun: "hedgehog", HP: 4, Walk: 9, Run: 0, Flee: hedgehogFlee, Cap: 0,
		Coat: [7]uint32{0x2e241c, 0x5a4634, 0x8a7456, 0xd8c8a6, 0xdcc49c, 0xb09474, 0x2a2020}},
}

type Wildlife struct {
	Kind          WildKind
	HomeX, HomeY  float64
	fleeT, think  float64
	tx, ty        float64
	graze         bool
	chargeT, cool float64 // a boar's charge, and its breather after one
	runT          float64 // seconds it's been running (it tires)
	from          *Actor  // what it's running from
	Rec           int32   // the animal it is (ecolive.go)
	recRegion     int
	Wary          float64 // its learned fear of people
	Kept          int32   // the record of a kept animal (captivity.go); Rec is 0
	Led           bool    // on a rope behind the player (keepers.go)
	// what it makes of who's about (wildfear.go)
	Mood   int     // relaxed, alert, curious, fleeing, hiding
	Watch  *Actor  // whoever it's watching
	alertT float64 // how long it's been watching them
	lastD  float64 // how far off they were, a moment ago
	Under  bool    // down its burrow, out of sight
	underT float64 // till it comes up again
	senseT float64
	// a duck in the air (ducks.go), a hedgehog making for its nest
	// (hedgehogs.go)
	Air               float64 // how high it is
	flyT, flyDur      float64
	fromX, fromY      float64
	duckGone, hogHome bool
	hogHomeT          float64
	below             *Map    // the map above the burrow it's down (wildfear.go)
	lying             bool    // bedded down at its resting hours (wildrest.go)
	food              *Object // food put down it's going to, or eating (wildfeed.go)
	winter            bool    // in its winter coat (FIXES §68)
	foodLook, eatT    float64
}

// airLift: how high above the ground a creature is just now.
func (a *Actor) airLift() float64 {
	if a.Wild != nil {
		return a.Wild.Air
	}
	return 0
}

func init() {
	def := func(id ItemID, name string, cat ItemCat, price int, desc string) *ItemDef {
		d := &ItemDef{Name: name, Cat: cat, Price: price, Desc: desc}
		Items[id] = d
		return d
	}
	def(IRabbitMeat, "Rabbit", CatFood, 4, "A brace of rabbit. Better in a stew.").Food = 6
	def(IVenison, "Venison", CatFood, 9, "Lean red meat from a forest deer. Roast it.").Food = 10
	def(IDeerHide, "Deer hide", CatMaterial, 14, "A supple hide, worth good coin to a leatherworker.")
	def(IRabbitStew, "Rabbit stew", CatFood, 15, "Rabbit and carrots, slow cooked.").Food = 55
	def(IRoastVenison, "Roast venison", CatFood, 18, "Seared over the fire. A hunter's supper.").Food = 50
	def(IBoarMeat, "Boar meat", CatFood, 8, "Dark, rich meat. Roast it on the spit.").Food = 7
	def(ITusk, "Boar tusk", CatMaterial, 16, "A curved ivory tusk. Proof you faced one down.")
	def(IRoastBoar, "Spit-roast boar", CatFood, 22, "Crackling skin and wild garlic. A feast for the brave.").Food = 64
	Recipes = append(Recipes, Recipe{IRoastBoar, 2, StStove, map[ItemID]int{IBoarMeat: 1, IFirewood: 1, IRamsons: 1}, 2})
	finishItems(IRabbitMeat, IVenison, IDeerHide, IRabbitStew, IRoastVenison, IBoarMeat, ITusk, IRoastBoar)
}

func paintWildIcon(m *Img, id ItemID) bool {
	switch id {
	case IRabbitMeat:
		m.FillEllipse(3, 5, 10, 7, e.Hex(0xc87a6a))
		m.FillEllipse(4, 6, 6, 3, e.Hex(0xe8a898))
		m.FillRect(11, 4, 3, 2, e.Hex(0xf0e8dc))
	case IVenison:
		m.FillEllipse(2, 4, 12, 9, e.Hex(0x9a3a2a))
		m.FillEllipse(4, 5, 7, 4, e.Hex(0xc85a48))
		m.FillEllipse(2, 10, 12, 3, e.Hex(0xf0e0d0))
	case IDeerHide:
		m.FillEllipse(2, 3, 12, 11, e.Hex(0xb07a42))
		m.FillRect(1, 5, 2, 2, e.Hex(0xb07a42))
		m.FillRect(13, 5, 2, 2, e.Hex(0xb07a42))
		m.FillEllipse(5, 6, 6, 5, e.Hex(0xd8a868))
	case IRabbitStew:
		m.FillEllipse(1, 7, 14, 8, e.Hex(0x7a5a3a))
		m.FillEllipse(2, 5, 12, 5, e.Hex(0xb07a4a))
		m.Set(5, 6, e.Hex(0xe87a2a))
		m.Set(9, 7, e.Hex(0xe8c8b8))
	case IRoastVenison:
		m.FillEllipse(2, 5, 12, 8, e.Hex(0x7a3a1a))
		m.FillEllipse(4, 6, 7, 4, e.Hex(0xa85a30))
		m.Line(12, 3, 14, 1, e.Hex(0xf0e8dc))
	case IBoarMeat:
		m.FillEllipse(2, 4, 12, 9, e.Hex(0x7a2a24))
		m.FillEllipse(4, 5, 7, 4, e.Hex(0xa8443a))
		m.FillEllipse(9, 9, 4, 3, e.Hex(0xf0e0d0))
	case ITusk:
		m.Line(3, 12, 6, 6, e.Hex(0xf0e6cc))
		m.Line(4, 12, 7, 6, e.Hex(0xf0e6cc))
		m.Line(6, 6, 10, 3, e.Hex(0xe0d4b8))
		m.Line(7, 6, 11, 3, e.Hex(0xe0d4b8))
		m.Set(12, 3, e.Hex(0xc8b8a0))
	case IRoastBoar:
		m.FillEllipse(1, 5, 14, 9, e.Hex(0x6a3014))
		m.FillEllipse(3, 6, 9, 4, e.Hex(0xb06a34))
		m.Set(5, 7, e.Hex(0x6aa040))
		m.Set(10, 8, e.Hex(0x6aa040))
	default:
		return false
	}
	return true
}

func (w *World) SpawnWild(m *Map, x, y float64, k WildKind) *Actor {
	sp := &wildSpeciesList[k]
	a := &Actor{ID: w.NewID(), Name: capFirst(sp.Noun), Kind: KWild, Map: m, X: x, Y: y, Speed: sp.Walk, Inv: NewInv(), Size: 5, Dir: DirLeft}
	a.MaxHP, a.HP = sp.HP, sp.HP
	if k == WildDeer {
		a.Size = 8
	}
	a.Wild = &Wildlife{Kind: k, HomeX: x, HomeY: y, tx: x, ty: y}
	a.Valor = sp.Valor
	if k == WildBoar {
		a.Size = 8
	}
	w.Actors = append(w.Actors, a)
	return a
}

// wildSpot finds somewhere a creature of this kind would live.
func (w *World) wildSpot(k WildKind) (float64, float64, bool) {
	m := w.Over
	sp := &wildSpeciesList[k]
	r := w.amb()
	for tries := 0; tries < 600; tries++ {
		tx, ty := 3+r.Intn(m.W-6), 3+r.Intn(m.H-6)
		if m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 {
			continue
		}
		if math.Hypot(float64(tx)-60, float64(ty)-45.5) < sp.MinFromHome {
			continue
		}
		if p := w.Player; p != nil && p.Map == m && dist(p.X, p.Y, float64(tx*TS), float64(ty*TS)) < 12*TS {
			continue // nothing pops up under your nose
		}
		if sp.NeedsTrees {
			trees := 0
			for _, o := range m.Objects {
				if o.Kind == OTree && iabs(o.TX-tx) <= 4 && iabs(o.TY-ty) <= 4 {
					trees++
				}
			}
			if trees < 3 {
				continue
			}
		}
		x, y := tileCenter(tx, ty)
		return x, y, true
	}
	return 0, 0, false
}

func iabs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// wildlifeDay tops the valley's game back up, a little at a time.
func (w *World) wildlifeDay(initial bool) {
	count := [NumWildKinds]int{}
	for _, a := range w.Actors {
		if a.Wild != nil && !a.Removed {
			count[a.Wild.Kind]++
		}
	}
	for k := WildKind(0); k < NumWildKinds; k++ {
		add := 2
		if initial {
			add = wildSpeciesList[k].Cap
		}
		for i := 0; i < add && count[k] < wildSpeciesList[k].Cap; i++ {
			if x, y, ok := w.wildSpot(k); ok {
				w.SpawnWild(w.Over, x, y, k)
				count[k]++
			}
		}
	}
}

func (w *World) updateWildlife(dt float64) {
	p := w.Player
	for _, a := range w.Actors {
		if a.Wild == nil || a.Removed {
			continue
		}
		a.Wild.winter = w.Season() == 3 // the winter coat, grown in for the cold months
		if a.Wild.Under {
			// down the burrow: up again when it's time and it's quiet above
			w.underground(a, dt)
			continue
		}
		if p != nil && a.Map != p.Map && (w.Tick+a.ID)%6 != 0 {
			continue
		}
		wl := a.Wild
		sp := &wildSpeciesList[wl.Kind]
		a.AnimT += dt
		if a.HurtT > 0 {
			a.HurtT -= dt
		}
		w.applyKnockback(a, dt)
		wl.fleeT -= dt
		wl.think -= dt
		a.Moving = false
		if w.ledTick(a, dt) || w.tamedTick(a, dt) {
			continue
		}
		if wl.Kind == WildDuck {
			w.updateDuck(a, dt)
			continue
		}
		if wl.Kind == WildHedgehog {
			w.updateHedgehog(a, dt)
			continue
		}
		if sp.Charge > 0 && w.boarTurn(a, p, sp, dt) {
			continue
		}
		// who's about, and what it makes of them (wildfear.go): it notices
		// people (anyone, not only you) and wolves from further off than it
		// runs, sooner if they come running or riding; it watches before it
		// goes; some are curious; it grows used to those who leave it be
		if th, mood := w.wildSense(a, sp, dt); th != nil && mood == wsFlee {
			if wl.fleeT <= 0 && th == p {
				w.ecoStartled(a)
			}
			wl.fleeT = 2.5
			wl.from = th
		}
		if wl.fleeT <= 0 && wl.lying && w.wildResting(a) && wl.Mood != wsCurious {
			// bedded down, it watches from where it lies, head up, and
			// stays down unless something comes near enough to put it up
			w.wildMood(a, dt)
			a.Moving = false
			continue
		}
		if wl.fleeT <= 0 && w.wildMood(a, dt) {
			continue // watching, or creeping closer to see
		}
		if wl.fleeT <= 0 {
			wl.runT = math.Max(0, wl.runT-dt*0.5)
		}
		src := wl.from
		if src == nil || src.Removed || src.Map != a.Map {
			src = p
		}
		if wl.fleeT > 0 && src != nil && w.bolt(a, src, sp, dt) {
			continue // to ground (wildfear.go)
		}
		if wl.fleeT > 0 && src != nil {
			dx, dy := a.X-src.X, a.Y-src.Y
			d := math.Max(1, math.Hypot(dx, dy))
			step := wildSpeed(wl, sp.Run) * dt
			wl.runT += dt
			ox, oy := a.X, a.Y
			w.moveBy(a, dx/d*step, dy/d*step)
			if math.Hypot(a.X-ox, a.Y-oy) < step*0.3 {
				// cornered: dart sideways
				w.moveBy(a, -dy/d*step, dx/d*step)
			}
			a.Moving = true
			a.Dir = dirFromVec(dx, dy)
			wl.graze = false
			if wl.Kept == 0 {
				wl.HomeX, wl.HomeY = a.X, a.Y // settle wherever it ends up
			}
			continue
		}
		// a rabbit's resting hours: home, and down
		if w.rabbitResting(a) && wl.Kept == 0 && !wl.Led && w.hasBurrow(a) {
			d := dist(a.X, a.Y, wl.HomeX, wl.HomeY)
			if d < 6 {
				w.goBelow(a)
				wl.underT = 20
				continue
			}
			step := math.Min(d, sp.Walk*dt)
			if w.moveBy(a, (wl.HomeX-a.X)/d*step, (wl.HomeY-a.Y)/d*step) {
				a.Moving = true
				a.Dir = dirFromVec(wl.HomeX-a.X, wl.HomeY-a.Y)
				continue
			}
		}
		// food put down near it (wildfeed.go)
		if w.wildFeedTick(a, sp, dt) {
			continue
		}
		// a deer's or a boar's resting hours: to its lying-up place, and down
		if (wl.Kind == WildDeer || wl.Kind == WildBoar) && w.wildRestTick(a, sp, dt) {
			continue
		}
		// amble and graze
		if wl.think <= 0 {
			wl.think = 2 + w.amb().Float()*5
			wl.graze = w.amb().Chance(0.5)
			wl.tx = wl.HomeX + w.amb().FRange(-3, 3)*TS
			wl.ty = wl.HomeY + w.amb().FRange(-2, 2)*TS
		}
		if !wl.graze {
			dx, dy := wl.tx-a.X, wl.ty-a.Y
			if d := math.Hypot(dx, dy); d > 3 {
				step := math.Min(d, sp.Walk*dt)
				if !w.moveBy(a, dx/d*step, dy/d*step) {
					wl.think = 0
				}
				a.Moving = true
				a.Dir = dirFromVec(dx, dy)
			}
		}
	}
}

// boarTurn: a boar's temper. Returns true if it's charging this tick.
func (w *World) boarTurn(a, p *Actor, sp *wildSpecies, dt float64) bool {
	wl := a.Wild
	wl.cool -= dt
	if p == nil || p.Map != a.Map || p.Removed || p.KO || p.Riding != nil && wl.chargeT <= 0 {
		wl.chargeT = 0
		return false
	}
	d := dist(a.X, a.Y, p.X, p.Y)
	if a.HP < a.MaxHP*0.35 {
		// badly hurt: it breaks away
		wl.chargeT = 0
		if d < 180 {
			wl.fleeT = 2.5
		}
		return false
	}
	if wl.chargeT <= 0 && wl.cool <= 0 && wl.fleeT <= 0 && d < sp.Charge {
		wl.chargeT = 2.2
		wl.graze = false
		w.Float(a.Map, a.X, a.Y-22, "!", 0xff6040)
		w.Sound("growl", a)
		w.Emit(a.Map, PDust, a.X, a.Y, 6, 6, 0x9a8a7a)
	}
	if wl.chargeT <= 0 {
		return false
	}
	wl.chargeT -= dt
	dx, dy := p.X-a.X, p.Y-a.Y
	dd := math.Max(1, math.Hypot(dx, dy))
	step := sp.Run * dt
	w.moveBy(a, dx/dd*step, dy/dd*step)
	a.Moving = true
	a.Dir = dirFromVec(dx, dy)
	if dd < 18 {
		if p.Iframe <= 0 && !(p.Cb.Dodge > 0) {
			w.Damage(a, p, sp.Gore, dx/dd, dy/dd, 220, false)
		}
		wl.chargeT, wl.cool, wl.fleeT = 0, 3.5, 1.1 // back off, then come again
	}
	if wl.chargeT <= 0 && wl.cool <= 0 {
		wl.cool = 2.5 // missed: catch its breath
	}
	return true
}

// killWild: a hunted creature falls; the hunter takes what it gives.
func (w *World) killWild(src, t *Actor) {
	t.Removed = true
	w.ecoDied(t, src)
	w.keptKilled(t, "killed in its pen")
	w.Emit(t.Map, PDust, t.X, t.Y, 4, 10, 0x9a8a7a)
	if src == nil || src != w.Player {
		return
	}
	sp := &wildSpeciesList[t.Wild.Kind]
	if len(sp.Loot) == 0 {
		w.Toast(fmt.Sprintf("You kill the %s. Nobody will thank you for it.", sp.Noun), 0xc0a090)
		return
	}
	got := map[ItemID]int{}
	for _, id := range sp.Loot {
		got[id]++
	}
	msg := ""
	for _, id := range sp.Loot {
		if n := got[id]; n > 0 {
			src.Inv.Add(id, n)
			logCatch(src, id, n)
			if msg != "" {
				msg += ", "
			}
			msg += itemCount(id, n)
			got[id] = 0
		}
	}
	w.Float(t.Map, t.X, t.Y-24, "+"+msg, 0xe0c090)
	w.Toast(fmt.Sprintf("You bring down a %s: %s.", sp.Noun, msg), 0xe0d0a0)
}

var wildCache = map[string]*Img{}

// pxlTrimmed draws a sprite cropped to its painted pixels, so a padded
// sheet cell stands on its feet exactly like the built-in drawing.
func pxlTrimmed(spr *pxlSprite, pal pxlPalette, flip bool) *Img {
	x0, y0, x1, y1 := spr.w, spr.h, -1, -1
	for y := 0; y < spr.h; y++ {
		for x := 0; x < spr.w; x++ {
			if spr.px[y*spr.w+x] != '.' {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		x0, y0, x1, y1 = 0, 0, spr.w-1, spr.h-1
	}
	img := e.NewImage(x1-x0+1, y1-y0+1)
	ox := -x0
	if flip {
		ox = -(spr.w - 1 - x1)
	}
	drawPxl(img, spr, ox, -y0, pal, false, flip)
	return img
}

func wildFrame(a *Actor) *Img {
	wl := a.Wild
	if wl.Kind == WildDuck && wl.Air > 0 {
		return duckFlyFrame(a)
	}
	sp := &wildSpeciesList[wl.Kind]
	dn, flip := "left", false
	switch a.Dir {
	case DirDown:
		dn = "down"
	case DirUp:
		dn = "up"
	case DirRight:
		flip = true
	}
	f := 0
	if a.Moving {
		speed := 8.0
		if wl.fleeT > 0 || wl.chargeT > 0 {
			speed = 14
		}
		f = [4]int{0, 1, 0, 2}[int(a.AnimT*speed)%4]
	} else if wl.graze && dn == "left" && wl.Kind == WildDeer {
		f = 3
	}
	if wl.Kind == WildDuck {
		f = 0
		if wl.graze && dn == "left" {
			f = 1 // dabbling, tail up
		}
	}
	if wl.Kind == WildHedgehog && wl.fleeT > 0 {
		dn, f, flip = "left", 3, false // rolled up
	}
	// how it holds itself (FIXES §79-80): head up and still, watching; neck
	// out, creeping nearer to see; the deer's white tail up as it goes
	pose := 0
	switch {
	case wl.Mood < 0: // (the plain frame the pose is made from)
	case wildLying(a) && dn == "left":
		pose = 4 // lying down (wildrest.go)
	case wl.Kind == WildHedgehog && wl.fleeT > 0:
	case wl.Mood == wsAlert && !a.Moving:
		pose = 1
	case wl.Mood == wsCurious:
		pose = 2
	case wl.Kind == WildDeer && a.Moving && wl.fleeT > 0:
		pose = 3
	}
	if pose != 0 && dn != "left" && pose != 3 && pose != 4 {
		pose = 0 // (seen head-on or from behind, the head's already up)
	}
	if pose != 0 {
		key := fmt.Sprintf("%s/%s/%d/%v/p%d", sp.Noun, dn, f, flip, pose)
		if img, ok := wildCache[key]; ok {
			return img
		}
		a2 := *a
		w2 := *wl
		w2.Mood = -1
		a2.Wild = &w2
		img := wildPose(wildFrame(&a2), pose, flip, sp)
		wildCache[key] = img
		return img
	}
	key := fmt.Sprintf("%s/%s/%d/%v", sp.Noun, dn, f, flip)
	if wl.winter {
		key += "/winter"
	}
	if img, ok := wildCache[key]; ok {
		return img
	}
	spr := pxl(fmt.Sprintf("wild_%s_%s_%d", sp.Noun, dn, f))
	if spr == nil {
		spr = pxl(fmt.Sprintf("wild_%s_%s_0", sp.Noun, dn))
	}
	var img *Img
	if spr != nil {
		c := sp.Coat
		if wl.winter {
			c = winterCoat(wl.Kind, c)
		}
		pal := pxlPalette{'1': e.Hex(c[0]), '2': e.Hex(c[1]), '3': e.Hex(c[2]), '4': e.Hex(c[3]), 'c': e.Hex(c[4]), 'C': e.Hex(c[5]), 'b': e.Hex(c[6]),
			'e': e.Hex(0x1c1626), 'n': e.Hex(0x2a2228), 'p': e.Hex(0xe08a8a),
			'g': e.Hex(0x2a7a4a), 'y': e.Hex(0xe8c030), 'w': e.Hex(0xf4f4f0)} // a mallard's head, beak and collar
		img = pxlTrimmed(spr, pal, flip)
	} else {
		img = e.NewImage(10, 8)
		img.FillEllipse(0, 0, 10, 8, e.Hex(sp.Coat[2]))
		img.Outline(cOutline)
	}
	wildCache[key] = img
	return img
}
