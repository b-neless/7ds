package game

import "fmt"

// Where you came from (NO PREDETERMINED LIFE §21, §73, §80). Raised by
// someone other than your mother and father, you don't simply know why:
// you were a baby. From about eight you can ask, and what you hear depends
// on who you ask and what they actually know:
//
//   - your birth mother or father, if living, knows, and may tell you;
//   - whoever took you in knows why (your parents died, or you were given
//     up), and whose child you are, unless you were left at the chapel door
//     with nobody seeing who left you;
//   - your birth family's kin know whose you are and what became of them;
//   - anyone else knows only what everyone does, which may be nothing.
//
// Being told is remembered; SIN sees the truth regardless (/missing).

// knowsYourOrigin: whether they know whose child you are.
func (w *World) knowsYourOrigin(a *Actor) bool {
	p := w.Player
	if a.NPC == nil || p.P == nil {
		return false
	}
	for _, id := range p.P.Parents {
		if a.ID == id {
			return true
		}
	}
	if a.ID == p.P.Guardian {
		return !p.P.OriginAnon
	}
	for _, id := range p.P.Parents {
		if pa := w.actorByID(id); pa != nil && pa.NPC != nil {
			for _, k := range w.grownKin(pa) {
				if k == a {
					return true
				}
			}
		}
	}
	return false
}

// originOptions: the talk wheel's question, for a child raised by others.
func (w *World) originOptions(t *Actor) []wheelOpt {
	p := w.Player
	if p.P == nil || p.P.Guardian == 0 || p.P.KnowsOrigin || w.ageYears(p) < 8 || t.NPC == nil {
		return nil
	}
	return []wheelOpt{{"Ask where you really came from", func() string { return w.AskOrigin(t) }}}
}

// AskOrigin: what they tell you, if they know.
func (w *World) AskOrigin(t *Actor) string {
	p := w.Player
	pd := p.P
	name := firstName(t.Name)
	mum, dad := w.actorByID(pd.Parents[0]), w.actorByID(pd.Parents[1])
	parentName := func(a *Actor) string {
		if a == nil {
			return "someone"
		}
		return a.Name
	}
	switch {
	case t == mum || t == dad:
		pd.KnowsOrigin = true
		t.NPC.Remember(w, MemGrief, p.ID, 0.8, "told "+firstName(p.Name)+" I'm their parent")
		if pd.Origin == "given up" && t == mum {
			return fmt.Sprintf("%s goes very quiet. \"I'm your mother. I had nothing, not a coin or a crust, and nobody to turn to. I gave you to people who could feed you. I've watched you grow up from across the lane.\"", name)
		}
		return fmt.Sprintf("%s: \"I'm your %s, child. I should have told you long since.\"", name, map[bool]string{true: "mother", false: "father"}[t == mum])
	case t.ID == pd.Guardian && pd.OriginAnon:
		pd.KnowsOrigin = true // knowing that nobody knows is knowing something
		return fmt.Sprintf("%s: \"You were left at the chapel door, in a blanket, at first light. Nobody saw who left you. Whoever she was, she must have had nothing left.\"", name)
	case !w.knowsYourOrigin(t):
		return fmt.Sprintf("%s: \"Where you came from? I couldn't tell you. Ask whoever took you in.\"", name)
	}
	pd.KnowsOrigin = true
	t.NPC.Remember(w, MemMet, p.ID, 0.5, "told "+firstName(p.Name)+" whose child they are")
	switch pd.Origin {
	case "given up":
		return fmt.Sprintf("%s: \"Your mother is %s. She was alone and at the end of her means, and gave you up so you'd be fed. Your father was %s.\"", name, parentName(mum), parentName(dad))
	default:
		return fmt.Sprintf("%s: \"Your mother was %s and your father %s. They died when you were small, and there was nobody else, so you came to us.\"", name, parentName(mum), parentName(dad))
	}
}
