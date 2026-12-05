package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Keeping wild animals. A box trap (a workbench: wood and cord) set on
// open grass takes, overnight, a rabbit or a hedgehog that really lives in
// that part of the valley: the very animal, out of the country's own
// count, with its parents, its age and its traits. Take the trap up and
// you carry it; the animal frets, and a day and more shut in a box can
// kill it. Let it out facing into an enclosure and it's yours to keep;
// let it out anywhere else and it's wild again, back in the country.
//
// Kept animals need what wild ones find for themselves. Food in a
// trough (rabbits eat greens and grain, and graze a grassy pen;
// hedgehogs want worms, grubs or eggs); water in a trough or at the
// pen's edge; a hutch to hide in; room. Short of any of it they lose
// condition and fret, and in the end they die. Content, with a mate of
// their own kind, they breed in season like wild ones, and their young
// are real animals with real parents. An animal that can get out will:
// rabbits dig under hurdles, and anything walks out of an open gate or
// through a rotten panel, into the country, wild again. The country's
// count knows its kept animals: a kind gone from the wild but alive in a
// pen is not extinct.

func init() {
	Items[ILiveTrap] = &ItemDef{Name: "Box trap", Cat: CatTool, Price: 7, Desc: "A wooden box with a drop door, baited and set on open grass overnight. Takes a rabbit or a hedgehog alive."}
	Items[IFullTrap] = &ItemDef{Name: "Box trap (occupied)", Cat: CatQuest, Price: 0, Desc: "There's an animal in it, scrabbling. Use it facing into an enclosure to let it into your keeping, or anywhere else to let it go."}
	finishItems(ILiveTrap, IFullTrap)
	Recipes = append(Recipes, Recipe{ILiveTrap, 1, StBench, map[ItemID]int{IWood: 2, IRope: 1}, 1})
}

func paintCaptiveIcon(m *Img, id ItemID) bool {
	switch id {
	case ILiveTrap, IFullTrap:
		m.FillRect(1, 5, 14, 9, e.Hex(0x9a7a4a))
		m.FillRect(1, 4, 14, 2, e.Hex(0xb8945a))
		for x := 3; x < 14; x += 3 {
			m.VLine(x, 7, 12, e.Hex(0x5a3e24))
		}
		if id == IFullTrap {
			m.FillEllipse(5, 8, 6, 4, e.Hex(0x8a7a68))
			m.Set(6, 9, cOutline)
		}
	default:
		return false
	}
	return true
}

// (deer and boar come in haye nets: keepers.go)

// trappable: kinds a box trap takes.
func trappable(key string) bool { return key == "rabbit" || key == "hedgehog" }

// Captive: an animal in someone's keeping.
type Captive struct {
	Rec    int32
	PenX   int // a tile inside its enclosure (-1: in a box trap you carry)
	PenY   int
	Since  int     // the day it was taken
	Stress float64 // 0 calm .. 1 frantic
	Hungry int     // days without enough food
	Thirst int     // days without water
	Owner  int
	Keeper int // the keeper who feeds it, if any (keepers.go)
	actor  *Actor
}

// Cage: the box trap you're carrying, and what's in it.
type Cage struct {
	Rec   int32
	Since float64 // when you took it up (game minutes)
	Led   bool    // a netted animal on a rope, walking behind you
}

// --------------------------------------------------------------------------
// The country's side: kept animals stay real records

// Capture takes a wild animal out of the country's count into keeping.
func (ec *Eco) Capture(id int32) *Animal {
	an := ec.Animal(id)
	if an == nil || !an.alive() {
		return nil
	}
	for i, a := range ec.Animals {
		if a == an {
			ec.Animals = append(ec.Animals[:i], ec.Animals[i+1:]...)
			break
		}
	}
	an.Home, an.Pack = 0, 0
	ec.Kept = append(ec.Kept, an)
	ec.byID[an.ID] = an
	sp := Species[an.Sp]
	ec.note(fmt.Sprintf("Day %d: a %s taken alive out of %s.", ec.dayNo(ec.Day), lower(lastWord(sp.Name)), ec.Regions[an.Region].Name))
	return an
}

