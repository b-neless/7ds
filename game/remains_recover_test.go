package game

import (
	"strings"
	"testing"
)

// Someone dies out in the woods; a close friend goes out by daylight,
// gathers up their things and carries them home to the family, who
// remember who did it.
func TestFriendBringsTheirThingsHome(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var dead, heir *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && a.NPC.Spouse != 0 && a.NPC.Role != RoleWarden {
			if h := w.actorByID(a.NPC.Spouse); h != nil && h.NPC != nil && h.NPC.Home != nil {
				dead, heir = a, h
				break
			}
		}
	}
	if dead == nil {
		t.Skip("no married villager")
	}
	friend := villager(w, dead, heir)
	friend.NPC.R(dead.ID).Aff = 80
	dead.Inv.Add(ISword, 1)
	// out in the trees, away from home
	dead.Map = w.Over
	dead.X, dead.Y = openSpot(t, w)
	o := w.leaveRemains(dead)
	dead.NPC.Dead, dead.Removed = true, true
	if o == nil || o.Owner != heir {
		t.Fatal("no remains, or no heir")
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 9*60
	friend.Sleeping = false
	w.SetActivity(friend, nil)
	w.recoveryHour()
	if friend.NPC.Act == nil || !strings.Contains(friend.NPC.Act.Label, "things home") {
		t.Fatalf("no friend set out (%v)", friend.NPC.Act)
	}
	for i := 0; i < 240 && friend.NPC.Act != nil && strings.Contains(friend.NPC.Act.Label, "things home"); i++ {
		runMinutes(w, 1)
	}
	if heir.Inv.Count(ISword) == 0 || heir.Inv.Count(IKeepsake) == 0 {
		t.Fatal("the family never got the sword and the keepsake")
	}
	for id := range o.Items {
		if id != ISpoiled {
			t.Fatal("things left lying with the body")
		}
	}
	remembered := false
	for _, m := range heir.NPC.Mem {
		remembered = remembered || m.Who == friend.ID && strings.Contains(m.Note, "things")
	}
	if !remembered {
		t.Fatal("the family don't remember who brought them")
	}
}
