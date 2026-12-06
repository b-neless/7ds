package game

import (
	"strings"
	"testing"
)

// The Midsummer Tilt (LIFE §45, §52) is really ridden: the Wardens hold
// it at the lists on the common; villagers charge down their own side of
// the barrier on horses under them and bring their lances down as they
// pass; you ride a lent horse down yours and bring your lance down with
// the attack key, and a lance brought down too soon strikes nothing.
// Lances broken score, a rider put out of the saddle loses, the bracket
// runs to a champion, and the Wardens' string and their lances go back.
func TestMidsummerTilt(t *testing.T) {
	w := newTestWorld(t)
	d := tourneyDefOf("tilt")
	if d == nil || d.Season != 1 {
		t.Fatal("no summer tilt")
	}
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("tilt", w.dayIndex()+1)
	if org := w.tOrg(tt); org == nil || org.NPC.Role != RoleWarden {
		t.Fatal("the Wardens don't hold it")
	}
	p := w.Player
	p.Coins = 20
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't enter: %s", msg)
	}
	// make sure there are villagers riding against each other too
	for _, a := range w.Actors {
		if len(tt.Entrants) >= 4 {
			break
		}
		if a.NPC != nil && a.Kind == KNPC && !tt.entered(a.ID) && w.eligible(tt, a) == "" && a != w.tOrg(tt) && a.NPC.Age < 45 {
			tt.Entrants = append(tt.Entrants, a.ID)
		}
	}
	for w.dayIndex() < tt.Day || w.Hour() < d.Hour-0.3 {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 10)
	}
	runMinutes(w, 20)
	if w.tring == nil || len(w.tring.posts) < 10 {
		t.Fatal("the lists weren't put up")
	}
	if tt.State != 1 || len(tt.Matches) < 2 {
		t.Fatalf("no draw: state %d, %d matches", tt.State, len(tt.Matches))
	}
	sawNPCs, ridden := false, false
	playerRode := false
	tooSoon := false
	for i := 0; i < 600 && tt.State == 1; i++ {
		m := tt.match()
		ts := w.tilt
		if m == nil || ts == nil {
			runMinutes(w, 0.5)
			continue
		}
		mine := m.A == p.ID || m.B == p.ID
		side := 0
		if m.B == p.ID {
			side = 1
		}
		if !mine && tt.FightAt > 0 && ts.phase == 1 {
			// villagers riding a course: in the saddle, horses under them, moving
			a := w.actorByID(m.A)
			x0 := a.X
			runMinutes(w, 0.5)
			if a.Riding != nil && dist(a.X, a.Y, a.Riding.X, a.Riding.Y) > 1 {
				t.Fatalf("%s's horse isn't under them", a.Name)
			}
			if a.Riding != nil && dist(a.X, 0, x0, 0) > 2*TS {
				ridden = true
			}
			sawNPCs = true
			continue
		}
		if !mine {
			runMinutes(w, 0.25)
			continue
		}
		// your match: to your end and up on your horse
		if tt.FightAt == 0 {
			h := ts.horse[side]
			if h == nil {
				t.Fatal("no horse for you at the lists")
			}
			if h.Horse.ForDay == 0 || !ts.lent[side] {
				t.Fatal("not lent from the Wardens' string")
			}
			if p.P.Weapon != ITiltLance {
				t.Fatal("not handed a lance")
			}
			if p.Riding == nil {
				ex, ey := tiltEnd(side, 0, false)
				w.Teleport(p, w.Over, ex, ey)
				h.X, h.Y = p.X, p.Y
				if why := w.Mount(p, h); why != "" {
					t.Fatalf("can't mount: %s", why)
				}
				p.hopDur = 0
			}
			runMinutes(w, 0.25)
			continue
		}
		if ts.phase != 1 || ts.down >= 0 {
			runMinutes(w, 0.1)
			continue
		}
		// ride your course: gallop down your side, lance down as they come level
		playerRode = true
		fx, _ := tiltEnd(side, ts.course, true)
		_, ly := tiltEnd(side, ts.course, false)
		course := ts.course
		for k := 0; k < 3000 && w.tilt == ts && ts.phase == 1 && ts.course == course; k++ {
			step := 150 * tick
			if fx < p.X {
				step = -step
			}
			if dist(p.X, 0, fx, 0) > 4 {
				p.X += step
				p.Y = ly
				if p.Riding != nil {
					p.Riding.X, p.Riding.Y = p.X, p.Y
				}
			}
			gap := w.tiltGap(ts, []*Actor{w.actorByID(m.A), w.actorByID(m.B)})
			if !ts.struck[side] {
				if course == 0 && !tooSoon && gap > tiltWindow+TS {
					p.Cb.AtkT = 0.3 // too soon, on purpose
					w.Step(tick)
					if !ts.struck[side] || ts.pts[side] != 0 {
						t.Fatal("a lance brought down on empty air counted")
					}
					tooSoon = true
					p.Cb.AtkT = 0
					continue
				}
				if gap > 0 && gap < 1.4*TS {
					p.Cb.AtkT = 0.3
				}
			}
			if p.Cb.AtkT > 0 {
				p.Cb.AtkT -= tick
			}
			w.Step(tick)
		}
	}
	if !playerRode {
		t.Fatal("you never rode a course")
	}
	if !tooSoon {
		t.Fatal("the too-soon lance wasn't tried")
	}
	if !sawNPCs || !ridden {
		t.Fatal("no villagers rode against each other")
	}
	for i := 0; i < 120 && tt.State == 1; i++ {
		runMinutes(w, 1)
	}
	if tt.State != 2 || tt.ChampName == "" {
		t.Fatalf("no champion: %s", strings.Join(w.bracketLines(tt), "; "))
	}
	t.Log(strings.Join(w.bracketLines(tt), "; "))
	decided := 0
	for _, m := range tt.Matches {
		if strings.Contains(m.How, "lances") || strings.Contains(m.How, "unhorsed") || strings.Contains(m.How, "marshal's word") {
			decided++
		}
	}
	if decided < 2 {
		t.Fatal("fewer than two matches were ridden out")
	}
	if p.P.Tilt <= 0 {
		t.Fatal("riding the lists taught you nothing")
	}
	// the string and the lance go back; nobody's left in the saddle
	for _, h := range w.Actors {
		if h.Horse != nil && !h.Removed && h.Horse.ForDay != 0 {
			t.Fatalf("%s from the string is still out", h.Name)
		}
	}
	if p.Inv.Count(ITiltLance) > 0 || p.P.Weapon == ITiltLance {
		t.Fatal("you kept the Wardens' lance")
	}
	for _, id := range tt.Entrants {
		if a := w.actorByID(id); a != nil && a.NPC != nil && (a.Riding != nil || a.Speed > 60) {
			t.Fatalf("%s is still in the saddle or at a gallop", a.Name)
		}
	}
	if w.tilt != nil {
		t.Fatal("the lists are still being ridden")
	}
}

