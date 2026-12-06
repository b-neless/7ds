package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The town crier. Every morning but Restday, at half past nine, one of
// the Wardens (or another grown-up, if none is free) goes to the well in
// the square, rings a handbell and cries the day's news: a festival, a
// wedding or a funeral, market day, birthdays, word come from the realm,
// what the village works still want, and tomorrow's weather. Each cry is
// spoken aloud, and if you're in earshot it's written for you too.

const (
	crierHour  = 9.5
	crierItems = 5
)

var crierSpot = [2]int{59, 44} // by the well

// handbell: four quick strokes of a small bell.
func handbell() *e.Sound {
	var p []*e.Sound
	var o []float64
	for i := 0; i < 4; i++ {
		p = append(p, e.Bell(1180+float64(i%2)*60, 0.5, []float64{1, 2.4, 3.9}))
		o = append(o, float64(i)*0.19)
	}
	return e.MixSounds(p, o)
}

// crierNews: what's to be cried today, most important first.
func (w *World) crierNews() []string {
	var out []string
	day := w.dayIndex()
	if w.flooding() {
		out = append(out, "The Wend is in flood! Keep the children and the beasts from the banks!")
	}
	sd := w.SeasonDay()
	if f := w.FestivalToday(); f >= 0 {
		if f == 1 {
			out = append(out, fmt.Sprintf("It's %s! All to the square from nine bells, and the Midsummer fire at dusk!", FestivalNames[f]))
		} else {
			out = append(out, fmt.Sprintf("It's %s! All to the square from nine bells!", FestivalNames[f]))
		}
	} else if d := festivalDay - sd; d > 0 && d <= 3 {
		when := fmt.Sprintf("in %d days", d)
		if d == 1 {
			when = "tomorrow"
		}
		out = append(out, fmt.Sprintf("%s %s! Mend your best clothes!", capFirst(FestivalNames[w.Season()]), when))
	}
	for _, t := range w.Tourneys {
		d := t.def()
		switch days := t.Day - day; {
		case t.State == 0 && days == 0:
			who := "Fighters"
			if d.Judged != "" {
				who = "Entrants"
			}
			out = append(out, fmt.Sprintf("%s today at %s, from %s! %s to %s!", capFirst(d.Name), d.Where, clockWord(d.Hour), who, firstNameOr(w.tOrg(t), "the organiser")))
		case t.State == 0 && days > 0 && days <= 4:
			out = append(out, fmt.Sprintf("%s in %d days! %d pennies to enter; %d gold in the purse!", capFirst(d.Name), days, t.fee(), t.Gold+t.Fees))
		case t.State == 2 && days == 0:
			out = append(out, fmt.Sprintf("%s is champion of %s!", t.ChampName, d.Name))
		}
	}
	cs := append([]*Ceremony(nil), w.Ceremonies...)
	sort.Slice(cs, func(i, j int) bool { return cs[i].Day < cs[j].Day || cs[i].Day == cs[j].Day && cs[i].Hour < cs[j].Hour })
	for _, c := range cs {
		if c.Day != day && c.Day != day+1 {
			continue
		}
		when := "today"
		if c.Day == day+1 {
			when = "tomorrow"
		}
		at := fmt.Sprintf("at %d o'clock", int(c.Hour))
		if c.Kind == "naming" {
			out = append(out, fmt.Sprintf("A naming %s %s at the chapel: little %s!", when, at, c.Names))
		} else if c.Kind == "wedding" {
			out = append(out, fmt.Sprintf("A wedding %s %s at the chapel: %s!", when, at, c.Names))
		} else {
			out = append(out, fmt.Sprintf("We bury %s %s, %s. Come and see them off.", c.Names, when, at))
		}
	}
	if w.grinderToday() && w.Hour() < grinderTo {
		out = append(out, "The knife-grinder's in the square today! Bring out your blunt blades!")
	} else if w.SeasonDay() == grinderDay-1 {
		out = append(out, "The knife-grinder's due tomorrow! Find your blunt knives!")
	}
	if w.derbyToday() && w.Hour() < derbyTo {
		out = append(out, fmt.Sprintf("The Wend Derby today! Rods to the bridge, %d pennies to Wen Lo, weigh-in at two bells!", derbyFee))
	} else if w.Season() == derbySeason && w.SeasonDay() == derbyDay-1 {
		out = append(out, "The Wend Derby tomorrow! Dig your worms tonight!")
	}
	switch {
	case w.marketDay():
		out = append(out, "Market day! Stalls on the square till three bells!")
	case (w.WeekDay()+1)%7 == marketWeekDay:
		out = append(out, "Market tomorrow! Bring your goods to the square!")
	}
	if w.shearingTime() && w.flockToShear() > 0 {
		out = append(out, "Shearing at the Barrow farm! Gil wants hands of a morning!")
	}
	var bdays []string
	for _, a := range w.Actors {
		if a.NPC != nil && !a.Removed && a.Kind == KNPC && !a.NPC.Dead && w.isBirthday(a) {
			bdays = append(bdays, firstName(a.Name))
		}
	}
	sort.Strings(bdays)
	if len(bdays) > 0 {
		out = append(out, "Many happy returns to "+andList(bdays)+"!")
	}
	if r := w.Realm; r != nil {
		var best *News
		for _, nw := range r.News {
			if nw.Delivered && nw.Arrive >= day-3 && nw.Arrive <= day && (best == nil || nw.Sal > best.Sal) {
				best = nw
			}
		}
		if best != nil {
			out = append(out, "Word from afar: "+strings.TrimSuffix(best.Text, ".")+"!")
		}
	}
	if wk := w.currentWork(); wk != nil {
		if def := workDefFor(wk.Key); def != nil {
			var want []string
			for _, id := range sortedIDs(def.Needs) {
				if n := def.Needs[id] - wk.Have[id]; n > 0 {
					want = append(want, countName(id, n))
				}
			}
			if len(want) > 0 {
				out = append(out, fmt.Sprintf("For %s, the village still wants %s. See the notice board!", def.Short, andList(want)))
			}
		}
	}
	out = append(out, fmt.Sprintf("Tomorrow's weather: %s, says Gil Barrow!", strings.ToLower(OutlookNames[w.Weather.Tomorrow])))
	if len(out) > crierItems {
		out = out[:crierItems]
	}
	return out
}

