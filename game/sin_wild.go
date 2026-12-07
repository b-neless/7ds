package game

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// SIN's wildlife and furniture inspectors (FIXES §86, §88, §89): the real
// numbers of the valley's animals part by part, why one animal is doing
// what it's doing, what one bird is about, and everything about a piece of
// furniture. They read the simulation; they change nothing.

func init() {
	reg("Ecology", "eco regions", "eco regions [species]", "The wildlife census part by part of the valley: each kind's living animals (grown and young), how crowded against what the land holds, the food standing, the birds here and away, those in people's keeping, and this year's births and deaths. Every figure counts real animals.", false, func(c *sinCtx, a []string) (string, error) {
		only := -1
		if len(a) > 0 {
			si, err := parseSpecies(strings.Join(a, " "))
			if err != nil {
				return "", err
			}
			only = si
		}
		return c.w.wildCensus(only), nil
	})
	reg("Ecology", "eco why", "eco why [id]", "Why the animal nearest you (or by record number) is doing what it's doing: what it's after, how fed it is, who it's afraid of and how far off it would run from each, who it's used to, its range and den, how it's moving, and what it remembers.", false, func(c *sinCtx, a []string) (string, error) {
		an, err := c.ecoAnimal(a)
		if err != nil {
			return "", err
		}
		return c.w.wildWhy(an), nil
	})
	reg("Ecology", "eco bird", "eco bird", "The bird nearest you: its kind, its own place, what it's doing and why, its flock, who it's used to, and whether you can see it.", false, func(c *sinCtx, a []string) (string, error) {
		p := c.w.Player
		var best *LiveBird
		bd := math.MaxFloat64
		for _, b := range c.w.Birdfolk {
			if d := dist(b.X, b.Y, p.X, p.Y); d < bd {
				best, bd = b, d
			}
		}
		if best == nil || p.Map != c.w.Over {
			return "", errors.New("no birds about (they're in the valley, out of doors)")
		}
		return c.w.birdWhy(best), nil
	})
	reg("Debug", "furniture", "furniture", "The piece of furniture nearest you: what it is and its model, where it stands and which way, its size and what it blocks, where people sit or lie at it, who's in it, its condition and whose it is, and anything wrong with how it's placed.", false, func(c *sinCtx, a []string) (string, error) {
		p := c.w.Player
		var best *Object
		bd := 4.0 * TS
		for _, o := range p.Map.Objects {
			if o.Hidden || !isFurniture(o) {
				continue
			}
			if d := dist(o.X, o.Y, p.X, p.Y); d < bd {
				best, bd = o, d
			}
		}
		if best == nil {
			return "", errors.New("no furniture within four paces")
		}
		return c.w.furnitureReport(best), nil
	})
}

// isFurniture: the things people sit, lie, eat, keep and work at.
func isFurniture(o *Object) bool {
	switch o.Kind {
	case OTree, OBush, ORock, OCrop, OGarden, OFishSpot, OGlint, ORubble, ODig, OCave:
		return false
	}
	return true
}

