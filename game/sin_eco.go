package game

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// SIN's ecology tools: look into the country's animals, trace a family,
// and (as an admin, openly) change things. Nothing here happens to the
// ecology on its own: these are powers the player uses.

func init() {
	reg("Ecology", "eco census", "eco census", "Every species: how many in the country and in the valley, and how each stands.", false, func(c *sinCtx, a []string) (string, error) {
		ec := c.w.eco()
		var b strings.Builder
		yr := strings.Join(ec.Clim.Words(), ", ")
		if yr == "" {
			yr = "a fair year"
		}
		fmt.Fprintf(&b, "Day %d of the country (%s).\n", ec.dayNo(ec.Day), yr)
		for si, sp := range Species {
			fmt.Fprintf(&b, "%-10s %5d (%d in the valley)  %s\n", sp.Name, ec.Living(si, false), ec.Living(si, true), ec.BeastStatus(si))
		}
		return strings.TrimRight(b.String(), "\n"), nil
	})
	reg("Ecology", "eco species", "eco species <name>", "A species in detail: numbers, condition, this year's births and deaths.", false, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		si, err := parseSpecies(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		ec := c.w.eco()
		sp := Species[si]
		var b strings.Builder
		fmt.Fprintf(&b, "%s: %d alive (%d in the valley), %s. Average condition %.2f.\n", sp.Name, ec.Living(si, false), ec.Living(si, true), ec.BeastStatus(si), ec.FedOf(si))
		if y := ec.year; y != nil {
			fmt.Fprintf(&b, "This year: %d born; died %d starved, %d killed by hunters, %d hunted by people, %d of age, %d of sickness, %d otherwise.\n",
				y.Births[si], y.Starved[si], y.Killed[si], y.Hunted[si], y.Old[si], y.Ill[si], y.Other[si])
		}
		var regs []string
		for ri, rg := range ec.Regions {
			n := 0
			for _, x := range ec.Animals {
				if x.alive() && int(x.Sp) == si && int(x.Region) == ri {
					n++
				}
			}
			if n > 0 {
				regs = append(regs, fmt.Sprintf("%s %d", rg.Name, n))
			}
		}
		if len(regs) > 0 {
			fmt.Fprintf(&b, "Where: %s.", strings.Join(regs, ", "))
		}
		if d, ok := ec.Extinct[sp.Key]; ok {
			fmt.Fprintf(&b, "Extinct since day %d.", ec.dayNo(d))
		}
		return strings.TrimRight(b.String(), "\n"), nil
	})
	reg("Ecology", "eco inspect", "eco inspect [id]", "The animal nearest you (or by record number): everything its record holds.", false, func(c *sinCtx, a []string) (string, error) {
		an, err := c.ecoAnimal(a)
		if err != nil {
			return "", err
		}
		return c.w.Eco.describe(an), nil
	})
	reg("Ecology", "eco ancestry", "eco ancestry [id]", "An animal's family: parents, grandparents, and its young.", false, func(c *sinCtx, a []string) (string, error) {
		an, err := c.ecoAnimal(a)
		if err != nil {
			return "", err
		}
		return c.w.Eco.ancestry(an), nil
	})
	reg("Ecology", "eco log", "eco log", "The country's notable happenings: dens made, sicknesses, species lost and returned.", false, func(c *sinCtx, a []string) (string, error) {
		ec := c.w.eco()
		if len(ec.Log) == 0 {
			return "Nothing of note yet.", nil
		}
		from := max(0, len(ec.Log)-12)
		return strings.Join(ec.Log[from:], "\n"), nil
	})
	reg("Ecology", "eco fertility", "eco fertility <species> <0-1>", "Set the inherited fertility of every living animal of a species.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		v, err := parseNum(a[len(a)-1])
		if err != nil || v < 0 || v > 1 {
			return "", errors.New("fertility is between 0 and 1")
		}
		si, err := parseSpecies(strings.Join(a[:len(a)-1], " "))
		if err != nil {
			return "", err
		}
		n := 0
		for _, x := range c.w.eco().Animals {
			if x.alive() && int(x.Sp) == si {
				x.Genes.Fertility = float32(v)
				n++
			}
		}
		return fmt.Sprintf("%d %s now have fertility %.2f.", n, Species[si].Plural, v), nil
	})
	reg("Ecology", "eco accelerate", "eco accelerate <years>", "Let the country's animals live on ahead for 1 to 50 years (the world's own calendar doesn't move).", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		v, err := parseNum(a[0])
		if err != nil || v < 1 || v > 50 {
			return "", errors.New("1 to 50 years")
		}
		ec := c.w.eco()
		before, _ := ec.Census()
		days := int(v) * DaysPerYear
		for i := 0; i < days; i++ {
			ec.Step()
		}
		// the country is now ahead of the world: keep its calendar in step
		ec.Epoch += days
		c.w.ecoSync()
		after, _ := ec.Census()
		var ch []string
		for si, sp := range Species {
			ch = append(ch, fmt.Sprintf("%s %d→%d", sp.Plural, before[si], after[si]))
		}
		return fmt.Sprintf("%d years pass for the animals: %s.", int(v), strings.Join(ch, ", ")), nil
	})
	reg("Ecology", "eco fish", "eco fish [here|all]", "The fish: every kind's numbers and standing, or what lives in the water you're by (here), or every water in the country (all).", false, func(c *sinCtx, a []string) (string, error) {
		ec := c.w.eco()
		var b strings.Builder
		switch {
		case len(a) > 0 && strings.EqualFold(a[0], "here"):
			p := c.w.Player
			ri := c.w.ecoRegionAt(p.Map, p.X, p.Y)
			if ri < 0 || ec.FishWaterLine(ri) == "" {
				return "", errors.New("there's no water in this part of the valley")
			}
			return ec.FishWaterLine(ri), nil
		case len(a) > 0 && strings.EqualFold(a[0], "all"):
			for ri := range ec.Regions {
				if l := ec.FishWaterLine(ri); l != "" {
					b.WriteString(l + "\n")
				}
			}
		default:
			for fi, f := range Fishes {
				all, valley := ec.fishCount(fi)
				caught := 0
				if y := ec.year; y != nil && len(y.FishCaught) == len(Fishes) {
					caught = y.FishCaught[fi]
				}
				fmt.Fprintf(&b, "%-14s %6d (%d in the Wend)  %s; %d taken this year\n", f.Name, all, valley, ec.FishStatus(fi), caught)
			}
		}
		return strings.TrimRight(b.String(), "\n"), nil
	})
	reg("Ecology", "eco net", "eco net <fish> <count>", "Net grown fish of a kind out of the water you're by (as a fisher would: they're gone from it).", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		v, err := parseNum(a[len(a)-1])
		if err != nil || v < 1 {
			return "", errors.New("a count of at least 1")
		}
		fi := fishIdx(strings.ToLower(strings.Join(a[:len(a)-1], " ")))
		if fi < 0 {
			return "", errors.New("no such fish: try trout, perch, pike, eel, salmon, roach, bream...")
		}
		p := c.w.Player
		ri := c.w.ecoRegionAt(p.Map, p.X, p.Y)
		ec := c.w.eco()
		if ri < 0 || ec.Regions[ri].Water <= 0 {
			return "", errors.New("there's no water in this part of the valley")
		}
		n := ec.TakeFish(ri, fi, int(v))
		ec.note(fmt.Sprintf("Day %d: %d %s netted out of %s by order.", ec.dayNo(ec.Day), n, Fishes[fi].Plural, ec.Regions[ri].Name))
		return fmt.Sprintf("%d %s netted from %s.", n, Fishes[fi].Plural, ec.Regions[ri].Name), nil
	})
	reg("Ecology", "zoo census", "zoo census", "Every animal in keeping: what it is, where it's penned, how it's faring; and the kinds alive only in captivity.", false, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		ec := w.eco()
		var b strings.Builder
		fmt.Fprintf(&b, "%d animals in keeping.\n", len(w.Captives))
		for _, cp := range w.Captives {
			an := ec.Animal(cp.Rec)
			if an == nil {
				continue
			}
			where := "in a box trap"
			if cp.PenX >= 0 {
				where = fmt.Sprintf("penned at %d,%d", cp.PenX, cp.PenY)
			}
			fmt.Fprintf(&b, "#%d %s (%s), %s since day %d: stress %.2f, condition %.2f, hungry %d days, thirsty %d days\n",
				an.ID, w.animalNoun(an), w.animalWords(an), where, cp.Since, cp.Stress, an.Fed, cp.Hungry, cp.Thirst)
		}
		for si, sp := range Species {
			if _, ok := ec.Gone["wild:"+sp.Key]; ok {
				fmt.Fprintf(&b, "%s: none left in the wild; %d in captivity.\n", sp.Name, ec.keptCount(si))
			}
		}
		return strings.TrimRight(b.String(), "\n"), nil
	})
	reg("Ecology", "zoo inspect", "zoo inspect", "The enclosure in front of you: its size, grass, water, shelter, fences and the animals in it.", false, func(c *sinCtx, a []string) (string, error) {
		p := c.w.Player
		fx, fy := dirVec(p.Dir)
		tx, ty := p.TileXY()
		return strings.Join(c.w.penReport(p.Map, tx+int(fx), ty+int(fy)), "\n"), nil
	})
	reg("Ecology", "eco cull", "eco cull <species> [region|all]", "Kill every animal of a species in the valley region you're in (or everywhere): extinction is permanent.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		all := strings.EqualFold(a[len(a)-1], "all")
		name := a
		if all {
			name = a[:len(a)-1]
		}
		si, err := parseSpecies(strings.Join(name, " "))
		if err != nil {
			return "", err
		}
		ec := c.w.eco()
		p := c.w.Player
		rg := c.w.ecoRegionAt(p.Map, p.X, p.Y)
		if !all && rg < 0 {
			return "", errors.New("you're not in the valley: say \"all\" to cull everywhere")
		}
		n := 0
		for _, x := range ec.Animals {
			if x.alive() && int(x.Sp) == si && (all || int(x.Region) == rg) {
				ec.kill(x, ec.Day, "culled")
				n++
			}
		}
		c.w.ecoSync()
		return fmt.Sprintf("%d %s culled.", n, Species[si].Plural), nil
	})
	reg("Ecology", "eco introduce", "eco introduce <species> <count>", "Bring new founders of a species into the part of the valley you're in (they come from outside the country, and the log says so).", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		v, err := parseNum(a[len(a)-1])
		if err != nil || v < 1 || v > 40 {
			return "", errors.New("1 to 40 at a time")
		}
		si, err := parseSpecies(strings.Join(a[:len(a)-1], " "))
		if err != nil {
			return "", err
		}
		p := c.w.Player
		rg := c.w.ecoRegionAt(p.Map, p.X, p.Y)
		if rg < 0 {
			return "", errors.New("stand in the valley to bring animals in")
		}
		ec := c.w.eco()
		sp := Species[si]
		if sp.Aggregate {
			ec.Regions[rg].Agg[si] += v
		} else if sp.OnlyAlphas {
			ec.foundPack(rg, ec.Day, int(v))
		} else {
			for i := 0; i < int(v); i++ {
				ec.found(si, rg, ec.Day)
			}
		}
		ec.index()
		delete(ec.Extinct, sp.Key)
		ec.note(fmt.Sprintf("Day %d: %d %s were brought into %s from outside the country.", ec.dayNo(ec.Day), int(v), sp.Plural, ec.Regions[rg].Name))
		c.w.ecoSync()
		return fmt.Sprintf("%d %s brought into %s.", int(v), sp.Plural, ec.Regions[rg].Name), nil
	})
}