// Release: a kept animal goes back to the wild, in a region.
func (ec *Eco) Release(an *Animal, region int, x, y float64) {
	for i, a := range ec.Kept {
		if a == an {
			ec.Kept = append(ec.Kept[:i], ec.Kept[i+1:]...)
			break
		}
	}
	an.Region = uint8(region)
	an.X, an.Y = float32(x), float32(y)
	an.Caution = float32(math.Max(float64(an.Caution), 0.6))
	an.Home = 0
	ec.Animals = append(ec.Animals, an)
	ec.byID[an.ID] = an
}

// keptDied: a kept animal dies; its record goes on in the country's
// remembrance like any other.
func (ec *Eco) keptDied(an *Animal, cause string) {
	for i, a := range ec.Kept {
		if a == an {
			ec.Kept = append(ec.Kept[:i], ec.Kept[i+1:]...)
			break
		}
	}
	an.Cause, an.Died = cause, int32(ec.Day)
	ec.Animals = append(ec.Animals, an) // remembered with the dead till pruned
}

// keptBirth: young born in keeping, to a kept mother.
func (ec *Eco) keptBirth(f, m *Animal) []*Animal {
	sp := Species[f.Sp]
	n := sp.Litter[0] + ec.Rng.Intn(sp.Litter[1]-sp.Litter[0]+1)
	k := (0.55 + 0.45*float64(f.Fed)) * (0.75 + 0.5*float64(f.Genes.Fertility))
	if m != nil && kin(f, m) {
		k *= 0.6
	}
	n = int(math.Max(1, math.Round(float64(n)*k)))
	var out []*Animal
	for i := 0; i < n; i++ {
		y := &Animal{ID: ec.newID(), Sp: f.Sp, Sex: uint8(ec.Rng.Intn(2)), Born: int32(ec.Day), Mother: f.ID, Region: f.Region, Fed: 0.6}
		y.Genes = ec.inherit(f, m)
		if m != nil {
			y.Father = m.ID
			if kin(f, m) {
				y.Hurt = 0.2
			}
		}
		ec.Kept = append(ec.Kept, y)
		ec.byID[y.ID] = y
		out = append(out, y)
	}
	f.Due, f.Sire, f.LastBred = 0, 0, int32(ec.Day)
	return out
}

// keptCount: a kind's animals in keeping.
func (ec *Eco) keptCount(si int) int {
	n := 0
	for _, a := range ec.Kept {
		if int(a.Sp) == si && a.alive() {
			n++
		}
	}
	return n
}

// --------------------------------------------------------------------------
// Box traps

// SetLiveTrap: a box trap on the grass ahead.
func (w *World) SetLiveTrap(a *Actor) string {
	tx, ty, ok := w.grassAhead(a)
	if !ok || a.Map != w.Over {
		return "Face a patch of open grass outdoors."
	}
	if !a.Inv.Take(ILiveTrap, 1) {
		return ""
	}
	o := w.put(a.Map, OLiveTrap, tx, ty, 0, 0, single(paintBoxTrap(false), 10, 12))
	o.Owner, o.Placed, o.Kit = a, true, ILiveTrap
	return "You prop the door up and bait it. Look in the morning."
}

func paintBoxTrap(shut bool) *Img {
	m := e.NewImage(20, 14)
	m.FillRect(1, 4, 18, 9, e.Hex(0x9a7a4a))
	m.FillRect(1, 3, 18, 2, e.Hex(0xb8945a))
	for x := 4; x < 18; x += 4 {
		m.VLine(x, 6, 11, e.Hex(0x5a3e24))
	}
	if shut {
		m.FillRect(0, 3, 2, 10, e.Hex(0x6a4a2a))
	} else {
		m.Line(0, 3, 0, 0, e.Hex(0x6a4a2a))
		m.HLine(0, 3, 0, e.Hex(0x6a4a2a))
	}
	m.Outline(cOutline)
	return m
}

