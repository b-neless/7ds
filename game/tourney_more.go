package game

import (
	"fmt"
	"math"
)

// Two more of the valley's competitions (LIFE §45, §52).
//
// The Staff Bout, held by the Wardens in the yard ring each autumn:
// quarterstaffs instead of wooden swords, the same rules as the Bouts
// (to a yield or a fall, or on points), fought for real with the Bouts'
// own fighting. A quarterstaff is lent at the ring; strike with anything
// else and you're out.
//
// The Martial Showing, held by the Wardens in the yard each spring: those
// who have learnt one of the fighting styles show its forms, one at a
// time, and the captain marks how well they've made it theirs. No one
// strikes anyone. Your own showing is your forms at the ring (the
// training post's "Practise your forms" when it's your turn), marked by
// how far you've really come in the style; a villager's by theirs.

func init() {
	Items[IQuarterstaff] = &ItemDef{Name: "Quarterstaff", Cat: CatWeapon, Price: 5, Desc: "A length of seasoned ash, shod at both ends, for the staff bout and the training yard. It cracks knuckles but cuts nothing.",
		Weapon: &Weapon{Dmg: 5, Reach: 38, Speed: 0.9, Knock: 110, Held: HStaff, Style: "Staff"}}
	finishItems(IQuarterstaff)
	Recipes = append(Recipes, Recipe{IQuarterstaff, 1, StHand, map[ItemID]int{IWood: 2}, 3})
	handTools[IQuarterstaff] = []ItemID{IScraper, IDagger, IOldKnife}
	handCat[IQuarterstaff] = "Primitive tools"
	tourneyDefs = append(tourneyDefs,
		&tourneyDef{Key: "staff", Name: "the Staff Bout", What: "the staff bout", Kind: "staff bout", Season: 2, Day: 13, Hour: 10, Fee: 3, Max: 8, MaxGold: 20,
			Venue: "ring", Where: "the Warden Post yard, in the ring",
			Rules:    "Quarterstaffs, lent at the ring. One against one, until one yields or goes down; if it runs long, it's given on points. Nothing but the staff: no steel, no magic, and no blow after a yield. Winners go through to the next round.",
			Eligible: "Anyone sixteen or older, villager or visitor, who isn't sick, hurt or under arrest.",
			orgRole:  RoleWarden,
			prize: func(w *World) (ItemID, int, *Building) {
				b := w.BuildingByKind(BStore)
				if b != nil && b.Stock[IBandage] >= 2 {
					return IBandage, 2, b
				}
				return INone, 0, b
			}},
		&tourneyDef{Key: "forms", Name: "the Martial Showing", What: "the showing", Kind: "showing of forms", Judged: "forms", Season: 0, Day: 14, Hour: 11, Fee: 1, Max: 8, MaxGold: 12,
			Venue: "ring", Where: "the Warden Post yard, in the ring",
			Rules:    "Each in turn shows the forms of a fighting style they've learnt, alone in the ring; the captain marks how well they've made the style their own. Nobody strikes anybody.",
			Eligible: "Anyone sixteen or older who has learnt a fighting style.",
			orgRole:  RoleWarden,
			prize: func(w *World) (ItemID, int, *Building) {
				return INone, 0, nil // the purse alone: the honour's the thing
			}})
}

// formsEntry: a villager's showing, by how far they've come in their best
// style and how steadily they practise.
func (w *World) formsEntry(t *Tourney, a *Actor) (float64, string) {
	pr := w.practiceOf(a)
	best, key := 0.0, ""
	if pr != nil {
		for k, l := range pr.Level {
			if l > best || l == best && k < key {
				best, key = l, k
			}
		}
	}
	what := "drill forms of the Wardens' own"
	if s := styleByKey(key); s != nil && best > 4.99 {
		what = "the forms of " + s.Name
	}
	noise := hash01(fmt.Sprintf("forms%d:%d", t.Year, a.ID))
	base := 20 + 0.7*best
	if a.NPC != nil {
		base += 12 * a.NPC.Tr.Diligent
		if a.NPC.Role == RoleWarden {
			base += 10
		}
	}
	return math.Min(100, base+10*noise), what
}

// hasForms: whether someone has a style (or the Wardens' drill) to show.
func (w *World) hasForms(a *Actor) bool {
	if a.P != nil {
		return w.activeStyle(a) != nil
	}
	return w.activeStyle(a) != nil || a.NPC != nil && a.NPC.Role == RoleWarden
}

// ShowForms: your turn in the showing, done at the ring.
func (w *World) ShowForms() string {
	p := w.Player
	t := w.judgedTurn(p, "forms")
	if t == nil {
		return ""
	}
	if !w.atVenue(t, p) {
		return "Your turn at the showing: go to the ring in the Warden Post yard."
	}
	s := w.activeStyle(p)
	if s == nil {
		return "You've no style to show."
	}
	l := w.styleLevel(p, s.Key)
	score := math.Min(100, 20+0.75*l+0.1*p.P.Skill("vigor"))
	p.PlayAnim(AnAttack, HFists, 0.6)
	w.markEntry(t, t.match(), p, score, "the forms of "+s.Name)
	return fmt.Sprintf("You show the forms of %s, step by step, as you were taught and as you've made them. The captain marks it %d.", s.Name, int(score))
}
