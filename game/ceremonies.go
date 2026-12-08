package game

import (
	"fmt"
	"math"
	"strings"
)

// Weddings and funerals. When two villagers marry, the wedding is held the
// next day at eleven bells in the Chapel of the Dawn; when someone dies,
// they're laid to rest the next afternoon at three in the chapel yard. The
// notice board announces it, family and friends drop what they're doing to
// be there (guests on the pews, the couple at the altar; mourners round the
// grave), the priest speaks, and anyone who comes, the player included, is
// remembered for it.

type Ceremony struct {
	Kind   string // "wedding", "funeral" or "naming"
	Day    int    // calendar day index
	Hour   float64
	Who    []int // the couple, or the departed
	Guests []int
	Names  string
	Told   bool `json:",omitempty"` // the player's attendance has been noted
	Player bool `json:",omitempty"` // the player's own wedding
	Tries  int  `json:",omitempty"` // how many times it's been put off
}

func (c *Ceremony) live(w *World) bool {
	h := w.Hour()
	return w.dayIndex() == c.Day && h >= c.Hour && h < c.Hour+1.25
}

func (c *Ceremony) isWho(id int) bool {
	for _, x := range c.Who {
		if x == id {
			return true
		}
	}
	return false
}

func (c *Ceremony) isGuest(id int) bool {
	for _, x := range c.Guests {
		if x == id {
			return true
		}
	}
	return false
}

// guestsFor: those close to the people at the heart of it, and the priest.
func (w *World) guestsFor(who []*Actor) []int {
	var out []int
	for _, o := range w.Actors {
		n := o.NPC
		if n == nil || o.Removed || n.Dead || n.Away != "" || o.Kind != KNPC {
			continue
		}
		skip := false
		for _, a := range who {
			if a == o {
				skip = true
			}
		}
		if skip {
			continue
		}
		close := n.Role == RolePriest
		for _, a := range who {
			if r := n.Rel[a.ID]; r != nil && (r.Aff > 30 || r.Family) {
				close = true
			}
		}
		if close {
			out = append(out, o.ID)
		}
	}
	return out
}

// scheduleWedding: the next day at eleven.
func (w *World) scheduleWedding(a, b *Actor) {
	c := &Ceremony{Kind: "wedding", Day: w.dayIndex() + 1, Hour: 11, Who: []int{a.ID, b.ID}, Guests: w.guestsFor([]*Actor{a, b}),
		Names: firstName(a.Name) + " and " + firstName(b.Name)}
	w.Ceremonies = append(w.Ceremonies, c)
	w.PostNotice(fmt.Sprintf("Day %d: Tomorrow at eleven bells, %s and %s will be wed at the Chapel of the Dawn. All are welcome.", w.Day(), a.Name, b.Name))
	w.weddingInvite(a, b)
}

// scheduleFuneral: the next afternoon at three.
func (w *World) scheduleFuneral(t *Actor) {
	if t.NPC != nil && regionOf(t) != "" {
		w.buryAbroad(t) // laid to rest in their own place out in the realm, not the valley's yard (liveburial.go)
		return
	}
	if t.NPC == nil || t.Kind != KNPC || t.NPC.Extra && t.NPC.Home == nil {
		return
	}
	c := &Ceremony{Kind: "funeral", Day: w.dayIndex() + 1, Hour: 15, Who: []int{t.ID}, Guests: w.guestsFor([]*Actor{t}), Names: t.Name}
	w.Ceremonies = append(w.Ceremonies, c)
	w.PostNotice(fmt.Sprintf("Day %d: %s will be laid to rest tomorrow at three, in the chapel yard. Come and remember them.", w.Day(), t.Name))
	w.funeralWord(t)
}

// activeCeremonyFor: a ceremony this villager should be at (or setting off
// for) right now. The couple and the priest leave half an hour early,
// guests a quarter of an hour.
func (w *World) activeCeremonyFor(a *Actor) *Ceremony {
	h := w.Hour()
	for _, c := range w.Ceremonies {
		if w.dayIndex() != c.Day || h >= c.Hour+1.25 {
			continue
		}
		lead := 0.0
		switch {
		case c.isWho(a.ID) || a.NPC != nil && a.NPC.Role == RolePriest && (c.isGuest(a.ID)):
			lead = 0.5
		case c.isGuest(a.ID):
			lead = 0.25
		default:
			continue
		}
		if h >= c.Hour-lead {
			return c
		}
	}
	return nil
}

func (w *World) chapel() *Building { return w.BuildingByKind(BChapel) }