// liveTrapsDay: overnight, an animal of that part of the valley may walk in.
func (w *World) liveTrapsDay() {
	ec := w.Eco
	if ec == nil || w.Over == nil {
		return
	}
	for _, o := range w.Over.Objects {
		if o.Kind != OLiveTrap || o.Hidden || o.Stage != 0 {
			continue
		}
		ri := w.ecoRegionAt(o.Map, o.X, o.Y)
		if ri < 0 {
			continue
		}
		net := o.Var == 1
		var cands []*Animal
		for _, an := range ec.Animals {
			k := Species[an.Sp].Key
			takes := trappable(k) && !net || netted(k) && net
			if an.alive() && int(an.Region) == ri && takes && an.ageYears(ec.Day) >= 0.2 {
				if Species[an.Sp].Hibernates && ec.season(ec.Day) == 3 {
					continue // asleep for the winter
				}
				cands = append(cands, an)
			}
		}
		rg := ec.Regions[ri]
		chance := math.Min(0.6, float64(len(cands))/math.Max(1, rg.Meadow+rg.Garden)*12)
		if net {
			chance = math.Min(0.35, float64(len(cands))/math.Max(1, rg.Meadow+rg.Forest)*60)
		}
		if len(cands) == 0 || !w.amb().Chance(chance) {
			continue
		}
		an := cands[w.amb().Intn(len(cands))]
		// wary animals pass it by
		if w.amb().Chance(float64(an.Caution) * 0.7) {
			continue
		}
		w.retireActorOf(an.ID)
		ec.Capture(an.ID)
		o.Stage = int(an.ID)
		if net {
			o.Art = single(PaintHayeNet(true), 16, 21)
		} else {
			o.Art = single(paintBoxTrap(true), 10, 12)
		}
	}
}

// retireActorOf: the creature on the map for a record goes.
func (w *World) retireActorOf(id int32) {
	for _, a := range w.Actors {
		if !a.Removed && actorRec(a) == id {
			a.Removed = true
		}
	}
}

// TakeUpTrap: lift a box trap; with an animal in it, you carry it.
func (w *World) TakeUpTrap(a *Actor, o *Object) string {
	kit := o.Kit
	if kit == INone {
		kit = ILiveTrap
	}
	if o.Stage == 0 {
		w.RemoveObject(o)
		a.Inv.Add(kit, 1)
		if kit == IHayeNet {
			return "Nothing ran into it. You take the net down."
		}
		return "Empty. You knock the bait out and take the trap up."
	}
	if a.P == nil {
		return ""
	}
	if a.P.Cage != nil {
		return "You've already an animal in a trap to carry. See to that one first."
	}
	an := w.Eco.Animal(int32(o.Stage))
	w.RemoveObject(o)
	if an == nil || !an.alive() {
		a.Inv.Add(kit, 1)
		return "Whatever was in it is dead."
	}
	if kit == IHayeNet {
		// untangled and on a rope: it walks behind you
		a.Inv.Add(IHayeNet, 1)
		a.Inv.Add(ILedAnimal, 1)
		a.P.Cage = &Cage{Rec: an.ID, Since: w.Clock, Led: true}
		if k, live := wildKindOf(int(an.Sp)); live {
			c := w.SpawnWild(o.Map, o.X, o.Y, k)
			c.Wild.Kept, c.Wild.Led = an.ID, true
			w.recLook(c, an)
		}
		what := "It trembles, but it comes."
		if Species[an.Sp].Key == "boar" {
			what = "It fights the rope every step: hold on."
		}
		return fmt.Sprintf("There's %s in the net, %s. You get a rope on it and free it from the mesh. %s Lead it to a pen and let it go over the fence.",
			aOrAn(lower(w.animalNoun(an))), w.animalWords(an), what)
	}
	a.P.Cage = &Cage{Rec: an.ID, Since: w.Clock}
	a.Inv.Add(IFullTrap, 1)
	return fmt.Sprintf("There's %s in it, %s. You lift the box; it scrabbles inside. Let it out facing into a pen to keep it, or anywhere else to let it go.",
		aOrAn(lower(w.animalNoun(an))), w.animalWords(an))
}

// animalNoun: "buck rabbit", "hedgehog".
func (w *World) animalNoun(an *Animal) string {
	sp := Species[an.Sp]
	n := lower(lastWord(sp.Name))
	if sp.Key == "rabbit" {
		if an.Sex == 1 {
			return "buck rabbit"
		}
		return "doe rabbit"
	}
	return n
}

