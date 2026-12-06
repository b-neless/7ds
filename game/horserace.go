package game

import (
	"fmt"
	"math"
)

// The Harvest Gallop (LIFE §45, §52): a horse race once round the valley,
// held by the farmer who keeps the valley's horses, each autumn. From the
// east road, west along the high road and down the south road to the
// first flag, across to the second by the farm road, and back up the
// high road to the post. Riders really ride it: each horse at its own
// gallop (its kind, how it's kept and how blown it gets), each rider by
// their nerve in the saddle; you ride your own horse, or one of the
// farmer's string lent for the day, and steer it round yourself. Pass the
// flags in order; get down and you're out of it. First past the post
// wins; the rest are placed by when they came in.

const (
	raceMins     = 50.0 // the post comes down after this long
	raceWalkPace = 72.0 // the walking pace a mount's gallop is reckoned from
)

func init() {
	tourneyDefs = append(tourneyDefs,
		&tourneyDef{Key: "gallop", Name: "the Harvest Gallop", What: "the gallop", Kind: "horse race", Judged: "race", Season: 2, Day: 6, Hour: 16, Fee: 2, Max: 6, MaxGold: 15,
			Venue: "course", Where: "the east road, once round the valley and back",
			Rules:    "Once round: from the east road along the high road and down the south road to the first flag, across by the farm road to the second, and back to the post on the east road. Pass the flags in order and stay in the saddle; get down and you're out. A horse from the farmer's string is lent to anyone without one. First past the post wins.",
			Eligible: "Anyone sixteen or older who can sit a horse.",
			orgRole:  RoleFarmer,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BStore)
				if b != nil && b.Stock[IApple] >= 6 {
					return IApple, 6, b // for the winning horse
				}
				return INone, 0, b
			}})
}

func raceTourney(t *Tourney) bool { return t.def().Judged == "race" }

// raceCourse: the start, the two flags, and the post (the start again).
func raceCourse() [][2]float64 {
	var out [][2]float64
	for _, c := range [][2]int{{100, 46}, {61, 70}, {32, 55}, {100, 46}} {
		x, y := tileCenter(c[0], c[1])
		out = append(out, [2]float64{x, y})
	}
	return out
}

// raceRider: one in the race.
type raceRider struct {
	ID     int
	Horse  *Actor
	Lent   bool    // one of the farmer's string, back to him after
	Next   int     // the flag they're riding for
	Done   float64 // when they passed the post (0 not yet)
	Out    string
	speed0 float64
}

// raceState: the race being run (not kept: a race broken off by a reload
// is run again from the call).
type raceState struct {
	key     string
	riders  []*raceRider
	started bool
	at      float64
}

func (r *raceState) rider(id int) *raceRider {
	for _, x := range r.riders {
		if x.ID == id {
			return x
		}
	}
	return nil
}

// courseUp: the start and the flags along the course.
func (w *World) courseUp(r *tourneyRing) {
	for i, c := range raceCourse()[:3] {
		tx, ty := int(c[0])/TS, int(c[1])/TS-1
		if w.objAtTile(w.Over, tx, ty) != nil {
			continue
		}
		col := uint32(0xd04040)
		if i == 0 {
			col = 0xe0c040
		}
		o := w.put(w.Over, OProp, tx, ty, 0, 0, &Art{Frames: []*Img{PaintBanner(col, 0), PaintBanner(col, 1), PaintBanner(col, 2), PaintBanner(col, 3)}, OX: 5, OY: 66})
		o.AnimRate = 5
		o.Name = []string{"The start and the post", "The first flag", "The second flag"}[i]
		r.posts = append(r.posts, o)
	}
}

// ownHorse: a horse someone owns and has to hand, if any.
func (w *World) ownHorse(a *Actor) *Actor {
	if a.Riding != nil {
		return a.Riding
	}
	for _, h := range w.Actors {
		if h.Horse != nil && !h.Removed && h.Horse.Owner == a.ID && h.Map == w.Over && h.Horse.Kind <= 1 {
			return h
		}
	}
	return nil
}

// raceGallop: how fast a rider gets a horse round, in px a second.
func (w *World) raceGallop(a, h *Actor) float64 {
	hs := h.Horse
	v := raceWalkPace * mkOf(hs).Run * w.horseSpeed(hs)
	if hs.Tire > 0.6 {
		v *= 1 - (hs.Tire-0.6)*0.9
	}
	if a.NPC != nil {
		v *= 0.9 + 0.1*a.NPC.Tr.Brave + 0.06*hash01(fmt.Sprintf("seat%d", a.ID))
	}
	return v
}

