package game

import "sort"

// Childhood friends (BIRTH §106). The children you grew up with (met in
// the street, at lessons, at play, at a festival, on the road) are your
// friends by what you did together. Coming of age, the closest of them
// are childhood friends from then on: they remember growing up with you,
// greet you as an old friend, and it holds through the years.

// childhoodFriends: at coming of age, the closest friends of childhood.
func (w *World) childhoodFriends(p *Actor) []*Actor {
	if p == nil || p.P == nil || !bornInWorld(p) {
		return nil
	}
	var cands []*Actor
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead || a.Removed || w.isParentOf(a, p) {
			continue
		}
		r := a.NPC.Rel[p.ID]
		if r == nil || r.Family || r.Aff < 35 || r.Fam < 30 {
			continue
		}
		if age := w.AgeOf(a) / (adultAge(raceOf(a)) / 16); age > w.ageYears(p)/growScale(p)+6 {
			continue // (a grown-up who was kind, not a friend of your own age)
		}
		cands = append(cands, a)
	}
	sort.Slice(cands, func(i, j int) bool {
		ri, rj := cands[i].NPC.Rel[p.ID], cands[j].NPC.Rel[p.ID]
		return ri.Aff+ri.Fam > rj.Aff+rj.Fam || ri.Aff+ri.Fam == rj.Aff+rj.Fam && cands[i].ID < cands[j].ID
	})
	if len(cands) > 3 {
		cands = cands[:3]
	}
	for _, a := range cands {
		r := a.NPC.R(p.ID)
		r.Tag = "childhood friend"
		r.Loyal = max(r.Loyal, 30)
		a.NPC.Remember(w, MemQuestDone, p.ID, 0.6, "grew up with "+firstName(p.Name))
		w.rememberChildhood(p, a.ID, "grew up alongside, friends from the first:")
	}
	return cands
}
