package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Expedition members' lives after (LIFE §109), beyond coming home,
// settling, keeping a camp or joining a company: some marry someone they
// met in a town on the way (and either settle there with them or bring
// them home to the valley, where they live as anyone does), and some take
// up the trade they practised on the road in a town that wanted it (the
// cartographer, the physician, the merchant). You can meet those who
// stayed in their towns.

// tradeAbroad: what a role on the road becomes as a trade in a town.
var tradeAbroad = map[string]string{
	"cartographer": "map-maker", "researcher": "scribe", "physician": "physician", "cook": "cook at an inn",
	"merchant": "merchant", "guide": "guide", "interpreter": "interpreter", "animal handler": "horse-trader",
	"warrior": "watchman", "adventurer": "sell-sword", "labourer": "builder",
}

// spouseAbroad: someone from that town, a real person from now on.
func (w *World) spouseAbroad(a *Actor, s *Settlement, home *Building, seed string) *Actor {
	r := e.NewRand(uint64(hash01(seed)*1e15) + 1)
	race := raceOf(a)
	skins := RaceSkins(race)
	l := Look{Race: race, Build: r.Intn(4), Height: r.Intn(3), Skin: skins[r.Intn(len(skins))], Hair: r.Intn(int(NumHair)),
		HairC: HairColors[r.Intn(len(HairColors))], Eye: EyeColors[r.Intn(len(EyeColors))], Top: []int{TopTunic, TopVest, TopDress, TopJerkin}[r.Intn(4)],
		C1: ClothColors[r.Intn(len(ClothColors))], C2: ClothColors[r.Intn(len(ClothColors))], Pants: 0x4a3a2e, Boots: 0x2e2220}
	sur := surnames[r.Intn(len(surnames))]
	name := w.freeName(func() string { return givenNames[r.Intn(len(givenNames))] + " " + sur })
	age := max(18, int(w.AgeOf(a))+r.Intn(7)-3)
	role := RoleTraveller
	if home != nil {
		role = []Role{RoleFarmer, RoleFisher, RoleWoodcutter}[r.Intn(3)]
	}
	main := w.Rng
	w.Rng = r                       // their own dice; the world's go on as they were
	x, y := tileCenter(OverW-2, 45) // up the east road
	if home != nil && len(home.Doors) > 0 {
		dx, dy := home.DoorTile(0)
		x, y = float64(dx)*TS+TS/2, float64(dy+1)*TS+TS/2
	}
	sp := w.SpawnPerson(PersonSpec{Name: name, Look: l, Role: role, Home: home, Born: w.dayIndex() - age*DaysPerYear, Surname: sur, Map: w.Over, X: x, Y: y})
	w.Rng = main
	sp.NPC.Bio = fmt.Sprintf("Born in %s, who met %s on the road.", s.Name, firstName(a.Name))
	return sp
}

// lifeAfterAbroad: the two new fates, for a member who came to love a
// town. Returns true if one applied.
func (w *World) lifeAfterAbroad(x *Expedition, m *ExpMember, a *Actor, loved *Settlement, h float64) bool {
	if a == nil || a.NPC == nil || loved == nil {
		return false
	}
	n := a.NPC
	switch {
	case h < 0.31 && n.Spouse == 0 && !isChild(a) && w.AgeOf(a) >= 18:
		home := n.Home
		bring := home != nil && hash01(fmt.Sprintf("bring:%d:%s", x.ID, m.Name)) < 0.5
		if !bring {
			home = nil
		}
		sp := w.spouseAbroad(a, loved, home, fmt.Sprintf("sp:%d:%s", x.ID, m.Name))
		if !bring {
			sp.NPC.Away, sp.Removed = loved.Name, true
		}
		wedAbroad(w, a, sp)
		if bring {
			m.Fate = fmt.Sprintf("married %s of %s and brought them home", sp.Name, loved.Name)
			w.PostNotice(fmt.Sprintf("Day %d: %s came home from %s married, with %s of %s.", w.Day(), a.Name, x.Name, sp.Name, loved.Name))
		} else {
			m.Stays, m.Fate = loved.Name, fmt.Sprintf("married %s and settled in %s", sp.Name, loved.Name)
			w.Travellers = append(w.Travellers, sp.ID)
		}
		w.ChronicleKind(HMarriage, 2, fmt.Sprintf("%s, of %s, married %s of %s.", a.Name, x.Name, sp.Name, loved.Name), a.ID, sp.ID)
		return true
	case h < 0.36:
		trade := tradeAbroad[m.Role]
		if trade == "" {
			trade = "builder"
		}
		m.Stays, m.Fate = loved.Name, "took up the trade of "+trade+" in "+loved.Name
		n.Title = capFirst(trade) + " in " + loved.Name
		w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s stayed in %s after %s and became its %s.", a.Name, loved.Name, x.Name, trade), a.ID)
		return true
	}
	return false
}

// metAbroadLine: what someone who stayed says when you call on them.
func (w *World) metAbroadLine(a *Actor) string {
	n := a.NPC
	if n.Spouse != 0 {
		if sp := w.actorByID(n.Spouse); sp != nil && sp.NPC != nil && sp.NPC.Away == n.Away {
			return fmt.Sprintf("%s introduces you to %s. \"This is why I never came home.\"", firstName(a.Name), sp.Name)
		}
	}
	if strings.Contains(n.Title, " in ") {
		return fmt.Sprintf("%s is busy at their new trade (%s), but stops for you.", firstName(a.Name), strings.ToLower(n.Title))
	}
	return ""
}

// wedAbroad: married on the road (not at the chapel: no wedding here).
func wedAbroad(w *World, a, b *Actor) {
	a.NPC.Spouse, b.NPC.Spouse = b.ID, a.ID
	a.NPC.Courting, b.NPC.Courting = 0, 0
	for _, p := range [][2]*Actor{{a, b}, {b, a}} {
		r := p[0].NPC.R(p[1].ID)
		r.Romance, r.Family, r.Kin, r.Tag = 4, true, "spouse", "spouse"
		r.Aff, r.Fam = 90, 100
		p[0].NPC.Remember(w, MemMarried, p[1].ID, 1, "married "+firstName(p[1].Name)+" on the road")
	}
}