// callRace: the riders are called to the start, and the farmer leads out
// horses for those who need them.
func (w *World) callRace(t *Tourney) {
	org := w.tOrg(t)
	start := raceCourse()[0]
	rs := &raceState{key: t.Key}
	for i, m := range t.Matches {
		a := w.actorByID(m.A)
		if a == nil {
			continue
		}
		rd := &raceRider{ID: a.ID}
		if h := w.ownHorse(a); h != nil {
			rd.Horse = h
			rd.Lent = a.NPC != nil && h.Horse.Lent != 0 // the string's, from a race broken off
		} else {
			// one of the farmer's string, saddled for the day
			owner := 0
			if org != nil {
				owner = org.ID
			}
			coat := int(hash01(fmt.Sprintf("string%d:%d", t.Year, i)) * float64(len(horseCoats)-3))
			h := w.SpawnHorse(w.Over, start[0]+float64(i*24-48), start[1]+40, coat, horseNames[(t.Year+i)%len(horseNames)], a.ID)
			h.Horse.Lent, h.Horse.Saddle, h.Horse.Bridle, h.Horse.Bond = owner, true, true, 40
			h.Horse.Trained, h.Horse.FedDay = 3, w.today1() // broken to the saddle, and fed
			h.Horse.ForDay = w.dayIndex() + 1
			rd.Horse, rd.Lent = h, true
			if a == w.Player {
				w.Toast(fmt.Sprintf("%s leads %s up for you, saddled: mount up at the start.", firstNameOr(org, "The farmer"), h.Name), 0xffe060)
			}
		}
		rs.riders = append(rs.riders, rd)
		if a.NPC != nil {
			if a.Seat != nil || a.Sleeping {
				w.StandUp(a)
				a.Sleeping = false
			}
			act := newAct(ActFestival, "at the start of the gallop", goTo(w.Over, start[0]+float64(i*20-40), start[1]), use(AnIdle, HNone, 30, nil))
			act.Interruptible = false
			act.Until = w.Clock + 40
			a.NPC.Act = act
			w.SetActivity(a, act)
		}
	}
	w.race = rs
	t.CalledAt = w.Clock
	if org != nil {
		org.Say("Riders to the start, on the east road! Mount up!", 4)
	}
}

// atStart: at the start, mounted (or about to be).
func atStart(a *Actor) bool {
	s := raceCourse()[0]
	return a.Map != nil && a.Map.ID == "over" && dist(a.X, a.Y, s[0], s[1]) < 4*TS
}

// startRace: they're off.
func (w *World) startRace(t *Tourney) {
	rs := w.race
	rs.started, rs.at = true, w.Clock
	t.FightAt = w.Clock
	course := raceCourse()
	for _, rd := range rs.riders {
		a := w.actorByID(rd.ID)
		if a == nil || rd.Out != "" {
			continue
		}
		rd.Next = 1
		if a.NPC != nil {
			a.Riding = rd.Horse
			rd.Horse.X, rd.Horse.Y = a.X, a.Y
			rd.speed0 = a.Speed
			a.Speed = w.raceGallop(a, rd.Horse) / 1.8 // a run step's pace is the gallop
			var steps []*Step
			for _, c := range course[1:] {
				steps = append(steps, runTo(w.Over, c[0], c[1]))
			}
			act := newAct(ActFestival, "riding in the gallop", steps...)
			act.Interruptible = false
			act.Until = w.Clock + raceMins + 5
			a.NPC.Act = act
			w.SetActivity(a, act)
		}
	}
	if org := w.tOrg(t); org != nil {
		org.Say("They're off!", 3)
	}
}

// runRace: from the call to the post.
func (w *World) runRace(t *Tourney) {
	rs := w.race
	if rs == nil || rs.key != t.Key {
		w.callRace(t)
		return
	}
	p := w.Player
	if !rs.started {
		ready := true
		for _, rd := range rs.riders {
			a := w.actorByID(rd.ID)
			if a == nil || rd.Out != "" {
				continue
			}
			if w.eligible(t, a) != "" {
				rd.Out = "couldn't ride"
				continue
			}
			if !atStart(a) || a == p && p.Riding != rd.Horse && p.Riding == nil {
				ready = false
			}
		}
		if ready || w.Clock-t.CalledAt > tCallWait {
			for _, rd := range rs.riders {
				a := w.actorByID(rd.ID)
				switch {
				case a == nil || rd.Out != "":
				case !atStart(a):
					rd.Out = "didn't come to the start"
				case a == p && p.Riding == nil:
					rd.Out = "wasn't in the saddle at the start"
				case a == p:
					rd.Horse = p.Riding
				}
			}
			w.startRace(t)
		}
		return
	}
	// the post comes down
	all := true
	for _, rd := range rs.riders {
		if rd.Out == "" && rd.Done == 0 {
			all = false
		}
	}
	if all || w.Clock-rs.at > raceMins {
		w.finishRace(t)
	}
}

