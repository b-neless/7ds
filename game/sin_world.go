package game

import (
	"fmt"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// World-facing helpers used by SIN: person profiles and life stories,
// lore that spreads into people's knowledge, and custom items.

// Profile summarises everything the simulation knows about a person.
func (w *World) Profile(a *Actor) string {
	n := a.NPC
	if n == nil {
		return a.Name + " (the player)"
	}
	var b strings.Builder
	status := "alive"
	switch {
	case n.Dead:
		status = "dead (" + n.DeathCause + ")"
	case n.Jailed:
		status = fmt.Sprintf("in the cells, %.1f days left", (n.JailUntil-w.Clock)/1440)
	case a.KO:
		status = "unconscious"
	case a.Restrained:
		status = "tied up"
	}
	fmt.Fprintf(&b, "%s  #%d · %s · %s · age %d · %s\n", a.Name, a.ID, RaceNames[raceOf(a)], n.Title, n.Age, status)
	place := w.placeName(a.X, a.Y)
	if bld := w.BuildingAt(a.Map, a.X, a.Y); bld != nil {
		place = bld.Name
	}
	act := "idle"
	if n.Act != nil {
		act = ActNames[n.Act.Kind]
	}
	fmt.Fprintf(&b, "Where: %s (%s) · doing: %s · HP %.0f/%.0f · %d gold\n", place, a.Map.Name, act, a.HP, a.MaxHP, a.Coins)
	home := "none"
	if n.Home != nil {
		home = n.Home.Name
	}
	fmt.Fprintf(&b, "Home: %s · Faction: %s · Bounty: %d · Fame: %.0f\n", home, firstNonEmpty(n.Faction, "villagers"), n.Bounty, n.Fame)
	t := n.Tr
	fmt.Fprintf(&b, "Personality: social %.1f, diligent %.1f, brave %.1f, temper %.1f, curious %.1f, pious %.1f, generous %.1f, cheer %.1f\n", t.Social, t.Diligent, t.Brave, t.Temper, t.Curious, t.Pious, t.Generous, t.Cheer)
	e := n.Emo
	fmt.Fprintf(&b, "Mood: happy %.1f, angry %.1f, afraid %.1f, sad %.1f · Ambition: %s\n", e.Happy, e.Anger, e.Fear, e.Sad, firstNonEmpty(n.Ambition, "none"))
	mg := "no innate magic"
	if n.Magic.Affinity >= 0 {
		mg = fmt.Sprintf("%s, potential %.2f", AffNames[n.Magic.Affinity], n.Magic.Potential)
	}
	if n.Magic.Rare != "" {
		mg += " · rare gift: " + n.Magic.Rare
	}
	fmt.Fprintf(&b, "Magic: %s\n", mg)
	fam := []string{}
	if n.Spouse != 0 {
		fam = append(fam, "spouse "+w.nameOf(n.Spouse))
	}
	for _, p := range n.Parents {
		if p != 0 {
			fam = append(fam, "parent "+w.nameOf(p))
		}
	}
	for _, c := range n.Children {
		fam = append(fam, "child "+w.nameOf(c))
	}
	if len(fam) > 0 {
		b.WriteString("Family: " + strings.Join(fam, ", ") + "\n")
	}
	type rel struct {
		id int
		r  *Rel
	}
	var rs []rel
	for id, r := range n.Rel {
		rs = append(rs, rel{id, r})
	}
	sort.Slice(rs, func(i, j int) bool { return abs(int(rs[i].r.Aff)) > abs(int(rs[j].r.Aff)) })
	var rl []string
	for i := 0; i < len(rs) && i < 5; i++ {
		tag := rs[i].r.Tag
		if tag == "" {
			tag = "knows"
		}
		rl = append(rl, fmt.Sprintf("%s (%s, %+.0f)", w.nameOf(rs[i].id), tag, rs[i].r.Aff))
	}
	b.WriteString("Feelings: " + strings.Join(rl, ", ") + "\n")
	if len(n.Fate) > 0 {
		var fs []string
		for _, f := range n.Fate {
			if !f.Done {
				fs = append(fs, f.Kind)
			}
		}
		if len(fs) > 0 {
			b.WriteString("Destiny: " + strings.Join(fs, ", ") + "\n")
		}
	}
	if n.LastDecision != "" {
		b.WriteString("Thinking: " + n.LastDecision + "\n")
	}
	return b.String()
}

// dateOfDay formats a calendar day index.
func dateOfDay(d int) string {
	if d < 0 {
		y := StartYear + (d-DaysPerYear+1)/DaysPerYear
		return fmt.Sprintf("%d AE", y)
	}
	s := (d / DaysPerSeason) % 4
	return fmt.Sprintf("%d %s %d", d%DaysPerSeason+1, MonthNames[s], StartYear+d/DaysPerYear)
}

// LifeStory lays out a person's life as a timeline: birth, family, the
// events of the chronicle they took part in, memories, and where they are.
func (w *World) LifeStory(a *Actor) string {
	n := a.NPC
	if n == nil {
		return "Your own story is in your journal."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "THE LIFE OF %s\n", strings.ToUpper(a.Name))
	born := "in " + firstNonEmpty(n.Hometown, "the valley")
	fmt.Fprintf(&b, "%s — born %s", dateOfDay(n.Born), born)
	var ps []string
	for _, p := range n.Parents {
		if p != 0 {
			ps = append(ps, w.nameOf(p))
		}
	}
	if len(ps) > 0 {
		b.WriteString(" to " + strings.Join(ps, " and "))
	}
	b.WriteString(".\n")
	if n.Bio != "" {
		b.WriteString("    " + n.Bio + "\n")
	}
	for _, h := range w.History {
		for _, id := range h.Who {
			if id == a.ID {
				fmt.Fprintf(&b, "%s — %s\n", h.DateString(), h.Text)
				break
			}
		}
	}
	var mem []*Memory
	for _, m := range n.Mem {
		if m.Sev >= 0.6 {
			mem = append(mem, m)
		}
	}
	sort.Slice(mem, func(i, j int) bool { return mem[i].Day < mem[j].Day })
	for _, m := range mem {
		fmt.Fprintf(&b, "day %d — remembers: %s\n", m.Day, m.Note)
	}
	if n.Dead {
		fmt.Fprintf(&b, "%s — died: %s.\n", dateOfDay(n.DeathDay), n.DeathCause)
	} else {
		fmt.Fprintf(&b, "Now — %s, age %d. Dreams to %s.\n", n.Title, n.Age, firstNonEmpty(n.Ambition, "live well"))
	}
	return b.String()
}

func (w *World) sortHistory() {
	sort.SliceStable(w.History, func(i, j int) bool {
		a, b := w.History[i], w.History[j]
		if a.Year != b.Year {
			return a.Year < b.Year
		}
		if a.Season != b.Season {
			return a.Season < b.Season
		}
		return a.Day < b.Day
	})
}

// spreadLore lets a share of people learn a piece of history, so they can
// mention it in conversation (and scholars and elders are likelier to know).
func (w *World) spreadLore(h *HistEntry, frac float64) { w.spreadLoreRng(h, frac, w.Rng) }

func (w *World) spreadLoreRng(h *HistEntry, frac float64, rng *e.Rand) {
	ev := w.NewEvent(EvLegend, nil, nil, w.Over.Name, 0.5, false)
	ev.Text = h.Text
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead {
			continue
		}
		p := frac
		if a.NPC.Role == RoleScholar || a.NPC.Role == RoleElder || a.NPC.Role == RolePriest {
			p += 0.3
		}
		if rng.Chance(p) {
			a.NPC.Knows[ev.ID] = true
		}
	}
}

// addCustomItem registers a custom item (made in SIN) and returns its ID.
// Items with the same name are reused, so reloading never duplicates them.
func (w *World) addCustomItem(ci CustomItem) ItemID {
	for id, it := range Items {
		if it != nil && it.Custom && it.Name == ci.Name {
			return ItemID(id)
		}
	}
	base := Items[ci.Base]
	d := *base
	d.Name = ci.Name
	d.Custom = true
	if ci.Desc != "" {
		d.Desc = ci.Desc
	}
	if ci.Price > 0 {
		d.Price = ci.Price
	}
	if base.Weapon != nil {
		wp := *base.Weapon
		if ci.Dmg > 0 {
			wp.Dmg = ci.Dmg
		}
		d.Weapon = &wp
	}
	if ci.Armour > 0 {
		d.Armour = ci.Armour
	}
	Items = append(Items, &d)
	return ItemID(len(Items) - 1)
}
