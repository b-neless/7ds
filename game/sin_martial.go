package game

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// SIN's tools for the fighting arts: who knows what, a person's whole
// record, and (as an admin, openly) setting someone's proficiency.

func parseStyle(s string) (*StyleDef, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, st := range Styles {
		if st.Key == s || strings.ToLower(st.Name) == s || strings.HasPrefix(strings.ToLower(st.Name), s) {
			return st, nil
		}
	}
	return nil, errors.New("no such style: stoneroot, willow, lantern, ember or hearth")
}

func init() {
	reg("People", "arts census", "arts census", "Every living practitioner of every fighting style, with their level and teacher; and what nobody living knows.", false, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		var b strings.Builder
		for _, s := range Styles {
			ms := w.styleMasters(s.Key)
			fmt.Fprintf(&b, "%s: %d practitioners, best %.0f.\n", s.Name, len(ms), w.StyleLost[s.Key])
			for _, m := range ms {
				pr := w.Martial[m.ID]
				sec := ""
				if pr.Secret[s.Key] {
					sec = " (keeps it quiet)"
				}
				fmt.Fprintf(&b, "  %-24s %5.1f %s, taught by %s%s\n", m.Name, pr.Level[s.Key], rankOf(pr.Level[s.Key]), pr.From[s.Key], sec)
			}
			for _, t := range s.Techniques {
				if w.LostTech[s.Key+":"+t.Key] {
					fmt.Fprintf(&b, "  lost: %s\n", t.Name)
				}
			}
		}
		return strings.TrimRight(b.String(), "\n"), nil
	})
	reg("People", "arts of", "arts of <name|me>", "One person's fighting arts: levels, ceilings, teachers, students, history.", false, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		w := c.w
		who := w.Player
		if !strings.EqualFold(a[0], "me") {
			x, err := c.findActor(strings.Join(a, " "))
			if err != nil {
				return "", err
			}
			who = x
		}
		pr := w.practiceOf(who)
		if pr == nil {
			return who.Name + " knows no fighting art.", nil
		}
		var b strings.Builder
		for _, s := range Styles {
			if pr.Level[s.Key] <= 0 && pr.Ceil[s.Key] <= 0 {
				continue
			}
			fmt.Fprintf(&b, "%s: %.1f (%s), taught to %.1f by %s, %d lessons, aptitude %.2f\n", s.Name, pr.Level[s.Key], rankOf(pr.Level[s.Key]), pr.Ceil[s.Key], pr.From[s.Key], pr.Lessons[s.Key], w.aptitude(who, s.Key))
			if st := pr.Taught[s.Key]; len(st) > 0 {
				fmt.Fprintf(&b, "  students: %s\n", strings.Join(st, ", "))
			}
		}
		for _, h := range pr.History {
			b.WriteString(h + "\n")
		}
		return strings.TrimRight(b.String(), "\n"), nil
	})
	reg("People", "arts set", "arts set <name|me> <style> <level>", "Set someone's proficiency in a style (and what they've been taught) directly.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 3); err != nil {
			return "", err
		}
		w := c.w
		lv, err := strconv.ParseFloat(a[len(a)-1], 64)
		if err != nil || lv < 0 || lv > 100 {
			return "", errors.New("level must be 0 to 100")
		}
		s, err := parseStyle(a[len(a)-2])
		if err != nil {
			return "", err
		}
		who := w.Player
		if name := strings.Join(a[:len(a)-2], " "); !strings.EqualFold(name, "me") {
			x, err := c.findActor(name)
			if err != nil {
				return "", err
			}
			who = x
		}
		if who.NPC == nil && who.P == nil {
			return "", errors.New("only people learn fighting arts")
		}
		pr := w.ensurePractice(who)
		pr.Level[s.Key], pr.Ceil[s.Key], pr.Last[s.Key] = lv, lv, w.Day()
		if pr.From[s.Key] == "" {
			pr.From[s.Key] = "SIN"
		}
		pr.note(w.Day(), fmt.Sprintf("set to %.0f in the %s by SIN", lv, s.Name))
		return fmt.Sprintf("%s: %s %.0f (%s).", who.Name, s.Name, lv, rankOf(lv)), nil
	})
}