// raceTick, every frame of the race: horses under their riders, flags
// passed in order, the post.
func (w *World) raceTick(dt float64) {
	rs := w.race
	if rs == nil || !rs.started {
		return
	}
	course := raceCourse()
	for _, rd := range rs.riders {
		a := w.actorByID(rd.ID)
		if a == nil || rd.Out != "" || rd.Done != 0 {
			continue
		}
		h := rd.Horse
		if a.NPC != nil {
			h.Map, h.X, h.Y, h.Dir, h.Moving = a.Map, a.X, a.Y, a.Dir, a.Moving
			if a.Moving {
				h.Horse.Tire = math.Min(1, h.Horse.Tire+4/mkOf(h.Horse).Stamina*w.gameMinutes(dt))
			}
		} else if a.Riding == nil {
			rd.Out = "got down"
			continue
		}
		c := course[rd.Next]
		if dist(a.X, a.Y, c[0], c[1]) < 3*TS {
			rd.Next++
			if rd.Next >= len(course) {
				rd.Done = w.Clock
				w.Sound("cheer", a)
				if a == w.Player {
					w.Toast("Past the post!", 0xffe060)
				}
				if a.NPC != nil {
					// down from the saddle at the post, the horse blowing beside them
					a.Riding = nil
					h.Moving = false
					h.Horse.HomeX, h.Horse.HomeY = h.X+20, h.Y
					if rd.speed0 > 0 {
						a.Speed = rd.speed0
					}
				}
			} else if a == w.Player {
				w.Toast(fmt.Sprintf("Round the %s flag!", []string{"", "first", "second"}[rd.Next-1]), 0xffe060)
			}
		}
	}
}

// finishRace: placed by when they came in; the horses go back.
func (w *World) finishRace(t *Tourney) {
	rs := w.race
	for _, rd := range rs.riders {
		a := w.actorByID(rd.ID)
		var m *TMatch
		for _, x := range t.Matches {
			if x.A == rd.ID {
				m = x
			}
		}
		if m != nil {
			m.Done = true
			if rd.Done > 0 {
				mins := rd.Done - rs.at
				m.Score, m.How = math.Max(1, 100-mins*2), "marked"
				m.What = fmt.Sprintf("home in %.0f minutes", math.Max(1, mins))
			} else {
				why := rd.Out
				if why == "" {
					why = "didn't finish"
				}
				m.How = why
				t.setOut(rd.ID, why)
			}
		}
		if a == nil {
			continue
		}
		if a.NPC != nil {
			if a.Riding != nil {
				a.Riding = nil
			}
			if rd.speed0 > 0 {
				a.Speed = rd.speed0
			}
			a.NPC.Act = nil
		}
		if rd.Lent {
			if a == w.Player && a.Riding == rd.Horse {
				w.Dismount(a)
			}
			rd.Horse.Removed = true // back to the farmer's string
		}
	}
	w.race = nil
	w.judgeAll(t)
}

// raceRidden: a horse under a villager in the gallop.
func (w *World) raceRidden(h *Actor) bool {
	if w.race == nil || !w.race.started {
		return false
	}
	for _, rd := range w.race.riders {
		if rd.Horse == h && rd.Out == "" && rd.Done == 0 {
			if a := w.actorByID(rd.ID); a != nil && a.NPC != nil {
				return true
			}
		}
	}
	return false
}

// raceStringHome: any of the farmer's string still out with a villager
// (a race broken off by a reload) goes back to him.
func (w *World) raceStringHome() {
	if w.race != nil || w.tilt != nil {
		return
	}
	for _, h := range w.Actors {
		if h.Horse == nil || h.Removed || h.Horse.Lent == 0 {
			continue
		}
		if h.Horse.ForDay != 0 && h.Horse.ForDay-1 < w.dayIndex() {
			// lent for a contest that's over, even to you: led back
			if p := w.Player; p != nil && p.Riding == h {
				w.Dismount(p)
				w.Toast(h.Name+" is led back to the string she was lent from.", 0xe0d0a0)
			}
			h.Removed = true
			continue
		}
		if a := w.actorByID(h.Horse.Owner); a != nil && a.NPC != nil {
			if a.Riding == h {
				a.Riding = nil
			}
			h.Removed = true
		}
	}
}
