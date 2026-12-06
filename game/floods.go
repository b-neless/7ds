package game

// Spring floods. After a long soaking in spring (four hours and more of
// heavy rain in a day) the Wend comes up over its banks: the low meadows
// beside the shallows go under, a few squares a minute as the water
// rises, and stay under till a couple of days after the rain has
// stopped, when the river draws back to its bed. Villagers talk of
// nothing else (and Wen goes quiet), the crier warns folk off the banks,
// the children are kept from the water, and a boat can be rowed out over
// the drowned grass. The flood plain is fixed when the world is made, so
// a loaded game knows what to drain back to.

const (
	floodRainNeeded = 240 // minutes of heavy rain in a day that bring it up
	floodDays       = 2   // days it stays up after the rain stops
	floodRate       = 6   // squares a minute as it rises or falls
)

// notePlain marks the low meadow beside the shallows that floods.
func (w *World) notePlain() {
	m := w.Over
	w.plain = nil
	near := func(x, y int) bool {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if m.In(x+dx, y+dy) && m.At(x+dx, y+dy) == TWater {
					return true
				}
			}
		}
		return false
	}
	for i, t := range m.T {
		x, y := i%m.W, i/m.W
		if t != TGrass || m.Height[i] != 0 || m.BldAt(x, y) >= 0 || m.Block[i] > 0 || !near(x, y) {
			continue
		}
		if w.objAtTile(m, x, y) != nil || m.PortalAt(x, y) != nil {
			continue
		}
		w.plain = append(w.plain, int32(i))
	}
}

// flooding: the Wend is over its banks (or on its way).
func (w *World) flooding() bool { return w.FloodUntil > 0 }

// floodTick runs once a game minute.
func (w *World) floodTick() {
	if w.Over == nil || len(w.plain) == 0 {
		return
	}
	day := w.today1()
	if w.floodDay != day {
		w.floodDay, w.floodRain = day, 0
	}
	if w.Season() == 0 && w.Weather.Rain >= 0.7 {
		w.floodRain++
	}
	if w.flooding() && w.greatFloodRain() && !w.env().GreatNow {
		w.env().GreatNow = true // twice the soaking: a great flood (environment.go)
		w.PostNotice("Day " + itoa(w.Day()) + ": The Wend is higher than anyone living has seen it.")
	}
	switch {
	case !w.flooding() && float64(w.floodRain) >= float64(floodRainNeeded)/w.cond().disasterFactor() && w.Season() == 0:
		w.FloodUntil = day + floodDays
		w.floodNews()
	case w.flooding() && w.Weather.Raining() && w.Season() == 0:
		w.FloodUntil = max(w.FloodUntil, day+floodDays) // still coming down
	case w.flooding() && (day >= w.FloodUntil || w.Season() != 0):
		if w.drain(floodRate) == 0 {
			w.FloodUntil = 0
			w.Toast("The Wend has gone back to its bed. The meadows are mud and drowned grass.", 0xb0c8d8)
			w.strandFlotsam() // driftwood and what it carried off (flood_salvage.go)
			if w.env().GreatNow {
				w.env().GreatNow = false
				w.scourBanks()
			}
		}
		return
	}
	if w.flooding() {
		w.rise(floodRate)
	}
}

// occupied: someone's standing on or beside the square (the water comes
// up round them, not over them).
func (w *World) occupied(m *Map, x, y int) bool {
	for _, a := range w.Actors {
		if a.Map != m || a.Removed || a.Boat != nil || a.InBoat != nil {
			continue
		}
		ax, ay := a.TileXY()
		if abs(ax-x) <= 1 && abs(ay-y) <= 1 {
			return true
		}
	}
	return false
}

// rise floods up to n more squares of the plain, nearest the river first.
func (w *World) rise(n int) int {
	m := w.Over
	done := 0
	for _, i := range w.plain {
		if done >= n {
			break
		}
		x, y := int(i)%m.W, int(i)/m.W
		if m.T[i] != TGrass {
			continue
		}
		// only next to water already: it creeps out from the bank
		wet := false
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if m.At(x+d[0], y+d[1]) == TWater {
				wet = true
			}
		}
		if !wet || w.occupied(m, x, y) || w.objAtTile(m, x, y) != nil {
			continue
		}
		w.SetTile(m, x, y, TWater)
		done++
	}
	if done > 0 {
		m.ver++
	}
	return done
}

// drain gives back up to n squares of the plain; it returns how many
// were still under.
func (w *World) drain(n int) int {
	m := w.Over
	under, done := 0, 0
	for k := len(w.plain) - 1; k >= 0; k-- {
		i := w.plain[k]
		if m.T[i] != TWater {
			continue
		}
		under++
		if done < n {
			w.SetTile(m, int(i)%m.W, int(i)/m.W, TGrass)
			done++
		}
	}
	if done > 0 {
		m.ver++
	}
	return under
}

// applyFlood squares the plain with the flood (a loaded game): drained if
// the flood's over.
func (w *World) applyFlood() {
	if w.flooding() || w.Over == nil {
		return
	}
	for w.drain(1<<30) > 0 {
	}
}

func (w *World) floodNews() {
	w.Toast("The Wend is over its banks! The low meadows are going under.", 0xb0c8d8)
	w.PostNotice("Day " + itoa(w.Day()) + ": The Wend is in flood. Keep children and beasts from the banks until it goes down.")
	for _, a := range w.Actors {
		if a.NPC != nil && !a.Removed && a.Map == w.Over && !a.Sleeping && w.amb().Chance(0.3) {
			if a.Name == "Wen Lo" {
				a.Say("Same as the year she went.", 4)
			} else {
				a.Say(pickAmb(w, "The Wend's over the meadows!", "Look at the water!", "Keep the little ones back from it."), 3)
			}
		}
	}
}

// floodRemark: what folk say about it.
func (w *World) floodRemark() string {
	if !w.flooding() {
		return ""
	}
	return pickAmb(w, "Have you seen the river? Right over the meadows.", "My gran says it came up to the square once.", "Don't go near the banks while it's up.", "It'll go down. It always goes down.")
}
