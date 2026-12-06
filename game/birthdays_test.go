package game

import (
	"strings"
	"testing"
)

func TestBirthdays(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	marta := w.ByName["Marta Hollis"]
	hettie := w.ByName["Hettie Crumb"]
	today := w.dayIndex()
	marta.NPC.Born = today - 41*DaysPerYear
	if !w.isBirthday(marta) || w.isBirthday(hettie) && hettie.NPC.Born%DaysPerYear != today%DaysPerYear {
		t.Fatal("birthday arithmetic is off")
	}
	n := len(w.Notices)
	w.birthdaysDay()
	if len(w.Notices) <= n || !strings.Contains(w.Notices[len(w.Notices)-1], "Marta Hollis (41)") {
		t.Fatalf("no birthday notice: %v", w.Notices[len(w.Notices)-1:])
	}
	// friends wish her well
	hettie.NPC.R(marta.ID).Aff = 40
	if l := w.greetLine(hettie, marta); !strings.Contains(strings.ToLower(l), "birthday") && !strings.Contains(l, "returns") {
		t.Fatalf("a friend's greeting on her birthday: %q", l)
	}
	// a present counts double, once
	var neutral ItemID = IStone
	marta.NPC.Likes = nil
	marta.NPC.Dislikes = nil
	p.Inv.Add(neutral, 2)
	a0 := marta.NPC.R(p.ID).Aff
	w.GiveGift(marta, neutral)
	a1 := marta.NPC.R(p.ID).Aff
	w.GiveGift(marta, neutral)
	a2 := marta.NPC.R(p.ID).Aff
	if a1-a0 < 9 || a2-a1 > (a1-a0)*0.7 {
		t.Fatalf("birthday gift gains %.0f then %.0f", a1-a0, a2-a1)
	}
	// asking puts it on the calendar
	marta.NPC.R(p.ID).Fam = 0
	marta.NPC.Born = today - 41*DaysPerYear + 3 // three days ago this season... or the next
	line := w.birthdayLine(marta)
	if !strings.Contains(line, "birthday") {
		t.Fatalf("asked about her birthday: %q", line)
	}
	s, d := birthDay(marta.NPC)
	found := false
	if s == w.Season() {
		for _, c := range w.calendarRows() {
			for _, nt := range c.notes {
				if c.day == d && strings.Contains(nt, "Marta") {
					found = true
				}
			}
		}
		if !found {
			t.Fatal("her birthday isn't on the calendar after asking")
		}
	}
	rows := w.calendarRows()
	if len(rows) != DaysPerSeason || !strings.HasPrefix(rows[4].notes[0], "Festival") {
		t.Fatal("the calendar should show the festival on the fifth")
	}
}
