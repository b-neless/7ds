package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The Midsummer Tilt (LIFE §45, §52): jousting at the lists, held by the
// Wardens at the end of summer on the common west of the square. A low
// barrier runs down the middle of the lists; two riders, each on their
// own side of it, charge from opposite ends with blunted lances and a
// lance is brought down on the other as they pass. A lance broken square
// on the other rider scores; one that puts them out of the saddle wins
// the match there and then. Three courses, turning at the ends; level
// after three and they ride again. Nobody is meant to be hurt: the lances
// are blunted with a crown of three points, and a fall is a fall.
//
// Everything is really ridden. Villagers ride at a gallop down their side
// and bring their lance down as the other comes level, by their nerve and
// their eye; you ride your own horse (or one lent from the Wardens'
// string) down your side yourself, and bring your lance down with the
// attack key as you come level: too soon and it comes down on empty air,
// too late and they're past. Stray from your side and the strike doesn't
// count. A shield helps you keep your seat. Each course ridden teaches you
// the knack (PlayerData.Tilt), and a blunted lance of your own can be made
// at the bench.

const (
	tiltCourses    = 3
	tiltMaxCourses = 6
	tiltRowN       = 55 // the north side of the barrier
	tiltRowS       = 57 // the south side
	tiltRowB       = 56 // the barrier
	tiltWest       = 35 // the ends
	tiltEast       = 57
	tiltBarW       = 38
	tiltBarE       = 54
	tiltCourseMins = 6.0
	tiltWindow     = 3.5 * TS // how far off a lance can be brought down
	tiltCallWait   = 50.0     // longer than the ring's: the common's a walk from the Post, and there's a horse to fetch
)

func init() {
	Items[ITiltLance] = &ItemDef{Name: "Tilting lance", Cat: CatWeapon, Price: 12,
		Desc:   "A long ash lance for the lists, blunted with an iron crown of three points so that it breaks rather than pierces. Bring it down on a rider as you pass at the tilt.",
		Weapon: &Weapon{Dmg: 3, Reach: 46, Speed: 0.7, Knock: 160, Held: HSpear, Style: "Spear"}}
	finishItems(ITiltLance)
	Recipes = append(Recipes, Recipe{ITiltLance, 1, StBench, map[ItemID]int{IWood: 3, IIronIngot: 1}, 4})
	tourneyDefs = append(tourneyDefs,
		&tourneyDef{Key: "tilt", Name: "the Midsummer Tilt", What: "the tilt", Kind: "tilt", Season: 1, Day: 10, Hour: 14, Fee: 3, Max: 8, MaxGold: 25,
			Venue: "lists", Where: "the lists on the common, west of the square",
			Rules:    "Two riders, one each side of the barrier, charge from opposite ends with blunted lances, and bring them down as they pass. A lance broken on the other rider scores one; a rider put out of the saddle loses the match there and then. Three courses, turning at the ends; level after three and you ride again. Stay on your own side, or the strike doesn't count. Get down, or leave the lists, and you've given it up. Horses and lances are lent by the Wardens to anyone who hasn't their own.",
			Eligible: "Anyone sixteen or older, villager or visitor, who isn't sick, hurt or under arrest, and can sit a horse.",
			orgRole:  RoleWarden,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BForge)
				if b == nil {
					return INone, 0, nil
				}
				for _, id := range []ItemID{IIronShield, IWoodShield} {
					if b.Stock[id] > 0 {
						return id, 1, b
					}
				}
				return INone, 0, b
			}})
}

func tiltTourney(t *Tourney) bool { return t.def().Kind == "tilt" }

// tiltState: the match at the lists (not kept: a match broken off by a
// reload is called again).
type tiltState struct {
	match  int
	course int     // courses run
	pts    [2]int  // lances broken
	phase  int     // 0 at the ends, 1 riding a course, 2 between courses
	at     float64 // when the phase began
	struck [2]bool // lance brought down this course
	astray [2]bool // off their side of the barrier this course
	passed bool
	down   int // the side put out of the saddle (-1 none)
	horse  [2]*Actor
	lent   [2]bool
	speed0 [2]float64
	pAtk   bool // your swing last tick, to catch a new one
	gap0   float64
}

