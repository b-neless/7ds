package game

import (
	"fmt"
	"strconv"
	"strings"
)

// SIN and the Seven Threads (THREADS Volume XXI). Ordinary play shows
// people only what they could know; the realm's keeper sees everything.
//
//	/powers [thread|power]        the catalogue: by thread, or one power's three moves
//	/power <name|me>              someone's whole magical profile, hidden parts too
//	/grant <name|me> <power> [stage]  give someone a power (woken, at a stage 1-3)
//	/awakening                    the Awakening registry: the natural holder, and any made
//	/awakening make <name|me>     make someone a holder (the keeper's override)
//	/threads                      how many in the valley can work magic, and how far

func init() {
	reg("Magic", "powers", "powers [thread|power]", "The Seven Threads' catalogue: every power by thread, or one power's three moves in full.", false, func(c *sinCtx, a []string) (string, error) {
		return c.w.powersText(strings.Join(a, " "))
	})
	reg("Magic", "power", "power <name|me>", "Someone's whole magical profile: thread, potential, power, how many moves, reserve, what's at work on them.", false, func(c *sinCtx, a []string) (string, error) {
		x, err := c.findActor(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		return c.w.inspectMagic(x), nil
	})
	reg("Magic", "grant", "grant <name|me> <power> [stage]", "Give someone a power from the catalogue, woken, at a stage of 1-3 (the Awakening only through /awakening make).", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		stage := 1
		if n, err := strconv.Atoi(a[len(a)-1]); err == nil && len(a) >= 3 {
			stage, a = max(1, min(3, n)), a[:len(a)-1]
		}
		// the power is the longest tail of the words that names one
		for i := 1; i < len(a); i++ {
			if pw := findPower(strings.Join(a[i:], " ")); pw != nil {
				x, err := c.findActor(strings.Join(a[:i], " "))
				if err != nil {
					return "", err
				}
				return c.w.grantPower(x, pw, stage)
			}
		}
		return "", fmt.Errorf("no power by that name or number (see /powers)")
	})
	reg("Magic", "awakening", "awakening [make <name|me>]", "The Awakening registry: the one natural holder (who, where, alive or not, how they use it) and any the keeper has made.", false, func(c *sinCtx, a []string) (string, error) {
		if len(a) >= 2 && norm(a[0]) == "make" {
			x, err := c.findActor(strings.Join(a[1:], " "))
			if err != nil {
				return "", err
			}
			return c.w.makeAwakener(x)
		}
		return c.w.awakeningText(), nil
	})
	reg("Magic", "laws", "laws [marks|domains|events]", "The ten Legendary Laws: who holds each and the keeper's grants; or the marks and dominions in force; or the last judgements, each with its cause.", false, func(c *sinCtx, a []string) (string, error) {
		what := ""
		if len(a) > 0 {
			what = norm(a[0])
		}
		return c.w.lawsText(what), nil
	})
	reg("Magic", "law", "law grant <name|me> <law> | law remove <name|me> | law clear <name|me|all>", "Give someone a Legendary Law, take it back (and every mark of it), or clear the Laws' judgements from someone or everyone.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		switch norm(a[0]) {
		case "grant":
			for i := 2; i < len(a)+1; i++ {
				q := strings.ToLower(strings.Join(a[i:], " "))
				for _, l := range Laws {
					if q != "" && (strconv.Itoa(l.ID) == q || strings.Contains(strings.ToLower(l.Name), q)) {
						x, err := c.findActor(strings.Join(a[1:i], " "))
						if err != nil {
							return "", err
						}
						return c.w.grantLaw(x, l)
					}
				}
			}
			return "", fmt.Errorf("which Law? (see /laws)")
		case "remove":
			x, err := c.findActor(strings.Join(a[1:], " "))
			if err != nil {
				return "", err
			}
			return c.w.removeLaw(x)
		case "clear":
			if norm(a[1]) == "all" {
				return fmt.Sprintf("Cleared %d judgements.", c.w.clearLaw(nil)), nil
			}
			x, err := c.findActor(strings.Join(a[1:], " "))
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("Cleared %d judgements from %s.", c.w.clearLaw(x), x.Name), nil
		}
		return "", fmt.Errorf("grant, remove or clear")
	})
	reg("Magic", "magicwhy", "magicwhy <name>", "What an awakened villager last thought about using their power, and why.", false, func(c *sinCtx, a []string) (string, error) {
		x, err := c.findActor(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		if x.NPC == nil || !x.NPC.Magic.Awake {
			return x.Name + " has no woken power.", nil
		}
		why := x.NPC.magicWhy
		if why == "" {
			why = "nothing yet"
		}
		return fmt.Sprintf("%s (%s, reserve %.0f/%.0f): %s.", x.Name, powerByID[x.NPC.Magic.Power].Name, x.MP, x.MaxMP, why), nil
	})
	reg("Magic", "realmmagic", "realmmagic", "The kingdoms' magic: what each has kept of the knowledge, its order of magical knights and their powers, its academy.", false, func(c *sinCtx, a []string) (string, error) {
		return c.w.realmMagicText(), nil
	})
	reg("Magic", "threads", "threads", "How many of the valley's grown people can work magic, how far they've taken it, and who.", false, func(c *sinCtx, a []string) (string, error) {
		return c.w.threadsText(), nil
	})
}

