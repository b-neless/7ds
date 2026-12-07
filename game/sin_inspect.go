package game

import (
	"fmt"
	"strings"
)

// SIN's inspectors for the master correction (FIXES §86-90): what the keys
// did, and where someone is attached (carried, mounted, seated, in bed).

func init() {
	reg("Debug", "keys", "keys", "The last keys pressed: where each went (play, a baby's turn, a panel), the action it's bound to, and what came of it, or that nothing took it.", false, func(c *sinCtx, a []string) (string, error) {
		return strings.Join(c.g.keyLogLines(), "\n"), nil
	})
	reg("Debug", "attach", "attach <name|me>", "Where someone is held: who carries them, what they ride, the seat or bed they're in, their position and the carrier's, asleep or not, and their movement.", false, func(c *sinCtx, a []string) (string, error) {
		x, err := c.findActor(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		return c.w.attachReport(x), nil
	})
}

// attachReport: everything that pins someone to something else.
func (w *World) attachReport(a *Actor) string {
	var b strings.Builder
	mp := "nowhere"
	if a.Map != nil {
		mp = a.Map.ID
	}
	fmt.Fprintf(&b, "%s at %.1f, %.1f (tile %d, %d) on %s; facing %d\n", a.Name, a.X, a.Y, int(a.X)/TS, int(a.Y)/TS, mp, a.Dir)
	if c := a.CarriedBy; c != nil {
		off := fmt.Sprintf("%.1f, %.1f from them", a.X-c.X, a.Y-c.Y)
		if c.Map != a.Map {
			off = "ON ANOTHER MAP: " + c.Map.ID
		}
		fmt.Fprintf(&b, "Carried by %s (at %.1f, %.1f): %s\n", c.Name, c.X, c.Y, off)
	} else {
		b.WriteString("Not carried\n")
	}
	if t := a.CarryingActor; t != nil {
		fmt.Fprintf(&b, "Carrying %s\n", t.Name)
	}
	if a.Riding != nil {
		fmt.Fprintf(&b, "Riding %s\n", a.Riding.Name)
	}
	if a.Behind != nil {
		fmt.Fprintf(&b, "Riding behind %s\n", a.Behind.Name)
	}
	if a.Pillion != nil {
		fmt.Fprintf(&b, "%s rides behind\n", a.Pillion.Name)
	}
	if s := a.Seat; s != nil {
		fmt.Fprintf(&b, "In/on: %s #%d at %.1f, %.1f (spot %d)\n", s.Label(), s.ID, s.X, s.Y, a.SeatSpot)
	} else {
		b.WriteString("Not on any furniture\n")
	}
	fmt.Fprintf(&b, "Asleep: %v · moving: %v · animation %d\n", a.Sleeping, a.Moving, a.Anim)
	if a.P != nil || w.careAge(a) {
		c := w.ensureCare(a)
		fmt.Fprintf(&b, "Care: in cradle %v, carrier #%d, minder #%d, someone coming #%d\n", c.Cradle, c.Carrier, c.Minder, c.Tender)
	}
	// the same person twice, or a bed with two of them
	n := 0
	for _, x := range w.Actors {
		if x == a {
			n++
		}
	}
	if n != 1 {
		fmt.Fprintf(&b, "WARNING: in the world %d times\n", n)
	}
	return b.String()
}
