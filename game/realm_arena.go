package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Arenas across the realm. Every kingdom keeps its own customs about
// fighting for sport: some hold friendly village bouts, some knightly
// tourneys, a cruel few keep fighting pits, and some forbid it outright.
// Towns and cities have real grounds of their own (a sparring ground, a
// wooden ring, a tourney field, a pit below a market hall), and a rich,
// settled kingdom may spend years and a good part of its treasury raising
// a great stone colosseum in its capital, and stop when the money runs out
// or a war comes. Tournaments are held at them, and the travelling fighters
// who come to Thistledown fight in them between visits, so their names
// grow. Very rarely, a cruel regime forces captives from a war into its
// pits; word of it reaches the valley, and so does how it ended: a ransom,
// a rescue by one of the realm's companies, or a new ruler who ends it.
// None of this is ever shown, only told, as news.

// Arena customs.
const (
	ArenaFriendly  = "friendly"
	ArenaKnightly  = "knightly"
	ArenaCruel     = "gladiatorial"
	ArenaForbidden = "forbidden"
)

// ArenaCaptivity: captives made to fight, and how it ends.
type ArenaCaptivity struct {
	Kingdom, Where, Who, Taken string
	Start                      int
	State                      int // 0 held, 1 freed
	How                        string
	Admin                      bool `json:",omitempty"` // a controlled test through SIN
}

// arenaCustom: what a kingdom's people think of fighting for sport.
func arenaCustom(k *Kingdom, home bool) string {
	h := hash01("arena:" + k.Name)
	switch {
	case home:
		if h < 0.5 {
			return ArenaFriendly
		}
		return ArenaKnightly
	case k.Gov == "theocracy":
		if h < 0.6 {
			return ArenaForbidden
		}
		return ArenaFriendly
	case k.Gov == "clanholds":
		if h < 0.35 {
			return ArenaCruel
		}
		return ArenaFriendly
	case k.Gov == "league":
		if h < 0.5 {
			return ArenaFriendly
		}
		return ArenaKnightly
	}
	if h < 0.12 {
		return ArenaCruel
	}
	if h < 0.75 {
		return ArenaKnightly
	}
	return ArenaFriendly
}

// arenaFor: the ground a settlement has, by its size and its kingdom's
// customs.
func arenaFor(s *Settlement, custom string) string {
	if custom == ArenaForbidden {
		return ""
	}
	switch s.Kind {
	case "hamlet":
		return ""
	case "village":
		if custom == ArenaCruel {
			return ""
		}
		return "sparring ground"
	case "town":
		switch custom {
		case ArenaKnightly:
			return "tourney field"
		case ArenaCruel:
			return "fighting pit beneath the market hall"
		}
		return "wooden fighting ring"
	}
	switch custom {
	case ArenaKnightly:
		return "royal tourney ground"
	case ArenaCruel:
		return "fighting pit"
	}
	return "small arena"
}

// arenasSet: every kingdom gets its custom and every town its ground (old
// saves too).
func (w *World) arenasSet() {
	r := w.Realm
	if r == nil || r.ArenasSet {
		return
	}
	r.ArenasSet = true
	home := r.Home()
	cruel := 0
	for _, k := range r.Kingdoms {
		k.Arena = arenaCustom(k, home != nil && home.Kingdom == k.Name)
		if k.Arena == ArenaCruel {
			cruel++
			if cruel > 1 {
				k.Arena = ArenaKnightly // a cruel custom is rare: one kingdom at most
			}
		}
	}
	for _, s := range r.Settlements {
		if k := r.K(s.Kingdom); k != nil && !s.Home {
			s.Arena = arenaFor(s, k.Arena)
		}
	}
}

