package game

import (
	"testing"
)

// A new life knows only what that person knows: the people they know,
// their own things; nothing the last life learnt, read, marked or
// noted comes with it (LIFE §158).
func TestNewLifeKnowsOnlyItsOwn(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	v := villager(w)
	// the old life knew a lot
	var stranger *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a != v && a.Kind == KNPC {
			if r := v.NPC.Rel[a.ID]; r == nil || r.Fam <= 10 {
				stranger = a
				break
			}
		}
	}
	if stranger != nil {
		p.P.Codex["npc:"+stranger.Name] = true
	}
	p.P.Lore = map[string]bool{"the-old-dominion": true}
	p.P.Marks = append(p.P.Marks, MapMark{Map: w.Over.ID, TX: 10, TY: 10, Note: "a secret spring"})
	p.P.ReadBooks[3] = true
	w.BecomeSomeone(v, "inhabitant")
	np := w.Player.P
	if stranger != nil && np.Codex["npc:"+stranger.Name] {
		t.Fatal("the new life knows someone only the old one knew")
	}
	if len(np.Lore) != 0 || len(np.Marks) != 0 || len(np.ReadBooks) != 0 {
		t.Fatal("lore, map marks or books read came across from the last life")
	}
	known := false
	for _, a := range w.Actors {
		if a.NPC != nil {
			if r := v.NPC.Rel[a.ID]; r != nil && r.Fam > 10 && np.Codex["npc:"+a.Name] {
				known = true
			}
		}
	}
	if !known {
		t.Fatal("the new life doesn't know the people they know")
	}
}
