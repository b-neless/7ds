package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Warmth. Winter nights, rain and snow chill you; walls, hearths, fires and
// a good cloak keep you warm. Cold slows your recovery; freezing hurts.
// Some peoples feel it less (stone, scales, ember skin).

func (w *World) ambientCold(a *Actor) float64 {
	// degrees of cold pressure per hour, 0 = comfortable
	c := []float64{0.5, 0, 1.5, 4}[w.Season()]
	if w.hardWinter() {
		c += 2 // a hard winter (environment.go)
	}
	if w.IsNight() {
		c += 1.5
	}
	wt := w.Weather
	if wt.Raining() {
		c += 1.5
	}
	if wt.Kind == WStorm {
		c += 1.5
	}
	if wt.Snow > 0.3 {
		c += 2
	}
	if a.Swimming {
		c += 4
	}
	return c + wetCold(a)
}

// shelterWarmth: what's warming you where you stand.
func (w *World) shelterWarmth(a *Actor) float64 {
	warm := 0.0
	if b := w.BuildingAt(a.Map, a.X, a.Y); a.Map.Indoor || b != nil {
		warm += 5 - b.draughtLoss() // a building falling apart holds less warmth (upkeep.go)
	}
	if a.Map.Under {
		warm += 2
	}
	for _, o := range a.Map.Objects {
		if o.Hidden || !(o.Kind == OCampfire || o.Kind == OHearth || o.Kind == OStove || o.Kind == OFurnace || o.Kind == OFire) {
			continue
		}
		if !w.heatOn(o) {
			continue // your own stove, gone cold
		}
		if dist(o.X, o.Y, a.X, a.Y) < 3.5*TS {
			warm += 6
			break
		}
	}
	warm += w.campShelterWarmth(a) // out of the rain and the wind
	for _, f := range w.Fires {
		fx, fy := tileCenter(f.TX, f.TY)
		if f.Map == a.Map && dist(fx, fy, a.X, a.Y) < 3*TS {
			warm += 4
			break
		}
	}
	return warm
}

// insulation: clothing and body.
func (p *PlayerData) insulation() float64 {
	ins := 0.0
	if p.Equip[SlotCloak] != INone {
		ins += 2
	}
	if p.Equip[SlotHead] == IHoodItem || p.Equip[SlotHead] == ILeatherCap {
		ins += 0.7
	}
	if p.Equip[SlotBody] == ILeatherJerkin {
		ins += 0.8
	}
	if p.Equip[SlotFeet] != INone {
		ins += 0.5
	}
	ins += p.woolWarmth()
	switch p.Race {
	case Stoneborn, Wyrmblood, Giant:
		ins += 1.5
	case Cinderkin:
		ins += 3
	case Sylph:
		ins -= 0.5
	}
	return ins
}

// updateWarmth runs with the player's needs (dm in game minutes).
func (w *World) updateWarmth(a *Actor, dm float64) {
	p := a.P
	if p == nil || w.Survival == 0 || w.Admin.On(CheatNoNeeds) {
		p.Needs.Warmth = 100
		return
	}
	h := dm / 60
	cold := w.ambientCold(a) - p.insulation() - w.shelterWarmth(a) - w.mealWarmth(a)
	if f := a.fx("warmth"); f != nil {
		cold -= f.Mag // warmth called up by magic (threads.go)
	}
	if p.powerActive(Cinderkin) {
		cold -= 10
	}
	if cold > 0 {
		p.Needs.Warmth = math.Max(0, p.Needs.Warmth-cold*4*h*survivalRate[min(w.Survival, 3)])
	} else {
		p.Needs.Warmth = math.Min(100, p.Needs.Warmth+(-cold+2)*6*h)
	}
	if p.Needs.Warmth < 10 && w.Survival >= 2 && !w.Admin.On(CheatGod) {
		a.HP = math.Max(1, a.HP-h*12)
		if w.Tick%90 == 0 {
			w.Emit(a.Map, PDust, a.X, a.Y-20, 4, 3, 0xd8e8ff)
		}
	}
	if p.Needs.Warmth < 30 && !p.warnCold {
		p.warnCold = true
		w.Toast("You're getting cold. Find a fire, a roof or a cloak.", 0xc0d8ff)
	} else if p.Needs.Warmth > 50 {
		p.warnCold = false
	}
}