// tiltEnd: where a side starts (or, far, finishes) a course.
func tiltEnd(side, course int, far bool) (float64, float64) {
	west := (side == 0) == (course%2 == 0)
	if far {
		west = !west
	}
	x, y := tiltEast, tiltRowN
	if west {
		x = tiltWest
	}
	if side == 1 {
		y = tiltRowS
	}
	return tileCenter(x, y)
}

// atTiltEnd: at one's end of the lists.
func atTiltEnd(a *Actor, side, course int, far bool) bool {
	x, y := tiltEnd(side, course, far)
	return a != nil && a.Map != nil && a.Map.ID == "over" && dist(a.X, a.Y, x, y) < 2*TS
}

// onSide: on one's own side of the barrier.
func onSide(a *Actor, side int) bool {
	_, y := tileCenter(0, tiltRowN)
	if side == 1 {
		_, y = tileCenter(0, tiltRowS)
	}
	return math.Abs(a.Y-y) < 1.1*TS
}

// tilting: riding in a match at the lists now.
func (w *World) tilting(a *Actor) bool {
	ts := w.tilt
	if ts == nil || ts.phase == 0 {
		return false
	}
	for _, h := range ts.horse {
		if h != nil && a.Riding == h {
			return true
		}
	}
	return false
}

// tiltRidden: a horse under a villager at the lists.
func (w *World) tiltRidden(h *Actor) bool {
	ts := w.tilt
	if ts == nil {
		return false
	}
	for _, x := range ts.horse {
		if x == h {
			for _, a := range w.Actors {
				if a.Riding == h && a.NPC != nil {
					return true
				}
			}
		}
	}
	return false
}

// tiltSkill: someone's eye with a lance from the saddle.
func (w *World) tiltSkill(a *Actor) float64 {
	if a.P != nil {
		s := 0.15 + a.P.Tilt/160 + a.P.Vigor/400
		if h := a.Riding; h != nil && h.Horse != nil {
			s += math.Min(0.12, h.Horse.Bond/700) // a horse that trusts you runs true
		}
		return clampF(s, 0.1, 0.95)
	}
	n := a.NPC
	if n == nil {
		return 0.3
	}
	s := 0.15 + 0.3*n.Tr.Brave + 0.15*hash01(fmt.Sprintf("lance%d", a.ID))
	switch n.Role {
	case RoleWarden:
		s += 0.25
	case RoleFarmer:
		s += 0.05 // in the saddle all their days
	}
	if n.Age > 45 {
		s -= float64(n.Age-45) / 100
	}
	return clampF(s, 0.1, 0.9)
}

// tiltSeat: how well someone keeps the saddle when a lance takes them.
func (w *World) tiltSeat(a *Actor) float64 {
	if a.P != nil {
		s := 0.2 + a.P.Tilt/220 + a.P.Vigor/300
		if w.tech(a, "stoneroot", "rooted") {
			s += 0.1
		}
		return clampF(s, 0.1, 0.9)
	}
	n := a.NPC
	if n == nil {
		return 0.3
	}
	s := 0.2 + 0.2*n.Tr.Brave + 0.15*hash01(fmt.Sprintf("seat%d", a.ID))
	if n.Role == RoleWarden || n.Role == RoleFarmer {
		s += 0.15
	}
	return clampF(s, 0.1, 0.85)
}

