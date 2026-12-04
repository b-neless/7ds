package game

import (
	"fmt"
	"sort"
	"strings"
)

// SIN commands for the wider realm: see everything (not just what the
// village has heard) and push history around.

func init() {
	reg("History", "realm", "realm", "The whole realm as it really is: kingdoms, rulers, wars, plagues, parties.", false, func(c *sinCtx, a []string) (string, error) {
		r := c.w.Realm
		if r == nil {
			return "", fmt.Errorf("this world has no realm")
		}
		var b strings.Builder
		for _, k := range r.Kingdoms {
			st := ""
			if k.Fallen {
				st = " (fallen)"
			}
			fmt.Fprintf(&b, "%s%s, a %s: %s (age %.0f), heir %s. Strength %.0f, wealth %.0f, stability %.0f. Thistledown believes the ruler is %s.\n", k.Name, st, k.Gov, k.Ruler, k.RulerAge, k.Heir, k.Strength, k.Wealth, k.Stability, k.KnownRuler)
		}
		for _, wr := range r.Wars {
			if wr.End == 0 {
				fmt.Fprintf(&b, "WAR: %s, %s vs %s, %d battles, %d dead, score %.1f.\n", wr.Name, wr.A, wr.B, wr.Battles, wr.Dead, wr.Score)
			}
		}
		for _, s := range r.Settlements {
			if s.Plague > 0 {
				fmt.Fprintf(&b, "PLAGUE: %s (%d days left).\n", s.Name, s.Plague)
			}
		}
		act := 0
		for _, p := range r.Parties {
			if !p.Gone {
				act++
				fmt.Fprintf(&b, "PARTY: %s of %s, off to %s (%d days).\n", p.Name, p.Home, p.Job, p.Days)
			}
		}
		pending := 0
		for _, n := range r.News {
			if !n.Delivered {
				pending++
			}
		}
		fmt.Fprintf(&b, "%d settlements, %d guilds, %d news items still on the road.", len(r.Settlements), len(r.Guilds), pending)
		return b.String(), nil
	})
	reg("History", "realm war", "realm war <kingdom> <kingdom>", "Start a war between two kingdoms.", true, func(c *sinCtx, a []string) (string, error) {
		r := c.w.Realm
		if r == nil || len(a) < 2 {
			return "", fmt.Errorf("usage: realm war <kingdom> <kingdom>")
		}
		ka, kb := realmK(r, a[0]), realmK(r, a[1])
		if ka == nil || kb == nil || ka == kb {
			return "", fmt.Errorf("name two different kingdoms: %s", kingdomList(r))
		}
		if r.AtWar(ka.Name, kb.Name) != nil {
			return "", fmt.Errorf("%s and %s are already at war", ka.Name, kb.Name)
		}
		day := c.w.Day()
		wr := &War{Name: "the War SIN Willed", A: ka.Name, B: kb.Name, Cause: "a quarrel no one can explain", Start: day}
		r.Wars = append(r.Wars, wr)
		ka.Rel[kb.Name], kb.Rel[ka.Name] = -90, -90
		c.w.realmNews(day, r.S(ka.Capital), 0.9, HWar, fmt.Sprintf("%s declared war on %s over %s.", ka.Name, kb.Name, wr.Cause)).War = wr.Name
		return fmt.Sprintf("%s and %s are at war. The news will take a few days to reach Thistledown.", ka.Name, kb.Name), nil
	})
	reg("History", "realm peace", "realm peace <kingdom> [kingdom]", "End a war.", true, func(c *sinCtx, a []string) (string, error) {
		r := c.w.Realm
		if r == nil || len(a) < 1 {
			return "", fmt.Errorf("usage: realm peace <kingdom> [kingdom]")
		}
		k := realmK(r, a[0])
		if k == nil {
			return "", fmt.Errorf("unknown kingdom: %s", kingdomList(r))
		}
		wr := r.InWar(k.Name)
		if wr == nil {
			return "", fmt.Errorf("%s is at peace", k.Name)
		}
		wr.Score = 0
		c.w.endWar(wr, c.w.Day(), c.w.realmRand(c.w.Day()*5+3))
		return wr.Name + " is over.", nil
	})
	reg("History", "realm ruler", "realm ruler <kingdom> <new ruler name>", "Put someone new on a throne.", true, func(c *sinCtx, a []string) (string, error) {
		r := c.w.Realm
		if r == nil || len(a) < 2 {
			return "", fmt.Errorf("usage: realm ruler <kingdom> <name>")
		}
		k := realmK(r, a[0])
		if k == nil {
			return "", fmt.Errorf("unknown kingdom: %s", kingdomList(r))
		}
		old := k.Ruler
		k.Ruler = strings.Join(a[1:], " ")
		k.RulerAge = 30
		nw := c.w.realmNews(c.w.Day(), r.S(k.Capital), 0.95, HRuler, fmt.Sprintf("%s was set aside. %s now rules %s.", old, k.Ruler, k.Name))
		nw.RulerOf, nw.NewRuler = k.Name, k.Ruler
		return k.Ruler + " rules " + k.Name + ".", nil
	})
	reg("History", "realm plague", "realm plague <settlement> [days]", "Start (or with 0 days, end) a sickness in a town.", true, func(c *sinCtx, a []string) (string, error) {
		r := c.w.Realm
		if r == nil || len(a) < 1 {
			return "", fmt.Errorf("usage: realm plague <settlement> [days]")
		}
		s := r.S(a[0])
		if s == nil || s.Home {
			return "", fmt.Errorf("unknown settlement (Thistledown itself isn't simulated this way)")
		}
		d := 15
		if len(a) > 1 {
			v, err := parseNum(a[1])
			if err != nil {
				return "", err
			}
			d = int(v)
		}
		s.Plague = d
		if d > 0 {
			c.w.realmNews(c.w.Day(), s, 0.75, HDisaster, fmt.Sprintf("A wasting fever broke out in %s.", s.Name))
			return fmt.Sprintf("Sickness in %s for %d days.", s.Name, d), nil
		}
		return "The sickness in " + s.Name + " is gone.", nil
	})
	reg("History", "realm news", "realm news", "Deliver every piece of news on the road to Thistledown now.", true, func(c *sinCtx, a []string) (string, error) {
		r := c.w.Realm
		if r == nil {
			return "", fmt.Errorf("this world has no realm")
		}
		n := 0
		for _, nw := range r.News {
			if !nw.Delivered {
				nw.Arrive = 0
				n++
			}
		}
		c.w.deliverNews(c.w.Day(), true)
		return fmt.Sprintf("%d pieces of news arrived at once.", n), nil
	})
	reg("History", "realm towns", "realm towns [kingdom]", "List settlements with population and state.", false, func(c *sinCtx, a []string) (string, error) {
		r := c.w.Realm
		if r == nil {
			return "", fmt.Errorf("this world has no realm")
		}
		ss := append([]*Settlement(nil), r.Settlements...)
		sort.Slice(ss, func(i, j int) bool { return ss[i].Pop > ss[j].Pop })
		var b strings.Builder
		for _, s := range ss {
			if len(a) > 0 && !strings.EqualFold(s.Kingdom, a[0]) {
				continue
			}
			st := ""
			if s.Abandoned {
				st = " abandoned"
			}
			if s.Plague > 0 {
				st += " plague"
			}
			fmt.Fprintf(&b, "%s (%s of %s, %s): pop %d, prosperity %.0f%s\n", s.Name, s.Kind, s.Kingdom, RBiomeNames[s.Biome], s.Pop, s.Prosper, st)
		}
		return strings.TrimSpace(b.String()), nil
	})
}

func realmK(r *Realm, name string) *Kingdom {
	for _, k := range r.Kingdoms {
		if strings.EqualFold(k.Name, name) || strings.HasPrefix(strings.ToLower(k.Name), strings.ToLower(name)) {
			return k
		}
	}
	return nil
}

func kingdomList(r *Realm) string {
	var n []string
	for _, k := range r.Kingdoms {
		n = append(n, k.Name)
	}
	return strings.Join(n, ", ")
}