// wildCensus: each part of the valley, every kind counted from the animals
// themselves.
func (w *World) wildCensus(only int) string {
	ec := w.eco()
	var b strings.Builder
	day := ec.Day
	young := func(a *Animal) bool {
		return float64(day-int(a.Born)) < Species[a.Sp].Maturity*DaysPerYear
	}
	fmt.Fprintf(&b, "Wildlife census, day %d of the country. Counts are of living animals on record (species definitions aside).\n", ec.dayNo(day))
	type tally struct{ adult, young int }
	per := map[[2]int]*tally{}
	for _, a := range ec.Animals {
		if !a.alive() {
			continue
		}
		k := [2]int{int(a.Region), int(a.Sp)}
		t := per[k]
		if t == nil {
			t = &tally{}
			per[k] = t
		}
		if young(a) {
			t.young++
		} else {
			t.adult++
		}
	}
	onMap := map[int32]bool{}
	below := 0
	for _, x := range w.Actors {
		if r := actorRec(x); r != 0 && !x.Removed {
			onMap[r] = true
			if underground(x) {
				below++
			}
		}
	}
	for ri, rg := range ec.Regions {
		if !rg.Valley || ri >= 9 {
			continue
		}
		area := float64((rg.X1 - rg.X0) * (rg.Y1 - rg.Y0))
		fmt.Fprintf(&b, "\n%s (%d×%d tiles; meadow %.0f, forest %.0f, water %.0f, gardens %.0f)\n", rg.Name, rg.X1-rg.X0, rg.Y1-rg.Y0, rg.Meadow, rg.Forest, rg.Water, rg.Garden)
		fmt.Fprintf(&b, "  Food standing: grass %.0f, browse %.0f, beetles and worms %.0f, pond %.0f, seed %.0f, flies %.0f, mice %.0f, carrion %.0f\n",
			rg.Grass, rg.Browse, rg.Bugs, rg.Pond, rg.Seeds, rg.Flies, rg.Mice, rg.Carrion)
		for si, sp := range Species {
			if only >= 0 && si != only {
				continue
			}
			if sp.Aggregate {
				if n := rg.Agg[si]; n >= 1 {
					fmt.Fprintf(&b, "  %-12s about %.0f (counted, not named)\n", sp.Plural, n)
				}
				continue
			}
			t := per[[2]int{ri, si}]
			if t == nil {
				continue
			}
			room := math.Max(1, rg.habitat(sp)*crowdOf(sp, rg))
			n := t.adult + t.young
			seen := 0
			for _, a := range ec.Animals {
				if a.alive() && int(a.Region) == ri && int(a.Sp) == si && onMap[a.ID] {
					seen++
				}
			}
			sick := ""
			if rg.Sick[si] > int32(day) {
				sick = ", SICKNESS among them"
			}
			fmt.Fprintf(&b, "  %-12s %3d (%d grown, %d young) · %.1f per 100 tiles · %.0f%% of what the land holds · %d on the map%s\n",
				sp.Plural, n, t.adult, t.young, float64(n)/area*100, float64(n)/room*100, seen, sick)
		}
		var bs []string
		tot, away := 0.0, 0.0
		for bi, s := range rg.Birds {
			if only >= 0 {
				break
			}
			tot += s.count()
			away += s.Away
			if c := s.count(); c >= 1 {
				bs = append(bs, fmt.Sprintf("%s %.0f", Birds[bi].Plural, c))
			}
		}
		if len(bs) > 0 {
			sort.Strings(bs)
			fmt.Fprintf(&b, "  Birds %.0f (%.0f away for the season): %s\n", tot, away, strings.Join(bs, ", "))
		}
	}
	// the valley's whole, the year so far, and those kept
	if y := ec.year; y != nil {
		b.WriteString("\nThis year in the valley and beyond:\n")
		for si, sp := range Species {
			if only >= 0 && si != only || sp.Aggregate {
				continue
			}
			dead := y.Starved[si] + y.Killed[si] + y.Hunted[si] + y.Old[si] + y.Ill[si] + y.Other[si]
			if y.Births[si] == 0 && dead == 0 {
				continue
			}
			fmt.Fprintf(&b, "  %-12s %d born, %d died (starved %d, killed %d, hunted %d, old %d, sick %d, other %d)\n",
				sp.Plural, y.Births[si], dead, y.Starved[si], y.Killed[si], y.Hunted[si], y.Old[si], y.Ill[si], y.Other[si])
		}
	}
	kept := map[int]int{}
	for _, a := range ec.Kept {
		if a.alive() {
			kept[int(a.Sp)]++
		}
	}
	if len(kept) > 0 {
		var ks []string
		for si, n := range kept {
			ks = append(ks, fmt.Sprintf("%s %d", Species[si].Plural, n))
		}
		sort.Strings(ks)
		fmt.Fprintf(&b, "In people's keeping: %s\n", strings.Join(ks, ", "))
	}
	fmt.Fprintf(&b, "On the map now: %d animals (%d down their burrows); birds in the valley: %d, %d of them about you.",
		len(onMap), below, len(w.Birdfolk), len(w.LiveBirds))
	return b.String()
}