// listsUp: the barrier down the common and a banner at each end.
func (w *World) listsUp(r *tourneyRing) {
	for x := tiltBarW; x <= tiltBarE; x++ {
		if w.objAtTile(w.Over, x, tiltRowB) != nil {
			continue
		}
		o := w.put(w.Over, OProp, x, tiltRowB, 1, 1, tiltBarrierArt(x%2 == 0))
		o.Name = "The tilt barrier"
		r.posts = append(r.posts, o)
	}
	for i, x := range []int{tiltWest, tiltEast} {
		if w.objAtTile(w.Over, x, tiltRowB) != nil {
			continue
		}
		col := []uint32{0x3a6ab0, 0xb03a3a}[i]
		o := w.put(w.Over, OProp, x, tiltRowB, 0, 0, &Art{Frames: []*Img{PaintBanner(col, 0), PaintBanner(col, 1), PaintBanner(col, 2), PaintBanner(col, 3)}, OX: 5, OY: 66})
		o.AnimRate = 5
		o.Name = []string{"The west end of the lists", "The east end of the lists"}[i]
		r.posts = append(r.posts, o)
	}
}

// tiltBarrierArt: a length of the low plank barrier, hung with cloth.
func tiltBarrierArt(stripe bool) *Art {
	m := e.NewImage(32, 22)
	wood, dark := e.Hex(0x8a5a32), e.Hex(0x5a3a1e)
	m.FillRect(2, 6, 3, 16, dark)
	m.FillRect(27, 6, 3, 16, dark)
	m.FillRect(0, 4, 32, 4, wood)
	cloth := e.Hex(0xc8b070)
	if stripe {
		cloth = e.Hex(0x3a6a4a)
	}
	m.FillRect(0, 8, 32, 9, cloth)
	m.HLine(0, 31, 16, dark)
	m.Outline(cOutline)
	return single(m, 16, 21)
}

// toLists: a villager answers the call to their end of the lists.
func (w *World) toLists(t *Tourney, x *Actor, side int) {
	if x.Seat != nil || x.Sleeping {
		w.StandUp(x)
		x.Sleeping = false
	}
	sx, sy := tiltEnd(side, 0, false)
	ox, oy := tiltEnd(side, 0, true)
	act := newAct(ActFestival, "at the end of the lists", runTo(w.Over, sx, sy), &Step{Kind: SFace, X: ox, Y: oy}, use(AnIdle, HSpear, 60, nil))
	act.Interruptible = false
	act.Until = w.Clock + 60
	x.NPC.Act = act
	w.SetActivity(x, act)
}

// tiltHorse: the horse someone rides at the lists: their own if it's at
// hand, else one of the Wardens' string, led up and saddled.
func (w *World) tiltHorse(t *Tourney, a *Actor, side int) (*Actor, bool) {
	sx, sy := tiltEnd(side, 0, false)
	if h := w.ownHorse(a); h != nil && h.Horse.Lame == 0 && (a.Riding == h || a.P != nil || dist(h.X, h.Y, sx, sy) < 12*TS) {
		if h.Horse.ForDay == w.dayIndex()+1 {
			return h, true // the string's, from a match broken off
		}
		if a.NPC != nil {
			h.Horse.HomeX, h.Horse.HomeY = sx+20, sy
		}
		return h, false
	}
	owner := 0
	if org := w.tOrg(t); org != nil {
		owner = org.ID
	}
	coat := int(hash01(fmt.Sprintf("tiltstring%d:%d", t.Day, a.ID)) * float64(len(horseCoats)-1))
	h := w.SpawnHorse(w.Over, sx+20, sy, coat, horseNames[(t.Year+a.ID)%len(horseNames)], a.ID)
	h.Horse.Lent, h.Horse.Saddle, h.Horse.Bridle, h.Horse.Bond = owner, true, true, 40
	h.Horse.Trained, h.Horse.FedDay, h.Horse.ForDay = 3, w.today1(), w.dayIndex()+1
	return h, true
}

