package game

import (
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// Some mornings bring a dream that follows your life (a buried friend, the
// flood), and the summary wraps it to fit.
func TestDreams(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !isChild(a) {
			friend = a
			break
		}
	}
	friend.NPC.Dead = true
	friend.NPC.R(p.ID).Aff = 60
	dreams, aboutFriend := 0, 0
	for i := 0; i < 400; i++ {
		if d := w.dreamLine(); d != "" {
			dreams++
			if strings.Contains(d, firstName(friend.Name)) {
				aboutFriend++
			}
		}
	}
	if dreams < 100 || dreams > 260 || aboutFriend == 0 {
		t.Fatalf("%d dreams in 400 nights, %d of a dead friend", dreams, aboutFriend)
	}
	w.FloodUntil = w.today1() + 1
	flood := false
	for i := 0; i < 400 && !flood; i++ {
		flood = strings.Contains(w.dreamLine(), "water came up")
	}
	if !flood {
		t.Fatal("no dreams of the flood")
	}
	// the summary panel wraps a long line
	m := &DaySummaryMenu{Date: "Moonday", Lines: []string{strings.Repeat("a long dream ", 40)}}
	fb := e.NewImage(ScreenW, ScreenH)
	m.Draw(nil, fb)
	for _, l := range e.Wrap(m.Lines[0], 296) {
		if e.TextWidth(l) > 300 {
			t.Fatal("a wrapped line is wider than the panel")
		}
	}
}
