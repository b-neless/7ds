package game

import (
	"strings"
	"testing"
)

// Longnight: paper lanterns round the square lit at dusk, sky lanterns
// sent up from the bonfire, and one of your own.
func TestLongnightLanterns(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	for w.Season() != 3 || w.SeasonDay() != festivalDay {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 14*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	runMinutes(w, 30)
	if !w.Festival {
		t.Fatal("no Longnight festival")
	}
	var lanterns []*Object
	for _, o := range w.festObjs {
		if o.Name == "Longnight lantern" {
			lanterns = append(lanterns, o)
		}
	}
	fire := w.longnightFire()
	if len(lanterns) < 4 || fire == nil {
		t.Fatalf("%d lanterns, fire %v", len(lanterns), fire != nil)
	}
	if lanterns[0].Lit {
		t.Fatal("lanterns lit in the afternoon")
	}
	x, y := fire.X, fire.Y+40
	w.Teleport(p, w.Over, x, y)
	p.Dir = DirUp
	if w.objectAction(p, fire) == "Light a sky lantern" {
		t.Fatal("offered a lantern before dusk")
	}
	for w.Hour() < longnightDusk+0.6 {
		runMinutes(w, 1)
	}
	if !lanterns[0].Lit {
		t.Fatal("lanterns dark at dusk")
	}
	up := 0
	for _, pt := range w.Parts {
		if pt.Kind == PLantern {
			up++
		}
	}
	if up == 0 {
		t.Fatal("no sky lanterns from the bonfire")
	}
	// one of your own, for an old friend
	var friend *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !isChild(a) && a.Name != "Mira Venn" {
			friend = a
			break
		}
	}
	friend.NPC.Dead = true
	friend.NPC.R(p.ID).Aff = 50
	if w.objectAction(p, fire) != "Light a sky lantern" {
		t.Fatalf("label %q", w.objectAction(p, fire))
	}
	msg := w.UseObject(p, fire)
	if !strings.Contains(msg, firstName(friend.Name)) {
		t.Fatalf("lantern: %q", msg)
	}
	if w.objectAction(p, fire) == "Light a sky lantern" || w.LightLantern(p) == msg {
		t.Fatal("a second lantern")
	}
}
