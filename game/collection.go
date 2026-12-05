package game

import (
	"fmt"
	"math"
	"strings"
)

// The Archive's collection. Mira is putting together a natural history of
// the valley: one of every fish in the Wend, every wild food of the woods
// and meadows, every insect. Bring her a specimen she hasn't got and she'll
// take one for the cabinet (and pay a little for it); finish a shelf and
// the Archive rewards you, and finishing the lot makes you the valley's
// naturalist (a deed). The Codex marks what's already in the cabinet.

type shelf struct {
	Name   string
	Kinds  []ItemID
	Reward int
}

func collectionShelves() []shelf {
	return []shelf{
		{"the fish of the Wend", []ItemID{IFish, IPerch, IEel, ISalmon, IPike, IBurbot}, 60},
		{"the wild foods", forageKinds, 40},
		{"the insects", bugKinds, 60},
	}
}

// inCabinet: already in the Archive's collection.
func (p *PlayerData) inCabinet(id ItemID) bool { return p.Cabinet[id] }

// donatable: what you're carrying that the cabinet still lacks.
func (w *World) donatable() []ItemID {
	p := w.Player
	var out []ItemID
	for _, sh := range collectionShelves() {
		for _, id := range sh.Kinds {
			if !p.P.inCabinet(id) && p.Inv.Count(id) > 0 {
				out = append(out, id)
			}
		}
	}
	return out
}

// shelfDone: every specimen of a shelf given.
func (p *PlayerData) shelfDone(sh shelf) bool {
	for _, id := range sh.Kinds {
		if !p.inCabinet(id) {
			return false
		}
	}
	return true
}

// collectionDone: the whole cabinet.
func (p *PlayerData) collectionDone() bool {
	for _, sh := range collectionShelves() {
		if !p.shelfDone(sh) {
			return false
		}
	}
	return true
}

// cabinetCount: given, of how many.
func (p *PlayerData) cabinetCount() (int, int) {
	n, of := 0, 0
	for _, sh := range collectionShelves() {
		for _, id := range sh.Kinds {
			of++
			if p.inCabinet(id) {
				n++
			}
		}
	}
	return n, of
}

// markDonated records a specimen in the cabinet; it returns the reward
// for any shelf it completes.
func (w *World) markDonated(id ItemID) (string, int) {
	pd := w.Player.P
	if pd.Cabinet == nil {
		pd.Cabinet = map[ItemID]bool{}
	}
	if pd.Cabinet[id] {
		return "", 0
	}
	pd.Cabinet[id] = true
	for _, sh := range collectionShelves() {
		has := false
		for _, k := range sh.Kinds {
			has = has || k == id
		}
		if has && pd.shelfDone(sh) {
			return sh.Name, sh.Reward
		}
	}
	return "", 0
}

// Donate gives Mira one of each specimen her cabinet lacks.
func (w *World) Donate(mira *Actor) string {
	p := w.Player
	ids := w.donatable()
	if len(ids) == 0 {
		return "Nothing I haven't got, I'm afraid. Keep looking: the Wend has more in it than you'd think."
	}
	var names, shelves []string
	pay := 0
	for _, id := range ids {
		p.Inv.Take(id, 1)
		names = append(names, lower(Items[id].Name))
		pay += 8
		if sh, r := w.markDonated(id); sh != "" {
			shelves = append(shelves, sh)
			pay += r
		}
	}
	p.Coins += pay
	r := mira.NPC.R(p.ID)
	r.Respect = math.Min(100, r.Respect+float64(len(ids)))
	r.Aff = math.Min(100, r.Aff+float64(len(ids))*0.5)
	w.Sound("coin", nil)
	msg := fmt.Sprintf("For the cabinet: %s. Thank you! Here's %d gold for your trouble.", andList(names), pay)
	if len(shelves) > 0 {
		msg += " That's all of " + strings.Join(shelves, " and ") + " now. The shelf's complete!"
	}
	n, of := p.P.cabinetCount()
	if p.P.collectionDone() {
		msg += " ...And that's the whole collection. Every one. I'll write your name in the front of the book."
	} else {
		msg += fmt.Sprintf(" (%d of %d in the cabinet.)", n, of)
	}
	return msg
}