// parseSpecies: a species by key, name or plural.
func parseSpecies(s string) (int, error) {
	q := norm(s)
	for si, sp := range Species {
		if q == sp.Key || q == norm(sp.Name) || q == norm(sp.Plural) || q == norm(lastWord(sp.Name)) || q == sp.Key+"s" {
			return si, nil
		}
	}
	var keys []string
	for _, sp := range Species {
		keys = append(keys, sp.Key)
	}
	return -1, fmt.Errorf("no species \"%s\" (try %s)", s, strings.Join(keys, ", "))
}

// ecoAnimal: the animal a command means: by record number, or the creature
// nearest the player.
func (c *sinCtx) ecoAnimal(a []string) (*Animal, error) {
	ec := c.w.eco()
	if len(a) > 0 {
		v, err := parseNum(a[0])
		if err != nil {
			return nil, errors.New("give a record number")
		}
		if an := ec.Animal(int32(v)); an != nil {
			return an, nil
		}
		return nil, fmt.Errorf("no animal %d on record (the long dead are forgotten)", int(v))
	}
	p := c.w.Player
	var best *Actor
	bd := math.MaxFloat64
	for _, x := range c.w.Actors {
		if actorRec(x) == 0 || x.Removed || x.Map != p.Map {
			continue
		}
		if d := dist(x.X, x.Y, p.X, p.Y); d < bd {
			best, bd = x, d
		}
	}
	if best == nil {
		return nil, errors.New("no animal about: give a record number")
	}
	return ec.Animal(actorRec(best)), nil
}

