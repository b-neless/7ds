package game

import (
	"fmt"
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// The knife-grinder. On the third day of every season Wat Grindle comes up
// the east road pushing his grinding barrow, sets it up at the edge of the
// square and works the treadle all day: the stone humming, a shriek of
// steel, a spray of sparks. He'll put an edge back on anything that has one
// (swords, axes, spears) for well under what the smith charges, though he
// won't touch a hammer or a pick: that wants a forge. Half the village
// turns up with a blunt knife from the kitchen or a hatchet from the
// woodshed. He packs up at four and goes on to the next village, with
// whatever news he's picked up on the road.

const (
	grinderDay   = 3
	grinderFrom  = 9.0
	grinderTo    = 16.0
	grinderName  = "Wat Grindle"
	grinderShare = 0.55 // of the smith's price
)

// grinderToday: is it his day?
func (w *World) grinderToday() bool { return w.SeasonDay() == grinderDay }

// grinderHere: he's set up and working.
func (w *World) grinderHere() bool {
	g := w.Grinder
	h := w.Hour()
	return g != nil && !g.Removed && w.grindstone != nil && h >= grinderFrom && h < grinderTo
}

// edged: a blade the grinder can put an edge on.
func edged(id ItemID) bool {
	it := Items[id]
	if it == nil || it.Weapon == nil || it.Weapon.Ranged {
		return false
	}
	switch it.Weapon.Held {
	case HSword, HAxe, HSpear:
		return true
	}
	return false
}

// grindPrice: what he asks to sharpen everything with an edge you carry.
func (w *World) grindPrice(a *Actor) (int, []ItemID) {
	if a.P == nil {
		return 0, nil
	}
	total := 0.0
	var ids []ItemID
	var keys []ItemID
	for id := range a.P.Wear {
		keys = append(keys, id)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, id := range keys {
		wr := a.P.Wear[id]
		if wr < 0.05 || !edged(id) || a.Inv.Count(id) == 0 && a.P.Weapon != id {
			continue
		}
		total += float64(max(8, Items[id].Price)) * 0.35 * wr * grinderShare
		ids = append(ids, id)
	}
	return int(math.Ceil(total)), ids
}

// Grind: the player's blades on the stone.
func (w *World) Grind(a, grinder *Actor) string {
	if !w.grinderHere() {
		return "He's packing up. Next season, he says."
	}
	price, ids := w.grindPrice(a)
	if len(ids) == 0 {
		if _, all := w.mendPrice(a); len(all) > 0 {
			return "\"That's not an edge, that's a dent. You want the smith for that.\""
		}
		return "\"Nothing of yours wants an edge. Come back when you've dulled something.\""
	}
	if a.Coins < price {
		return fmt.Sprintf("\"%d pennies, friend. I don't grind on promises.\"", price)
	}
	a.Coins -= price
	grinder.Coins += price
	for _, id := range ids {
		a.P.Wear[id] = 0
	}
	grinder.NPC.R(a.ID).Aff = math.Min(100, grinder.NPC.R(a.ID).Aff+2)
	w.grindSparks(30)
	return fmt.Sprintf("He works the treadle and holds each blade to the stone in turn, sparks flying. \"Shave with that, you could.\" %d pennies.", price)
}

// grindstoneArt: a two-wheeled barrow with the big stone on its axle and
// the treadle beneath; two frames of the stone turning.
func grindstoneArt() *Art {
	frame := func(f int) *Img {
		m := e.NewImage(44, 44)
		wood, dark := e.Hex(0x8a5a32), e.Hex(0x5a3a1e)
		m.ThickLine(4, 40, 40, 30, 3, wood) // the frame
		m.ThickLine(6, 38, 8, 24, 2, dark)  // legs
		m.ThickLine(36, 32, 34, 22, 2, dark)
		m.FillCircle(37, 36, 5, dark) // barrow wheel
		m.FillCircle(37, 36, 3, wood)
		m.ThickLine(10, 40, 26, 34, 2, dark) // treadle
		// the stone
		stone := e.Hex(0x9a948a)
		m.FillCircle(21, 18, 12, e.Shade(stone, 0.8))
		m.FillCircle(21, 18, 11, stone)
		m.FillCircle(21, 18, 3, dark)
		for k := 0; k < 3; k++ {
			ang := float64(k)*2.1 + float64(f)*0.7
			m.Line(21+int(math.Cos(ang)*4), 18+int(math.Sin(ang)*4), 21+int(math.Cos(ang)*10), 18+int(math.Sin(ang)*10), e.Shade(stone, 0.7))
		}
		m.FillRect(30, 26, 6, 4, e.Hex(0x6a8aa8)) // the water trough
		m.Outline(cOutline)
		return m
	}
	return &Art{Frames: []*Img{frame(0), frame(1)}, OX: 22, OY: 42}
}

// grindSparks: a spray off the stone.
func (w *World) grindSparks(n int) {
	if o := w.grindstone; o != nil {
		w.EmitAmb(o.Map, PSpark, o.X-2, o.Y-14, 18, n, 0xffd080)
	}
}

// grinderSpot: a free tile at the edge of the square for the barrow.
func (w *World) grinderSpot() (int, int, bool) {
	m := w.Over
	free := func(x, y int) bool { return m.Walkable(x, y) && m.BldAt(x, y) < 0 && w.objAtTile(m, x, y) == nil }
	for r := 0; r < 5; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				x, y := 66+dx, 47+dy
				if free(x, y) && free(x-1, y) && free(x, y+1) && free(x-1, y+1) {
					return x, y, true
				}
			}
		}
	}
	return 0, 0, false
}

