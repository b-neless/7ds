package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Bigger animals and keepers.
//
// A haye net (a workbench: cord and a pole) strung across open ground
// takes, overnight, a roe deer or a wild boar of that part of the valley
// that runs into it: a real animal out of the country's count, like the
// box trap's. Take it up and lead the animal on the rope; a deer comes
// along trembling, a boar fights the rope and may tear free and turn on
// you. Lead it to a pen and let it go over the fence to keep it.
//
// In a pen a deer clears low hurdles, and a boar shoves at them until one
// breaks: palisades hold both. A boar loose from someone's pen is talked
// about, and not kindly.
//
// A keeper: at your park sign you can take on a villager to look after the
// animals for a daily wage paid from the park's box (or your purse). Each
// morning they go round the troughs: water from the well, feed from the
// feed bin by the sign (keep it stocked), a rotten panel mended if there's
// wood in the bin. Animals fed by a keeper they know fret less. Leave the
// wage unpaid and they give it up.

func init() {
	Items[IHayeNet] = &ItemDef{Name: "Haye net", Cat: CatTool, Price: 12, Desc: "A long cord net on poles, strung across open ground overnight. Takes a roe deer or a wild boar alive. Lead it home on the rope."}
	Items[ILedAnimal] = &ItemDef{Name: "Lead rope (an animal on it)", Cat: CatQuest, Price: 0, Desc: "A netted animal on a rope behind you. Use it facing into a pen, over the fence, to keep it; anywhere else to let it go."}
	Items[IFeedBin] = &ItemDef{Name: "Feed bin", Cat: CatMaterial, Price: 6, Desc: "A lidded bin for your park: keep feed and wood in it for a keeper to use."}
	finishItems(IHayeNet, ILedAnimal, IFeedBin)
	outdoorKits = append(outdoorKits, IFeedBin)
	Recipes = append(Recipes,
		Recipe{IHayeNet, 1, StBench, map[ItemID]int{IRope: 4, IWood: 1}, 2},
		Recipe{IFeedBin, 1, StBench, map[ItemID]int{IWood: 3}, 1},
	)
}

func paintKeeperIcon(m *Img, id ItemID) bool {
	switch id {
	case IHayeNet:
		for x := 2; x < 15; x += 3 {
			m.VLine(x, 3, 13, e.Hex(0xc8c0a0))
		}
		for y := 4; y < 14; y += 3 {
			m.HLine(1, 14, y, e.Hex(0xc8c0a0))
		}
		m.VLine(1, 1, 15, e.Hex(0x8a6a3a))
		m.VLine(14, 1, 15, e.Hex(0x8a6a3a))
	case ILedAnimal:
		m.Line(1, 14, 8, 6, e.Hex(0xc8b890))
		m.FillEllipse(7, 3, 8, 6, e.Hex(0x9a6a42))
		m.Set(13, 4, cOutline)
	case IFeedBin:
		m.FillRect(2, 5, 12, 10, e.Hex(0x8a6a3a))
		m.FillRect(1, 3, 14, 3, e.Hex(0xa8844a))
		m.HLine(4, 11, 9, e.Hex(0xc8a860))
	default:
		return false
	}
	return true
}

func PaintFeedBin() *Img {
	m := e.NewImage(20, 20)
	m.FillRect(2, 6, 16, 13, e.Hex(0x8a6a3a))
	m.FillRect(1, 3, 18, 4, e.Hex(0xa8844a))
	for _, x := range []int{6, 12} {
		m.VLine(x, 8, 18, e.Hex(0x6a4a2a))
	}
	m.Outline(cOutline)
	return m
}

func PaintHayeNet(full bool) *Img {
	m := e.NewImage(32, 22)
	m.VLine(1, 2, 21, e.Hex(0x8a6a3a))
	m.VLine(30, 2, 21, e.Hex(0x8a6a3a))
	for x := 3; x < 30; x += 3 {
		m.VLine(x, 4, 20, e.WithAlpha(0xd8d0b0, 220))
	}
	for y := 5; y < 21; y += 3 {
		m.HLine(2, 29, y, e.WithAlpha(0xd8d0b0, 220))
	}
	if full {
		m.FillEllipse(9, 9, 14, 9, e.Hex(0x8a5a32))
	}
	m.Outline(cOutline)
	return m
}

