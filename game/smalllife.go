package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Small things. Rain soaks you through unless you're under something, a
// swim more so, and wet clothes make the cold bite; they dry slowly, fast
// by a fire. Smoke and dust and the spring pollen set people sneezing,
// and someone nearby says bless you. Drink too fast and you get the
// hiccups, which some find funny and some don't. An empty stomach growls,
// and a kind soul with something to eat may share it. The tired yawn, rub
// their eyes and drag their feet. You can sit down wherever there's
// ground to sit on, or lie down and rest, or sleep rough. Look up and see
// the sky as it is: the hour, the weather, the moon and the stars.
// Villagers hum and whistle tunes of their own as they go about.

// ---- getting wet

// wetTick: getting wet and drying out, with the other needs.
func (w *World) wetTick(a *Actor, h float64) {
	p := a.P
	if p == nil {
		return
	}
	was := p.Wet
	outdoors := a.Map != nil && !a.Map.Indoor && !a.Map.Under && w.BuildingAt(a.Map, a.X, a.Y) == nil
	covered := !outdoors || a.InBoat != nil && false || w.shelterAt(a.Map, a.X, a.Y) != 0
	switch {
	case a.Swimming:
		p.Wet = 1
	case w.Weather.Raining() && !covered:
		k := 0.6 + 0.6*w.Weather.Rain
		if p.Equip[SlotHead] == IHoodItem || p.Equip[SlotCloak] != INone {
			k *= 0.55 // a hood and a good cloak keep the worst off
		}
		p.Wet = math.Min(1, p.Wet+h*k)
	default:
		dry := 0.25
		if w.nearHeat(a) {
			dry = 1.2
		} else if !outdoors {
			dry = 0.5
		} else if w.hot() {
			dry = 0.6
		}
		p.Wet = math.Max(0, p.Wet-h*dry)
	}
	if p.Wet >= 0.7 && was < 0.7 {
		if len(w.rustingCarried(a)) > 0 {
			w.Toast("You're wet through, and so is your iron: dry off by a fire before it rusts.", 0xa0c0ff)
		} else {
			w.Toast("You're wet through. A fire would dry you out.", 0xa0c0ff)
		}
	}
	w.rustTick(a, h)
	if p.Wet == 0 && was > 0.3 {
		w.Toast("You're dry again.", 0xd0e0a0)
	}
}

// rusts: iron blades and tools that rust if they're kept wet.
var rusts = map[ItemID]bool{ISword: true, IAxe: true, IPickaxe: true, IHammer: true, ISpear: true, IGreatsword: true, IDagger: true, IHammerWar: true}

