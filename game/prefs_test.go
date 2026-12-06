package game

import (
	"strings"
	"testing"
)

// LIFE §155: friends remember what you don't care for, never ask you to it
// or bring it, and do ask you to the things they enjoy; they really come,
// and missing it is no broken promise.
func TestRememberedDislikesAndInvitations(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	h := w.ByName["Hettie Crumb"]
	n := h.NPC
	n.R(p.ID).Aff = 80
	if msg := w.TellDislike(h, newUtter("I really don't like dancing, to be honest")); !strings.Contains(msg, "dancing") || !n.KnowsDislike["dancing"] {
		t.Fatalf("telling a dislike: %q", msg)
	}
	w.TellDislike(h, newUtter("and I can't stand the kettle, too crowded"))
	if msg := w.TellDislike(h, newUtter("I hate turnips")); msg == "" {
		// no turnips in this world: any food will do
		w.TellDislike(h, newUtter("I hate "+strings.ToLower(Items[IApple].Name)))
	}
	// never asked to what they know you dislike
	for d := 0; d < 60; d++ {
		iv := w.inviteFor(h)
		if iv != nil && (iv.Key == "dancing" || iv.Place == "the Kettle") {
			t.Fatalf("asked to %s after being told", iv.What)
		}
		w.Clock += 1440
	}
	// never brought what they know you hate
	for id := range n.KnowsHate {
		if got := w.notHated(h, id); got == id {
			t.Fatal("a present you've said you hate")
		}
	}
	// asked to something, and they come
	w.Meetings = nil
	msg := ""
	for d := 0; d < 30 && msg == ""; d++ {
		msg = w.Invite(h)
		w.Clock += 1440
	}
	if msg == "" || len(w.Meetings) == 0 || !w.Meetings[0].Invite {
		t.Fatalf("no invitation: %q", msg)
	}
	m := w.Meetings[0]
	w.Clock = w.clockOfDay(m.Day, m.Hour) - 60
	aff := n.R(p.ID).Aff
	runMinutes(w, 140)
	if m.State != meetMissed {
		t.Fatalf("the meeting: state %d", m.State)
	}
	if got := n.R(p.ID).Aff; aff-got > 2 || n.RecallAbout(p.ID, MemBrokenPromise) != nil {
		t.Fatal("not coming to an invitation was treated as a broken promise")
	}
	if news := w.meetingNews(h); !strings.Contains(news, "another time") {
		t.Fatalf("what they said after: %q", news)
	}
	t.Logf("invited: %s", msg)
}