// newTilt: the riders are called: horses led up, lances handed out.
func (w *World) newTilt(t *Tourney, idx int) *tiltState {
	m := t.Matches[idx]
	ts := &tiltState{match: idx, down: -1}
	p := w.Player
	org := w.tOrg(t)
	for side, id := range []int{m.A, m.B} {
		a := w.actorByID(id)
		if a == nil {
			continue
		}
		ts.horse[side], ts.lent[side] = w.tiltHorse(t, a, side)
		if a == p {
			if ts.lent[side] && p.Riding != ts.horse[side] {
				w.Toast(fmt.Sprintf("%s leads %s up for you at your end, saddled: mount up.", firstNameOr(org, "A Warden"), ts.horse[side].Name), 0xffe060)
			}
			if p.P.Weapon != ITiltLance {
				if p.Inv.Count(ITiltLance) == 0 {
					if !t.Lent {
						t.Lent, t.PrevWeap = true, p.P.Weapon
					}
					p.Inv.Add(ITiltLance, 1)
					w.Toast("You're handed a blunted lance.", 0xe0d0a0)
				} else if !t.Lent {
					t.PrevWeap = p.P.Weapon
				}
				p.P.Weapon = ITiltLance
				w.RefreshLook(p)
			}
		}
	}
	return ts
}

// runTiltMatch: a match at the lists, from the call to the last course.
func (w *World) runTiltMatch(t *Tourney, m *TMatch) {
	a, b := w.actorByID(m.A), w.actorByID(m.B)
	idx := 0
	for i, x := range t.Matches {
		if x == m {
			idx = i
		}
	}
	riders := []*Actor{a, b}
	if t.FightAt == 0 {
		for i, x := range riders {
			o := riders[1-i]
			if x == nil || w.eligible(t, x) != "" {
				w.endTilt(t)
				w.finishMatch(t, m, o.ID, x.ID, "walkover")
				return
			}
		}
		ts := w.tilt
		if ts == nil || ts.match != idx {
			ts = w.newTilt(t, idx)
			w.tilt = ts
		}
		ready := true
		for side, x := range riders {
			if !atTiltEnd(x, side, 0, false) {
				ready = false
				continue
			}
			if x.NPC != nil && x.Riding == nil && ts.horse[side] != nil {
				h := ts.horse[side]
				x.Riding = h // up into the saddle
				h.X, h.Y, h.Map = x.X, x.Y, x.Map
				ts.speed0[side] = x.Speed
			}
			if x.Riding == nil || x.Riding != ts.horse[side] && x.P == nil {
				ready = false
			}
		}
		if ready {
			for side, x := range riders {
				ts.horse[side] = x.Riding // yours, whichever you came on
			}
			t.FightAt = w.Clock
			w.layOn(t, ts)
			return
		}
		for side, x := range riders {
			if x.NPC != nil && x.Riding == nil && (x.NPC.Act == nil || x.NPC.Act.Label != "at the end of the lists") {
				w.toLists(t, x, side)
			}
		}
		if w.Clock-t.CalledAt > tiltCallWait {
			for side, x := range riders {
				if !atTiltEnd(x, side, 0, false) || x.Riding == nil {
					why := "didn't come to the lists"
					if atTiltEnd(x, side, 0, false) {
						why = "wasn't in the saddle at the call"
					}
					t.setOut(x.ID, why)
					w.endTilt(t)
					w.finishMatch(t, m, riders[1-side].ID, x.ID, "walkover")
					return
				}
			}
		}
		return
	}
	ts := w.tilt
	if ts == nil || ts.match != idx {
		// broken off (a reload): called again
		t.FightAt, t.CalledAt = 0, w.Clock
		w.callMatch(t, m)
		return
	}
	// getting down, or leaving the lists, gives it up
	cx, cy := tileCenter((tiltWest+tiltEast)/2, tiltRowB)
	for side, x := range riders {
		if side == ts.down {
			continue
		}
		why := ""
		switch {
		case x.Map != w.Over || dist(x.X, x.Y, cx, cy) > 18*TS:
			why = "left the lists"
		case x.Riding == nil:
			why = "got down from the saddle"
		}
		if why != "" {
			t.setOut(x.ID, why)
			w.endTilt(t)
			w.finishMatch(t, m, riders[1-side].ID, x.ID, "forfeit")
			return
		}
	}
	switch ts.phase {
	case 1:
		done := ts.down >= 0
		if !done {
			done = true
			for side, x := range riders {
				if !atTiltEnd(x, side, ts.course, true) && x.NPC != nil {
					done = false
				}
				if x.P != nil && !ts.passed {
					done = false
				}
				if x.P != nil && ts.passed && !atTiltEnd(x, side, ts.course, true) && w.Clock-ts.at < tiltCourseMins/2 {
					done = false // give you time to ride it out
				}
			}
		}
		if done || w.Clock-ts.at > tiltCourseMins {
			w.endCourse(t, m, ts)
		}
	case 2:
		ready := true
		for side, x := range riders {
			if !atTiltEnd(x, side, ts.course, false) {
				ready = false
			}
		}
		if w.Clock-ts.at > 1 && ready || w.Clock-ts.at > 3 {
			w.layOn(t, ts)
		}
	}
}