// arenaDay: colosseums rise (or don't), tournaments are held, and the
// rare dark story runs its course.
func (w *World) arenaDay(day int, rng *e.Rand) {
	r := w.Realm
	w.arenasSet()
	for _, k := range r.Kingdoms {
		if k.Fallen || k.Arena == ArenaForbidden || k.Arena == ArenaFriendly {
			continue
		}
		c := r.S(k.Capital)
		if c == nil || c.Abandoned || c.Arena == "colosseum" {
			continue
		}
		war := r.InWar(k.Name) != nil
		switch {
		case c.ArenaWork == 0 && !war && k.Wealth > 60 && k.Stability > 50 && rng.Chance(0.003):
			c.ArenaWork = 0.001
			c.ArenaBegun = day
			w.realmNews(day, c, 0.4, HGeneral, fmt.Sprintf("%s has begun raising a great stone colosseum at %s. Masons are coming from every corner of the kingdom; they say it will take years.", k.Ruler, c.Name))
		case c.ArenaWork > 0 && (war || k.Wealth < 30):
			if !c.ArenaPaused {
				c.ArenaPaused = true
				why := "the treasury is empty"
				if war {
					why = "the masons have been called to the war"
				}
				w.realmNews(day, c, 0.25, HGeneral, fmt.Sprintf("Work on the colosseum at %s has stopped: %s. It stands half-built.", c.Name, why))
			}
		case c.ArenaWork > 0:
			if c.ArenaPaused {
				c.ArenaPaused = false
				w.realmNews(day, c, 0.2, HGeneral, fmt.Sprintf("The masons are back at work on the colosseum at %s.", c.Name))
			}
			// three to five years of labour, paid for out of the kingdom's wealth
			c.ArenaWork += 1 / (float64(DaysPerYear) * (3 + 2*hash01("col:"+c.Name)))
			k.Wealth = e_clamp(k.Wealth-0.04, 0, 100)
			if c.ArenaWork >= 1 {
				c.ArenaWork = 0
				c.Arena = "colosseum"
				years := (day - c.ArenaBegun) / DaysPerYear
				w.realmNews(day, c, 0.55, HGeneral, fmt.Sprintf("The great colosseum at %s is finished, after %d years: seats for thousands, a royal box, gates for the fighters, and stalls all round. %s will open it with a grand tourney.", c.Name, max(1, years), k.Ruler))
			}
		}
	}
	// a tournament somewhere, now and then; travelling fighters go to them
	if rng.Chance(0.04) {
		w.tourneyAbroad(day, rng)
	}
	w.arenaCaptives(day, rng)
}

// tourneyAbroad: a competition at some town's ground, and who won it.
func (w *World) tourneyAbroad(day int, rng *e.Rand) {
	r := w.Realm
	var hosts []*Settlement
	for _, s := range r.Settlements {
		if s.Arena != "" && !s.Home && !s.Abandoned && s.Kind != "village" && s.Plague == 0 {
			hosts = append(hosts, s)
		}
	}
	if len(hosts) == 0 {
		return
	}
	s := hosts[rng.Intn(len(hosts))]
	k := r.K(s.Kingdom)
	if k == nil || r.InWar(k.Name) != nil && rng.Chance(0.7) {
		return
	}
	kind := "sword tournament"
	switch k.Arena {
	case ArenaKnightly:
		kind = pickR(rng, []string{"tourney", "joust", "sword tournament", "archery contest"})
	case ArenaCruel:
		kind = "pit fights"
	case ArenaFriendly:
		kind = pickR(rng, []string{"wrestling", "sword tournament", "archery contest", "staff-fighting contest"})
	}
	// who won: a travelling fighter who's away from the valley, a famous
	// company's champion, or a local name
	winner := ""
	var fighter *Actor
	for _, id := range w.Fighters {
		a := w.actorByID(id)
		if a == nil || a.NPC == nil || a.NPC.Dead || a.NPC.Away == "" || a.NPC.Retired != "" {
			continue
		}
		if rng.Chance(0.25 + float64(a.Valor)/800) {
			fighter = a
			break
		}
	}
	switch {
	case fighter != nil:
		winner = fighter.Name
		fighter.NPC.Fame += 2
		fighter.NPC.Wins++
		if rng.Chance(0.3) {
			fighter.Valor += 4 // seasoned by it
		}
	case len(r.Parties) > 0 && rng.Chance(0.4):
		p := r.Parties[rng.Intn(len(r.Parties))]
		if !p.Gone && len(p.Members) > 0 {
			winner = p.Members[0] + " of " + p.Name
			p.Fame += 1
		}
	}
	if winner == "" {
		winner = givenNames[rng.Intn(len(givenNames))] + " " + surnames[rng.Intn(len(surnames))] + " of " + s.Name
	}
	where := s.Arena
	if s.Arena == "colosseum" {
		where = "the great colosseum"
	}
	sal := 0.15
	if fighter != nil || s.Arena == "colosseum" {
		sal = 0.35
	}
	w.realmNews(day, s, sal, HGeneral, fmt.Sprintf("At the %s in %s's %s, %s won the purse.", kind, s.Name, strings.TrimPrefix(where, "the "), winner))
}

