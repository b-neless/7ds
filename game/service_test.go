package game

import "testing"

// Restday morning: the bell, the village up at the chapel filling the
// pews, Aldo preaching; sit through it and you come away steadier.
func TestRestdayService(t *testing.T) {
	w := newTestWorld(t)
	w.Clock = float64(int(w.Clock/1440)+1)*1440 + 8.5*60
	for !w.IsRestDay() {
		w.Clock += 1440
	}
	w.SetWeather(WClear)
	w.Weather.Forced = true
	bells := 0
	w.Sfx = func(name string, x, y float64, m *Map, vol float32) {
		if name == "bell" {
			bells++
		}
	}
	ch := w.BuildingByKind(BChapel)
	var pews []*Object
	for _, o := range ch.Map.Objects {
		if o.Kind == OPew && o.Bld == ch.ID {
			pews = append(pews, o)
		}
	}
	p := w.Player
	most, preached := 0, false
	for w.Hour() < 10.4 {
		runMinutes(w, 1)
		if w.Hour() >= serviceBell && p.Seat == nil {
			for _, pew := range pews {
				if i := pew.FreeSpot(SpSit, p); i >= 0 {
					x, y := pew.SpotPos(i)
					w.Teleport(p, pew.Map, x, y)
					w.SitOn(p, pew, i)
					break
				}
			}
		}
		n := 0
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "at the Restday service" && w.BuildingAt(a.Map, a.X, a.Y) == ch {
				n++
			}
		}
		most = max(most, n)
		if al := w.ByName["Brother Aldo"]; al != nil && al.BubbleT > 0 && w.BuildingAt(al.Map, al.X, al.Y) == ch && w.Hour() >= serviceStart {
			preached = true
		}
	}
	if bells == 0 || most < 6 || !preached {
		t.Fatalf("bell %d, at most %d in the chapel, preached %v", bells, most, preached)
	}
	if p.P.ServiceDay != w.today1() {
		t.Logf("seat %v mins %d", p.Seat != nil, p.P.ServiceMins)
		t.Fatalf("sat through it: day %d, resolve %.1f", p.P.ServiceDay, p.P.Resolve)
	}
	// not on a working day
	w.Clock += 1440
	for w.IsRestDay() {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 9.6*60
	if w.serviceTime() {
		t.Fatal("a service on a working day")
	}
}