// layOn: a course begins.
func (w *World) layOn(t *Tourney, ts *tiltState) {
	ts.phase, ts.at = 1, w.Clock
	ts.struck, ts.astray, ts.passed = [2]bool{}, [2]bool{}, false
	m := t.Matches[ts.match]
	riders := []*Actor{w.actorByID(m.A), w.actorByID(m.B)}
	ts.gap0 = w.tiltGap(ts, riders)
	if org := w.tOrg(t); org != nil {
		if ts.course == 0 {
			org.Say(fmt.Sprintf("%s and %s, lances up! Lay on!", firstName(riders[0].Name), firstName(riders[1].Name)), 3)
		} else {
			org.Say(fmt.Sprintf("Course %d... lay on!", ts.course+1), 3)
		}
	}
	for side, x := range riders {
		if x.NPC == nil {
			if x == w.Player && ts.course == 0 {
				w.Toast("Ride for the far end on your side of the barrier, and bring your lance down (attack) as you come level.", 0xffe060)
			}
			continue
		}
		h := ts.horse[side]
		if h == nil {
			continue
		}
		fx, fy := tiltEnd(side, ts.course, true)
		x.Speed = w.raceGallop(x, h) / 1.8 // a run step's pace is the gallop
		act := newAct(ActFestival, "riding a course", runTo(w.Over, fx, fy), use(AnIdle, HSpear, 30, nil))
		act.Interruptible = false
		act.Until = w.Clock + tiltCourseMins + 2
		x.NPC.Act = act
		w.SetActivity(x, act)
	}
}

// tiltGap: how far apart the two are along the lists, closing (positive
// before they pass).
func (w *World) tiltGap(ts *tiltState, riders []*Actor) float64 {
	if riders[0] == nil || riders[1] == nil {
		return 0
	}
	dir := 1.0 // side 0 rides east on even courses
	if ts.course%2 == 1 {
		dir = -1
	}
	return (riders[1].X - riders[0].X) * dir
}

// tiltTick, every frame of a match: horses under their riders, sides
// kept, lances brought down.
func (w *World) tiltTick(dt float64) {
	ts := w.tilt
	if ts == nil {
		return
	}
	t := w.tourneyToday()
	if t == nil || !tiltTourney(t) || ts.match >= len(t.Matches) {
		w.endTilt(nil)
		return
	}
	m := t.Matches[ts.match]
	riders := []*Actor{w.actorByID(m.A), w.actorByID(m.B)}
	if riders[0] == nil || riders[1] == nil {
		return
	}
	for side, x := range riders {
		h := ts.horse[side]
		if x.NPC != nil && h != nil && x.Riding == h {
			if x.AnimLock <= 0 {
				x.Held = HSpear // the lance, couched
			}
			h.Map, h.X, h.Y, h.Dir, h.Moving = x.Map, x.X, x.Y, x.Dir, x.Moving
			if x.Moving {
				h.Horse.Tire = math.Min(1, h.Horse.Tire+3/mkOf(h.Horse).Stamina*w.gameMinutes(dt))
			}
		}
	}
	p := w.Player
	atk := p != nil && p.Cb.AtkT > 0
	newAtk := atk && !ts.pAtk
	ts.pAtk = atk
	if ts.phase != 1 || ts.down >= 0 {
		return
	}
	gap := w.tiltGap(ts, riders)
	for side, x := range riders {
		if !ts.passed && !onSide(x, side) {
			ts.astray[side] = true
		}
		if x.Riding == nil || ts.struck[side] {
			continue
		}
		if x == p {
			if !newAtk {
				continue
			}
			ts.struck[side] = true
			switch {
			case ts.passed || gap <= 0:
				w.Toast("Too late: they're past you.", 0xe0c0a0)
			case gap > tiltWindow:
				w.Toast("Too soon: your lance comes down on empty air.", 0xe0c0a0)
			default:
				timing := clampF(1-math.Abs(gap-1.2*TS)/tiltWindow, 0.3, 1)
				w.tiltStrike(t, ts, riders, side, timing)
			}
			continue
		}
		if x.NPC != nil && gap > 0 && gap < 1.6*TS {
			ts.struck[side] = true
			timing := 0.7 + 0.3*hash01(fmt.Sprintf("tiltt:%d:%d:%d:%d", t.Day, ts.match, ts.course, side))
			w.tiltStrike(t, ts, riders, side, timing)
		}
	}
	if gap <= 0 && !ts.passed {
		ts.passed = true
	}
}