// arenaCaptives: exceedingly rare. A cruel regime at war forces captives
// into its pits; it ends in a ransom, a rescue, or a change of ruler.
func (w *World) arenaCaptives(day int, rng *e.Rand) {
	r := w.Realm
	for _, c := range r.Captives {
		if c.State != 0 {
			continue
		}
		k := r.K(c.Kingdom)
		switch {
		case k == nil || k.Fallen || k.Arena != ArenaCruel:
			c.State, c.How = 1, "the custom was ended"
			w.realmNews(day, r.S(c.Where), 0.45, HGeneral, fmt.Sprintf("The captives held for the pits at %s have been set free: %s no longer keeps the custom.", c.Where, c.Kingdom))
		case day-c.Start > 6 && rng.Chance(0.04):
			c.State, c.How = 1, "ransomed"
			w.realmNews(day, r.S(c.Where), 0.4, HGeneral, fmt.Sprintf("Envoys have ransomed the %s held at %s. They are on the road home.", c.Who, c.Where))
		case day-c.Start > 3 && len(r.Parties) > 0 && rng.Chance(0.03):
			p := r.Parties[rng.Intn(len(r.Parties))]
			if p.Gone {
				continue
			}
			p.Fame += 3
			c.State, c.How = 1, "rescued by "+p.Name
			w.realmNews(day, r.S(c.Where), 0.5, HGeneral, fmt.Sprintf("%s broke into the holding cells at %s by night and brought out the %s. %s is said to be furious.", p.Name, c.Where, c.Who, k.Ruler))
		}
	}
	// a new one, almost never
	for _, wr := range r.Wars {
		if wr.End != 0 || wr.Battles < 2 || !rng.Chance(0.0015) {
			continue
		}
		for _, name := range []string{wr.A, wr.B} {
			k := r.K(name)
			if k == nil || k.Arena != ArenaCruel {
				continue
			}
			s := r.S(k.Capital)
			if s == nil || s.Arena == "" {
				continue
			}
			foe := wr.B
			if foe == name {
				foe = wr.A
			}
			c := &ArenaCaptivity{Kingdom: name, Where: s.Name, Who: "soldiers of " + foe + " taken in the war", Taken: foe, Start: day}
			r.Captives = append(r.Captives, c)
			w.realmNews(day, s, 0.45, HWar, fmt.Sprintf("%s has sent %s to fight in the pits at %s. %s's envoys are demanding their release.", k.Ruler, c.Who, s.Name, foe))
			return
		}
	}
}

// arenaLine: what's known of a place's ground, for the realm map.
func arenaLine(s *Settlement, k *Kingdom) string {
	switch {
	case s.Home:
		return "the Warden Post yard: the Bouts and the wrestling"
	case k != nil && k.Arena == ArenaForbidden:
		return "fighting for sport is forbidden here"
	case s.Arena == "colosseum":
		return "a great stone colosseum"
	case s.ArenaWork > 0 && s.ArenaPaused:
		return fmt.Sprintf("a colosseum, half-built (%d%%), work stopped", int(s.ArenaWork*100))
	case s.ArenaWork > 0:
		return fmt.Sprintf("a colosseum going up (%d%%)", int(s.ArenaWork*100))
	case s.Arena != "":
		return "a " + s.Arena
	}
	return ""
}
