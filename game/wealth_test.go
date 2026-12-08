package game

import "testing"

// A comfortable household (BIRTH §149): a family out in the realm that's
// well off by its own work and its place's wealth lives in a larger house,
// dressed in finer cloth, with a servant of the place living in who keeps
// the house in working hours; none of it given, all of it from who they
// are (the birth is controlled only to fall to such a household).
func TestAComfortableHousehold(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		s := placeOf(w, p)
		if s == nil || s.Kind != "town" && s.Kind != "city" || p.Lodging != "house" {
			return false
		}
		f := w.folkIdx().byID[p.Mother]
		return f != nil && householdMeans(s, w.folkHousehold(s.Name, f.House), "house") == 2
	})
	w := g.W
	mo, lp := checkBornAbroad(t, w, "house")
	h := w.liveHomeOf(mo)
	if h == nil || h.Means != 2 {
		t.Fatal("not a comfortable household after all")
	}
	if b := mo.NPC.Home; b.W < 10 || b.H < 8 {
		t.Fatalf("a comfortable household in a %dx%d house", b.W, b.H)
	}
	if !mo.Sheet.Look.Cape {
		t.Fatal("not dressed in good cloth")
	}
	sv := w.actorByID(h.Servant)
	if sv == nil || sv.NPC == nil || sv.NPC.Occupation != "servant" || sv.NPC.Home != mo.NPC.Home || sv.NPC.Region != lp.Name {
		t.Fatal("no servant of the place living in")
	}
	// in working hours the servant keeps the house
	for i := 0; i < 400 && (sv.NPC.Act == nil || sv.NPC.Act.Label != "keeping the house"); i++ {
		runMinutes(w, 30)
	}
	if sv.NPC.Act == nil || sv.NPC.Act.Label != "keeping the house" {
		t.Fatal("the servant never kept the house")
	}
}

// A tutor for a comfortable household's child (BIRTH §149: tutors, formal
// education): a scholar of the place engaged to come to the house on
// working mornings; the child sits their lessons with them at home.
// (Controlled: the child is made six.)
func TestATutorAtHome(t *testing.T) {
	g := bornGameWhere(t, 777, func(w *World, p Pregnancy) bool {
		s := placeOf(w, p)
		if s == nil || s.Kind != "town" && s.Kind != "city" || p.Lodging != "house" {
			return false
		}
		f := w.folkIdx().byID[p.Mother]
		if f == nil || householdMeans(s, w.folkHousehold(s.Name, f.House), "house") != 2 {
			return false
		}
		for _, o := range w.folkIdx().living(s.Name) {
			if o.Work == "scholar" && o.House != f.House {
				return true
			}
		}
		return false
	})
	w := g.W
	p := w.Player
	mo, lp := checkBornAbroad(t, w, "house")
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy, p.Cuddled = nil, false
	}
	for i := 0; i < 6 && w.folkIdx().byID[p.ID] == nil; i++ {
		runMinutes(w, 360) // (the child's own record is kept from their first day's end)
	}
	p.P.BornAt -= 6 * DaysPerYear * 1440 * growScale(p)
	p.P.Age = w.ageYears(p)
	if f := w.folkIdx().byID[p.ID]; f != nil {
		f.Born -= int(6 * DaysPerYear * growScale(p)) // (the records' age with it)
	} else {
		t.Fatal("no record of the child")
	}
	w.engageTutors()
	tu := w.tutorFor(p)
	if tu == nil || tu.NPC == nil || w.folkIdx().byID[tu.ID].Work != "scholar" || tu.NPC.Region != lp.Name {
		t.Fatal("no scholar of the place engaged to teach the child")
	}
	if has, who := w.schoolFor(p); !has || who != firstName(tu.Name) {
		t.Fatalf("the child's lessons aren't with their tutor (%v, %q)", has, who)
	}
	// a working morning: the tutor comes to the house, and the lessons
	for w.IsRestDay() || w.Hour() < 9 || w.Hour() >= 10 {
		w.Clock += 30
	}
	if act := w.regionWork(tu, lp); act == nil || act.Label != "teaching the "+w.liveHomeOf(mo).Family+" children" {
		t.Fatal("the tutor doesn't come to teach")
	}
	if msg := g.SitLessons(); msg != "#close" || p.P.SchoolDay != w.dayIndex()+1 {
		t.Fatalf("no lessons at home: %q", msg)
	}
}
