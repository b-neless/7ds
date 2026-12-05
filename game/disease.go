package game

import (
	"fmt"
	"math"
)

// Illness in the village. Colds come with the cold seasons; fevers come up
// the road when a nearby town has the sickness (usually with the caravan).
// Illness spreads inside households and workplaces and through close
// contact. The sick take to their beds; Elsie and Brother Aldo look in on
// the people they know are ill; a potion or herbs given by anyone helps.
// Fever can kill the very young and the old. The player can catch it too.

type Illness struct {
	Kind    int     // 0 cold, 1 fever, 2 wasting fever
	Days    float64 // days until it runs its course
	Sev     float64 // 0..1
	Treated bool
	From    string // where it came from, as people tell it
}

var IllnessNames = []string{"a cold", "a fever", "the wasting fever", "the flux"}

func (s *Illness) Name() string { return IllnessNames[s.Kind] }

// bedridden reports whether this illness keeps someone in bed.
func (s *Illness) bedridden() bool { return s != nil && (s.Kind > 0 && s.Sev > 0.3) }

func (w *World) Sicken(a *Actor, kind int, from string) bool {
	if a.NPC != nil {
		n := a.NPC
		if n.Dead || n.Sick != nil || (n.ImmuneUntil > w.dayIndex() && kind != 3) {
			return false
		}
		n.Sick = w.newIllness(kind, from)
		ev := w.NewEvent(EvSick, a, nil, w.placeName(a.X, a.Y), 0.35+0.2*float64(kind), false)
		ev.Text = n.Sick.Name()
		n.Knows[ev.ID] = true
		for _, o := range w.Actors {
			if o.NPC != nil && o != a && (o.NPC.Home == n.Home || o.NPC.Spouse == a.ID || o.NPC.Role == RoleHerbalist) {
				o.NPC.Knows[ev.ID] = true
			}
		}
		return true
	}
	if a.P != nil {
		p := a.P
		if p.Sick != nil || (p.ImmuneUntil > w.dayIndex() && kind != 3) {
			return false
		}
		p.Sick = w.newIllness(kind, from)
		w.Toast("You've come down with "+p.Sick.Name()+".", 0xffc080)
		return true
	}
	return false
}

func (w *World) newIllness(kind int, from string) *Illness {
	s := &Illness{Kind: kind, From: from}
	switch kind {
	case 0:
		s.Days, s.Sev = 3+w.Rng.FRange(0, 3), w.Rng.FRange(0.15, 0.35)
	case 1:
		s.Days, s.Sev = 4+w.Rng.FRange(0, 4), w.Rng.FRange(0.35, 0.6)
	case 3: // the flux: bad water
		s.Days, s.Sev = 2+w.Rng.FRange(0, 2), w.Rng.FRange(0.3, 0.5)
	default:
		s.Days, s.Sev = 8+w.Rng.FRange(0, 7), w.Rng.FRange(0.55, 0.85)
	}
	return s
}

// Cure ends an illness (medicine, magic or SIN).
func (w *World) Cure(a *Actor) {
	if a.NPC != nil && a.NPC.Sick != nil {
		a.NPC.Sick = nil
		a.NPC.ImmuneUntil = w.dayIndex() + 60
	}
	if a.P != nil && a.P.Sick != nil {
		a.P.Sick = nil
		a.P.ImmuneUntil = w.dayIndex() + 60
	}
}

// Treat is medicine: it eases and shortens an illness.
func (w *World) Treat(a *Actor, strength float64) {
	var s *Illness
	if a.NPC != nil {
		s = a.NPC.Sick
	} else if a.P != nil {
		s = a.P.Sick
	}
	if s == nil {
		return
	}
	s.Treated = true
	s.Sev = math.Max(0, s.Sev-strength)
	s.Days = math.Max(0, s.Days-strength*4)
	if s.Kind == 0 && strength >= 0.3 {
		w.Cure(a)
	}
}

// nearPlague: the nearest town with the sickness, and how far (in days).
func (w *World) nearPlague() (*Settlement, int) {
	r := w.Realm
	if r == nil {
		return nil, 99
	}
	var best *Settlement
	bd := 99
	for _, s := range r.Settlements {
		if s.Plague > 0 && !s.Abandoned && !s.Home {
			if d := r.travelDays(s); d < bd {
				bd, best = d, s
			}
		}
	}
	return best, bd
}