// findPower: a power by number or name (or the start of a name).
func findPower(s string) *PowerDef {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return nil
	}
	if n, err := strconv.Atoi(s); err == nil {
		return powerByID[n]
	}
	for _, p := range sortedPowers() {
		if strings.ToLower(p.Name) == s {
			return p
		}
	}
	for _, p := range sortedPowers() {
		if strings.HasPrefix(strings.ToLower(p.Name), s) {
			return p
		}
	}
	return nil
}

// powersText: the catalogue, or one entry.
func (w *World) powersText(q string) (string, error) {
	var b strings.Builder
	if pw := findPower(q); pw != nil {
		var affs []string
		for _, af := range pw.Aff {
			affs = append(affs, AffNames[af])
		}
		rare := map[float64]string{3: "common among the gifted", 1: "rare", 0.2: "exceptional", 0: "unique"}[pw.Tier]
		fmt.Fprintf(&b, "%d %s: %s. Thread: %s. %s.\nUsed for: %s. Limits: %s.\n", pw.ID, pw.Name, pw.Class, strings.Join(affs, " or "), rare, pw.Uses, pw.Limits)
		for i, mv := range pw.Moves {
			fmt.Fprintf(&b, "  Move %s, %s [%s]: %s Cost %.0f, recovery %.1fs.\n", []string{"I", "II", "III"}[i], mv.Name, mv.Kit, mv.Desc, mv.Cost, mv.CD)
		}
		return strings.TrimRight(b.String(), "\n"), nil
	}
	var only = -1
	for i, n := range AffNames {
		if q != "" && strings.EqualFold(n, q) {
			only = i
		}
	}
	if q != "" && only < 0 {
		return "", fmt.Errorf("no thread or power called \"%s\"", q)
	}
	for af := Affinity(0); af < NumAff; af++ {
		if only >= 0 && int(af) != only {
			continue
		}
		var names []string
		for _, p := range sortedPowers() {
			if p.Aff[0] == af {
				names = append(names, fmt.Sprintf("%d %s", p.ID, p.Name))
			}
		}
		fmt.Fprintf(&b, "%s (%d): %s\n", AffNames[af], len(names), strings.Join(names, ", "))
	}
	fmt.Fprintf(&b, "%d powers, %d moves.", len(Powers), 3*len(Powers))
	return b.String(), nil
}

// inspectMagic: the keeper's view of someone's magic.
func (w *World) inspectMagic(x *Actor) string {
	var b strings.Builder
	pot, aff, awake := w.potentialOf(x)
	fmt.Fprintf(&b, "%s: potential %.2f (%s), thread %s, ", x.Name, pot, potentialWords(pot), AffNames[aff%NumAff])
	if x.P != nil {
		fmt.Fprintf(&b, "gift %s, mastery %.0f (level %d), knows it: %v. ", giftNames[min(max(x.P.Gift, 0), 3)], x.P.Mastery, masteryLevel(x.P.Mastery), x.P.MagicKnown || !bornInWorld(x))
	}
	if awake {
		b.WriteString("awake.\n")
	} else {
		b.WriteString("not awake.\n")
	}
	if pw := w.powerOf(x); pw != nil {
		fmt.Fprintf(&b, "Power: %d %s (%s); moves within reach: %d of 3.\n", pw.ID, pw.Name, pw.Class, w.moveStage(x))
		for i, mv := range pw.Moves {
			cd := ""
			if x.Cb.MoveCD[i] > 0 {
				cd = fmt.Sprintf(" (recovering %.1fs)", x.Cb.MoveCD[i])
			}
			fmt.Fprintf(&b, "  %s: %s%s\n", []string{"I", "II", "III"}[i], mv.Name, cd)
		}
	} else if x.P != nil && x.P.Gift != giftNone {
		w.ensurePower(x)
		if pw := powerByID[x.P.Power]; pw != nil {
			fmt.Fprintf(&b, "Power (asleep): %s.\n", pw.Name)
		}
	}
	fmt.Fprintf(&b, "Reserve %.0f of %.0f.", x.MP, x.MaxMP)
	if fx := fxList(x); fx != "" {
		b.WriteString("\nAt work on them: " + fx)
	}
	for _, h := range w.awakeningHolders() {
		if h.ID == x.ID {
			fmt.Fprintf(&b, "\nHolds the Awakening (%s).", awakeningWayWords[h.Way])
		}
	}
	return b.String()
}

// fxList: the statuses on someone, for reading.
func fxList(x *Actor) string {
	var parts []string
	for _, k := range fxKeys(x) {
		parts = append(parts, fmt.Sprintf("%s %.0fs", fxName(k), x.Fx[k].T))
	}
	return strings.Join(parts, ", ")
}