// spawnGrinder: up the east road with his barrow.
func (w *World) spawnGrinder() {
	l := Look{Race: Human, Build: 2, Skin: 0xd09a70, Hair: HairShort, HairC: 0x8a8a8a, Beard: 1, Eye: 0x4a6a8a, Top: TopJerkin, C1: 0x6a5a48, C2: 0x3a3a3a, Hat: HatBandana, HatC: 0x8a2a2a, Pants: 0x3a3028, Boots: 0x2a2020, Height: 1}
	a := &Actor{ID: w.NewID(), Name: grinderName, Kind: KNPC, Map: w.Over, Speed: 42, Inv: NewInv(), Coins: 30, Size: 5}
	a.Sheet = NewSheet(l)
	a.MaxHP, a.HP = 50, 50
	n := &NPC{Role: RoleTraveller, Title: "Knife-grinder", Pron: "he", Tr: Traits{Social: 0.8, Cheer: 0.7, Brave: 0.4, Curious: 0.7}, Rel: map[int]*Rel{}, Knows: map[int]bool{}, Told: map[int]map[int]bool{}, Greeted: map[int]float64{},
		Bio: "Goes from village to village with his grinding barrow. Sharpens anything with an edge, and carries news the way other men carry a cold."}
	n.Sched = []Block{{0, 24, ActLeisure}}
	for i := range n.Needs {
		n.Needs[i] = 70
	}
	a.NPC = n
	a.X, a.Y = tileCenter(OverW-2, 45)
	// he's heard what the road's heard
	for _, ev := range w.Events {
		if ev.Kind == EvRealm && ev.Day >= w.Day()-12 {
			n.Knows[ev.ID] = true
		}
	}
	w.Actors = append(w.Actors, a)
	w.ByName[a.Name] = a
	w.Grinder = a
	w.grindServed = map[*Actor]bool{}
	tx, ty, ok := w.grinderSpot()
	if !ok {
		a.Removed = true
		return
	}
	sx, sy := tileCenter(tx, ty)
	act := newAct(ActWork, "grinding knives", goTo(w.Over, sx+TS, sy+4), fxS(func(w *World, a *Actor) bool {
		o := w.put(w.Over, OProp, tx, ty, 0, 0, grindstoneArt())
		o.Name = "Grindstone"
		o.AnimRate = 0
		w.grindstone = o
		a.Say("Knives! Scissors! Axes! Bring 'em out!", 3)
		return true
	}), &Step{Kind: SFace, X: sx, Y: sy}, useTick(AnWork, HNone, 1e6, func(w *World, a *Actor, dm float64) {
		o := w.grindstone
		if o == nil {
			return
		}
		busy := false
		for c := range w.grindServed {
			if c.NPC != nil && c.NPC.Act != nil && c.NPC.Act.Label == "having a knife ground" && dist(c.X, c.Y, o.X, o.Y) < 3*TS {
				busy = true
			}
		}
		if p := w.Player; p != nil && dist(p.X, p.Y, o.X, o.Y) < 3*TS {
			busy = busy || w.amb().Chance(0.3)
		}
		if busy {
			o.AnimRate = 8
			if w.amb().Chance(dm * 2) {
				w.grindSparks(6)
			}
		} else {
			o.AnimRate = 0
		}
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.04) {
			a.Say(pickAmb(w, "Knives! Scissors! Axes!", "An edge you could shave with!", "Blunt blades ground sharp!", "Heard there's wolves past Kingsbridge."), 2.5)
		}
	}, nil))
	act.Interruptible = false
	act.Until = float64(int(w.Clock/1440))*1440 + grinderTo*60
	n.Act = act
	w.SetActivity(a, act)
}