func (p *PlayerData) coldStatus() string {
	switch {
	case p.Needs.Warmth < 10:
		return "freezing"
	case p.Needs.Warmth < 30:
		return "cold"
	}
	return ""
}

// -----------------------------------------------------------------------
// Rare happenings: things most people see once in a lifetime, or never.

// rareDay rolls for rare events each morning; some happen later that day.
func (w *World) rareDay() {
	r := w.Rng
	day := w.Day()
	switch {
	case r.Chance(0.004):
		w.RareEvent = &Rare{Kind: "tremor", At: w.Clock + 60*(6+r.FRange(0, 14))}
	case w.Season() != 3 && r.Chance(0.006):
		// the full moon goes copper-red for an hour (a night when it's
		// full, or nothing)
		if moonPhaseOf(w.dayIndex()) == 4 {
			w.RareEvent = &Rare{Kind: "redmoon", At: math.Floor(w.Clock/1440)*1440 + 60*23}
		}
	case r.Chance(0.004):
		w.RareEvent = &Rare{Kind: "spirit", At: math.Floor(w.Clock/1440)*1440 + 60*(23+r.FRange(0, 0.9))}
	case r.Chance(0.0015):
		w.RareEvent = &Rare{Kind: "dragon", At: w.Clock + 60*(8+r.FRange(0, 8))}
	}
	_ = day
}

type Rare struct {
	Kind string
	At   float64
	T    float64 // seconds it has been running
	X, Y float64
	done bool
}

// updateRare plays out a rare event when its time comes.
func (w *World) updateRare(dt float64) {
	ev := w.RareEvent
	if ev == nil || w.Clock < ev.At {
		return
	}
	first := ev.T == 0
	ev.T += dt
	p := w.Player
	switch ev.Kind {
	case "tremor":
		if first {
			w.Shake = math.Max(w.Shake, 9)
			w.Sound("rumble", nil)
			w.Toast("The ground shakes!", 0xffd0a0)
			w.ChronicleKind(HDisaster, 2, "A tremor shook Thistledown. Pots fell from shelves, and old folk spoke of the singing stones.")
			ev2 := w.NewEvent(EvLegend, nil, nil, w.Over.Name, 0.6, false)
			ev2.Text = "The ground shook! Nan says the mountain is waking."
			for _, a := range w.Actors {
				if a.NPC != nil && !a.NPC.Dead {
					a.NPC.Knows[ev2.ID] = true
					a.NPC.Emo.Fear = math.Min(1, a.NPC.Emo.Fear+0.4)
					if a.BubbleT <= 0 && !a.Sleeping && w.Rng.Chance(0.5) {
						a.Say(pickStr(w, "The ground!", "Earthquake!", "Gods preserve us!"), 2)
					}
				}
			}
		}
		if ev.T < 3 {
			w.Shake = math.Max(w.Shake, 3)
		} else {
			w.RareEvent = nil
		}
	case "redmoon":
		// the earth's shadow on the full moon: it darkens to copper for an
		// hour and the night goes red-brown; the old folk call it an omen
		if first {
			w.Toast("The full moon is turning red as copper.", 0xe09070)
			w.ChronicleKind(HGeneral, 2, "The full moon turned copper-red over the valley one night; folk came out to watch it, and the old ones called it an omen.")
			for _, a := range w.Actors {
				n := a.NPC
				if n == nil || n.Dead || a.Removed || a.Sleeping {
					continue
				}
				if n.Age >= 60 {
					n.Emo.Fear = math.Min(1, n.Emo.Fear+0.15)
				}
				if a.BubbleT <= 0 && a.Map == w.Over && w.amb().Chance(0.5) {
					a.Say(pickAmb(w, "Look at the moon! Red as a coal.", "A blood moon. My gran'd be saying her prayers.", "It'll pass. It always does, they say."), 2.5)
				}
			}
		}
		if w.Clock > ev.At+70 {
			w.RareEvent = nil
		}
	case "spirit":
		if first {
			// a pale figure among the graves
			ev.X, ev.Y = tileCenter(78, 11)
			w.ChronicleKind(HGeneral, 1, "Someone saw a pale figure among the graves on chapel hill at midnight.")
		}
		if p != nil && p.Map == w.Over && dist(p.X, p.Y, ev.X, ev.Y) < 3*TS && !ev.done {
			ev.done = true
			if h := w.LoreFor(p); h != nil {
				p.P.LearnLore(h)
				w.Message("A pale figure", "\"Remember...\" it whispers, and you see it, as if you were there: "+h.Text+" Then there is only mist.")
			}
			w.RareEvent = nil
		} else if ev.T > 60*3 {
			w.RareEvent = nil
		}
		if w.RareEvent != nil && w.Tick%10 == 0 {
			w.Emit(w.Over, PMagic, ev.X, ev.Y-14, 6, 2, 0xd8e0f0)
		}
	case "dragon":
		if first {
			w.Sound("charge", nil)
			w.Shake = math.Max(w.Shake, 4)
			w.Toast("A vast shadow passes over the valley. A dragon!", 0xffb080)
			w.ChronicleKind(HGeneral, 4, fmt.Sprintf("A dragon flew over Thistledown on %s, heading north. Nobody living had seen one before.", w.DateString()))
			ev2 := w.NewEvent(EvLegend, nil, nil, w.Over.Name, 0.95, false)
			ev2.Text = "A DRAGON flew right over the village! I saw it with my own eyes!"
			for _, a := range w.Actors {
				if a.NPC != nil && !a.NPC.Dead {
					a.NPC.Knows[ev2.ID] = true
					a.NPC.Emo.Fear = math.Min(1, a.NPC.Emo.Fear+0.6)
					if !a.Sleeping && a.BubbleT <= 0 && w.Rng.Chance(0.6) {
						a.Say(pickStr(w, "A DRAGON!", "Look up! LOOK UP!", "Run! Inside, now!"), 3)
					}
				}
			}
		}
		if ev.T > 12 {
			w.RareEvent = nil
		}
	}
}