// wildWhy: why an animal is doing what it's doing.
func (w *World) wildWhy(an *Animal) string {
	ec := w.eco()
	sp := Species[an.Sp]
	var b strings.Builder
	name := an.Name
	if name == "" {
		name = "a " + strings.ToLower(sp.Name)
	}
	fmt.Fprintf(&b, "%s, record %d, %s, in %s\n", name, an.ID, map[uint8]string{0: "female", 1: "male"}[an.Sex], ec.Regions[an.Region].Name)
	fmt.Fprintf(&b, "Hunger: body condition %.2f (1 well fed); hurt %.2f", an.Fed, an.Hurt)
	if an.Sick > int32(ec.Day) {
		b.WriteString("; ill")
	}
	b.WriteString("\n")
	if an.Home != 0 {
		if h := ec.HomeOf(an.Home); h != nil {
			fmt.Fprintf(&b, "Den or nest: %s at tile %d, %d\n", homeNames[h.Kind], h.TX, h.TY)
		}
	}
	var x *Actor
	for _, a := range w.Actors {
		if actorRec(a) == an.ID && !a.Removed {
			x = a
			break
		}
	}
	if x == nil || x.Wild == nil {
		b.WriteString("Not on the map just now: it lives on in the country's count (where it is, it does as its kind does there).")
		return b.String()
	}
	wl := x.Wild
	wsp := &wildSpeciesList[wl.Kind]
	// what it's after
	goal := "standing about"
	switch {
	case wl.Under:
		goal = fmt.Sprintf("down its burrow (up again in %.0f s at the earliest", math.Max(0, wl.underT))
		if w.rabbitResting(x) {
			goal += "; it's a resting hour, so it stays below"
		}
		goal += ")"
	case wl.Mood == wsFlee && wl.Watch != nil:
		goal = fmt.Sprintf("running from %s, %.0f s so far", wl.Watch.Name, wl.runT)
	case wl.Mood == wsAlert && wl.Watch != nil:
		goal = fmt.Sprintf("stopped, head up, watching %s (%.1f s)", wl.Watch.Name, wl.alertT)
	case wl.Mood == wsCurious && wl.Watch != nil:
		goal = fmt.Sprintf("creeping nearer to see what %s is", wl.Watch.Name)
	case wl.chargeT > 0:
		goal = "charging"
	case wl.graze:
		goal = "grazing"
	case x.Moving:
		goal = fmt.Sprintf("wandering toward tile %d, %d", int(wl.tx)/TS, int(wl.ty)/TS)
	}
	fmt.Fprintf(&b, "Now: %s · mood %s\n", goal, wildMoodNames[max(0, min(wl.Mood, len(wildMoodNames)-1))])
	fmt.Fprintf(&b, "Moving: %v, facing %d, at %.0f, %.0f (tile %d, %d); its range is round tile %d, %d, %.1f tiles off it\n",
		x.Moving, x.Dir, x.X, x.Y, int(x.X)/TS, int(x.Y)/TS, int(wl.HomeX)/TS, int(wl.HomeY)/TS, dist(x.X, x.Y, wl.HomeX, wl.HomeY)/TS)
	fmt.Fprintf(&b, "Fear: wariness %.2f (learned), boldness %.2f (its nature); its kind runs at %.0f\n", wl.Wary, wildBold(x), wsp.Flee)
	// who it's keeping an eye on
	type threat struct {
		a       *Actor
		d, r, k float64
	}
	var ts []threat
	for _, o := range w.Actors {
		if o == x || o.Map != x.Map || o.Removed {
			continue
		}
		if o != w.Player && o.NPC == nil && o.Kind != KWolf && !(o.Pet != nil && o.Pet.Kind == PetDog) && o.Horse == nil {
			continue
		}
		d := dist(x.X, x.Y, o.X, o.Y)
		if d > wsp.Flee*4.5 {
			continue
		}
		reach := w.wildReach(x, o, wsp)
		ts = append(ts, threat{o, d, reach, d / reach})
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].k < ts[j].k })
	if len(ts) == 0 {
		b.WriteString("Threats: nobody near enough to notice\n")
	}
	for i, t := range ts {
		if i >= 6 {
			break
		}
		will := "noticed, not minded"
		switch {
		case t.k < 1:
			will = "near enough to run from"
		case t.k < 2.4:
			will = "near enough to watch"
		}
		fmt.Fprintf(&b, "Threat: %s %.1f tiles off, would run at %.1f (pace %.2f, used to them %.2f): %s\n",
			t.a.Name, t.d/TS, t.r/TS, moverPace(t.a), w.wildFamOf(x, t.a), will)
	}
	if len(an.Fam) > 0 {
		var fs []string
		for _, f := range an.Fam {
			who := fmt.Sprintf("#%d", f.Who)
			for _, o := range w.Actors {
				if o.ID == f.Who {
					who = o.Name
				}
			}
			fs = append(fs, fmt.Sprintf("%s %.2f", who, f.Fam))
		}
		fmt.Fprintf(&b, "Used to: %s\n", strings.Join(fs, ", "))
	} else {
		b.WriteString("Used to: nobody\n")
	}
	fmt.Fprintf(&b, "Remembers: caution of people %.2f", an.Caution)
	if an.Hurt > 0 {
		b.WriteString(", being hurt")
	}
	return b.String()
}

