package game

// Dreams. Now and then a night's sleep leaves a dream behind, told in the
// morning's summary of the day. What you dream follows your life: the
// friends you've buried, the one you married, the flood, the old pike,
// your wounds, a cold house, a skinful of ale, or just the season.

// dreamLine: last night's dream, or "" (most nights you don't remember).
func (w *World) dreamLine() string {
	p := w.Player
	if p == nil || p.P == nil {
		return ""
	}
	r := w.amb()
	if !r.Chance(0.4) {
		return ""
	}
	pd := p.P
	var cands []string
	add := func(s ...string) { cands = append(cands, s...) }
	if drunkLevel(pd.Drink) >= 2 {
		add("You dreamt the Kettle was a boat, rowing itself down the Wend, and nobody would tell you where to.",
			"You dreamt of a goat that could talk, and talked only of taxes.")
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Dead && a.NPC.R(p.ID).Aff >= 30 {
			n := firstName(a.Name)
			add("You dreamt of "+n+", laughing at the Kettle as if nothing had happened. You woke missing them.",
				"You dreamt "+n+" was calling you from across the square, but you couldn't hear the words.")
			break
		}
	}
	if pd.Spouse != 0 {
		if sp := w.actorByID(pd.Spouse); sp != nil {
			add("You dreamt of " + firstName(sp.Name) + " on the day you met, and woke smiling.")
		}
	}
	if w.flooding() {
		add("You dreamt the water came up over the floor and round the bed, cold and quiet, and fish swam past the door.")
	}
	if w.LegendCaught {
		add("You dreamt of the Old King of the Wend, turning slow in green water, watching you.")
	}
	if inj := pd.Injury; inj.Bleed > 0 || inj.Arm > 0 || inj.Leg > 0 || inj.Head > 0 {
		add("You dreamt of teeth in the dark and running, and woke with your heart going.")
	}
	if w.Season() == 3 && pd.Needs.Warmth < 40 {
		add("You dreamt you were lost in the snow, and the lights of the village kept moving away.")
	}
	switch w.Season() {
	case 0:
		add("You dreamt of running through the orchard in blossom, the petals coming down like snow.",
			"You dreamt of the river in spate, loud as a crowd.")
	case 1:
		add("You dreamt of swimming the Wend on a hot day, the water green and gold.",
			"You dreamt of the Midsummer Games, and you were winning, and then you were flying.")
	case 2:
		add("You dreamt of apples, more than you could carry, rolling down the lane.",
			"You dreamt of geese going over, calling, and wanting to go with them.")
	case 3:
		add("You dreamt of snow falling inside the house, soft and warm, settling on the table.",
			"You dreamt of lanterns rising into the dark, more than there are stars.")
	}
	return cands[r.Intn(len(cands))]
}