// animalWords: its age and state, as you'd see them.
func (w *World) animalWords(an *Animal) string {
	sp := Species[an.Sp]
	age := an.ageYears(w.Eco.Day)
	var parts []string
	switch {
	case age < sp.Maturity:
		parts = append(parts, "young")
	case age > sp.Lifespan*0.6:
		parts = append(parts, "old")
	default:
		parts = append(parts, "grown")
	}
	if an.Sex == 0 && an.Due != 0 {
		parts = append(parts, "carrying young")
	}
	if an.Fed < 0.35 {
		parts = append(parts, "thin")
	}
	return strings.Join(parts, ", ")
}

// LetOut: open the trap you're carrying.
func (w *World) LetOut(a *Actor) string {
	if a.P == nil || a.P.Cage == nil {
		return ""
	}
	ec := w.eco()
	cage := a.P.Cage
	an := ec.Animal(cage.Rec)
	a.P.Cage = nil
	var led *Actor
	if cage.Led {
		a.Inv.Take(ILedAnimal, 1)
		for _, x := range w.Actors {
			if x.Wild != nil && x.Wild.Led && x.Wild.Kept == cage.Rec && !x.Removed {
				led = x
			}
		}
		if led != nil {
			led.Wild.Led = false
		}
	} else {
		a.Inv.Take(IFullTrap, 1)
		a.Inv.Add(ILiveTrap, 1)
	}
	if an == nil || !an.alive() {
		if led != nil {
			led.Removed = true
		}
		return "It's dead. It was too long held."
	}
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	nx, ny := tx+int(fx), ty+int(fy)
	m := a.Map
	if o := w.objAtTile(m, nx, ny); o != nil && (o.Kind == OFence || o.Kind == OGate) {
		nx, ny = nx+int(fx), ny+int(fy) // over the fence
	}
	if pen := w.enclosure(m, nx, ny); pen != nil {
		c := &Captive{Rec: an.ID, PenX: nx, PenY: ny, Since: w.Day(), Stress: 0.5, Owner: a.ID}
		w.Captives = append(w.Captives, c)
		if led != nil {
			// over the fence with it
			x, y := tileCenter(nx, ny)
			w.Teleport(led, m, x, y)
			led.Wild.HomeX, led.Wild.HomeY = x, y
			c.actor = led
			return fmt.Sprintf("You heave the %s over the fence and slip the rope. It's yours to keep now: food, water, room.", w.animalNoun(an))
		}
		w.showCaptive(c)
		return fmt.Sprintf("You open the box and the %s bolts out into the pen. It's yours to keep now: food, water, somewhere to hide.", w.animalNoun(an))
	}
	x, y := tileCenter(nx, ny)
	ri := w.ecoRegionAt(m, x, y)
	if ri < 0 || m != w.Over {
		ri = int(an.Region)
	}
	ec.Release(an, ri, x, y)
	if led != nil {
		led.Wild.Kept, led.Wild.Rec, led.Wild.recRegion = 0, an.ID, ri
		led.Wild.fleeT = 3
		return fmt.Sprintf("You slip the rope and the %s is away, wild again.", w.animalNoun(an))
	}
	w.ecoSync()
	return fmt.Sprintf("You open the box and the %s is gone into the grass, wild again.", w.animalNoun(an))
}

// cageHours: a carried animal frets; a day and more shut in can kill it.
func (w *World) cageTick() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Cage == nil {
		return
	}
	c := p.P.Cage
	if w.Clock-c.Since < 30*60 {
		return
	}
	an := w.Eco.Animal(c.Rec)
	p.P.Cage = nil
	if c.Led {
		p.Inv.Take(ILedAnimal, 1)
		for _, x := range w.Actors {
			if x.Wild != nil && x.Wild.Kept == c.Rec {
				x.Removed = true
			}
		}
	} else {
		p.Inv.Take(IFullTrap, 1)
		p.Inv.Add(ILiveTrap, 1)
	}
	if an != nil && an.alive() {
		w.Eco.keptDied(an, "died of exhaustion and fright")
	}
	w.Toast("The animal you were holding has died: too long held.", 0xd0b0a0)
}

