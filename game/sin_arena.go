package game

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// SIN for arenas and tournaments: inspect what's really there, and set up
// controlled tests. Anything made here is marked as set up through SIN, so
// it can always be told apart from what the world did by itself.

func init() {
	reg("Arenas", "arena inspect", "arena inspect", "The ring, this year's competitions: organisers, purses, entrants, the bracket and who's watching; and every past champion.", false, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		var b strings.Builder
		if w.tring != nil {
			b.WriteString("The ring is marked out in the Warden Post yard.\n")
		} else {
			b.WriteString("The Warden Post yard: the ring is marked out on competition days.\n")
		}
		for _, t := range w.Tourneys {
			if t.State >= 2 && t.Day < w.dayIndex()-DaysPerYear {
				continue
			}
			d := t.def()
			state := []string{"announced", "under way", "done", "called off"}[t.State]
			admin := ""
			if t.Admin {
				admin = " [set up through SIN]"
			}
			fmt.Fprintf(&b, "%s, %d (%s)%s: organiser %s; purse %d gold (%d from the organiser, %d in fees)", capFirst(d.Name), t.Year, state, admin, t.Sponsor, t.Gold+t.Fees, t.Gold, t.Fees)
			if t.Prize != INone {
				fmt.Fprintf(&b, ", prize %s from %s", countName(t.Prize, t.PrizeN), t.PrizeFrom)
			}
			b.WriteString("\n  Entrants: " + w.entrantNames(t) + "\n")
			for _, l := range w.bracketLines(t) {
				b.WriteString("  " + l + "\n")
			}
			if t.State == 1 {
				var watching []string
				for _, x := range w.Actors {
					if x.NPC != nil && x.NPC.Act != nil && strings.HasPrefix(x.NPC.Act.Label, "watching ") {
						watching = append(watching, x.Name+" ("+w.tourneyWatchWhy(t, x)+")")
					}
				}
				b.WriteString("  Watching: " + strings.Join(watching, ", ") + "\n")
			}
			if t.State == 2 {
				fmt.Fprintf(&b, "  Champion: %s; runner-up %s\n", t.ChampName, t.Runner)
			}
		}
		for _, id := range w.Fighters {
			if x := w.actorByID(id); x != nil && x.NPC != nil {
				where := "here"
				if x.NPC.Away != "" {
					where = "at home in " + x.NPC.Away
				}
				fmt.Fprintf(&b, "Travelling fighter %s (%s), valour %.0f, %d purses won elsewhere, %s.\n", x.Name, x.NPC.Title, x.Valor, x.NPC.Wins, where)
			}
		}
		rows := w.championRows()
		if len(rows) > 0 {
			b.WriteString("Roll of champions:\n  " + strings.Join(rows, "\n  "))
		}
		return strings.TrimRight(b.String(), "\n"), nil
	})
	reg("Arenas", "arena realm", "arena realm", "Every kingdom's custom for fighting as sport, every town's ground, colosseums going up, and any captives held for the pits.", false, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		r := w.Realm
		if r == nil {
			return "", errors.New("there's no realm in this world")
		}
		w.arenasSet()
		var b strings.Builder
		for _, k := range r.Kingdoms {
			fmt.Fprintf(&b, "%s: %s\n", k.Name, k.Arena)
			for _, s := range r.Settlements {
				if s.Kingdom == k.Name {
					if l := arenaLine(s, k); l != "" && !strings.HasPrefix(l, "fighting for sport") {
						fmt.Fprintf(&b, "  %s (%s): %s\n", s.Name, s.Kind, l)
					}
				}
			}
		}
		for _, cp := range r.Captives {
			st := "held"
			if cp.State == 1 {
				st = "freed: " + cp.How
			}
			admin := ""
			if cp.Admin {
				admin = " [set up through SIN]"
			}
			fmt.Fprintf(&b, "Captives: %s at %s (%s), since day %d, %s%s\n", cp.Who, cp.Where, cp.Kingdom, cp.Start, st, admin)
		}
		return strings.TrimRight(b.String(), "\n"), nil
	})
	reg("Arenas", "tourney create", "tourney create <bouts|wrestling> <days ahead>", "Announce a competition for a test, as if its organiser had: purse, prize and registration all real.", true, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		if len(a) < 2 {
			return "", errors.New("say which, and how many days ahead")
		}
		d := tourneyDefOf(strings.ToLower(a[0]))
		if d == nil {
			return "", errors.New("unknown competition (bouts or wrestling)")
		}
		n, err := strconv.Atoi(a[1])
		if err != nil || n < 1 || n > 30 {
			return "", errors.New("days ahead: 1 to 30")
		}
		day := w.dayIndex() + n
		if w.tourneyFor(d.Key, day) != nil {
			return "", errors.New("there's one that day already")
		}
		w.announceTourney(d, day)
		t := w.tourneyFor(d.Key, day)
		t.Admin = true
		return fmt.Sprintf("%s set for %d days from now. %d entered so far.", capFirst(d.Name), n, len(t.Entrants)), nil
	})
	reg("Arenas", "tourney enter", "tourney enter <name>", "Put someone's name down for the next competition (their fee is paid as normal).", true, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		ts := w.openTourneys()
		if len(ts) == 0 {
			return "", errors.New("nothing's open for entries")
		}
		x, err := c.findActor(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		t := ts[0]
		if x == w.Player {
			return w.Register(t), nil
		}
		if why := w.eligible(t, x); why != "" {
			return "", errors.New(x.Name + " can't enter: " + why)
		}
		if t.entered(x.ID) {
			return "", errors.New(x.Name + " is already entered")
		}
		x.Coins = max(0, x.Coins-t.def().Fee)
		t.Fees += t.def().Fee
		t.Entrants = append(t.Entrants, x.ID)
		t.Admin = true
		return x.Name + " is entered for " + t.def().Name + ".", nil
	})
	reg("Arenas", "tourney fund", "tourney fund <gold>", "Add gold to the next competition's purse from your own coins.", true, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		ts := w.openTourneys()
		if len(ts) == 0 || len(a) == 0 {
			return "", errors.New("nothing open, or no amount")
		}
		n, err := strconv.Atoi(a[0])
		if err != nil || n <= 0 {
			return "", errors.New("a number of gold")
		}
		p := w.Player
		if p.Coins < n {
			return "", errors.New("you haven't that much")
		}
		p.Coins -= n
		ts[0].Gold += n
		ts[0].Admin = true
		return fmt.Sprintf("The purse is now %d gold.", ts[0].Gold+ts[0].Fees), nil
	})
	reg("Arenas", "tourney start", "tourney start", "Draw lots for today's competition now rather than at its hour.", true, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		t := w.tourneyToday()
		if t == nil || t.State != 0 {
			return "", errors.New("no competition waiting to start today")
		}
		t.Admin = true
		w.ringUp(t)
		w.drawBracket(t)
		return strings.Join(w.bracketLines(t), "\n"), nil
	})
	reg("Arenas", "tourney foul", "tourney foul <name> <reason>", "Have the organiser disqualify a fighter in the bout under way, to test the rules.", true, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		t := w.tourneyToday()
		if t == nil || t.match() == nil || len(a) == 0 {
			return "", errors.New("no bout under way")
		}
		x, err := c.findActor(a[0])
		if err != nil {
			return "", err
		}
		m := t.match()
		if m.A != x.ID && m.B != x.ID {
			return "", errors.New(x.Name + " isn't fighting now")
		}
		why := "broke the rules"
		if len(a) > 1 {
			why = strings.Join(a[1:], " ")
		}
		t.Admin = true
		w.boutFoul(t, x, why)
		return x.Name + " disqualified: " + why + ".", nil
	})
	reg("Arenas", "arena captives", "arena captives <kingdom>", "A controlled test of the rare cruel custom: captives of a war held for a kingdom's pits, to see how it ends.", true, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		r := w.Realm
		if r == nil || len(a) == 0 {
			return "", errors.New("name a kingdom")
		}
		w.arenasSet()
		k := r.K(strings.Join(a, " "))
		if k == nil {
			for _, x := range r.Kingdoms {
				if strings.EqualFold(x.Name, strings.Join(a, " ")) {
					k = x
				}
			}
		}
		if k == nil {
			return "", errors.New("no such kingdom")
		}
		s := r.S(k.Capital)
		if s == nil {
			return "", errors.New("it has no capital")
		}
		if k.Arena != ArenaCruel {
			k.Arena = ArenaCruel
		}
		if s.Arena == "" {
			s.Arena = arenaFor(s, ArenaCruel)
		}
		cp := &ArenaCaptivity{Kingdom: k.Name, Where: s.Name, Who: "captives taken in a border fight", Start: w.Day(), Admin: true}
		r.Captives = append(r.Captives, cp)
		w.realmNews(w.Day(), s, 0.45, HWar, fmt.Sprintf("%s has sent %s to fight in the pits at %s. Envoys are demanding their release.", k.Ruler, cp.Who, s.Name))
		return fmt.Sprintf("Captives are held at %s. The realm will decide how it ends: a ransom, a rescue, or the custom ended.", s.Name), nil
	})
}