// diseaseDay runs once a day: new cases, spread, recovery and death.
func (w *World) diseaseDay() {
	today := w.dayIndex()
	var people []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a != w.Caravan {
			people = append(people, a)
		}
	}
	if len(people) == 0 {
		return
	}
	// colds in the cold half of the year
	if s := w.Season(); s == 2 || s == 3 {
		for _, a := range people {
			if w.Rng.Chance(0.006) {
				w.Sicken(a, 0, "the cold weather")
			}
		}
	}
	// fever up the road from a sick town
	if town, d := w.nearPlague(); town != nil && d <= 3 {
		p := 0.012
		caravan := w.Caravan != nil || w.CaravanDay >= today-1
		if caravan {
			p = 0.25 // it came with the caravan
		}
		if w.Rng.Chance(p) {
			a := people[w.Rng.Intn(len(people))]
			if ow := w.ByName["Oswin Pell"]; ow != nil && caravan && !ow.NPC.Dead {
				a = ow // he handles the caravan's goods
			}
			if w.Sicken(a, 2, town.Name) {
				w.ChronicleKind(HDisaster, 2, fmt.Sprintf("%s fell ill with the wasting fever, brought up the road from %s.", a.Name, town.Name), a.ID)
			}
		}
	}
	// spread
	var newCases []*Actor
	for _, a := range people {
		s := a.NPC.Sick
		if s == nil {
			continue
		}
		inf := []float64{0.22, 0.14, 0.2, 0.04}[s.Kind]
		for _, b := range people {
			if b == a || b.NPC.Sick != nil {
				continue
			}
			p := 0.0
			switch {
			case b.NPC.Home != nil && b.NPC.Home == a.NPC.Home:
				p = inf
			case b.NPC.Work != nil && b.NPC.Work == a.NPC.Work && !s.bedridden():
				p = inf * 0.5
			case b.NPC.Role == RoleHerbalist || b.NPC.Role == RolePriest:
				p = inf * 0.15 // they nurse the sick
			default:
				p = inf * 0.03
			}
			if w.Rng.Chance(p) {
				newCases = append(newCases, b)
			}
		}
	}
	for _, b := range newCases {
		w.Sicken(b, w.sourceKind(b), "a neighbour")
	}
	// the healers make their rounds
	healers := 0
	for _, a := range people {
		if (a.NPC.Role == RoleHerbalist || a.NPC.Role == RolePriest) && !a.NPC.Sick.bedridden() {
			healers += 3
		}
	}
	for _, a := range people {
		s := a.NPC.Sick
		if s == nil || healers == 0 {
			continue
		}
		healers--
		s.Treated = true
		s.Sev = math.Max(0, s.Sev-0.08)
		for _, h := range people {
			if h.NPC.Role == RoleHerbalist || h.NPC.Role == RolePriest {
				a.NPC.R(h.ID).Aff += 0.5
			}
		}
	}
	// course of the illness
	sickNow := 0
	for _, a := range people {
		n := a.NPC
		s := n.Sick
		if s == nil {
			continue
		}
		sickNow++
		s.Days--
		if s.Treated {
			s.Days -= 0.5
		}
		if !s.Treated && s.Kind > 0 && w.Rng.Chance(0.4) {
			s.Sev = math.Min(1, s.Sev+0.06)
		} else {
			s.Sev = math.Max(0, s.Sev-0.03)
		}
		n.Needs[NEnergy] = math.Min(n.Needs[NEnergy], 70)
		if s.Kind > 0 && !n.Immortal {
			age := w.AgeOf(a)
			frail := 0.3
			if age < 8 {
				frail = 1.2
			} else if age > 60 {
				frail = 1 + (age-60)/15
			}
			risk := math.Max(0, s.Sev-0.55) * frail * 0.07
			if s.Kind == 2 {
				risk *= 1.6
			}
			if w.Rng.Chance(risk) {
				w.KillActor(a, "of "+s.Name(), nil)
				w.addGrave(a)
				continue
			}
		}
		if s.Days <= 0 || s.Sev <= 0 {
			n.Sick = nil
			n.ImmuneUntil = today + 60
			n.Emo.Happy = math.Min(1, n.Emo.Happy+0.3)
		}
	}
	if sickNow >= 4 && w.Day()%5 == 0 {
		w.ChronicleKind(HDisaster, 2, fmt.Sprintf("Sickness in Thistledown: %d people are ill.", sickNow))
	}
	// the player
	if p := w.Player; p != nil && p.P != nil {
		pd := p.P
		if pd.Sick == nil && pd.Exposure > 0 && pd.ImmuneUntil <= today && w.Survival > 0 {
			if w.Rng.Chance(math.Min(0.6, pd.Exposure*0.15)) {
				w.Sicken(p, pd.ExposureKind, "someone you were near")
			}
		}
		pd.Exposure = 0
		if s := pd.Sick; s != nil {
			s.Days--
			if s.Treated {
				s.Days -= 0.5
			}
			if s.Days <= 0 {
				pd.Sick = nil
				if s.Kind != 3 { // the flux leaves no immunity: drink bad water and you'll have it again
					pd.ImmuneUntil = today + 60
				}
				w.Toast("You feel well again.", 0xa0ffa0)
			}
		}
	}
}

func (w *World) sourceKind(b *Actor) int {
	// catch what the household has, else a fever
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Sick != nil && a.NPC.Home == b.NPC.Home {
			return a.NPC.Sick.Kind
		}
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Sick != nil {
			return a.NPC.Sick.Kind
		}
	}
	return 0
}

// playerExposure is called often: time near a sick person builds exposure.
func (w *World) playerExposure(dt float64) {
	p := w.Player
	if p == nil || p.P == nil || p.P.Sick != nil {
		return
	}
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Sick == nil || a.Map != p.Map || a.Removed {
			continue
		}
		if dist(a.X, a.Y, p.X, p.Y) < 2.2*TS {
			p.P.Exposure += dt / 60 // a minute of close contact ~ 1
			if a.NPC.Sick.Kind > p.P.ExposureKind && a.NPC.Sick.Kind != 3 {
				p.P.ExposureKind = a.NPC.Sick.Kind
			}
		}
	}
}

// sickEffects slows a sick player and drains their energy.
func (p *PlayerData) SickSpeed() float64 {
	if p.Sick == nil {
		return 1
	}
	return 1 - p.Sick.Sev*0.25
}

// coughs: the sick are audible.
func (w *World) sickAmbient(a *Actor) {
	n := a.NPC
	if n == nil || n.Sick == nil || a.BubbleT > 0 || !w.Rng.Chance(0.004) {
		return
	}
	if n.Sick.Kind == 0 {
		a.Say(pickStr(w, "*sniff*", "Achoo!", "*cough cough*"), 1.5)
	} else {
		a.Say(pickStr(w, "*cough*", "Ugh... my head...", "*shivers*"), 1.8)
	}
}