// --------------------------------------------------------------------------
// In the pen

// showCaptive: a kept animal on the map, inside its pen.
func (w *World) showCaptive(c *Captive) *Actor {
	if c.PenX < 0 {
		return nil
	}
	an := w.Eco.Animal(c.Rec)
	if an == nil || !an.alive() {
		return nil
	}
	k, live := wildKindOf(int(an.Sp))
	if !live {
		return nil
	}
	m := w.Over
	tiles := w.enclosure(m, c.PenX, c.PenY)
	if tiles == nil {
		tiles = []int{c.PenY*m.W + c.PenX}
	}
	i := tiles[int(uint32(an.ID)*2654435761)%len(tiles)]
	x, y := tileCenter(i%m.W, i/m.W)
	a := w.SpawnWild(m, x, y, k)
	a.Wild.Kept = an.ID
	px, py := tileCenter(c.PenX, c.PenY)
	a.Wild.HomeX, a.Wild.HomeY = px, py
	w.recLook(a, an)
	c.actor = a
	return a
}

// restoreCaptives: the kept animals back in their pens after a load.
func (w *World) restoreCaptives() {
	for _, c := range w.Captives {
		c.actor = nil
		w.showCaptive(c)
	}
	// an animal on your rope comes along again
	if p := w.Player; p != nil && p.P != nil && p.P.Cage != nil && p.P.Cage.Led {
		if an := w.Eco.Animal(p.P.Cage.Rec); an != nil && an.alive() {
			if k, live := wildKindOf(int(an.Sp)); live {
				c := w.SpawnWild(p.Map, p.X, p.Y+16, k)
				c.Wild.Kept, c.Wild.Led = an.ID, true
				w.recLook(c, an)
			}
		}
	}
}

// captiveOf: the keeping record for an animal.
func (w *World) captiveOf(id int32) *Captive {
	for _, c := range w.Captives {
		if c.Rec == id {
			return c
		}
	}
	return nil
}

// eats: what a kept animal of a kind will take from a trough.
func keptFood(key string) []ItemID {
	switch key {
	case "rabbit":
		return []ItemID{ICarrot, ICabbage, IWheat, IApple}
	case "hedgehog":
		return []ItemID{IWorm, IGrub, IEgg}
	case "deer":
		return []ItemID{IApple, ICarrot, ICabbage, IWheat}
	case "boar":
		return []ItemID{IApple, IWheat, ICarrot, ICabbage, IHazelnuts, ISpoiled}
	}
	return nil
}

// penRoom: tiles of pen each animal of a kind wants.
func penRoom(key string) float64 {
	switch key {
	case "rabbit":
		return 2.5
	case "hedgehog":
		return 4
	case "deer":
		return 20
	case "boar":
		return 14
	}
	return 10
}

// escapes: how an animal of a kind gets out of a pen of hurdles.
func digsOut(key string) bool { return key == "rabbit" }

// slipsThrough: small enough to get between rails or bars.
func slipsThrough(key string) bool { return key == "rabbit" || key == "hedgehog" }