// describe: an animal's whole record.
func (ec *Eco) describe(a *Animal) string {
	sp := Species[a.Sp]
	sex := map[uint8]string{0: "female", 1: "male"}[a.Sex]
	state := "alive"
	if !a.alive() {
		state = fmt.Sprintf("died day %d (%s)", ec.dayNo(int(a.Died)), a.Cause)
	}
	home := "no home"
	if h := ec.HomeOf(a.Home); h != nil {
		home = fmt.Sprintf("%s #%d", homeNames[h.Kind], h.ID)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "#%d %s %s, %.1f years old, %s, in %s, %s.\n", a.ID, sex, lower(sp.Name), a.ageYears(ec.Day), state, ec.Regions[a.Region].Name, home)
	fmt.Fprintf(&b, "Condition %.2f, hurt %.2f, wary of people %.2f", a.Fed, a.Hurt, a.Caution)
	if a.Sick > 0 {
		b.WriteString(", sick")
	}
	if a.Due > 0 {
		fmt.Fprintf(&b, ", carrying young due day %d", ec.dayNo(int(a.Due)))
	}
	if a.Pack != 0 {
		fmt.Fprintf(&b, ", pack #%d (%d strong)", a.Pack, len(ec.packMembers(a.Pack)))
	}
	g := a.Genes
	fmt.Fprintf(&b, ".\nTraits: size %.2f, speed %.2f, fertility %.2f, resistance %.2f, coat %.2f, boldness %.2f", g.Size, g.Speed, g.Fertility, g.Resist, g.Coat, g.Bold)
	if g.Mark > 0 {
		b.WriteString([]string{"", ", a rare pale marking", ", a rare dark marking"}[g.Mark])
	}
	b.WriteString(".")
	return b.String()
}