// netted: kinds a haye net takes.
func netted(key string) bool { return key == "deer" || key == "boar" }

// SetHayeNet: string the net across the open ground ahead.
func (w *World) SetHayeNet(a *Actor) string {
	tx, ty, ok := w.grassAhead(a)
	if !ok || a.Map != w.Over {
		return "Face a stretch of open grass outdoors."
	}
	if !a.Inv.Take(IHayeNet, 1) {
		return ""
	}
	o := w.put(a.Map, OLiveTrap, tx, ty, 0, 0, single(PaintHayeNet(false), 16, 21))
	o.Owner, o.Placed, o.Kit, o.Var = a, true, IHayeNet, 1
	return "You stake the net out on its poles. Anything that runs this way tonight runs into it."
}

// ledTick: a led animal follows on its rope; a boar fights it.
func (w *World) ledTick(a *Actor, dt float64) bool {
	wl := a.Wild
	if !wl.Led {
		return false
	}
	p := w.Player
	if p == nil || p.Removed || p.P == nil || p.P.Cage == nil || p.P.Cage.Rec != wl.Kept {
		wl.Led = false
		return false
	}
	if a.Map != p.Map {
		w.Teleport(a, p.Map, p.X, p.Y+12)
	}
	fx, fy := dirVec(p.Dir)
	tx, ty := p.X-fx*22, p.Y-fy*18
	dx, dy := tx-a.X, ty-a.Y
	if d := math.Hypot(dx, dy); d > 6 {
		step := math.Min(d, 110*dt)
		if !w.moveBy(a, dx/d*step, dy/d*step) || d > 80 {
			a.X, a.Y = tx, ty // the rope drags it round the corner
		}
		a.Moving = true
		a.Dir = dirFromVec(dx, dy)
	}
	if wl.Kind == WildBoar && w.amb().Chance(dt*0.012) {
		// it tears the rope out of your hands
		w.breakFree(a)
	}
	return true
}

// breakFree: a led boar gets loose, wild again, and angry.
func (w *World) breakFree(a *Actor) {
	p := w.Player
	ec := w.Eco
	an := ec.Animal(a.Wild.Kept)
	p.P.Cage = nil
	p.Inv.Take(ILedAnimal, 1)
	a.Wild.Led = false
	if an == nil || !an.alive() {
		a.Removed = true
		return
	}
	ri := w.ecoRegionAt(a.Map, a.X, a.Y)
	if ri < 0 {
		ri = int(an.Region)
	}
	ec.Release(an, ri, a.X, a.Y)
	a.Wild.Kept, a.Wild.Rec, a.Wild.recRegion = 0, an.ID, ri
	a.Wild.chargeT, a.Wild.cool = 0, 0
	w.Toast("The boar tears the rope out of your hands and turns on you!", 0xff9a7a)
}

// boarAtTheFence: a kept boar shoves at a hurdle; one gives way.
func (w *World) boarAtTheFence(tiles []int) {
	m := w.Over
	fences, _ := w.penFences(m, tiles)
	for _, o := range fences {
		if o.Kind == OFence && (fenceKindOf(o.Var).BoarBreaks || o.HP < o.MaxHP*0.3) {
			o.HP -= 35
			if o.HP <= 0 {
				w.RemoveObject(o)
			} else {
				w.refreshPenPiece(o)
			}
			return
		}
	}
}

