package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Guild-held competitions (LIFE §52): some years one of the realm's guilds
// takes a valley contest in its own hands. The masons' brotherhood or a
// merchant company holds the Craft Fair; the adventurers' guild the Bouts,
// the Mêlée, the Archery or the Tilt; a mages' society the Weaving Duel.
// The guild sends a factor from its seat, who comes up the road the day
// before, puts up the guild's purse, runs the day and goes home after; and
// to the champion the guild offers a place: write to them by the caravan
// within the year and you're admitted without their usual bar and without
// the first season's dues. A villager who wins it is offered the same,
// and the valley hears of it.

// guildHoldChance: how many years in ten a guild takes a contest it would.
var guildHoldChance = 0.4

// guildKindsFor: which kinds of guild would hold a contest.
var guildKindsFor = map[string][]string{
	"craftfair": {"masons", "merchants"},
	"bouts":     {"adventurers"},
	"melee":     {"adventurers"},
	"archery":   {"adventurers"},
	"tilt":      {"adventurers"},
	"duel":      {"mages"},
}

// guildHolding: the guild that takes this year's contest, if one does:
// one the valley has heard of, of the right kind, some years.
func (w *World) guildHolding(d *tourneyDef, year int) *Guild {
	kinds := guildKindsFor[d.Key]
	if len(kinds) == 0 || w.Realm == nil {
		return nil
	}
	var cands []*Guild
	for _, g := range w.KnownGuilds() {
		for _, k := range kinds {
			if g.Kind == k && !g.Gone {
				cands = append(cands, g)
			}
		}
	}
	if len(cands) == 0 || hash01(fmt.Sprintf("guildholds%d:%s", year, d.Key)) >= guildHoldChance {
		return nil
	}
	return cands[int(hash01(fmt.Sprintf("guildpick%d:%s", year, d.Key))*float64(len(cands)))%len(cands)]
}

// guildFactor: the guild's factor, sent to hold it: a real person from the
// guild's seat, on the road until the day before.
func (w *World) guildFactor(t *Tourney, g *Guild) *Actor {
	// the guild sends the same factor as before, while they live
	for _, a := range w.Actors {
		n := a.NPC
		if n != nil && !n.Dead && n.Title == "Factor" && strings.HasPrefix(n.Bio, "A factor of "+g.Name+" ") && n.Away != "" && w.AgeOf(a) < 70 {
			n.Bio = fmt.Sprintf("A factor of %s from %s who has come to hold %s for the guild.", g.Name, g.Seat, t.def().Name)
			return a
		}
	}
	r := e.NewRand(w.Seed ^ uint64(t.Day*1301+len(g.Name)))
	race := Human
	skins := RaceSkins(race)
	l := Look{Race: race, Build: 1 + r.Intn(2), Height: 1 + r.Intn(2), Skin: skins[r.Intn(len(skins))], Hair: r.Intn(int(NumHair)),
		HairC: HairColors[r.Intn(len(HairColors))], Eye: EyeColors[r.Intn(len(EyeColors))], Top: []int{TopVest, TopTunic, TopJerkin}[r.Intn(3)],
		C1: ClothColors[r.Intn(len(ClothColors))], C2: ClothColors[r.Intn(len(ClothColors))], Pants: 0x3a3028, Boots: 0x2a2020}
	sur := surnames[r.Intn(len(surnames))]
	name := w.freeName(func() string { return givenNames[r.Intn(len(givenNames))] + " " + sur })
	age := 34 + r.Intn(20)
	main := w.Rng
	w.Rng = r
	a := w.SpawnPerson(PersonSpec{Name: name, Look: l, Role: RoleTraveller, Born: w.dayIndex() - age*DaysPerYear, Surname: sur, Map: w.Over, X: 0, Y: 0})
	w.Rng = main
	n := a.NPC
	n.Title = "Factor"
	n.Sched = []Block{{0, 24, ActLeisure}}
	n.Bio = fmt.Sprintf("A factor of %s from %s who has come to hold %s for the guild.", g.Name, g.Seat, t.def().Name)
	n.Away = g.Seat
	a.Removed = true
	a.Coins = 10 + r.Intn(20)
	for _, b := range w.Actors {
		if b.NPC != nil && b != a {
			delete(n.Rel, b.ID)
			delete(b.NPC.Rel, a.ID)
		}
	}
	return a
}

// guildAnnounce: at the announcement, the guild takes it, if it will.
// Returns the organiser to use (the factor), or nil to leave it as it was.
func (w *World) guildAnnounce(t *Tourney, d *tourneyDef) *Actor {
	g := w.guildHolding(d, t.Year)
	if g == nil {
		return nil
	}
	f := w.guildFactor(t, g)
	t.Guild = g.Name
	t.Visitors = append(t.Visitors, f.ID)
	t.Gold = min(d.MaxGold+15, 10+g.Members/3) // from the guild's chest
	if w.dayIndex() >= t.Day-1 {
		w.fighterArrives(f)
	}
	return f
}

// guildOffer: the guild's place for the champion.
func (w *World) guildOffer(t *Tourney, c *Actor) {
	g := w.guildNamed(t.Guild)
	if g == nil || g.Gone || c == nil {
		return
	}
	org := w.tOrg(t)
	if c == w.Player {
		pd := c.P
		pd.GuildOffer, pd.GuildOfferDay = g.Name, w.dayIndex()
		w.sendLetter(Mail{From: firstNameOr(org, g.Name), Sign: g.Name, Subject: "A place with us", Day: w.dayIndex() + 1,
			Body: fmt.Sprintf("You won %s, which we held, and won it well. %s would have you: write to us at %s by the caravan within the year, and you're admitted without the usual questions and without the first season's dues.", t.def().Name, capFirst(g.Name), g.Seat)})
		return
	}
	if c.NPC != nil {
		c.NPC.Bright, c.NPC.BrightWhy = 0.8, fmt.Sprintf("%s offered me a place after %s!", g.Name, t.def().What)
		w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s won %s, held that year by %s of %s, and was offered a place in the guild.", c.Name, t.def().Name, g.Name, g.Seat), c.ID)
	}
}

// guildOfferStands: the guild's offer to you, still open.
func (w *World) guildOfferStands(name string) bool {
	pd := w.Player.P
	return pd.GuildOffer != "" && strings.EqualFold(pd.GuildOffer, name) && w.dayIndex()-pd.GuildOfferDay <= DaysPerYear
}

// guildNotice: the line on the notice for a guild-held contest.
func (t *Tourney) guildLine() string {
	if t.Guild == "" {
		return ""
	}
	return fmt.Sprintf(" Held this year by %s, who offer the champion a place.", t.Guild)
}