// grantPower: the keeper gives someone a power.
func (w *World) grantPower(x *Actor, pw *PowerDef, stage int) (string, error) {
	if pw.ID == 147 {
		return "", fmt.Errorf("the Awakening is given only through /awakening make")
	}
	if lawByID[pw.ID] != nil {
		return "", fmt.Errorf("a Law is given only through /law grant")
	}
	switch {
	case x.P != nil:
		p := x.P
		if p.Gift == giftNone {
			p.Gift = giftModest
		}
		p.Aff, p.Power = pw.Aff[0], pw.ID
		p.MagicKnown, p.WakeLessons = true, 99
		if x.MaxMP < 40 {
			x.MaxMP = 60
		}
		x.MP = x.MaxMP
		if stage >= 3 && p.Mastery < 25 {
			p.Mastery = 25 // the third move needs the second level of mastery
		}
	case x.NPC != nil:
		m := &x.NPC.Magic
		m.Affinity, m.Power, m.Awake, m.Stage = int(pw.Aff[0]), pw.ID, true, stage
		m.Potential = maxf(m.Potential, 0.4)
		m.Capacity = maxf(m.Capacity, 20+m.Potential*180)
		x.MaxMP, x.MP = m.Capacity, m.Capacity
	default:
		return "", fmt.Errorf("%s can't hold a power", x.Name)
	}
	return fmt.Sprintf("%s now has %s (%s), woken, %d of its moves in reach.", x.Name, pw.Name, AffNames[pw.Aff[0]], min(stage, 3)), nil
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// makeAwakener: the keeper's override of the one-holder rule.
func (w *World) makeAwakener(x *Actor) (string, error) {
	if w.Threads == nil {
		w.settleThreads()
	}
	for _, h := range w.awakeningHolders() {
		if h.ID == x.ID && (h.ID != 0 || h.Name == x.Name) {
			return "", fmt.Errorf("%s already holds the Awakening", x.Name)
		}
	}
	h := &AwakeningHolder{Name: x.Name, ID: x.ID, Aware: true, Way: "freely", Made: true, Born: w.dayIndex()}
	switch {
	case x.P != nil:
		if x.P.Gift == giftNone {
			x.P.Gift = giftModest
		}
		x.P.Aff, x.P.Power, x.P.MagicKnown, x.P.WakeLessons = AffRadiance, 147, true, 99
		x.P.Awakener = true
		if x.MaxMP < 40 {
			x.MaxMP = 60
		}
		x.MP = x.MaxMP
	case x.NPC != nil:
		m := &x.NPC.Magic
		m.Affinity, m.Power, m.Awake, m.Stage = int(AffRadiance), 147, true, 3
		m.Capacity = maxf(m.Capacity, 120)
		x.MaxMP, x.MP = m.Capacity, m.Capacity
	default:
		return "", fmt.Errorf("%s can't hold a power", x.Name)
	}
	w.Threads.Made = append(w.Threads.Made, h)
	return fmt.Sprintf("%s now holds the Awakening, by the keeper's hand (not natural: it's recorded as made).", x.Name), nil
}

// awakeningText: the registry, as the keeper sees it.
func (w *World) awakeningText() string {
	if w.Threads == nil || w.Threads.Holder == nil {
		return "The Awakening registry hasn't been settled in this world yet."
	}
	var b strings.Builder
	line := func(h *AwakeningHolder) {
		where := h.Settlement + " in " + h.Kingdom
		if h.ID != 0 {
			where = "the valley"
		}
		state := "living"
		if h.Died != 0 {
			state = "died " + dateOfDay(h.Died)
		}
		age := float64(w.dayIndex()-h.Born) / DaysPerYear
		fmt.Fprintf(&b, "%s, of %s, %s (age %.0f); %s; has woken %d; word of them in the valley: %v.\n", h.Name, where, state, age, awakeningWayWords[h.Way], h.Woken, h.Known)
	}
	b.WriteString("Natural holder (one, ever): ")
	line(w.Threads.Holder)
	if len(w.Threads.Made) > 0 {
		b.WriteString("Made by the keeper:\n")
		for _, h := range w.Threads.Made {
			b.WriteString("  ")
			line(h)
		}
	}
	if len(w.awakeningHolders()) == 0 {
		b.WriteString("Nobody living holds the Awakening.")
	}
	return strings.TrimRight(b.String(), "\n")
}

// threadsText: the valley's magic, counted.
func (w *World) threadsText() string {
	adults, awake, adv, masters := w.threadsCensus()
	var b strings.Builder
	pct := 0.0
	if adults > 0 {
		pct = float64(awake) / float64(adults) * 100
	}
	fmt.Fprintf(&b, "Grown people: %d. Awake: %d (%.1f%%), advanced: %d, masters: %d.\n", adults, awake, pct, adv, masters)
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && a.NPC.Magic.Awake {
			if pw := powerByID[a.NPC.Magic.Power]; pw != nil {
				fmt.Fprintf(&b, "  %s: %s, %d of 3 moves\n", a.Name, pw.Name, a.NPC.Magic.Stage)
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}