// looseWarning: a dangerous animal out of someone's pen.
func (w *World) looseWarning(an *Animal, owner int) {
	sp := Species[an.Sp]
	if sp.Key != "boar" && sp.Key != "wolf" {
		return
	}
	w.PostNotice(fmt.Sprintf("Day %d: a %s is loose from a pen by the village. Keep the children in.", w.Day(), lower(lastWord(sp.Name))))
	if owner == w.Player.ID {
		w.AddFame(-1)
		for _, o := range w.Actors {
			if o.NPC != nil && !o.NPC.Dead && o.NPC.Role != RoleChild && w.Rng.Chance(0.3) {
				r := o.NPC.R(owner)
				r.Respect = math.Max(-100, r.Respect-3)
			}
		}
	}
}

// --------------------------------------------------------------------------
// Keepers

// Keeper: the villager you've taken on to see to the animals.
type Keeper struct {
	Who    int // actor ID
	Wage   int
	Since  int
	Owed   int // days unpaid
	Rounds int
}

const keeperWage = 3

// keeperOf: the hired keeper's actor.
func (w *World) keeper() *Actor {
	if w.Park == nil || w.Park.Keeper == nil {
		return nil
	}
	for _, a := range w.Actors {
		if a.ID == w.Park.Keeper.Who && a.NPC != nil && !a.NPC.Dead && !a.Removed {
			return a
		}
	}
	return nil
}

// keeperCandidate: someone who'd take the work: a grown villager with the
// least to do.
func (w *World) keeperCandidate() *Actor {
	var best *Actor
	bs := -1.0
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || n.Role == RoleChild || n.Age < 16 || n.Age > 70 {
			continue
		}
		s := (1 - math.Min(1, float64(a.Coins)/200)) + n.Tr.Curious*0.5
		if n.Work == nil {
			s += 1
		}
		if s > bs {
			best, bs = a, s
		}
	}
	return best
}

// HireKeeper: take someone on.
func (w *World) HireKeeper() string {
	pk := w.Park
	if pk == nil {
		return ""
	}
	if pk.Keeper != nil {
		k := w.keeper()
		pk.Keeper = nil
		if k != nil {
			return firstName(k.Name) + " is let go, with thanks."
		}
		return "You let the keeper go."
	}
	a := w.keeperCandidate()
	if a == nil {
		return "Nobody's free to take it on."
	}
	pk.Keeper = &Keeper{Who: a.ID, Wage: keeperWage, Since: w.Day()}
	return fmt.Sprintf("%s takes the work: %d coins a day, paid from the box (or your purse). They'll go round the troughs each morning.", a.Name, keeperWage)
}

// feedBin: the park's store.
func (w *World) feedBin() *Object {
	if w.Park == nil || w.Over == nil {
		return nil
	}
	pk := w.Park
	var best *Object
	bd := 1e9
	for _, o := range w.Over.Objects {
		if o.Kind == OFeedBin && !o.Hidden {
			if d := math.Hypot(float64(o.TX-pk.SignX), float64(o.TY-pk.SignY)); d < bd && d <= parkReach {
				best, bd = o, d
			}
		}
	}
	return best
}

// keeperRoundDue: the keeper's morning round, if there's one to do.
func (w *World) planKeeperRound(a *Actor) *Activity {
	pk := w.Park
	if pk == nil || pk.Keeper == nil || pk.Keeper.Who != a.ID || pk.Keeper.Rounds >= w.Day() {
		return nil
	}
	h := w.Hour()
	if h < 6 || h > 11 {
		return nil
	}
	var troughs []*Object
	var from []*Captive // whose pen each trough is in: the keeper works from its gate
	seen := map[*Object]bool{}
	for _, c := range w.parkAnimals() {
		tiles := w.enclosure(w.Over, c.PenX, c.PenY)
		for _, t := range w.penPieces(w.Over, tiles, OTrough) {
			if !seen[t] {
				seen[t] = true
				troughs = append(troughs, t)
				from = append(from, c)
			}
		}
	}
	pk.Keeper.Rounds = w.Day()
	if len(troughs) == 0 {
		return nil
	}
	var st []*Step
	if bin := w.feedBin(); bin != nil {
		bx, by := tileCenter(bin.TX, bin.TY+1)
		st = append(st, goTo(w.Over, bx, by), use(AnFarm, HNone, 3, nil))
	}
	for i, t := range troughs {
		t := t
		tx, ty, ok := w.penViewpoint(from[i])
		if !ok {
			continue
		}
		st = append(st, goTo(w.Over, tx, ty), use(AnFarm, HNone, 6, func(w *World, a *Actor) bool {
			w.keeperTends(a, t)
			return true
		}))
	}
	act := newAct(ActLeisure, "seeing to the animals", st...)
	act.Interruptible = false // they've been taken on for it
	return act
}