// rustingCarried: the iron you have on you, in hand or in the bag.
func (w *World) rustingCarried(a *Actor) []ItemID {
	var ids []ItemID
	for id := ItemID(0); id < NumItems; id++ {
		if rusts[id] && (a.Inv.Count(id) > 0 || a.P.Weapon == id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// rustTick: iron kept wet rusts, which wears it as use does (the smith or
// the grinder puts it right); dry it and it stops.
func (w *World) rustTick(a *Actor, h float64) {
	p := a.P
	if p.Wet < 0.8 {
		return
	}
	rate := 0.03
	if a.Swimming {
		rate = 0.08
	}
	for _, id := range w.rustingCarried(a) {
		if p.Wear == nil {
			p.Wear = map[ItemID]float64{}
		}
		before := p.Wear[id]
		p.Wear[id] = math.Min(1, before+h*rate)
		if before < 0.25 && p.Wear[id] >= 0.25 {
			w.Toast("Rust is getting into your "+lower(Items[id].Name)+". Dry it out; a smith can clean it up.", 0xe0b090)
		}
	}
}

// nearHeat: a fire, hearth or stove close by.
func (w *World) nearHeat(a *Actor) bool {
	for _, o := range a.Map.Objects {
		if !o.Hidden && (o.Kind == OCampfire || o.Kind == OHearth || o.Kind == OStove || o.Kind == OFurnace) && w.heatOn(o) && dist(o.X, o.Y, a.X, a.Y) < 3.5*TS {
			return true
		}
	}
	return false
}

// wetCold: how much colder wet clothes make it.
func wetCold(a *Actor) float64 {
	switch {
	case a.P != nil:
		return a.P.Wet * 2.5
	case a.NPC != nil:
		return a.NPC.Wet * 2.5
	}
	return 0
}

// ---- sneezes, coughs, hiccups and growls

// ambientBody: small bodily things, now and then, for villagers.
func (w *World) ambientBody(a *Actor) {
	n := a.NPC
	if n == nil || a.Sleeping || a.BubbleT > 0 || w.Clock-n.bodyT < 30 {
		return
	}
	r := w.amb()
	sneeze := ""
	switch {
	case w.smokeNear(a) && r.Chance(0.25):
		sneeze = "*cough cough* That smoke!"
	case n.Act != nil && strings.Contains(n.Act.Label, "sweep") && r.Chance(0.2):
		sneeze = "Achoo! The dust..."
	case w.Season() == 0 && a.Map == w.Over && allergic(w, a.ID) && r.Chance(0.15):
		sneeze = "Achoo! Achoo! Blessed flowers."
	case n.Tipsy > 0.5 && r.Chance(0.2):
		a.Say("*hic*", 1.2)
		n.bodyT = w.Clock
		return
	case n.Needs[NHunger] < 15 && r.Chance(0.2):
		a.Say("*stomach growls*", 1.5)
		n.bodyT = w.Clock
		return
	}
	if sneeze == "" {
		return
	}
	n.bodyT = w.Clock
	a.Say(sneeze, 1.6)
	if a.Seat == nil && a.AnimLock <= 0 {
		a.PlayAnim(AnGasp, HNone, 0.6)
	}
	w.blessYou(a)
}

// blessYou: someone nearby says it.
func (w *World) blessYou(a *Actor) {
	for _, b := range w.Actors {
		if b == a || b.NPC == nil || b.Sleeping || b.BubbleT > 0 || b.Map != a.Map || dist(a.X, a.Y, b.X, b.Y) > 4*TS {
			continue
		}
		if b.NPC.R(a.ID).Aff >= 0 && w.amb().Chance(0.6) {
			b.Say(pickAmb(w, "Bless you!", "Bless you.", "Gesundheit— er, bless you!"), 1.5)
		}
		return
	}
}

// allergic: some people sneeze all spring.
func allergic(w *World, id int) bool { return hash01(fmt.Sprintf("allergy%d.%d", w.Seed, id)) < 0.15 }

// smokeNear: smoke in the air close by.
func (w *World) smokeNear(a *Actor) bool {
	for _, o := range a.Map.Objects {
		if !o.Hidden && (o.Kind == OCampfire || o.Kind == OFire) && dist(o.X, o.Y, a.X, a.Y) < 2.5*TS {
			return true
		}
	}
	for _, f := range w.Fires {
		fx, fy := tileCenter(f.TX, f.TY)
		if f.Map == a.Map && dist(fx, fy, a.X, a.Y) < 4*TS {
			return true
		}
	}
	return false
}

// playerBody: the player's own small bodily things.
func (w *World) playerBody(a *Actor, h float64) {
	p := a.P
	if p == nil || a.Sleeping {
		return
	}
	p.bodyT -= h * 60
	if p.hicT > 0 {
		p.hicT -= h * 60
		if p.bodyT <= 0 {
			p.bodyT = 1.5
			a.Say("*hic*", 1)
			w.reactToHiccup(a)
		}
		return
	}
	if p.bodyT > 0 {
		return
	}
	r := w.amb()
	switch {
	case p.Needs.Hunger < 18 && r.Chance(0.3):
		p.bodyT = 20
		w.Toast("Your stomach growls.", 0xe0d0b0)
		w.offerFood(a)
	case p.Needs.Energy < 18 && a.AnimLock <= 0 && !a.Moving && r.Chance(0.3):
		p.bodyT = 25
		a.PlayAnim(AnYawn, HNone, 1.4)
	case (w.smokeNear(a) || w.Season() == 0 && a.Map == w.Over && allergic(w, a.ID)) && r.Chance(0.15):
		p.bodyT = 30
		a.Say("Achoo!", 1.2)
		w.blessYou(a)
	default:
		p.bodyT = 5
	}
}

// hiccupsFrom: drinking fast may set them off.
func (w *World) hiccupsFrom(a *Actor, id ItemID) {
	switch id {
	case IAle, IBeer, IWine, IMead, ICider, IFineMead, IFineWine, IGruit, IBrambleWine:
		if w.amb().Chance(0.15) {
			a.P.hicT = 12
			a.P.bodyT = 0
			a.P.hicSeen = false
		}
	}
}

// reactToHiccup: once a fit, someone nearby says something.
func (w *World) reactToHiccup(a *Actor) {
	if a.P.hicSeen {
		return
	}
	for _, b := range w.Actors {
		if b.NPC == nil || b.Sleeping || b.BubbleT > 0 || b.Map != a.Map || dist(a.X, a.Y, b.X, b.Y) > 4*TS {
			continue
		}
		a.P.hicSeen = true
		if b.NPC.Tr.Temper > 0.6 {
			b.Say("Must you?", 1.8)
		} else {
			b.Say(pickAmb(w, "Ha! Hold your breath.", "Drink some water upside down!", "*giggles*"), 1.8)
		}
		return
	}
}

// offerFood: a kind soul nearby shares something with the hungry.
func (w *World) offerFood(a *Actor) {
	for _, b := range w.Actors {
		n := b.NPC
		if n == nil || b.Sleeping || b.Map != a.Map || dist(a.X, a.Y, b.X, b.Y) > 4*TS {
			continue
		}
		if n.Tr.Generous < 0.55 || n.R(a.ID).Aff < 5 {
			continue
		}
		for _, id := range []ItemID{IBread, IApple, ICarrot, ICheese, IPie} {
			if b.Inv.Count(id) > 0 {
				b.Inv.Take(id, 1)
				a.Inv.Add(id, 1)
				b.Say(fmt.Sprintf("Was that your stomach? Here, have %s.", strings.ToLower(itemCount(id, 1))), 3)
				return
			}
		}
	}
}

// ---- sitting and lying anywhere

// SitHere: on the ground, a stump, a rock or the steps.
func (w *World) SitHere(a *Actor) string {
	m := a.Map
	if a.Seat != nil {
		return "You're already sitting."
	}
	if a.Moving || a.Swimming || a.InBoat != nil || a.Riding != nil {
		return "Not while you're on the move."
	}
	tx, ty := a.TileXY()
	if m.At(tx, ty).IsWater() {
		return "Not in the water."
	}
	what := "the ground"
	for _, o := range m.Objects {
		if o.Hidden || dist(o.X, o.Y, a.X, a.Y) > 1.2*TS {
			continue
		}
		switch o.Kind {
		case OStump:
			what = "the stump"
		case ORock:
			what = "the rock"
		}
	}
	if what == "the ground" {
		switch m.At(tx, ty) {
		case TGrass:
			what = "the grass"
		case TSand:
			what = "the sand"
		case TCobble:
			what = "the step"
		}
		if w.BuildingAt(m, a.X, a.Y) != nil {
			what = "the floor"
		}
	}
	o := &Object{Kind: OGroundSeat, Map: m, X: a.X, Y: a.Y, TX: tx, TY: ty, Bld: -1, Owner: a}
	o.Art, o.Flat = single(e.NewImage(1, 1), 0, 0), true
	o.addSpot(0, 0, a.Dir, SpSit)
	w.AddObject(o)
	w.SitOn(a, o, 0)
	if w.Weather.Raining() && w.BuildingAt(m, a.X, a.Y) == nil && a.P != nil {
		a.P.Wet = math.Min(1, a.P.Wet+0.2)
		return "You sit down on " + what + ". It's wet."
	}
	return "You sit down on " + what + "."
}

// LieHere: stretch out on the ground to rest, or sleep rough.
func (w *World) LieHere(a *Actor) (*Object, string) {
	m := a.Map
	if a.Seat != nil {
		w.StandUp(a)
	}
	if m.Indoor || w.BuildingAt(m, a.X, a.Y) != nil {
		return nil, "Not in here. Find a bed, or lie down outdoors."
	}
	tx, ty := a.TileXY()
	if m.At(tx, ty).IsWater() || !m.Walkable(tx, ty) {
		return nil, "Not here."
	}
	if why := w.campDanger(a); why != "" {
		return nil, why
	}
	o := &Object{Kind: OBedroll, Map: m, X: a.X, Y: a.Y + 8, TX: tx, TY: ty, Bld: -1, Owner: a, Var: groundBedVar}
	o.Flat = true
	o.Art = nativeArt(7, 4, paintFlattenedN())
	o.addSpot(0, -8, DirDown, SpSleep)
	w.AddObject(o)
	return o, "You lie back on the ground."
}

// paintFlattened: the grass pressed flat where someone lies.
func paintFlattened() *Img {
	m := e.NewImage(28, 14)
	m.FillEllipse(0, 2, 28, 11, e.Hex(0x4a7a32))
	for x := 3; x < 26; x += 4 {
		m.Line(x, 9, x+3, 7, e.Hex(0x3a6a2a))
	}
	return m
}

// standFromGround: a seat on the ground goes when you get up.
func (w *World) standFromGround(o *Object) {
	if o != nil && o.Kind == OGroundSeat {
		w.RemoveObject(o)
	}
}

// ---- the sky

// SkyView: what you see if you look up.
func (w *World) SkyView(a *Actor) string {
	if a.Map.Indoor || a.Map.Under || w.BuildingAt(a.Map, a.X, a.Y) != nil {
		return "There's a roof in the way."
	}
	h := w.Hour()
	wt := w.Weather
	var bits []string
	switch {
	case h >= 5 && h < 7:
		bits = append(bits, "The sun's coming up, pink and gold over the hills.")
	case h >= 7 && h < 17.5:
		bits = append(bits, "Broad day.")
	case h >= 17.5 && h < 20:
		bits = append(bits, "The sun's going down, the sky gone orange and violet in the west.")
	default:
		bits = append(bits, "Night.")
	}
	switch {
	case wt.Kind == WStorm:
		bits = append(bits, "Black storm clouds piled high; lightning in the distance.")
	case wt.Raining():
		bits = append(bits, "Low grey cloud, and the rain coming down out of it.")
	case wt.Snow > 0.3:
		bits = append(bits, "A white sky, and snow drifting down.")
	case wt.Cloud > 0.6:
		bits = append(bits, "Thick cloud from edge to edge.")
	case wt.Cloud > 0.3:
		bits = append(bits, "Fair-weather clouds drifting over.")
	default:
		bits = append(bits, "Not a cloud anywhere.")
	}
	night := h < 5 || h >= 20
	if night && wt.Cloud < 0.5 && !wt.Raining() {
		ph := w.MoonPhase()
		if w.redMoon() {
			bits = append(bits, "The full moon has darkened to the colour of copper, and the night has gone a dim rusty red.")
		} else if ph == 0 {
			bits = append(bits, "No moon tonight, and stars by the thousand.")
		} else {
			bits = append(bits, fmt.Sprintf("A %s, and the stars around it.", moonNames[ph]))
		}
		stars := [][2]string{{"the Shepherd's Crook", "low in the north"}, {"the Lantern", "overhead"}, {"the Wolf's Eye", "bright in the east"}, {"the Plough-and-Ox", "over the hills"}}
		s := stars[(w.dayIndex()/DaysPerSeason)%len(stars)]
		bits = append(bits, "You can make out "+s[0]+", "+s[1]+".")
	} else if !night && wt.Cloud < 0.4 && w.MoonPhase() >= 3 && w.MoonPhase() <= 5 && h < 9 {
		bits = append(bits, "A pale moon's still up in the daylight.")
	}
	if a.P != nil && w.Season() == 3 && night {
		bits = append(bits, "Your breath smokes in the cold.")
	}
	return strings.Join(bits, " ")
}

// ---- humming and whistling

var tunes = []string{"The Miller's Daughter", "Over the Wend", "The Longnight Carol", "Drovers' Road", "Hob's Jig", "Thistle and Briar", "The Fisher's Lament", "Barley in the Rain"}

// favouriteTune: the one someone has in their head.
func (w *World) favouriteTune(id int) string {
	return tunes[int(hash01(fmt.Sprintf("tune%d.%d", w.Seed, id))*float64(len(tunes)))%len(tunes)]
}

// ambientHum: the cheerful hum or whistle about their business.
func (w *World) ambientHum(a *Actor) {
	n := a.NPC
	if n == nil || a.Sleeping || a.BubbleT > 0 || n.Conv != nil || w.Clock-n.humT < 90 || isChild(a) && w.AgeOf(a) < 4 {
		return
	}
	if n.Emo.Happy < 0.45 || n.Tr.Cheer < 0.45 || !(a.Moving || n.Act != nil && n.Act.Kind == ActWork) {
		return
	}
	if !w.amb().Chance(0.08) {
		return
	}
	n.humT = w.Clock
	verb := "hums"
	if hash01(fmt.Sprintf("whistle%d.%d", w.Seed, a.ID)) < 0.4 {
		verb = "whistles"
	}
	a.Say("♪ "+verb+" "+w.favouriteTune(a.ID)+" ♪", 3)
	w.EmitAmb(a.Map, PNote, a.X+4, a.Y-26, 0, 1, 0xffe060)
}

// groundBedVar marks a patch of bare ground lain on (not a bedroll).
const groundBedVar = -7