// graveOf finds the departed's grave, or the chapel yard.
func (w *World) graveOf(c *Ceremony) (float64, float64) {
	for _, o := range w.Over.Objects {
		if o.Kind == OGrave && o.Name == c.Names && !o.Hidden {
			return o.X, o.Y + 10
		}
	}
	x, y := tileCenter(78, 10)
	return x, y
}

// planCeremony puts a villager where they belong at the ceremony.
func (w *World) planCeremony(a *Actor, c *Ceremony) *Activity {
	n := a.NPC
	until := float64(c.Day)*1440 - float64(w.DayOffset)*1440 + (c.Hour+1.25)*60
	if c.Kind == "naming" {
		return w.planNaming(a, c)
	}
	if c.Kind == "wedding" {
		ch := w.chapel()
		if ch == nil {
			return nil
		}
		altar := w.objIn(ch, OAltar)
		if c.isWho(a.ID) || n.Role == RolePriest {
			// at the altar: the priest behind it, the couple before it
			x, y := ch.Center()
			if altar != nil {
				x, y = altar.X, altar.Y+18
			}
			if n.Role == RolePriest {
				y -= 14
			} else if c.Who[0] == a.ID {
				x -= 10
			} else {
				x += 10
			}
			service := 80.0
			if n.Role != RolePriest {
				service = 50 // then the dancing
			}
			act := newAct(ActCeremony, "at the wedding", goTo(ch.Map, x, y), useTick(AnIdle, HNone, service, func(w *World, a *Actor, dm float64) {
				a.Dir = DirDown
				if n.Role != RolePriest {
					a.Dir = DirUp
					n.Emo.Happy = math.Min(1, n.Emo.Happy+dm*0.01)
					if w.amb().Chance(dm * 0.03) {
						w.Emit(a.Map, PHeart, a.X, a.Y-30, 0, 1, 0)
					}
				} else if a.BubbleT <= 0 && w.amb().Chance(dm*0.06) {
					a.Say(pickAmb(w, "We gather in the light of the Dawn...", "Two threads, woven into one.", "Will you stand by one another, in harvest and in frost?", "You may kiss!"), 3.5)
				}
			}, nil))
			if n.Role != RolePriest {
				act.Steps = append(act.Steps, w.weddingDanceSteps(a, c, ch, true)...)
				until += 45
			}
			act.Until = until
			return act
		}
		var steps []*Step
		for _, o := range ch.Map.Objects {
			if o.Bld == ch.ID && (o.Kind == OPew || o.Kind == OBench) && o.FreeSpot(SpSit, a) >= 0 {
				steps = append(steps, goObj(o, SpSit))
				break
			}
		}
		if len(steps) == 0 {
			x, y := ch.Center()
			steps = append(steps, goTo(ch.Map, x+w.amb().FRange(-30, 30), y+w.amb().FRange(10, 30)))
		}
		steps = append(steps, useTick(AnSit, HNone, 50, func(w *World, a *Actor, dm float64) {
			n.Needs[NFun] = math.Min(100, n.Needs[NFun]+dm*0.2)
			if a.BubbleT <= 0 && w.amb().Chance(dm*0.01) {
				a.Say(pickAmb(w, "Don't they look happy?", "*sniff* I always cry at weddings.", "About time!"), 2.5)
			}
		}, nil))
		steps = append(steps, w.weddingDanceSteps(a, c, ch, false)...)
		act := newAct(ActCeremony, "at the wedding", steps...)
		act.Until = until + 45
		return act
	}
	// funeral: round the grave
	gx, gy := w.graveOf(c)
	ang := float64(a.ID%12) / 12 * math.Pi * 2
	x, y := gx+math.Cos(ang)*34, gy+math.Sin(ang)*22+12
	an := AnPray
	if n.Role == RolePriest {
		x, y = gx, gy-20
		an = AnIdle
	}
	act := newAct(ActCeremony, "at a funeral", goTo(w.Over, x, y), useTick(an, HNone, 70, func(w *World, a *Actor, dm float64) {
		a.FaceToward(gx, gy)
		n.Emo.Sad = math.Min(1, n.Emo.Sad+dm*0.002)
		if n.Role == RolePriest && a.BubbleT <= 0 && w.amb().Chance(dm*0.05) {
			a.Say(pickAmb(w, "Their thread is woven back into the cloth.", "We remember "+firstName(c.Names)+".", "Rest now. The Dawn keeps you."), 3.5)
		}
	}, nil))
	act.Until = until
	return act
}