// capturesDay: a day for every kept animal: food, water, shelter, room,
// worry, escape, breeding, age.
func (w *World) capturesDay() {
	ec := w.Eco
	if ec == nil {
		return
	}
	m := w.Over
	day := ec.Day
	s := ec.season(day)
	type pen struct {
		tiles []int
		who   []*Captive
		hutch bool
		water bool
		grass int
		weak  penWeak
	}
	pens := map[int]*pen{}
	var order []int
	var gone []*Captive
	for _, c := range w.Captives {
		if c.PenX < 0 {
			continue
		}
		an := ec.Animal(c.Rec)
		if an == nil || !an.alive() {
			gone = append(gone, c)
			continue
		}
		tiles := w.enclosure(m, c.PenX, c.PenY)
		if tiles == nil {
			// the pen's open: it walks out into the country
			w.escape(c, an, "found the way out")
			gone = append(gone, c)
			continue
		}
		key := tiles[0]
		p := pens[key]
		if p == nil {
			p = &pen{tiles: tiles}
			_, p.weak = w.penFences(m, tiles)
			p.hutch = len(w.penPieces(m, tiles, OHutch)) > 0
			p.water = w.penWater(m, tiles)
			p.grass = grassIn(m, tiles)
			pens[key] = p
			order = append(order, key)
		}
		p.who = append(p.who, c)
	}
	sortInts(order)
	for _, key := range order {
		p := pens[key]
		troughs := w.penPieces(m, p.tiles, OTrough)
		for _, c := range p.who {
			an := ec.Animal(c.Rec)
			sp := Species[an.Sp]
			// escapes: by what the fences let through, and rotten panels
			esc := 0.0
			how := "got out through a rotten panel"
			if p.weak.dig && digsOut(sp.Key) {
				esc += 0.08
				how = "dug out under the fence"
			}
			if p.weak.gaps && slipsThrough(sp.Key) {
				esc += 0.15
				how = "slipped out between the rails"
			}
			if sp.Key == "deer" && p.weak.jump > 0 {
				esc += p.weak.jump // over the fence
				how = "jumped the fence"
			}
			if sp.Key == "boar" && (p.weak.boar || p.weak.rotten > 0) && w.amb().Chance(0.3+0.4*c.Stress) {
				w.boarAtTheFence(p.tiles)
				if w.enclosure(m, c.PenX, c.PenY) == nil {
					w.escape(c, an, "broken through the fence")
					gone = append(gone, c)
					continue
				}
			}
			esc += 0.06 * float64(p.weak.rotten)
			esc *= 0.5 + c.Stress
			if w.amb().Chance(esc) {
				w.escape(c, an, how)
				gone = append(gone, c)
				continue
			}
			// food: what's in the troughs, or grazing for a grazer with room
			fed := false
			if sp.Diet == DietGrazer && float64(p.grass)/float64(len(p.who)) >= penRoom(sp.Key) && s != 3 {
				fed = true
			}
			for _, t := range troughs {
				if fed {
					break
				}
				for _, id := range keptFood(sp.Key) {
					if t.Items[id] > 0 {
						t.Items[id]--
						if t.Items[id] == 0 {
							delete(t.Items, id)
						}
						fed = true
						w.refreshPenPiece(t)
						break
					}
				}
			}
			if fed {
				c.Hungry = 0
				an.Fed = float32(math.Min(1, float64(an.Fed)+0.1))
			} else {
				c.Hungry++
				an.Fed = float32(math.Max(0, float64(an.Fed)-0.12))
			}
			// water
			drank := p.water
			for _, t := range troughs {
				if drank {
					break
				}
				if t.Stage > 0 {
					t.Stage--
					drank = true
					w.refreshPenPiece(t)
				}
			}
			if drank {
				c.Thirst = 0
			} else {
				c.Thirst++
			}
			// worry: crowding, nowhere to hide, hunger and thirst; it eases
			crowd := float64(len(p.tiles)) / float64(len(p.who)) / penRoom(sp.Key)
			target := 0.1
			if crowd < 1 {
				target += 0.4 * (1 - crowd)
			}
			if !p.hutch {
				target += 0.25
			}
			if c.Hungry > 0 {
				target += 0.2
			}
			if c.Thirst > 0 {
				target += 0.3
			}
			if c.Keeper != 0 {
				target -= 0.1 // fed by someone they know
			}
			c.Stress += (math.Min(1, target) - c.Stress) * 0.25
			// death: thirst, hunger, fright, age
			ageY := an.ageYears(day)
			switch {
			case c.Thirst >= 3:
				w.captiveDied(c, an, "died of thirst")
			case an.Fed <= 0.05:
				w.captiveDied(c, an, "starved")
			case c.Stress > 0.92 && w.amb().Chance(0.2):
				w.captiveDied(c, an, "died of fright")
			case ageY > sp.Lifespan*0.75 && w.amb().Chance(0.02*(ageY/(sp.Lifespan*0.75))):
				w.captiveDied(c, an, "died of old age")
			default:
				continue
			}
			gone = append(gone, c)
		}
		// breeding, as in the wild, if they're settled enough
		for _, c := range p.who {
			an := ec.Animal(c.Rec)
			if an == nil || !an.alive() || an.Sex != 0 {
				continue
			}
			sp := Species[an.Sp]
			if an.Due != 0 && int(an.Due) <= day {
				young := ec.keptBirth(an, ec.Animal(an.Sire))
				for _, y := range young {
					nc := &Captive{Rec: y.ID, PenX: c.PenX, PenY: c.PenY, Since: w.Day(), Stress: 0.2, Owner: c.Owner}
					w.Captives = append(w.Captives, nc)
					w.showCaptive(nc)
				}
				w.Toast(fmt.Sprintf("Your %s has had %d young in the pen.", w.animalNoun(an), len(young)), 0xd8e0a8)
				continue
			}
			if an.Due != 0 || !sp.Breed[s] || c.Stress > 0.5 || an.Fed < 0.42 || an.ageYears(day) < sp.Maturity {
				continue
			}
			if an.LastBred > 0 && day-int(an.LastBred) < sp.Gap {
				continue
			}
			var mates []*Animal
			for _, o := range p.who {
				m := ec.Animal(o.Rec)
				if m != nil && m.alive() && m.Sp == an.Sp && m.Sex == 1 && m.ageYears(day) >= sp.Maturity {
					mates = append(mates, m)
				}
			}
			if len(mates) == 0 {
				continue
			}
			mate := mates[0]
			for _, m := range mates {
				if !kin(an, m) {
					mate = m
					break
				}
			}
			if w.amb().Chance(sp.Conceive * 0.8 * float64(an.Fed)) {
				an.Due, an.Sire = int32(day+sp.Gestation), mate.ID
			}
		}
	}
	for _, c := range gone {
		w.dropCaptive(c)
	}
}

