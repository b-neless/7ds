package game

// Dressing for the weather. When it turns cold or wet, villagers put on a
// cloak, and in rain or snow pull up a hood if they've no hat; when it
// clears they take them off again. It's only clothes: their saved look is
// always the plain one.

// cloakColours: plain wool, chosen per person so the square isn't all one
// colour.
var cloakColours = []uint32{0x6a4a32, 0x4a5a3a, 0x3a4a5e, 0x6a3a32, 0x5a5048, 0x3e3a4a}

// foulWeather: cloak weather.
func (w *World) foulWeather() (cloak, hood bool) {
	wet := w.Weather.Raining() || w.Weather.Snow > 0.1
	cold := w.Season() == 3 || w.Season() == 2 && w.Hour() < 8
	return wet || cold, wet
}

// weatherLook: someone's plain look, dressed for the weather.
func weatherLook(l Look, id int, hood bool) Look {
	if !l.Cape {
		l.Cape = true
		l.CapeC = cloakColours[id%len(cloakColours)]
	}
	if hood && l.Hat == HatNone {
		l.Hat = HatHood
		l.HatC = l.CapeC
	}
	return l
}

// dressForWeather: everyone checks the sky (hourly).
func (w *World) dressForWeather() {
	cloak, hood := w.foulWeather()
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Kind != KNPC || a.Removed || n.Dead || a.Sheet == nil {
			continue
		}
		if n.dressed && a.Sheet != n.foulSheet {
			// someone else changed their look (they grew up, say): start
			// again from that
			n.dressed = false
		}
		plain := a.Sheet
		if n.dressed {
			plain = n.plainSheet
		}
		want := plain.Look
		if cloak {
			want = weatherLook(want, a.ID, hood)
		}
		if n.CloakLent {
			want.Cape = false // you've got it
		}
		if it := Items[n.WearsLent]; it != nil && it.Look != nil && a.Inv.Count(n.WearsLent) > 0 {
			it.Look(&want) // what you lent them, on them
		}
		if want == plain.Look {
			if n.dressed {
				a.Sheet, n.dressed = plain, false
			}
			continue
		}
		n.plainSheet = plain
		if n.foulSheet == nil || n.foulSheet.Look != want {
			n.foulSheet = NewSheet(want)
		}
		a.Sheet, n.dressed = n.foulSheet, true
	}
}

// plainLook: what to save.
func plainLook(a *Actor) Look {
	if n := a.NPC; n != nil && n.dressed && n.plainSheet != nil && a.Sheet == n.foulSheet {
		return n.plainSheet.Look
	}
	return a.Sheet.Look
}