// ceremoniesTick notes the player's attendance and clears old ceremonies.
func (w *World) ceremoniesTick() {
	p := w.Player
	today := w.dayIndex()
	cur := w.Ceremonies
	w.Ceremonies = nil // any set during this pass (a second try) gather here
	var keep []*Ceremony
	for _, c := range cur {
		if today > c.Day+1 {
			continue
		}
		keep = append(keep, c)
		if c.Player {
			w.playerWeddingTick(c)
			continue
		}
		if p == nil || c.Told || !c.live(w) || w.Hour() < c.Hour+0.25 {
			continue
		}
		near := false
		if c.Kind == "wedding" || c.Kind == "naming" {
			if ch := w.chapel(); ch != nil && w.BuildingAt(p.Map, p.X, p.Y) == ch {
				near = true
			}
		} else {
			gx, gy := w.graveOf(c)
			near = p.Map == w.Over && dist(p.X, p.Y, gx, gy) < 5*TS
		}
		if !near {
			continue
		}
		c.Told = true
		note := "came to our wedding"
		switch c.Kind {
		case "funeral":
			note = "came to the funeral of " + firstName(c.Names)
		case "naming":
			note = "came to " + c.Names + "'s naming"
		}
		for _, id := range append(append([]int{}, c.Who...), c.Guests...) {
			if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead {
				r := a.NPC.R(p.ID)
				r.Aff = math.Min(100, r.Aff+4)
				a.NPC.Remember(w, MemHelped, p.ID, 0.5, note)
			}
		}
		if c.Kind == "naming" {
			w.Toast("You see little "+c.Names+" named before the village. The family are touched you came.", 0xffe0f0)
		} else if c.Kind == "wedding" {
			w.Toast("You attend the wedding of "+c.Names+". Everyone is glad you came.", 0xffd0e0)
		} else {
			w.Toast("You stand with the mourners for "+c.Names+".", 0xc0c8d8)
		}
	}
	w.Ceremonies = append(keep, w.Ceremonies...)
}

// schedulePlayerWedding: an engagement sets a day, the next restday at
// eleven, and the betrothed writes to say so.
func (w *World) schedulePlayerWedding(npc *Actor, tries int) {
	p := w.Player
	day := w.dayIndex() + 1
	for !w.isRestDayIndex(day) {
		day++
	}
	c := &Ceremony{Kind: "wedding", Day: day, Hour: 11, Who: []int{npc.ID, p.ID}, Guests: w.guestsFor([]*Actor{npc, p}),
		Names: firstName(npc.Name) + " and " + firstName(p.Name), Player: true, Tries: tries}
	w.Ceremonies = append(w.Ceremonies, c)
	w.PostNotice(fmt.Sprintf("Day %d: On restday at eleven bells, %s and %s will be wed at the Chapel of the Dawn. All are welcome.", w.Day(), npc.Name, p.Name))
	body := "It's settled: restday, eleven bells, at the chapel. Brother Aldo's agreed, half the village is coming, and I've no idea what I'll wear. Don't be late. Please don't be late."
	if tries > 0 {
		body = "Brother Aldo says we can try again on restday, eleven bells. I'll be there. Will you?"
	}
	m := w.mailFrom(npc, "Our wedding", body)
	m.Day = w.dayIndex()
	w.sendLetter(m)
}

// isRestDayIndex: whether a calendar day is a restday.
func (w *World) isRestDayIndex(day int) bool {
	save := w.Clock
	w.Clock = float64(day-w.DayOffset)*1440 + 12*60
	r := w.IsRestDay()
	w.Clock = save
	return r
}

