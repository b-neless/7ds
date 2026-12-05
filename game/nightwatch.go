package game

import "fmt"

// The night watch. The Warden on the night shift calls the hours as he
// walks his round: a shake of the handbell and "Midnight, and all's
// well!", or raining, or snowing, or a fog come down; a cold clear night
// in winter is "a hard frost". If he's seen wolves about that night he
// says so, and tells folk to bar their doors. You hear it if you're out,
// or lying awake near a window.

var hourWords = map[int]string{22: "Ten o'clock", 23: "Eleven o'clock", 0: "Midnight", 1: "One o'clock", 2: "Two o'clock", 3: "Three o'clock", 4: "Four o'clock", 5: "Five o'clock"}

// watchCall: what the watch cries at this hour.
func (w *World) watchCall(h int) string {
	when, ok := hourWords[h]
	if !ok {
		return ""
	}
	wt := w.Weather
	switch {
	case w.wolvesAbout():
		return when + ", and wolves about! Bar your doors!"
	case wt.Snow > 0.2:
		return when + ", and snowing!"
	case wt.Raining():
		return when + ", and raining!"
	case wt.Fog > 0.4:
		return when + ", and a fog come down!"
	case w.Season() == 3 && wt.Cloud < 0.4:
		return when + ", a hard frost, and all's well!"
	}
	return when + ", and all's well!"
}

// wolvesAbout: wolves near the village tonight (a raid, or wolves come in
// close; the packs out in the far woods are no news).
func (w *World) wolvesAbout() bool {
	for _, a := range w.Actors {
		if a.Wolf != nil && !a.Removed && a.HP > 0 && a.Map == w.Over && (a.Mon != nil && a.Mon.Raid || dist(a.X, a.Y, 60*TS, 45*TS) < 24*TS) {
			return true
		}
	}
	return false
}

// theWatch: the Warden on the night round, out on the streets.
func (w *World) theWatch() *Actor {
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Role != RoleWarden || a.Removed || n.Dead || a.Sleeping || a.KO || a.Map != w.Over || n.Act == nil || n.Act.Kind != ActWork {
			continue
		}
		if w.BuildingAt(a.Map, a.X, a.Y) != nil {
			continue // at the desk in the post
		}
		return a
	}
	return nil
}

// watchTick runs each game minute: on the hour, through the night, the
// watch calls it.
func (w *World) watchTick() {
	if int(w.Clock)%60 != 0 {
		return
	}
	h := int(w.Hour())
	call := w.watchCall(h)
	if call == "" || w.lastWatch == w.Clock {
		return
	}
	a := w.theWatch()
	if a == nil {
		return
	}
	w.lastWatch = w.Clock
	a.Say(call, 4)
	w.Sound("handbell", a)
	if p := w.Player; p != nil && !p.Sleeping && p.Map == w.Over && dist(a.X, a.Y, p.X, p.Y) > 14*TS && dist(a.X, a.Y, p.X, p.Y) < 30*TS {
		// further off: you hear it rather than see it
		w.Toast(fmt.Sprintf("Far off, the watch calls: \"%s\"", call), 0xb0b8d0)
	}
}