// At the lists a lance is the tilt's alone: a swing while riding a course
// hurts nobody, a shield helps keep the saddle, and a lance of your own
// can be made at the bench.
func TestTiltRules(t *testing.T) {
	w := newTestWorld(t)
	found := false
	for _, r := range Recipes {
		if r.Out == ITiltLance && r.Station == StBench {
			found = true
		}
	}
	if !found {
		t.Fatal("no lance at the bench")
	}
	// a shield takes the lance: the seat holds more often
	var a, b *Actor
	for _, x := range w.Actors {
		if x.NPC != nil && x.Kind == KNPC && !isChild(x) {
			if a == nil {
				a = x
			} else if b == nil {
				b = x
				break
			}
		}
	}
	tt := &Tourney{Key: "tilt", Day: 3, Matches: []*TMatch{{A: a.ID, B: b.ID}}}
	falls := func(shield ItemID) int {
		n := 0
		for i := 0; i < 300; i++ {
			ts := &tiltState{down: -1, course: i}
			tt.Day = i
			w.gearOf(b)[SlotOff] = shield
			b.Riding = &Actor{Horse: &Horse{}}
			w.tiltStrike(tt, ts, []*Actor{a, b}, 0, 1)
			if ts.down == 1 {
				n++
			}
			b.Riding = nil
			b.NPC.Injured = false
			b.HP = b.MaxHP
		}
		return n
	}
	bare, shielded := falls(INone), falls(IIronShield)
	if bare == 0 || shielded >= bare {
		t.Fatalf("a shield doesn't help keep the saddle: %d falls bare, %d with a shield", bare, shielded)
	}
	// a swing in the saddle at the lists hurts nobody
	p := w.Player
	h := w.SpawnHorse(w.Over, p.X, p.Y, 0, "Test", p.ID)
	p.Riding = h
	w.tilt = &tiltState{phase: 1, down: -1, horse: [2]*Actor{h, nil}}
	b.Map, b.X, b.Y = p.Map, p.X+20, p.Y
	hp := b.HP
	p.Inv.Add(ITiltLance, 1)
	p.P.Weapon = ITiltLance
	p.Cb.Hit = map[*Actor]bool{}
	w.meleeSweep(p, w.weaponOf(p), false)
	if b.HP != hp {
		t.Fatal("a lance at the lists struck like a weapon")
	}
}
