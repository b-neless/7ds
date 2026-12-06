package game

import (
	"fmt"
	"strings"
	"testing"
)

// Asked in plain words to meet at the well at noon tomorrow, a friend
// agrees and really comes, waits, and greets you; stood up, they remember
// it and say so; ill, they don't come and tell you why. Strangers,
// missing details, small hours and working hours get a no. Supper and
// gifts asked for in words do what the menus do.
func TestArrangingToMeet(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Clock = float64(int(w.Clock/1440))*1440 + 10*60
	marta := w.ByName["Marta Hollis"]
	marta.Sleeping = false
	r := marta.NPC.R(p.ID)
	r.Aff, r.Fam = 0, 0
	if reply, _ := w.Converse(marta, "Meet me at the well at noon tomorrow"); len(w.Meetings) != 0 || !(strings.Contains(reply, "know you") || strings.Contains(reply, "don't think so")) {
		t.Fatalf("a stranger agreed to meet: %q", reply)
	}
	r.Aff, r.Fam = 40, 40
	if reply, _ := w.Converse(marta, "Let's meet tomorrow"); !strings.Contains(reply, "Where") {
		t.Fatalf("no place given: %q", reply)
	}
	if reply, _ := w.Converse(marta, "Meet me at the well"); !strings.Contains(reply, "When") {
		t.Fatalf("no time given: %q", reply)
	}
	if reply, _ := w.Converse(marta, "Meet me at the well at 3am tomorrow"); !strings.Contains(reply, "hour") {
		t.Fatalf("agreed to three in the morning: %q", reply)
	}
	bram := w.ByName["Bram Ironvale"]
	bram.Sleeping = false
	bram.NPC.R(p.ID).Aff, bram.NPC.R(p.ID).Fam = 40, 40
	day := w.dayIndex() + 1
	for (day-w.DayOffset)%7 == 6 {
		day++
	}
	wd := strings.ToLower(WeekDays[(w.WeekDay()+day-w.dayIndex())%7])
	if bram.NPC.BlockAt(10) == ActWork {
		if reply, _ := w.Converse(bram, "Meet me at the well at 10am on "+wd); !strings.Contains(reply, "working") {
			t.Fatalf("agreed to meet in working hours: %q", reply)
		}
	}
	// an hour she's free
	free := -1
	for h := 7; h <= 21 && free < 0; h++ {
		if b := marta.NPC.BlockAt(float64(h)); b != ActWork && b != ActSleep {
			free = h
		}
	}
	if free < 0 {
		t.Skip("Marta's never free")
	}
	at := func(h int) string {
		if h >= 12 {
			return fmt.Sprintf("at %dpm", max(h-12, 0)+map[bool]int{true: 12, false: 0}[h == 12])
		}
		return fmt.Sprintf("at %dam", h)
	}
	reply, _ := w.Converse(marta, "Meet me at the well "+at(free)+" tomorrow")
	m := w.meetingWith(marta.ID)
	if m == nil || m.Hour != float64(free) || m.Day != w.dayIndex()+1 || !strings.Contains(reply, "well") {
		t.Fatalf("no meeting made: %q %+v", reply, m)
	}
	// she goes there
	start := w.clockOfDay(m.Day, m.Hour)
	w.Clock = start - 60
	for w.Clock < start+5 {
		runMinutes(w, 1)
	}
	if m.State != meetGoing || dist(marta.X, marta.Y, m.X, m.Y) > 3*TS {
		t.Fatalf("Marta isn't at the well (state %d, %.0f tiles off, doing %v)", m.State, dist(marta.X, marta.Y, m.X, m.Y)/TS, marta.NPC.Act)
	}
	aff := r.Aff
	w.Teleport(p, w.Over, m.X+TS, m.Y)
	runMinutes(w, 2)
	if m.State != meetMet || r.Aff <= aff {
		t.Fatal("met her, and she didn't notice")
	}
	// stood up
	w.Teleport(p, w.Over, m.X+60*TS, m.Y)
	marta.Sleeping = false
	w.Converse(marta, "Meet me at the square "+at(free)+" tomorrow")
	m2 := w.meetingWith(marta.ID)
	if m2 == nil {
		t.Fatal("no second meeting")
	}
	start = w.clockOfDay(m2.Day, m2.Hour)
	w.Clock = start - 60
	aff = r.Aff
	for w.Clock < start+80 {
		runMinutes(w, 1)
	}
	if m2.State != meetMissed || r.Aff >= aff {
		t.Fatalf("stood up and she didn't mind (state %d)", m2.State)
	}
	marta.Sleeping = false
	if reply, _ := w.Converse(marta, "Hello"); !strings.Contains(reply, "never came") {
		t.Fatalf("she didn't mention being stood up: %q", reply)
	}
	// she can't come: ill
	marta.Sleeping = false
	w.Converse(marta, "Meet me at the well "+at(free)+" tomorrow")
	m3 := w.meetingWith(marta.ID)
	start = w.clockOfDay(m3.Day, m3.Hour)
	w.Clock = start - 50
	marta.NPC.Sick = &Illness{Kind: 1, Days: 4, Sev: 0.5}
	runMinutes(w, 15)
	if m3.State != meetCantCome {
		t.Fatalf("ill and still coming (state %d)", m3.State)
	}
	marta.NPC.Sick = nil
	marta.Sleeping = false
	if reply, _ := w.Converse(marta, "Hello"); !strings.Contains(reply, "ill") {
		t.Fatalf("no word of why she didn't come: %q", reply)
	}
	// a gift, asked in words, opens the giving
	marta.Sleeping = false
	if _, act := w.Converse(marta, "I have a gift for you"); act != "#give" {
		t.Fatalf("a gift in words: %q", act)
	}
	// go away
	if _, act := w.Converse(marta, "Please leave me alone"); act != "#end" {
		t.Fatalf("asked to leave: %q", act)
	}
}