// escape: out of the pen and into the country, wild again.
func (w *World) escape(c *Captive, an *Animal, how string) {
	x, y := tileCenter(c.PenX, c.PenY)
	if c.actor != nil && !c.actor.Removed {
		x, y = c.actor.X, c.actor.Y
		c.actor.Removed = true
	}
	ri := w.ecoRegionAt(w.Over, x, y)
	if ri < 0 {
		ri = int(an.Region)
	}
	w.Eco.Release(an, ri, x, y)
	if c.Owner == w.Player.ID {
		w.Toast(fmt.Sprintf("Your %s has %s. It's loose in the country now.", w.animalNoun(an), how), 0xe0c0a0)
	}
	w.looseWarning(an, c.Owner)
}

func (w *World) captiveDied(c *Captive, an *Animal, cause string) {
	w.Eco.keptDied(an, cause)
	if c.actor != nil && !c.actor.Removed {
		c.actor.Removed = true
	}
	if c.Owner == w.Player.ID {
		w.Toast(fmt.Sprintf("Your %s has %s.", w.animalNoun(an), cause), 0xd0b0a0)
	}
}

func (w *World) dropCaptive(c *Captive) {
	for i, x := range w.Captives {
		if x == c {
			w.Captives = append(w.Captives[:i], w.Captives[i+1:]...)
			return
		}
	}
}

// keptKilled: a kept animal killed (by you or a wolf): its record dies.
func (w *World) keptKilled(a *Actor, cause string) {
	if a.Wild == nil || a.Wild.Kept == 0 {
		return
	}
	c := w.captiveOf(a.Wild.Kept)
	an := w.Eco.Animal(a.Wild.Kept)
	if an != nil && an.alive() {
		w.Eco.keptDied(an, cause)
	}
	if c != nil {
		w.dropCaptive(c)
	}
}