// andList: "a", "a and b", "a, b and c".
func andList(s []string) string {
	switch len(s) {
	case 0:
		return ""
	case 1:
		return s[0]
	}
	return strings.Join(s[:len(s)-1], ", ") + " and " + s[len(s)-1]
}

// freeHandNear: a Warden on duty if one's free, else a free grown-up,
// nearest a place.
func (w *World) freeHandNear(x, y float64) *Actor {
	var best *Actor
	bd := math.Inf(1)
	for _, warden := range []bool{true, false} {
		for _, a := range w.Actors {
			n := a.NPC
			if n == nil || a.Removed || n.Dead || a.KO || a.Sleeping || a.Map != w.Over || isChild(a) || n.Companion || n.Conv != nil {
				continue
			}
			if (n.Role == RoleWarden) != warden {
				continue
			}
			if c := n.Act; c != nil && (!c.Interruptible || c.Kind == ActCeremony || c.Kind == ActFlee || c.Kind == ActRespond || c.Kind == ActPursue || c.Kind == ActVisit) {
				continue
			}
			blk := n.BlockAt(w.Hour())
			if blk == ActSleep || !warden && blk == ActWork && !w.IsRestDay() {
				continue
			}
			if d := dist(a.X, a.Y, x, y); d < bd {
				best, bd = a, d
			}
		}
		if best != nil {
			return best
		}
	}
	return nil
}

// crierTick: once a morning, send someone to cry the news.
func (w *World) crierTick() {
	h := w.Hour()
	if w.IsRestDay() || h < crierHour || h >= crierHour+1 || w.crierDay == w.today1() {
		return
	}
	x, y := tileCenter(crierSpot[0], crierSpot[1])
	a := w.freeHandNear(x, y)
	if a == nil {
		return // try again next minute
	}
	w.crierDay = w.today1()
	w.SetActivity(a, w.planCrier(a, w.crierNews()))
}

func (w *World) planCrier(a *Actor, news []string) *Activity {
	x, y := tileCenter(crierSpot[0], crierSpot[1])
	m := w.Over
	hear := func(t string) *Step {
		return &Step{Kind: SFx, Fx: func(w *World, a *Actor) bool {
			a.Say(t, 5)
			if p := w.Player; p != nil && p.Map == a.Map && dist(p.X, p.Y, a.X, a.Y) < 13*TS {
				w.Toast(firstName(a.Name)+" cries: "+t, 0xf0d890)
			}
			return true
		}}
	}
	// a few moments between cries, so each can be heard (and read)
	st := []*Step{goTo(m, x, y), {Kind: SFace, X: x, Y: y + 40},
		use(AnWave, HNone, 0.15, func(w *World, a *Actor) bool {
			w.Sound("handbell", a)
			return true
		}), hear("Oyez! Oyez! Oyez!"), waitS(3)}
	for _, t := range news {
		st = append(st, hear(t), waitS(4.5))
	}
	st = append(st, hear("May the Dawn keep the valley!"), waitS(2))
	act := newAct(ActPatrol, "crying the news", st...)
	act.Until = w.Clock + 75
	return act
}

// countName: "1 iron ingot", "4 iron ingots", "6 firewood", "3 river trout".
func countName(id ItemID, n int) string {
	name := lower(Items[id].Name)
	if n == 1 {
		return "1 " + name
	}
	return fmt.Sprintf("%d %s", n, pluralName(name))
}

// pluralName: English plural of an item name, by its last word.
func pluralName(name string) string {
	i := strings.LastIndex(name, " ")
	head, last := name[:i+1], name[i+1:]
	switch last {
	case "firewood", "wood", "ore", "flour", "wheat", "milk", "honey", "stone", "rope", "salt", "seeds", "herbs",
		"cloth", "leather", "water", "ale", "mead", "cider", "garlic", "trout", "salmon", "pike", "perch", "burbot",
		"venison", "meat", "rabbit", "berries", "strawberries", "beans", "mushrooms", "hazelnuts", "food", "jam", "butter":
		return name
	case "loaf":
		return head + "loaves"
	case "knife":
		return head + "knives"
	case "leaf":
		return head + "leaves"
	}
	switch {
	case strings.HasSuffix(last, "s"), strings.HasSuffix(last, "sh"), strings.HasSuffix(last, "ch"), strings.HasSuffix(last, "x"):
		return name + "es"
	case strings.HasSuffix(last, "y") && len(last) > 1 && !strings.ContainsRune("aeiou", rune(last[len(last)-2])):
		return name[:len(name)-1] + "ies"
	}
	return name + "s"
}
