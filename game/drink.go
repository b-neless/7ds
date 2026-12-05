package game

import (
	"math"
)

// Ale and drunkenness. A mug or two at the Kettle and you're merry: warmer,
// and better company (a chat goes further). Keep going and you're drunk:
// the world sways (the Screen shake setting scales it), your feet wander
// and your swing goes wild. Past that you're reeling and liable to
// stumble, and a mug or so more and you wake the next morning with no idea
// how you got to bed, a lighter purse and a pounding head. A hangover
// slows you and your wind until it lifts; water and food help it along.
//
// Villagers drink too. Anyone leaving the Kettle after a mug or three
// walks home a little crooked, hiccupping.

const (
	drinkMerry  = 1.2
	drinkDrunk  = 2.6
	drinkReel   = 4.2
	drinkOut    = 5.8
	drinkDecay  = 0.45 // mugs an hour
	hangoverMin = 6 * 60
)

// drunkLevel: 0 sober, 1 merry, 2 drunk, 3 reeling.
func drunkLevel(v float64) int {
	switch {
	case v >= drinkReel:
		return 3
	case v >= drinkDrunk:
		return 2
	case v >= drinkMerry:
		return 1
	}
	return 0
}

var drunkWords = [4]string{"", "merry", "drunk", "reeling"}

// drinkAle: the player downs a mug. Returns true if they've had too much
// and pass out.
func (w *World) drinkAle(a *Actor, strength float64) bool {
	pd := a.P
	before := drunkLevel(pd.Drink)
	pd.Drink += strength
	pd.DrinkPeak = math.Max(pd.DrinkPeak, pd.Drink)
	pd.Needs.Warmth = math.Min(100, pd.Needs.Warmth+8)
	if pd.Drink >= drinkOut {
		return true
	}
	if l := drunkLevel(pd.Drink); l > before {
		switch l {
		case 1:
			w.Toast("You're feeling merry. (Warmer, and good company.)", 0xf0d080)
		case 2:
			w.Toast("You're drunk. The room has started to sway.", 0xf0b060)
		case 3:
			w.Toast("You're reeling. One more and you'll be under the table.", 0xf08060)
		}
	}
	return false
}

// updateDrink sobers the player up, and brings on the hangover.
func (w *World) updateDrink(a *Actor, dm float64) {
	pd := a.P
	if pd.Drink > 0 {
		pd.Drink = math.Max(0, pd.Drink-drinkDecay*dm/60)
		if pd.Drink >= drinkDrunk && a.Moving && w.amb().Chance(dm*0.04) {
			w.Float(a.Map, a.X, a.Y-40, "*hic*", 0xf0e0c0)
		}
		if pd.Drink < 0.6 && pd.DrinkPeak >= drinkDrunk {
			pd.DrinkPeak = 0
			pd.Hangover = hangoverMin
			w.Toast("Your head is starting to pound. Water and food will help.", 0xc8b8a0)
		} else if pd.Drink == 0 {
			pd.DrinkPeak = 0
		}
	}
	if pd.Hangover > 0 {
		pd.Hangover = math.Max(0, pd.Hangover-dm)
		if pd.Hangover == 0 {
			w.Toast("Your head has cleared.", 0xa0e0a0)
		}
	}
}

// soothe: water and food ease a hangover.
func (pd *PlayerData) soothe(id ItemID) {
	if pd.Hangover <= 0 {
		return
	}
	_, alcoholic := drinkStrength[id]
	switch {
	case id == IWater:
		pd.Hangover = math.Max(0, pd.Hangover-120)
	case !alcoholic && Items[id] != nil && Items[id].Food > 0:
		pd.Hangover = math.Max(0, pd.Hangover-40)
	}
}

// drinkStatus: the word for the HUD.
func (pd *PlayerData) drinkStatus() string {
	if l := drunkLevel(pd.Drink); l > 0 {
		return drunkWords[l]
	}
	if pd.Hangover > 0 {
		return "hungover"
	}
	return ""
}

// DrinkSpeed: drunk legs and a hangover both slow you a little.
func (pd *PlayerData) DrinkSpeed() float64 {
	s := 1.0
	if drunkLevel(pd.Drink) >= 3 {
		s *= 0.85
	}
	if pd.Hangover > 0 {
		s *= 0.9
	}
	return s
}

// DrinkDamage: a drunk's swing is wild.
func (pd *PlayerData) DrinkDamage() float64 {
	switch drunkLevel(pd.Drink) {
	case 2:
		return 0.85
	case 3:
		return 0.7
	}
	return 1
}

// veer turns a drunk's intended direction this way and that.
func veer(pd *PlayerData, t float64, mx, my float64) (float64, float64) {
	amt := 0.0
	switch drunkLevel(pd.Drink) {
	case 2:
		amt = 0.3
	case 3:
		amt = 0.6
	}
	if amt == 0 {
		return mx, my
	}
	th := amt * (math.Sin(t*1.7) + 0.5*math.Sin(t*3.1+1))
	c, s := math.Cos(th), math.Sin(th)
	return mx*c - my*s, mx*s + my*c
}

// stumble: reeling drunks trip over nothing now and then.
func (w *World) stumble(a *Actor, dt float64) {
	if drunkLevel(a.P.Drink) < 3 || a.Riding != nil || a.Cb.Stun > 0 || !w.amb().Chance(dt*0.12) {
		return
	}
	a.Cb.Stun = 0.7
	w.Float(a.Map, a.X, a.Y-40, "*stumbles*", 0xf0c0a0)
	w.Sound("hit", a)
}

