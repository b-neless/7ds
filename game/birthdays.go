package game

import (
	"fmt"
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// Birthdays. Everyone has one, on the calendar day they were born. On the
// day they're in high spirits, friends wish them well, the notice board
// says so, and a gift means twice as much (a favourite, far more). Ask
// someone when their birthday is and it goes on your calendar; the
// journal's Calendar page shows the season's birthdays you know of and its
// festival.

// birthDay is someone's birthday as (season, day of season), 0-based season.
func birthDay(n *NPC) (int, int) {
	d := ((n.Born % DaysPerYear) + DaysPerYear) % DaysPerYear
	return d / DaysPerSeason, d%DaysPerSeason + 1
}

func (w *World) isBirthday(a *Actor) bool {
	n := a.NPC
	if n == nil || n.Dead {
		return false
	}
	today := w.dayIndex()
	return today != n.Born && ((today-n.Born)%DaysPerYear+DaysPerYear)%DaysPerYear == 0
}

// birthdaysDay: the morning's notices and good spirits.
func (w *World) birthdaysDay() {
	var names []string
	for _, a := range w.Actors {
		if a.NPC == nil || a.Removed || a.Kind != KNPC || !w.isBirthday(a) {
			continue
		}
		a.NPC.Emo.Happy = math.Min(1, a.NPC.Emo.Happy+0.4)
		names = append(names, fmt.Sprintf("%s (%d)", a.Name, int(w.AgeOf(a)+0.01)))
	}
	if len(names) == 0 {
		return
	}
	sort.Strings(names)
	msg := names[0]
	for i := 1; i < len(names); i++ {
		if i == len(names)-1 {
			msg += " and " + names[i]
		} else {
			msg += ", " + names[i]
		}
	}
	w.PostNotice(fmt.Sprintf("Day %d: Many happy returns to %s today.", w.Day(), msg))
}

// knownBirthday: the player has learnt it (asked, or close to them).
func (w *World) knownBirthday(a *Actor) bool {
	p := w.Player
	if p == nil || p.P == nil || a.NPC == nil {
		return false
	}
	if p.P.Codex["bday:"+a.Name] {
		return true
	}
	r := a.NPC.R(p.ID)
	return r.Fam >= 40 || r.Family
}

func (w *World) learnBirthday(a *Actor) {
	if p := w.Player; p != nil && p.P != nil {
		if p.P.Codex == nil {
			p.P.Codex = map[string]bool{}
		}
		p.P.Codex["bday:"+a.Name] = true
	}
}

// birthdayLine: what someone says when asked about their birthday.
func (w *World) birthdayLine(a *Actor) string {
	s, d := birthDay(a.NPC)
	w.learnBirthday(a)
	if w.isBirthday(a) {
		return "It's today, as it happens!"
	}
	return fmt.Sprintf("My birthday's the %d%s of %s.", d, ordinal(d), MonthNames[s])
}

func ordinal(n int) string {
	switch {
	case n%100 >= 11 && n%100 <= 13:
		return "th"
	case n%10 == 1:
		return "st"
	case n%10 == 2:
		return "nd"
	case n%10 == 3:
		return "rd"
	}
	return "th"
}

// calendarDay is what's on a day of the current season.
type calEntry struct {
	day   int
	notes []string
}

func (w *World) calendarRows() []calEntry {
	season := w.Season()
	rows := make([]calEntry, DaysPerSeason)
	for i := range rows {
		rows[i].day = i + 1
	}
	rows[4].notes = append(rows[4].notes, "Festival: "+FestivalNames[season])
	rows[grinderDay-1].notes = append(rows[grinderDay-1].notes, "The knife-grinder comes")
	if season == derbySeason {
		rows[derbyDay-1].notes = append(rows[derbyDay-1].notes, "The Wend Derby (fishing)")
	}
	for i := range rows {
		wd := (w.Day() - 1 - (w.SeasonDay() - rows[i].day)) % 7
		if wd < 0 {
			wd += 7
		}
		if wd == marketWeekDay && i != 4 {
			rows[i].notes = append(rows[i].notes, "Market day")
		}
	}
	var people []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !a.Removed && !a.NPC.Dead && w.knownBirthday(a) {
			people = append(people, a)
		}
	}
	sort.Slice(people, func(i, j int) bool { return people[i].Name < people[j].Name })
	for _, c := range w.Ceremonies {
		if c.Day/DaysPerSeason == w.dayIndex()/DaysPerSeason {
			d := c.Day%DaysPerSeason + 1
			rows[d-1].notes = append(rows[d-1].notes, capFirst(ceremonyLabel(c)))
		}
	}
	if w.Player != nil && w.Player.P != nil && w.Player.P.TaxDue > 0 && !w.Player.P.TaxLate {
		pd := w.Player.P
		rows[taxDueDay-1].notes = append(rows[taxDueDay-1].notes, fmt.Sprintf("Hearth tax due (%d gold)", pd.taxOwed()))
	}
	for _, t := range w.Tourneys {
		if t.Day/DaysPerSeason == w.dayIndex()/DaysPerSeason && t.State != 3 {
			s := capFirst(t.def().Name)
			if t.entered(w.Player.ID) && !t.isOut(w.Player.ID) {
				s += " (you're entered)"
			}
			if t.State == 2 {
				s += ": " + t.ChampName + " won"
			}
			rows[t.Day%DaysPerSeason].notes = append(rows[t.Day%DaysPerSeason].notes, s)
		}
	}
	for _, mt := range w.Meetings {
		if mt.Day/DaysPerSeason == w.dayIndex()/DaysPerSeason && mt.State == meetPending {
			if a := w.actorByID(mt.Who); a != nil {
				d := mt.Day%DaysPerSeason + 1
				rows[d-1].notes = append(rows[d-1].notes, fmt.Sprintf("Meet %s at %s, %s", firstName(a.Name), mt.Place, w.whenWords(mt.Day, mt.Hour)))
			}
		}
	}
	for _, a := range people {
		s, d := birthDay(a.NPC)
		if s == season {
			rows[d-1].notes = append(rows[d-1].notes, firstName(a.Name)+"'s birthday")
		}
	}
	return rows
}