// keeperTends: water from the well, feed from the bin, a panel mended.
func (w *World) keeperTends(a *Actor, t *Object) {
	t.Stage = 8
	bin := w.feedBin()
	if bin != nil && bin.Items != nil {
		for _, key := range []string{"rabbit", "hedgehog", "deer", "boar"} {
			for _, id := range keptFood(key) {
				n := min(6, bin.Items[id])
				if n > 0 && t.Items[id] < 6 {
					bin.Items[id] -= n
					if bin.Items[id] == 0 {
						delete(bin.Items, id)
					}
					if t.Items == nil {
						t.Items = map[ItemID]int{}
					}
					t.Items[id] += n
				}
			}
		}
		// a rotten panel mended
		tiles := w.enclosure(w.Over, t.TX, t.TY)
		if tiles != nil && bin.Items[IWood] > 0 {
			fences, _ := w.penFences(w.Over, tiles)
			for _, f := range fences {
				if f.Kind == OFence && f.MaxHP > 0 && f.HP < f.MaxHP*0.5 && fenceKindOf(f.Var).Mend == IWood {
					bin.Items[IWood]--
					f.HP = f.MaxHP
					w.restorePieceArt(f)
					break
				}
			}
		}
	}
	w.refreshPenPiece(t)
	// the animals know who feeds them
	tiles := w.enclosure(w.Over, t.TX, t.TY)
	for _, c := range w.Captives {
		if c.PenX >= 0 && tiles != nil && containsInt(tiles, c.PenY*w.Over.W+c.PenX) {
			c.Keeper = a.ID
		}
	}
	if a.BubbleT <= 0 && w.amb().Chance(0.3) {
		a.Say(pickAmb(w, "There you are, my beauties.", "Breakfast, the lot of you.", "Easy now. It's only me."), 2.2)
	}
}

// keepersDay: the wage; unpaid long enough, they quit.
func (w *World) keepersDay() {
	pk := w.Park
	if pk == nil || pk.Keeper == nil {
		return
	}
	k := w.keeper()
	if k == nil {
		pk.Keeper = nil
		return
	}
	wage := pk.Keeper.Wage
	switch {
	case pk.Till >= wage:
		pk.Till -= wage
		k.Coins += wage
		pk.Keeper.Owed = 0
	case w.Player.Coins >= wage:
		w.Player.Coins -= wage
		k.Coins += wage
		pk.Keeper.Owed = 0
	default:
		pk.Keeper.Owed++
		if pk.Keeper.Owed >= 3 {
			pk.Keeper = nil
			w.Toast(firstName(k.Name)+" has given up keeping your animals: three days unpaid.", 0xe0c0a0)
			r := k.NPC.R(w.Player.ID)
			r.Respect = math.Max(-100, r.Respect-10)
		}
	}
}

// keeperLine: for the park sign.
func (w *World) keeperLine() string {
	pk := w.Park
	if pk == nil || pk.Keeper == nil {
		return "No keeper."
	}
	k := w.keeper()
	if k == nil {
		return "No keeper."
	}
	s := fmt.Sprintf("Keeper: %s, %d coins a day since day %d.", k.Name, pk.Keeper.Wage, pk.Keeper.Since)
	if bin := w.feedBin(); bin == nil {
		s += " There's no feed bin by the sign for them to stock the troughs from."
	} else if len(bin.Items) == 0 {
		s += " The feed bin's empty."
	}
	return strings.TrimSpace(s)
}
