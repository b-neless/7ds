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
func (s *Illness) bedridden() bool { return s != nil && illDef(s.Kind).Bed && s.Sev > 0.3 }

func (w *World) Sicken(a *Actor, kind int, from string) bool {
	if a.NPC != nil {
		n := a.NPC
		if n.Dead || n.Sick != nil || (n.ImmuneUntil > w.dayIndex() && kind != 3 && kind != IllMarsh && illDef(kind).Spread > 0) {
			return false
		}
		n.Sick = w.newIllness(kind, from)
		if kind == 3 {
			w.FluxCases = append(w.FluxCases, w.dayIndex()) // the elder keeps count (medicine.go)
		}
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
		if p.Sick != nil || (p.ImmuneUntil > w.dayIndex() && kind != 3 && kind != IllMarsh && illDef(kind).Spread > 0) {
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
	d := illDef(kind)
	if kind < 4 { // the old kinds draw from the shared stream, as they always have
		s.Days, s.Sev = w.Rng.FRange(d.Days[0], d.Days[1]), w.Rng.FRange(d.Sev[0], d.Sev[1])
		return s
	}
	h := hash01(fmt.Sprintf("ill:%d:%d:%s", kind, w.dayIndex(), from))
	s.Days, s.Sev = d.Days[0]+h*(d.Days[1]-d.Days[0]), d.Sev[0]+h*(d.Sev[1]-d.Sev[0])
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
	byPlace := map[string][]*Actor{}
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a != w.Caravan {
			if r := a.NPC.Region; r != "" {
				byPlace[r] = append(byPlace[r], a) // a place out in the realm keeps its own sickness
				continue
			}
			people = append(people, a)
		}
	}
	if len(people) > 0 {
		w.diseaseAmong(people, nil, today)
	}
	for _, lp := range w.Live {
		if ps := byPlace[lp.Name]; len(ps) > 0 {
			w.diseaseAmong(ps, lp, today)
		}
	}
	w.playerDiseaseDay(today)
}

// diseaseAmong: a day of sickness among one community's people: the
// valley's (with its fevers off the road and its herbalist and priest), or
// a place out in the realm's (lp: its own physician, paid for).
func (w *World) diseaseAmong(people []*Actor, lp *LivePlace, today int) {
	// colds in the cold half of the year
	if s := w.Season(); s == 2 || s == 3 {
		for _, a := range people {
			cold := 0.006
			if w.hardWinter() {
				cold *= 1.8
			}
			if w.Rng.Chance(cold) {
				w.Sicken(a, 0, "the cold weather")
			}
		}
	}
	// fever up the road from a sick town
	if town, d := w.nearPlague(); lp == nil && town != nil && d <= 3 {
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
		inf := illDef(s.Kind).Spread
		if inf <= 0 {
			continue
		}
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
	// the healers make their rounds (out in the realm: the place's own
	// physician, by what it keeps, for a fee from the household's purse)
	healers := 0
	for _, a := range people {
		if (a.NPC.Role == RoleHerbalist || a.NPC.Role == RolePriest) && !a.NPC.Sick.bedridden() {
			healers += 3
		}
	}
	if lp != nil {
		healers = 2 + 2*lp.Facts.S.Care
	}
	for _, a := range people {
		s := a.NPC.Sick
		if s == nil || healers == 0 {
			continue
		}
		if lp != nil && !w.payPhysician(a, lp) {
			continue // no coin in the house for the physician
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
		def := illDef(s.Kind)
		if s.Kind >= 4 {
			// the newer troubles run by their own nature, without the shared dice
			switch {
			case def.Chronic:
				s.Days = math.Max(s.Days, 2) // eased, never gone
				if !s.Treated {
					s.Sev = math.Min(0.4, s.Sev+0.01)
				}
				s.Treated = false
			case def.Deadly > 0 && !s.Treated && hash01(fmt.Sprintf("worse:%d:%d", a.ID, today)) < 0.4:
				s.Sev = math.Min(1, s.Sev+0.06)
			default:
				s.Sev = math.Max(0, s.Sev-0.03)
			}
		} else if !s.Treated && s.Kind > 0 && w.Rng.Chance(0.4) {
			s.Sev = math.Min(1, s.Sev+0.06)
		} else {
			s.Sev = math.Max(0, s.Sev-0.03)
		}
		if s.Kind < 4 || def.Bed || s.Sev > 0.3 {
			n.Needs[NEnergy] = math.Min(n.Needs[NEnergy], 70)
		}
		if def.Deadly > 0 && !n.Immortal {
			age := w.AgeOf(a)
			frail := 0.3
			if age < 8 {
				frail = 1.2
			} else if age > 60 {
				frail = 1 + (age-60)/15
			}
			risk := math.Max(0, s.Sev-0.55) * frail * 0.07 * def.Deadly
			die := false
			if s.Kind < 4 {
				die = w.Rng.Chance(risk)
			} else {
				die = hash01(fmt.Sprintf("die:%d:%d", a.ID, today)) < risk
			}
			if die {
				w.KillActor(a, "of "+s.Name(), nil)
				w.addGrave(a)
				continue
			}
		}
		if (s.Days <= 0 || s.Sev <= 0) && !def.Chronic {
			n.Sick = nil
			if s.Kind == IllMarsh && n.MarshRelapse == 0 && hash01(fmt.Sprintf("relapse:%d:%d", a.ID, today)) < 0.5 {
				n.MarshRelapse = today + 20 + int(hash01(fmt.Sprintf("rl:%d", a.ID))*40)
			}
			if def.Spread > 0 {
				n.ImmuneUntil = today + 60
			}
			n.Emo.Happy = math.Min(1, n.Emo.Happy+0.3)
		}
	}
	if sickNow >= 4 && w.Day()%5 == 0 && lp == nil {
		w.ChronicleKind(HDisaster, 2, fmt.Sprintf("Sickness in Thistledown: %d people are ill.", sickNow))
	}
}

// playerDiseaseDay: your own sickness, a day on.
func (w *World) playerDiseaseDay(today int) {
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
			def := illDef(s.Kind)
			if def.Chronic {
				s.Days = math.Max(s.Days, 2)
				if !s.Treated {
					s.Sev = math.Min(0.4, s.Sev+0.01)
				}
				s.Treated = false
			} else if def.Deadly > 0 && !s.Treated && s.Kind >= 4 {
				s.Sev = math.Min(1, s.Sev+0.04) // a festering wound or marsh fever untreated gets worse
				if s.Sev >= 0.95 && p.HP > 1 {
					p.HP = math.Max(1, p.HP-p.MaxHP*0.1)
				}
			}
			if s.Days <= 0 && !def.Chronic {
				pd.Sick = nil
				if s.Kind != 3 && def.Spread > 0 { // the flux leaves no immunity: drink bad water and you'll have it again
					pd.ImmuneUntil = today + 60
				}
				if s.Kind == IllMarsh && pd.MarshRelapse == 0 && hash01(fmt.Sprintf("prelapse:%d", today)) < 0.5 {
					pd.MarshRelapse = today + 20 + int(hash01(fmt.Sprintf("prl:%d", today))*40)
				}
				w.Toast("You feel well again.", 0xa0ffa0)
			}
		}
	}
}

func (w *World) sourceKind(b *Actor) int {
	// catch what the household has, else a fever
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Sick != nil && a.NPC.Home == b.NPC.Home && illDef(a.NPC.Sick.Kind).Spread > 0 {
			return a.NPC.Sick.Kind
		}
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Sick != nil && illDef(a.NPC.Sick.Kind).Spread > 0 {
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

// payPhysician: a day's physic for someone of a live place, from their
// own purse or a grown-up of their household's (false if nobody can).
func (w *World) payPhysician(a *Actor, lp *LivePlace) bool {
	fee := 1 + lp.Facts.S.Care
	if a.Coins >= fee {
		a.Coins -= fee
		return true
	}
	for _, b := range w.Actors {
		if b.NPC != nil && b.NPC.Region == lp.Name && b.NPC.House == a.NPC.House && !b.NPC.Dead && b.Coins >= fee {
			b.Coins -= fee
			return true
		}
	}
	return false
}