// drawDragonShadow: the shadow crossing the land.
func (g *Game) drawRareOverlay(fb *Img) {
	w := g.W
	ev := w.RareEvent
	if ev == nil || ev.Kind != "dragon" || w.Clock < ev.At || w.Player.Map != w.Over {
		return
	}
	t := ev.T / 12
	x := int(-200 + t*float64(ScreenW+400))
	y := int(260 - t*200)
	for dy := -18; dy <= 18; dy++ {
		wd := int(90 * math.Sqrt(1-float64(dy*dy)/324))
		fb.BlendRect(x-wd/2, y+dy, wd, 1, 0x50000000)
	}
	for dy := -6; dy <= 6; dy++ {
		wd := int(240 * math.Sqrt(1-float64(dy*dy)/36))
		fb.BlendRect(x-wd/2, y+dy-4, wd, 1, 0x40000000)
	}
	_ = e.Hex
}

// Message queues a dialogue box for the game to show.
func (w *World) Message(title, text string) {
	w.pendingMsgs = append(w.pendingMsgs, [2]string{title, text})
}

// WeatherLabel names the weather, season-aware.
func (w *World) WeatherLabel() string {
	if w.Weather.Kind == WStorm && (w.Season() == 3 || w.Weather.ForceSnow) {
		return "Blizzard"
	}
	if w.Weather.Snow > 0.3 {
		return "Snow"
	}
	return WeatherNames[w.Weather.Kind]
}

// placeStar puts back a glint of old bloom steel a saved game still has
// lying out (older worlds put these down; nothing new does).
func (w *World) placeStar(x, y int) *Object {
	o := w.put(w.Over, OGlint, x, y, 0, 0, &Art{Frames: []*Img{PaintGlint(0), PaintGlint(1)}, OX: 5, OY: 9})
	o.AnimRate = 3
	o.Name = "A glint of old steel"
	o.Items = map[ItemID]int{IBloomSteel: 1}
	o.Placed = false
	return o
}