// grinderTick runs each game minute: he arrives in the morning of his day
// and leaves in the afternoon.
func (w *World) grinderTick() {
	h := w.Hour()
	g := w.Grinder
	if g != nil && g.Removed {
		w.Grinder = nil
		return
	}
	if g == nil {
		if w.grinderToday() && h >= grinderFrom-0.5 && h < grinderTo-1 && !w.Weather.Raining() {
			w.spawnGrinder()
		}
		return
	}
	if h >= grinderTo || !w.grinderToday() || (w.Weather.Raining() && g.NPC.Act != nil && g.NPC.Act.Label == "grinding knives") {
		w.grinderLeaves()
	}
}

// grinderLeaves: barrow packed, off down the road.
func (w *World) grinderLeaves() {
	g := w.Grinder
	if g == nil || g.NPC.Act != nil && g.NPC.Act.Label == "on the road" {
		return
	}
	if o := w.grindstone; o != nil {
		w.RemoveObject(o)
		w.grindstone = nil
	}
	x, y := tileCenter(OverW-1, 45)
	act := newAct(ActTravel, "on the road", goTo(w.Over, x, y), fxS(func(w *World, a *Actor) bool {
		a.Removed = true
		return true
	}))
	act.Interruptible = false
	act.Until = 0
	g.NPC.Act = act
	w.SetActivity(g, act)
}

// planGrinding: a villager takes a blunt knife to the grinder.
func (w *World) planGrinding(a *Actor) *Activity {
	g := w.Grinder
	o := w.grindstone
	if !w.grinderHere() || o == nil || w.grindServed[a] || a.Coins < 2 || a.Map != w.Over {
		return nil
	}
	w.grindServed[a] = true
	waiting := 0
	for c := range w.grindServed {
		if c != a && c.NPC != nil && c.NPC.Act != nil && c.NPC.Act.Label == "having a knife ground" {
			waiting++
		}
	}
	x, y := o.X-TS-float64(waiting%3)*20, o.Y+TS+float64(waiting/3)*20
	act := newAct(ActShop, "having a knife ground", goTo(w.Over, x, y), &Step{Kind: SFace, X: o.X, Y: o.Y},
		useTick(AnIdle, HNone, 6, nil, func(w *World, a *Actor) bool {
			a.Coins -= 2
			g.Coins += 2
			w.grindSparks(12)
			a.Say(pickAmb(w, "Sharp as the day it was made!", "That'll do the bread nicely.", "Thank you kindly.", "See you next season, Wat."), 2.5)
			return true
		}))
	act.Until = w.Clock + 45
	return act
}