// drunkSway: how far the camera drifts, in world units.
func (g *Game) drunkSway() (float64, float64) {
	p := g.W.Player
	if p == nil || p.P == nil || g.Set.Shake <= 0 {
		return 0, 0
	}
	amp := 0.0
	switch drunkLevel(p.P.Drink) {
	case 2:
		amp = 3
	case 3:
		amp = 6
	}
	if amp == 0 {
		return 0, 0
	}
	amp *= g.Set.Shake
	return math.Sin(g.Time*0.9) * amp, math.Sin(g.Time*1.3+0.7) * amp * 0.5
}

// actorSway: a drunk villager's (or player's) crooked walk, in pixels.
func actorSway(a *Actor, t float64) int {
	v := 0.0
	switch {
	case a.NPC != nil:
		v = a.NPC.Tipsy
	case a.P != nil:
		v = a.P.Drink
	}
	if v < drinkMerry || a.Seat != nil || a.Sleeping || a.KO {
		return 0
	}
	amp := math.Min(3, v-0.6)
	return int(math.Round(math.Sin(t*2.2+float64(a.ID)) * amp))
}

// npcDrinks: a villager finishes a mug.
func (w *World) npcDrinks(a *Actor) {
	n := a.NPC
	add := 1.0
	for _, l := range n.Likes {
		if l == IAle {
			add = 2 // a hardened drinker
		}
	}
	if a.Sheet != nil && a.Sheet.Look.Child {
		return
	}
	n.Tipsy = math.Min(5, n.Tipsy+add)
}

// npcSober: villagers sober up as the hours pass, hiccupping on the way home.
func (w *World) npcSober(a *Actor, dm float64) {
	n := a.NPC
	if n.Tipsy <= 0 {
		return
	}
	n.Tipsy = math.Max(0, n.Tipsy-drinkDecay*dm/60)
	if n.Tipsy >= 1.8 && a.Moving && a.BubbleT <= 0 && w.amb().Chance(dm*0.03) {
		a.Say(pickAmb(w, "*hic*", "*hic* ...'scuse me.", "La la laaa...", "Whoops. Who put that there?"), 2)
	}
}

// passOut: one mug too many. You wake in the morning somewhere safe,
// poorer and sore-headed.
func (g *Game) passOut() {
	w := g.W
	a := w.Player
	pd := a.P
	spent := min(a.Coins, a.Coins/6+w.amb().Intn(6))
	a.Coins -= spent
	day := math.Floor(w.Clock / 1440)
	end := day*1440 + 7*60
	if end <= w.Clock+120 {
		end += 1440
	}
	here := w.BuildingAt(a.Map, a.X, a.Y)
	// everyone in the room remembers your evening
	for _, o := range w.Actors {
		if o.NPC != nil && o.Map == a.Map && !o.Removed && !o.Sleeping && dist(o.X, o.Y, a.X, a.Y) < 9*TS {
			o.NPC.Remember(w, MemMet, a.ID, 0.25, "drank themselves under the table")
		}
	}
	a.Cb.Stun = 0
	g.SkipTime(end, "The room tilts, and then there's nothing at all...", func() {
		pd.Drink, pd.DrinkPeak = 0, 0
		pd.Hangover = hangoverMin
		w.snapDay()
		pd.Needs.Energy = math.Max(pd.Needs.Energy, 55)
		a.St = a.MaxSt * 0.6
		where, who := w.wakeAfterDrink(a, here)
		msg := pickAmb(w,
			"You don't remember? You sang. On the table. Lark's still laughing.",
			"Morning, sunshine. You tried to arm-wrestle the keg and lost.",
			"Somebody carried you here. Drink some water, love, you look like death.")
		if who == nil {
			msg = "You wake " + where + " with a mouth like old boots and no memory of getting here."
		}
		msg += " (You spent " + itoa(spent) + " gold you don't remember spending.)"
		name := ""
		if who != nil {
			name = who.Name
		}
		g.UI.Say(who, name, msg)
	})
}

// wakeAfterDrink: your own bed if you have one, otherwise a bench at the
// Kettle with Marta standing over you.
func (w *World) wakeAfterDrink(a *Actor, here *Building) (string, *Actor) {
	if b := w.playerHouse(); b != nil {
		for _, o := range b.Map.Objects {
			if o.Kind == OBed && w.BuildingAt(o.Map, o.X, o.Y-4) == b {
				w.Teleport(a, o.Map, o.X, o.Y+18)
				return "in your own bed", nil
			}
		}
		x, y := b.Center()
		w.Teleport(a, b.Map, x, y)
		return "on your own floor", nil
	}
	t := w.BuildingByKind(BTavern)
	if t == nil {
		return "where you fell", nil
	}
	x, y := t.Center()
	w.Teleport(a, t.Map, x, y+20)
	var keeper *Actor
	for _, o := range w.Actors {
		if o.NPC != nil && o.NPC.Role == RoleInnkeeper && !o.NPC.Dead && !o.Removed {
			keeper = o
		}
	}
	return "on a bench at the Kettle", keeper
}

// drunkChat: what people make of you when you've had a few.
func (w *World) drunkChat(npc *Actor) string {
	if drunkLevel(w.Player.P.Drink) < 2 {
		return ""
	}
	if npc.NPC.Role == RoleWarden {
		return pickAmb(w, "You've had a skinful. Go home and sleep it off before you do something I have to write down.",
			"Steady. Find your bed, friend.")
	}
	if npc.NPC.Tipsy >= drinkMerry {
		return pickAmb(w, "Ha! Another one! You're my favourite person in the whole valley, did you know that?",
			"Shh. Shh. Listen. I love you. I mean it. *hic*")
	}
	return pickAmb(w, "You've had a few, haven't you?", "Phew. You smell like the bottom of a keg.",
		"Sit down before you fall down.", "Is that the ale talking, or you?")
}