// tiltStrike: a lance brought down on the other rider as they pass.
func (w *World) tiltStrike(t *Tourney, ts *tiltState, riders []*Actor, side int, timing float64) {
	a, d := riders[side], riders[1-side]
	p := w.Player
	if a.NPC != nil {
		a.PlayAnim(AnAttack, HSpear, 0.4)
	}
	a.FaceToward(d.X, d.Y)
	if ts.astray[side] {
		if a == p {
			w.Toast("You've strayed from your side of the barrier: the strike doesn't count.", 0xe0c0a0)
		}
		return
	}
	skill := w.tiltSkill(a)
	if a == p {
		p.P.Tilt = math.Min(100, p.P.Tilt+1.5) // every course teaches the knack
	}
	hitP := (0.2 + 0.6*skill) * timing
	key := fmt.Sprintf("tilt:%d:%d:%d:%d", t.Day, ts.match, ts.course, side)
	r := hash01(key)
	if r >= hitP {
		w.Float(a.Map, a.X, a.Y-50, "wide", 0xc0c0c0)
		if a == p {
			w.Toast("Your lance goes wide.", 0xe0c0a0)
		} else if d == p {
			w.Toast(firstName(a.Name)+"'s lance goes wide of you.", 0xc0e0ff)
		}
		return
	}
	q := 1 - r/hitP // how square it took them
	unseat := 0.06 + 0.45*q*skill - 0.3*w.tiltSeat(d)
	if w.shieldOf(d) != INone {
		unseat *= 0.6 // taken on the shield
	}
	w.Sound("block", d)
	w.EmitAmb(d.Map, PSpark, d.X, d.Y-30, 14, 12, 0xd8b878) // splinters
	if hash01(key+":seat") < unseat {
		ts.down = 1 - side
		w.unhorse(t, d)
		if a == p {
			p.P.Tilt = math.Min(100, p.P.Tilt+3)
		}
		return
	}
	ts.pts[side]++
	w.Float(a.Map, a.X, a.Y-50, "lance broken!", 0xffe060)
	if a == p {
		p.P.Tilt = math.Min(100, p.P.Tilt+1)
		w.Toast(fmt.Sprintf("Your lance breaks on %s! A point.", firstName(d.Name)), 0xffe060)
	} else if d == p {
		w.Toast(fmt.Sprintf("%s's lance breaks on you%s. You keep your seat.", firstName(a.Name), map[bool]string{true: "r shield", false: ""}[w.shieldOf(d) != INone]), 0xc0e0ff)
	}
}