var birdStateNames = map[int]string{lbPerch: "perched", lbGround: "on the ground", lbFly: "flying", lbSoar: "soaring", lbHover: "hovering", lbStoop: "dropping on prey", lbSwim: "swimming", lbWade: "wading", lbSweep: "hawking low for flies"}

// birdWhy: what a bird is doing and why.
func (w *World) birdWhy(b *LiveBird) string {
	bd := Birds[b.Sp]
	var s strings.Builder
	rg := "?"
	if w.Eco != nil && b.Region >= 0 && b.Region < len(w.Eco.Regions) {
		rg = w.Eco.Regions[b.Region].Name
	}
	fmt.Fprintf(&s, "A %s (bird %d) of %s; its place is round tile %d, %d, %.1f tiles off it\n", bd.Name, b.ID, rg, int(b.HomeX)/TS, int(b.HomeY)/TS, dist(b.X, b.Y, b.HomeX, b.HomeY)/TS)
	what := birdStateNames[b.State]
	switch {
	case b.Roost:
		what += ", asleep on its roost"
	case b.Leaving:
		what += ", off out of the valley"
	case b.State == lbFly:
		what += fmt.Sprintf(" to tile %d, %d, to be %s there (%.1f s of %.1f; %.0f higher to clear what's between)",
			int(b.TX)/TS, int(b.TY)/TS, birdStateNames[b.Next], b.T, b.Dur, b.Lift)
	case b.Food != nil:
		what += ", feeding"
	}
	if b.Twig {
		what += "; carrying stuff for its nest"
	}
	if b.Bathe > 0 {
		what += "; bathing"
	}
	fmt.Fprintf(&s, "Now: %s · %.0f above the ground at tile %d, %d\n", what, b.H-w.Over.GroundY(b.X, b.Y), int(b.X)/TS, int(b.Y)/TS)
	if b.Flock != 0 {
		n := 0
		for _, o := range w.Birdfolk {
			if o.Flock == b.Flock {
				n++
			}
		}
		fmt.Fprintf(&s, "Flock %d: %d birds\n", b.Flock, n)
	} else {
		s.WriteString("Goes about on its own or with its mate\n")
	}
	if w.buildingNest(b) {
		s.WriteString("Its kind has a nest going up about its place\n")
	}
	if len(b.Fam) > 0 {
		var fs []string
		for _, f := range b.Fam {
			who := fmt.Sprintf("#%d", f.Who)
			for _, o := range w.Actors {
				if o.ID == f.Who {
					who = o.Name
				}
			}
			fs = append(fs, fmt.Sprintf("%s %.2f", who, f.Fam))
		}
		fmt.Fprintf(&s, "Used to: %s\n", strings.Join(fs, ", "))
	}
	near := false
	for _, l := range w.LiveBirds {
		if l == b {
			near = true
		}
	}
	fmt.Fprintf(&s, "Watched moment by moment: %v · can be seen from where you are: %v", near, w.birdVisible(b))
	return s.String()
}