// ancestry: two generations back and the young.
func (ec *Eco) ancestry(a *Animal) string {
	name := func(id int32) string {
		if id == 0 {
			return "a founder of the country"
		}
		x := ec.Animal(id)
		if x == nil {
			return fmt.Sprintf("#%d (forgotten)", id)
		}
		st := "alive"
		if !x.alive() {
			st = "dead"
		}
		return fmt.Sprintf("#%d (%s)", id, st)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "#%d %s. Mother %s, father %s.\n", a.ID, lower(Species[a.Sp].Name), name(a.Mother), name(a.Father))
	for _, p := range []struct {
		who string
		id  int32
	}{{"Mother", a.Mother}, {"Father", a.Father}} {
		if x := ec.Animal(p.id); x != nil {
			fmt.Fprintf(&b, "%s's parents: %s and %s.\n", p.who, name(x.Mother), name(x.Father))
		}
	}
	var kids []int32
	alive := 0
	for _, x := range ec.Animals {
		if x.Mother == a.ID || x.Father == a.ID {
			kids = append(kids, x.ID)
			if x.alive() {
				alive++
			}
		}
	}
	sort.Slice(kids, func(i, j int) bool { return kids[i] < kids[j] })
	fmt.Fprintf(&b, "Young on record: %d (%d alive)", len(kids), alive)
	if len(kids) > 0 {
		var ks []string
		for i, k := range kids {
			if i >= 8 {
				ks = append(ks, "...")
				break
			}
			ks = append(ks, fmt.Sprintf("#%d", k))
		}
		fmt.Fprintf(&b, ": %s", strings.Join(ks, ", "))
	}
	b.WriteString(".")
	return b.String()
}