// unhorse: a rider put out of the saddle. A fall and a bruising, and
// sometimes worse for a villager; nothing broken by design.
func (w *World) unhorse(t *Tourney, d *Actor) {
	h := d.Riding
	if d == w.Player {
		w.Dismount(d)
		d.Cb.Stun = 1.2
		w.Toast("You're put out of the saddle! You hit the ground hard.", 0xff9060)
	} else {
		d.Riding = nil
		if d.NPC != nil && hash01(fmt.Sprintf("tiltfall%d:%d", t.Day, d.ID)) < 0.2 {
			d.NPC.Injured = true
			d.Say("Ah... my arm.", 3)
		}
	}
	if h != nil {
		h.Moving = false
		h.Horse.HomeX, h.Horse.HomeY = h.X, h.Y
	}
	d.HP = math.Max(1, d.HP-d.MaxHP*0.12)
	d.PlayAnim(AnKO, HNone, 1.2)
	w.Sound("hit", d)
	w.Shake = 4
	w.Float(d.Map, d.X, d.Y-40, "unhorsed!", 0xff9060)
}

// endCourse: a course run; the marshal calls it, and either the match is
// decided or they turn for the next.
func (w *World) endCourse(t *Tourney, m *TMatch, ts *tiltState) {
	riders := []*Actor{w.actorByID(m.A), w.actorByID(m.B)}
	ts.course++
	org := w.tOrg(t)
	if ts.down >= 0 {
		win, lose := riders[1-ts.down], riders[ts.down]
		w.endTilt(t)
		w.finishMatch(t, m, win.ID, lose.ID, "was unhorsed")
		return
	}
	if ts.course >= tiltCourses && ts.pts[0] != ts.pts[1] || ts.course >= tiltMaxCourses {
		ws := 0
		if ts.pts[1] > ts.pts[0] {
			ws = 1
		}
		how := fmt.Sprintf("lost on lances broken, %d to %d", ts.pts[ws], ts.pts[1-ws])
		if ts.pts[0] == ts.pts[1] {
			// level after every course: the marshal gives it on the better riding
			sa := w.tiltSkill(riders[0]) + w.tiltSeat(riders[0])
			sb := w.tiltSkill(riders[1]) + w.tiltSeat(riders[1])
			ws = 0
			if sb > sa {
				ws = 1
			}
			how = "lost on the marshal's word, level on lances"
		}
		win, lose := riders[ws], riders[1-ws]
		w.endTilt(t)
		w.finishMatch(t, m, win.ID, lose.ID, how)
		return
	}
	ts.phase, ts.at = 2, w.Clock
	if org != nil {
		org.Say(fmt.Sprintf("%d to %d. Turn your horses!", ts.pts[0], ts.pts[1]), 3)
	}
	if riders[0] == w.Player || riders[1] == w.Player {
		w.Toast(fmt.Sprintf("Lances broken: %s %d, %s %d. Turn at your end for course %d.", firstName(riders[0].Name), ts.pts[0], firstName(riders[1].Name), ts.pts[1], ts.course+1), 0xffe060)
	}
}

// endTilt: down from the saddle, the string led back, the walk restored.
func (w *World) endTilt(t *Tourney) {
	ts := w.tilt
	if ts == nil {
		return
	}
	w.tilt = nil
	var riders []*Actor
	if t != nil && ts.match < len(t.Matches) {
		m := t.Matches[ts.match]
		riders = []*Actor{w.actorByID(m.A), w.actorByID(m.B)}
	}
	for side := 0; side < 2; side++ {
		var a *Actor
		if side < len(riders) {
			a = riders[side]
		}
		h := ts.horse[side]
		if a != nil && a.NPC != nil {
			if a.Riding != nil {
				a.Riding = nil
			}
			if ts.speed0[side] > 0 {
				a.Speed = ts.speed0[side]
			}
			if a.NPC.Act != nil && (a.NPC.Act.Label == "riding a course" || a.NPC.Act.Label == "at the end of the lists") {
				a.NPC.Act.Done = true
				w.SetActivity(a, nil)
			}
		}
		if h == nil {
			continue
		}
		h.Moving = false
		h.Horse.HomeX, h.Horse.HomeY = h.X, h.Y
		if ts.lent[side] && h.Horse.ForDay != 0 {
			if a != nil && a == w.Player && a.Riding == h {
				w.Dismount(a)
			}
			if a == nil || a.Riding != h {
				h.Removed = true // back to the Wardens' string
			}
		}
	}
}
