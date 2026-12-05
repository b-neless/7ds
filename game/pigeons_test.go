package game

import (
	"strings"
	"testing"
)

// The pigeon post: Kingsbridge birds in the loft by the Warden post carry
// a letter to Kingsbridge overnight, a courier takes it on by road to the
// friend who moved away, and the answer comes back by road and on a
// Thistledown bird; each bird has its name and home; the caravan swaps
// them; an empty grain bin weakens them; no bird, no letter.
func TestPigeonPost(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	if len(w.ObjectsOf(w.Over, OLoft)) != 1 {
		t.Fatal("no pigeon loft by the Warden post")
	}
	if len(w.loftReady()) != 3 {
		t.Fatalf("%d Kingsbridge birds in the loft", len(w.loftReady()))
	}
	// a friend moves away
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && a.NPC.Role != RoleChild && a.NPC.Role != RoleTraveller && a.NPC.Work == nil {
			friend = a
			break
		}
	}
	if friend == nil {
		t.Skip("nobody free to move")
	}
	town := ""
	for _, s := range w.Realm.Settlements {
		if !s.Home && s.Name != "Kingsbridge" && !s.Abandoned {
			town = s.Name
			break
		}
	}
	friend.NPC.R(p.ID).Fam, friend.NPC.R(p.ID).Aff = 40, 40
	w.MoveAway(friend, town)
	found := false
	for _, a := range w.awayFriends() {
		found = found || a == friend
	}
	if !found {
		t.Fatal("can't write to a friend who moved away")
	}
	w.Weather.Kind = WClear
	got := false
	for try := 0; try < 4 && !got; try++ {
		p.Coins = 10
		posts := len(p.P.Post)
		msg := w.SendByPigeon(friend, LNote)
		if p.Coins != 10-pigeonPostage || !strings.Contains(msg, "Kingsbridge") {
			t.Fatalf("sending: %q", msg)
		}
		for d := 0; d < 40 && len(p.P.Post) == posts; d++ {
			w.Clock += 1440
			w.pigeonsDay()
			if d%3 == 2 {
				w.caravanSwapsBirds()
			}
			lost := true
			for _, b := range w.Pigeons {
				if b.Msg != nil {
					lost = false
				}
			}
			if lost && len(w.PigeonMail) == 0 && len(p.P.Post) == posts {
				break // the bird was lost on the way: try again
			}
		}
		if len(p.P.Post) > posts {
			got = true
			if !strings.Contains(p.P.Post[len(p.P.Post)-1].Body, "pigeon") {
				t.Fatal("the reply didn't come by the pigeon post")
			}
		}
	}
	if !got {
		t.Fatal("four letters and never an answer")
	}
	// the caravan swaps the birds and fills the bin
	for _, b := range w.Pigeons {
		if !b.Lost && b.Msg == nil && b.Home == "Kingsbridge" {
			b.At = "Kingsbridge"
		}
	}
	w.caravanSwapsBirds()
	if len(w.loftReady()) == 0 {
		t.Fatal("the caravan brought no birds up")
	}
	// hunger
	w.LoftGrain = 0
	b := w.loftReady()[0]
	b.Weak = 0
	w.pigeonsDay()
	if b.Weak <= 0 {
		t.Fatal("an empty bin and the birds don't weaken")
	}
	p.Inv.Add(IBirdSeed, 3)
	if msg := w.FeedLoft(p); msg == "" || w.LoftGrain == 0 {
		t.Fatal("couldn't fill the bin")
	}
	// no birds, no letter
	for _, b := range w.Pigeons {
		if b.At == "Thistledown" && b.Home == "Kingsbridge" {
			b.At = "Kingsbridge"
		}
	}
	p.Coins = 10
	if msg := w.SendByPigeon(friend, LNote); !strings.Contains(msg, "no Kingsbridge bird") {
		t.Fatalf("sent with an empty loft: %q", msg)
	}
}
