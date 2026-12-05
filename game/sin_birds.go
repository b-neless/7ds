package game

import (
	"errors"
	"fmt"
	"strings"
)

// SIN's tools for the birds: every kind's numbers and standing, the nests
// in the valley near you, and (openly) a kind's numbers changed.

func init() {
	reg("Ecology", "eco birds", "eco birds", "The birds: every kind's numbers here and away, the valley's share, its nests and its standing.", false, func(c *sinCtx, a []string) (string, error) {
		ec := c.w.eco()
		var b strings.Builder
		for bi := range Birds {
			b.WriteString(ec.BirdLine(bi) + "\n")
		}
		return strings.TrimRight(b.String(), "\n"), nil
	})
	reg("Ecology", "eco nests", "eco nests", "The valley's nests within twelve paces of you: whose, where, and how they're getting on.", false, func(c *sinCtx, a []string) (string, error) {
		ec := c.w.eco()
		p := c.w.Player
		tx, ty := p.TileXY()
		var b strings.Builder
		n := 0
		for _, ns := range ec.Nests {
			if abs(int(ns.TX)-tx) > 12 || abs(int(ns.TY)-ty) > 12 {
				continue
			}
			n++
			fmt.Fprintf(&b, "#%d %s at %d,%d %s: %s\n", ns.ID, Birds[ns.Sp].Name, ns.TX, ns.TY, nestSiteNames[ns.Site], ns.stageWords(ec.Day))
		}
		if n == 0 {
			return "No nests near you.", nil
		}
		return strings.TrimRight(b.String(), "\n"), nil
	})
	reg("Ecology", "eco insight", "eco insight", "The birds in sight about you just now, and the food put out for them.", false, func(c *sinCtx, a []string) (string, error) {
		w := c.w
		l := w.liveBirdCensusLine()
		out := "In sight: none."
		if len(l) > 0 {
			out = "In sight: " + strings.Join(l, ", ") + "."
		}
		food := 0.0
		for _, fp := range w.BirdFood {
			food += fp.Left
		}
		return fmt.Sprintf("%s Food on the ground: %d places, %.0f pecks.", out, len(w.BirdFood), food), nil
	})
	reg("Ecology", "eco birdset", "eco birdset <kind> <number>", "Set a kind of bird's grown numbers in the part of the valley you're in.", true, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 2); err != nil {
			return "", err
		}
		bi := -1
		q := strings.ToLower(strings.Join(a[:len(a)-1], " "))
		for i, bd := range Birds {
			if bd.Key == q || strings.ToLower(bd.Name) == q || strings.Contains(strings.ToLower(bd.Name), q) {
				bi = i
				break
			}
		}
		if bi < 0 {
			return "", errors.New("no such bird")
		}
		var v int
		if _, err := fmt.Sscan(a[len(a)-1], &v); err != nil || v < 0 {
			return "", errors.New("give a number")
		}
		w := c.w
		ri := w.ecoRegionAt(w.Player.Map, w.Player.X, w.Player.Y)
		if ri < 0 {
			return "", errors.New("you're not in the valley")
		}
		ec := w.eco()
		ec.Regions[ri].Birds[bi].Adult = float64(v)
		ec.Regions[ri].Birds[bi].Young = 0
		delete(ec.Extinct, "bird:"+Birds[bi].Key)
		return fmt.Sprintf("%d %s in %s now.", v, Birds[bi].Plural, ec.Regions[ri].Name), nil
	})
}
