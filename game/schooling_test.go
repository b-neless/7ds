package game

import (
	"strings"
	"testing"
)

func TestLessonsAndApprenticeships(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	var kids []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleChild && !a.Removed {
			kids = append(kids, a)
		}
	}
	if len(kids) < 2 {
		t.Skipf("only %d children in this village", len(kids))
	}
	young, teen := kids[0], kids[1]
	// make one old enough for an apprenticeship, the other young
	teen.NPC.Born = w.dayIndex() - int((adultAge(raceOf(teen))-2)*DaysPerYear)
	young.NPC.Born = w.dayIndex() - int(8*DaysPerYear)
	w.apprenticeshipsDay()
	if teen.NPC.Master == 0 || teen.NPC.Trade == RoleChild {
		t.Fatal("a child two years off coming of age should have a master")
	}
	if young.NPC.Master != 0 {
		t.Fatal("an eight-year-old shouldn't be apprenticed")
	}
	master := w.actorByID(teen.NPC.Master)
	if master == nil || master.NPC.Role != teen.NPC.Trade {
		t.Fatal("the master doesn't ply the trade")
	}
	// a working morning: lessons for the young one, the trade for the teen
	for w.IsRestDay() || w.Hour() < 9 || w.Hour() > 9.2 {
		runMinutes(w, 10)
	}
	runMinutes(w, 150)
	if young.NPC.Lessons <= 0 {
		t.Fatalf("the young child sat no lessons (doing: %v)", young.NPC.Act)
	}
	// later, when the master's hours come round (a bard's are the evening)
	for i := 0; i < 150 && teen.NPC.Craft <= 0; i++ {
		runMinutes(w, 10)
	}
	if teen.NPC.Craft <= 0 {
		t.Logf("master %s (%v)", master.Name, master.NPC.Role)
		t.Fatal("the apprentice learned nothing at the master's side")
	}
	// they talk about it
	if s := w.apprenticeTalk(teen); s == "" {
		t.Fatal("an apprentice should talk about the trade")
	}
	// coming of age settles the trade
	trade := teen.NPC.Trade
	teen.NPC.Craft = 0.8
	w.comeOfAge(teen)
	if teen.NPC.Role != trade || teen.NPC.Title != "Journeyman "+lowerTitle(trade) {
		t.Fatalf("came of age as %v %q, want a journeyman %v", teen.NPC.Role, teen.NPC.Title, trade)
	}
	// saved
	young.NPC.Master, young.NPC.Trade, young.NPC.Craft = master.ID, master.NPC.Role, 0.3
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	y2 := g.W.ByName[young.Name]
	if y2 == nil || y2.NPC.Master == 0 || y2.NPC.Craft != 0.3 || y2.NPC.Lessons <= 0 {
		t.Fatal("apprenticeship and lessons weren't saved")
	}
}

func lowerTitle(r Role) string { return strings.ToLower(RoleTitles[r]) }

// Every door can be walked through: nothing stands just inside it.
func TestDoorwaysClear(t *testing.T) {
	for _, seed := range []uint64{777, 4242, 1} {
		w := GenerateWorld(seed)
		for _, b := range w.Buildings {
			for i := range b.Doors {
				dx, dy := b.DoorTile(i)
				if !b.Map.Walkable(dx, dy) || !b.Map.Walkable(dx, dy-1) {
					t.Fatalf("seed %d: the door of %s is blocked", seed, b.Name)
				}
			}
			if len(b.Doors) == 0 || b.Map.Indoor {
				continue
			}
			// every chair and bed can be reached from the door
			m := b.Map
			seen := map[pt]bool{}
			dx, dy := b.DoorTile(0)
			q := []pt{{dx, dy}}
			seen[q[0]] = true
			for len(q) > 0 {
				c := q[0]
				q = q[1:]
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					n := pt{c.X + d[0], c.Y + d[1]}
					if !seen[n] && b.Inside(n.X, n.Y) && m.Walkable(n.X, n.Y) {
						seen[n] = true
						q = append(q, n)
					}
				}
			}
			for _, o := range m.Objects {
				if o.Bld != b.ID || (o.Kind != OChair && o.Kind != OBed) {
					continue
				}
				ok := false
				for y := o.TY; y < o.TY+max(1, o.TH); y++ {
					for x := o.TX; x < o.TX+max(1, o.TW); x++ {
						for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
							if seen[pt{x + d[0], y + d[1]}] {
								ok = true
							}
						}
					}
				}
				if !ok {
					t.Fatalf("seed %d: a %s in %s can't be reached from the door", seed, o.Label(), b.Name)
				}
			}
		}
	}
}