// drawCalendar: the season at a glance, and what's on the chosen day.
func (m *JournalMenu) drawCalendar(g *Game, fb *Img, dx int) {
	w := g.W
	rows := w.calendarRows()
	fb.Text(dx, 72, fmt.Sprintf("%s, %d AE (%s) - today %s the %d%s", MonthNames[w.Season()], w.Year(), SeasonNames[w.Season()], WeekDays[w.WeekDay()], w.SeasonDay(), ordinal(w.SeasonDay())), uiSel, 1)
	rise, set := w.sunTimes()
	fb.Text(dx, 84, "Sunrise "+clockText(rise)+" · sunset "+clockText(set)+". Birthdays, meetings, festivals, competitions, market days, taxes.", uiInk2, 1)
	// a little month grid
	gx, gy := dx, 102
	for i, c := range rows {
		x, y := gx+(i%5)*56, gy+(i/5)*34
		col := e.Hex(0x2a3442)
		if c.day == w.SeasonDay() {
			col = e.Hex(0x5a4a26)
		}
		fb.FillRect(x, y, 52, 30, col)
		fb.RectLine(x, y, 52, 30, uiFrame)
		fb.Text(x+3, y+2, itoa(c.day), uiInk, 1)
		drawMoon(fb, x+44, y+7, 3, moonPhaseOf(w.dayIndex()-(w.SeasonDay()-c.day)))
		for j, nt := range c.notes {
			if j < 2 {
				dot := e.Hex(0xe8a0b0)
				if nt[0] == 'F' {
					dot = e.Hex(0xe8d070)
				}
				fb.FillRect(x+4+j*8, y+20, 5, 5, dot)
			}
		}
	}
	if m.l.sel < len(rows) {
		c := rows[m.l.sel]
		y := gy + 76
		day := (w.Day() - 1 - (w.SeasonDay() - c.day)) % 7
		if day < 0 {
			day += 7
		}
		fb.Text(dx, y, fmt.Sprintf("%s %d %s", WeekDays[day], c.day, MonthNames[w.Season()]), uiSel, 1)
		fb.Text(dx+170, y, capFirst(moonNames[moonPhaseOf(w.dayIndex()-(w.SeasonDay()-c.day))]), uiInk2, 1)
		y += 14
		if len(c.notes) == 0 {
			fb.Text(dx, y, "Nothing you know of.", uiInk2, 1)
		}
		for _, nt := range c.notes {
			fb.Text(dx+6, y, "- "+nt, uiInk, 1)
			y += 11
		}
	}
	fb.Text(dx, 300, "Ask people when their birthday is to add it here.", uiInk2, 1)
}