// playerWeddingTick: be at the chapel when it starts and you're married;
// miss it and there's heartbreak (and, the second time, no wedding at all).
func (w *World) playerWeddingTick(c *Ceremony) {
	p := w.Player
	npc := w.actorByID(c.Who[0])
	if p == nil || npc == nil || npc.NPC == nil || npc.NPC.Dead || c.Told {
		return
	}
	r := npc.NPC.R(p.ID)
	if r.Romance != RomEngaged {
		c.Told = true
		return
	}
	h := w.Hour()
	if w.dayIndex() == c.Day && c.live(w) && h >= c.Hour+0.1 {
		if ch := w.chapel(); ch != nil && w.BuildingAt(p.Map, p.X, p.Y) == ch {
			c.Told = true
			w.MarryPlayer(npc)
			for _, id := range c.Guests {
				if a := w.actorByID(id); a != nil && a.NPC != nil && !a.NPC.Dead && w.BuildingAt(a.Map, a.X, a.Y) == ch {
					a.Say(pickAmb(w, "Hurrah!", "*sniff* So beautiful.", "About time!", "Kiss! Kiss!"), 3)
					w.Emit(a.Map, PHeart, a.X, a.Y-30, 0, 1, 0)
					a.NPC.R(p.ID).Aff = math.Min(100, a.NPC.R(p.ID).Aff+3)
				}
			}
			w.Emit(npc.Map, PHeart, npc.X, npc.Y-30, 0, 6, 0)
			return
		}
	}
	if w.dayIndex() > c.Day || w.dayIndex() == c.Day && h >= c.Hour+1.25 {
		// left at the altar
		c.Told = true
		r.Aff = math.Max(-100, r.Aff-20)
		npc.NPC.Emo.Sad = 1
		npc.NPC.Remember(w, MemBrokenPromise, p.ID, 1, "didn't come to our wedding")
		if c.Tries == 0 {
			w.Toast(firstName(npc.Name)+" waited at the altar, and you never came.", 0xff9080)
			w.schedulePlayerWedding(npc, 1)
			return
		}
		w.Toast(firstName(npc.Name)+" waited at the altar a second time. The engagement is over.", 0xff9080)
		r.Romance = RomFormer
		r.Resent = math.Min(100, r.Resent+40)
		npc.NPC.Courting = 0
		p.P.Courting = 0
		w.ChronicleKind(HMarriage, 2, npc.Name+" was left at the altar by "+p.Name+".", p.ID, npc.ID)
	}
}

func ceremonyLabel(c *Ceremony) string {
	if c.Kind == "naming" {
		return "the naming of " + c.Names
	}
	if c.Kind == "wedding" {
		return "the wedding of " + c.Names
	}
	return strings.TrimSpace(c.Names) + "'s funeral"
}

// ceremoniesHeld: while years pass unseen, a ceremony is simply held on its
// day (the minute-by-minute gathering is ceremoniesTick's) and is over the
// day after, as it would have been.
func (w *World) ceremoniesHeld() {
	today := w.dayIndex()
	keep := w.Ceremonies[:0]
	for _, c := range w.Ceremonies {
		if today > c.Day+1 && !c.Player {
			continue
		}
		keep = append(keep, c)
	}
	w.Ceremonies = keep
}

// weddingDanceSteps: after the vows, out into the chapel yard, where the
// couple lead the wedding dance (the one they'd choose for a wedding,
// usually the Kingsbridge step) and the guests join in a ring round them.
// Those who don't know it pick it up as they go; the old free dance does
// for anyone who can't.
func (w *World) weddingDanceSteps(a *Actor, c *Ceremony, ch *Building, couple bool) []*Step {
	if len(ch.Doors) == 0 {
		return nil
	}
	dx, dy := ch.DoorTile(0)
	yx, yy := tileCenter(dx, dy+3)
	x, y := yx, yy
	if couple {
		if c.Who[0] == a.ID {
			x -= 10
		} else {
			x += 10
		}
	} else {
		ang := float64(a.ID%14) / 14 * math.Pi * 2
		x, y = yx+math.Cos(ang)*46, yy+math.Sin(ang)*28
	}
	style := func() *danceStyle {
		for _, id := range c.Who {
			if b := w.actorByID(id); b != nil && b.NPC != nil {
				if s := w.favouriteDance(b, "wedding"); s != nil {
					return s
				}
			}
		}
		return danceByKey("step")
	}
	return []*Step{goTo(ch.Map, x, y), useTick(AnIdle, HNone, 40, func(w *World, a *Actor, dm float64) {
		s := style()
		if a.AnimLock <= 0 {
			a.PlayAnim(s.An, HNone, 6)
			a.FaceToward(yx, yy)
		}
		w.learnDance(a, s.Key, dm*0.002)
		a.NPC.Needs[NFun] = math.Min(100, a.NPC.Needs[NFun]+dm*0.3)
		a.NPC.Emo.Happy = math.Min(1, a.NPC.Emo.Happy+dm*0.005)
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.01) {
			if couple {
				a.Say(pickAmb(w, "Come on, everyone!", "I've waited years for this dance.", "Don't tread on my feet!"), 2.5)
			} else {
				a.Say(pickAmb(w, "To the happy couple!", "Round we go!", "I haven't danced the "+s.Name+" in years."), 2.5)
			}
		}
	}, nil)}
}