// penReport: what a look over the fence tells you.
func (w *World) penReport(m *Map, tx, ty int) []string {
	tiles := w.enclosure(m, tx, ty)
	if tiles == nil {
		return []string{"This isn't closed in: an animal would walk straight out."}
	}
	var who []*Captive
	for _, c := range w.Captives {
		if c.PenX >= 0 {
			if t := w.enclosure(m, c.PenX, c.PenY); t != nil && t[0] == tiles[0] {
				who = append(who, c)
			}
		}
	}
	_, weak := w.penFences(m, tiles)
	rotten := weak.rotten
	lines := []string{fmt.Sprintf("An enclosure of %d tiles, %d of grass.", len(tiles), grassIn(m, tiles))}
	var needs []string
	if len(w.penPieces(m, tiles, OHutch)) == 0 {
		needs = append(needs, "no hutch to hide in")
	}
	if !w.penWater(m, tiles) {
		water := false
		for _, t := range w.penPieces(m, tiles, OTrough) {
			water = water || t.Stage > 0
		}
		if !water {
			needs = append(needs, "no water")
		}
	}
	if rotten > 0 {
		needs = append(needs, fmt.Sprintf("%d rotten %s", rotten, plural(rotten, "panel", "panels")))
	}
	needs = append(needs, weak.words()...)
	if len(needs) > 0 {
		lines = append(lines, "Wanting: "+strings.Join(needs, "; ")+".")
	}
	for _, c := range who {
		an := w.Eco.Animal(c.Rec)
		if an == nil {
			continue
		}
		mood := "settled"
		switch {
		case c.Stress > 0.7:
			mood = "frantic"
		case c.Stress > 0.4:
			mood = "uneasy"
		}
		lines = append(lines, fmt.Sprintf("A %s (%s), kept since day %d: %s.", w.animalNoun(an), w.animalWords(an), c.Since, mood))
	}
	return lines
}

// TroughMenu: feed and water for a pen.
type TroughMenu struct {
	Trough *Object
	l      list
	msg    string
}

func (m *TroughMenu) Name() string { return "trough" }

// troughFood: the first thing in your bag a kept animal would eat.
func troughFood(inv *Inventory) ItemID {
	for _, key := range []string{"rabbit", "hedgehog"} {
		for _, id := range keptFood(key) {
			if inv.Count(id) > 0 {
				return id
			}
		}
	}
	return INone
}

func (m *TroughMenu) Update(g *Game) bool {
	w := g.W
	a := w.Player
	t := m.Trough
	food := troughFood(a.Inv)
	put := "Put in feed (none in your bag)"
	if food != INone {
		put = fmt.Sprintf("Put in your %s (%d)", lower(Items[food].Name), a.Inv.Count(food))
	}
	m.l.items = []string{"Fill it with water", put, "Done"}
	m.l.off = []bool{false, food == INone, false}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-112, 236, 224, 13
	switch m.l.update(g) {
	case 0:
		m.msg = w.FillTrough(a, t)
	case 1:
		n := min(10, a.Inv.Count(food))
		a.Inv.Take(food, n)
		if t.Items == nil {
			t.Items = map[ItemID]int{}
		}
		t.Items[food] += n
		w.refreshPenPiece(t)
		m.msg = fmt.Sprintf("You tip %d %s into the trough.", n, lower(Items[food].Name))
	case 2, -2:
		return true
	}
	return false
}

func (m *TroughMenu) Draw(g *Game, fb *Img) {
	w := g.W
	t := m.Trough
	x0, y0, W, H := ScreenW/2-140, 82, 280, 220
	panel(fb, x0, y0, W, H)
	var lines []string
	water := "dry"
	if t.Stage > 0 {
		water = fmt.Sprintf("water for %d animal-days", t.Stage)
	}
	var feed []string
	for _, id := range sortedItems(t.Items) {
		feed = append(feed, fmt.Sprintf("%d %s", t.Items[id], lower(Items[id].Name)))
	}
	f := "no feed"
	if len(feed) > 0 {
		f = strings.Join(feed, ", ")
	}
	lines = append(lines, fmt.Sprintf("The trough: %s; %s.", water, f))
	lines = append(lines, w.penReport(t.Map, t.TX, t.TY)...)
	if m.msg != "" {
		lines = append(lines, m.msg)
	}
	y := y0 + 10
	for _, para := range lines {
		for _, l := range e.Wrap(para, W-24) {
			if y > 226 {
				break
			}
			fb.Text(x0+12, y, l, uiInk, 1)
			y += 10
		}
	}
	m.l.draw(fb, uiInk)
}
