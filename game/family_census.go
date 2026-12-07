package game

import "fmt"

// FamilyCensus (BIRTH §236): the valley's families in numbers, over a
// stretch of days: births, deaths in infancy and childhood, who looks
// after the children, households, schooling and the family lines that
// carry on. Counted from the people themselves (and the parish's lineage
// records for those long dead), never from wording in the chronicle.
type FamilyCensus struct {
	Births, InfantDeaths, ChildDeaths int // in the stretch
	Children, Babies, Orphans         int // living
	AloneOrphans                      int // orphaned children with no grown person at home
	Schooled, SchoolAge               int // children of five and over with lessons behind them
	Households, Lines                 int // homes with people in them; surnames still living
	Adults, Awake                     int
	TakenIn, GivenUp, Minded          int // children raised by a guardian (orphaned / given up), or minded while parents are away
	Missing, Held, Parted             int // people missing; children held; marriages that ended
}

func (w *World) familyCensus(since int) FamilyCensus {
	var c FamilyCensus
	now := w.dayIndex()
	seen := map[int]bool{}
	died := func(born, death int, r Race) {
		if death < since || death > now {
			return
		}
		age := float64(death-born) / DaysPerYear
		switch {
		case age < 2:
			c.InfantDeaths++
		case age < adultAge(r):
			c.ChildDeaths++
		}
	}
	homes := map[*Building][]*Actor{}
	lines := map[string]bool{}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil {
			continue
		}
		seen[a.ID] = true
		if n.Born >= since && n.Born <= now {
			c.Births++
		}
		if n.Dead {
			died(n.Born, n.DeathDay, raceOf(a))
			continue
		}
		if n.Missing != nil {
			c.Missing++
		}
		if n.Held != nil {
			c.Held++
		}
		c.Parted += len(n.Former) // counted from both sides; halved below
		if a.Removed {
			continue // gone away, not dead
		}
		if n.Home != nil {
			homes[n.Home] = append(homes[n.Home], a)
		}
		if n.Surname != "" {
			lines[n.Surname] = true
		}
		age := w.AgeOf(a)
		if !isChild(a) {
			c.Adults++
			if n.Magic.Awake {
				c.Awake++
			}
			continue
		}
		c.Children++
		switch {
		case n.Guardian != 0 && w.livingParent(a):
			c.GivenUp++
		case n.Guardian != 0:
			c.TakenIn++
		}
		if n.MindedBy != 0 {
			c.Minded++
		}
		if age < 2 {
			c.Babies++
		}
		if age >= 5 {
			c.SchoolAge++
			if n.Lessons > 0 {
				c.Schooled++
			}
		}
	}
	for id, l := range w.Lineage {
		if seen[id] {
			continue
		}
		if l.Born >= since && l.Born <= now {
			c.Births++
		}
		if l.Died != 0 {
			died(l.Born, l.Died, Human) // the parish doesn't note it; most are
		}
	}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || !isChild(a) || w.livingParent(a) {
			continue
		}
		c.Orphans++
		if !w.grownAtHome(a) {
			c.AloneOrphans++
		}
	}
	c.Parted /= 2
	c.Households = len(homes)
	c.Lines = len(lines)
	return c
}

func (c FamilyCensus) String() string {
	school := 0.0
	if c.SchoolAge > 0 {
		school = 100 * float64(c.Schooled) / float64(c.SchoolAge)
	}
	return fmt.Sprintf("families: births %d, died in infancy %d, in childhood %d; children %d (babies %d, orphaned %d, %d with no grown person at home; raised by a guardian %d orphaned + %d given up; minded %d; held %d), schooled %.0f%% of %d, households %d, family lines %d, marriages parted %d, missing %d, awake %d of %d grown",
		c.Births, c.InfantDeaths, c.ChildDeaths, c.Children, c.Babies, c.Orphans, c.AloneOrphans, c.TakenIn, c.GivenUp, c.Minded, c.Held, school, c.SchoolAge, c.Households, c.Lines, c.Parted, c.Missing, c.Awake, c.Adults)
}