// furnitureReport: everything about a piece of furniture, and anything wrong
// with how it stands.
func (w *World) furnitureReport(o *Object) string {
	var b strings.Builder
	m := o.Map
	fmt.Fprintf(&b, "%s #%d (kind %d)", o.Label(), o.ID, o.Kind)
	if o.Kind == OBed {
		fmt.Fprintf(&b, ", a %s", bedKindNames[w.bedKindOf(o)])
		if bedDouble(o) {
			b.WriteString(" for two")
		}
	}
	if o.Art != nil && len(o.Art.Frames) > 0 {
		f := o.Art.Frames[0]
		fmt.Fprintf(&b, "; picture %d×%d px, standing on %d, %d", f.W, f.H, o.Art.OX, o.Art.OY)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "At %.0f, %.0f on %s (tile %d, %d); turned %d\n", o.X, o.Y, m.ID, o.TX, o.TY, o.PlacedDir)
	fmt.Fprintf(&b, "Footprint %d×%d tiles; blocks the way: %v\n", o.TW, o.TH, o.Solid())
	for i, sp := range o.Spots {
		who := "free"
		if sp.Res != nil {
			who = "kept for " + sp.Res.Name
		}
		fmt.Fprintf(&b, "Place %d: %s at %.0f, %.0f facing %d (%s)\n", i, [...]string{"sit", "sleep", "use", "customer", "keeper"}[min(int(sp.Kind), 4)], o.X+sp.DX, o.Y+sp.DY, sp.Dir, who)
	}
	var in []string
	for _, a := range w.Actors {
		if a.Seat == o && !a.Removed {
			st := "sitting"
			if a.Sleeping {
				st = "asleep"
			}
			in = append(in, fmt.Sprintf("%s (%s, spot %d)", a.Name, st, a.SeatSpot))
		}
	}
	if len(in) > 0 {
		fmt.Fprintf(&b, "In it: %s\n", strings.Join(in, ", "))
	} else {
		b.WriteString("Nobody in it\n")
	}
	cond := []string{}
	if o.MaxHP > 0 {
		cond = append(cond, fmt.Sprintf("sound %.0f of %.0f", o.HP, o.MaxHP))
	}
	if o.Lit {
		cond = append(cond, "lit")
	}
	if o.Foul {
		cond = append(cond, "foul")
	}
	if len(o.Items) > 0 {
		n := 0
		for _, c := range o.Items {
			n += c
		}
		cond = append(cond, fmt.Sprintf("%d things in it", n))
	}
	if len(cond) == 0 {
		cond = append(cond, "as it should be")
	}
	fmt.Fprintf(&b, "Condition: %s\n", strings.Join(cond, ", "))
	whose := "nobody's in particular"
	switch {
	case o.Owner != nil:
		whose = o.Owner.Name + "'s"
	case o.Placed:
		whose = "yours (you set it there)"
	case o.Bld >= 0 && o.Bld < len(w.Buildings):
		if bl := w.Buildings[o.Bld]; bl != nil {
			whose = "part of " + bl.Name
		}
	}
	fmt.Fprintf(&b, "Whose: %s\n", whose)
	probs := w.furnitureProblems(o)
	if len(probs) == 0 {
		b.WriteString("Placement: sound (on the floor, clear of the walls and of everything else)")
	} else {
		b.WriteString("Placement problems: " + strings.Join(probs, "; "))
	}
	return b.String()
}

// furnitureProblems: what's wrong with where a piece stands: in a wall or
// off the floor, over another piece, a place to sit or lie that nobody can
// get to (FIXES §22, §86).
func (w *World) furnitureProblems(o *Object) []string {
	var out []string
	m := o.Map
	if !o.Solid() {
		return nil
	}
	for ty := o.TY; ty < o.TY+o.TH; ty++ {
		for tx := o.TX; tx < o.TX+o.TW; tx++ {
			t := m.At(tx, ty)
			if t.IsWater() || t == TWall || tx < 0 || ty < 0 || tx >= m.W || ty >= m.H {
				out = append(out, fmt.Sprintf("tile %d, %d isn't floor", tx, ty))
			}
		}
	}
	for _, q := range m.Objects {
		if q == o || q.Hidden || !q.Solid() || q.Kind == OTree && o.Kind == OTree {
			continue
		}
		if q.TX < o.TX+o.TW && o.TX < q.TX+q.TW && q.TY < o.TY+o.TH && o.TY < q.TY+q.TH {
			out = append(out, fmt.Sprintf("over %s #%d", q.Label(), q.ID))
		}
	}
	for i, sp := range o.Spots {
		x, y := o.X+sp.DX, o.Y+sp.DY
		tx, ty := int(x)/TS, int(y)/TS
		// a place in the piece itself (a bed, a bench) is reached from beside it
		inside := tx >= o.TX && tx < o.TX+o.TW && ty >= o.TY && ty < o.TY+o.TH
		if inside {
			ok := false
			for _, d := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}, {1, 1}, {-1, 1}} {
				for k := 1; k <= max(o.TW, o.TH); k++ {
					nx, ny := tx+d[0]*k, ty+d[1]*k
					if !(nx >= o.TX && nx < o.TX+o.TW && ny >= o.TY && ny < o.TY+o.TH) {
						if m.Walkable(nx, ny) {
							ok = true
						}
						break
					}
				}
			}
			if !ok {
				out = append(out, fmt.Sprintf("place %d can't be got to", i))
			}
		} else if !m.Walkable(tx, ty) {
			out = append(out, fmt.Sprintf("place %d stands in something", i))
		}
	}
	return out
}
