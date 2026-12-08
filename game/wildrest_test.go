package game

import (
	"fmt"
	"testing"
)

// Deer and boar keep resting hours (FIXES §81): a deer beds down at midday
// and is up and feeding at dusk; a boar lies up through the day and is out
// after dark; lying, they're drawn lying, legs under them; startled, up and
// away.
func TestDeerAndBoarKeepHours(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	inMap, inX, inY := p.Map, p.X, p.Y
	outdoorsAt(t, w, nearTrees(w, 2))
	m := w.Over
	tx, ty := p.TileXY()
	var deer, boar *Actor
	for dy := -60; dy <= 60 && boar == nil; dy += 3 {
		for dx := -80; dx <= 80 && boar == nil; dx += 3 {
			x, y := tx+dx, ty+dy
			if !m.In(x, y) || !m.Walkable(x, y) || m.At(x, y).IsWater() || m.BldAt(x, y) >= 0 {
				continue
			}
			cx, cy := tileCenter(x, y)
			busy := false
			for _, a := range w.Actors {
				if a.NPC != nil && !a.Removed && a.Map == m && dist(a.X, a.Y, cx, cy) < 16*TS {
					busy = true // somewhere out of the way of people
				}
			}
			if busy {
				continue
			}
			if deer == nil {
				deer = w.SpawnWild(m, cx, cy, WildDeer)
			} else if dist(cx, cy, deer.X, deer.Y) > 4*TS {
				boar = w.SpawnWild(m, cx, cy, WildBoar)
			}
		}
	}
	if deer == nil || boar == nil {
		t.Skip("no open ground")
	}
	if inMap == w.Over {
		t.Skip("nowhere indoors to be out of their sight")
	}
	w.Teleport(p, inMap, inX, inY) // indoors: nobody about to watch
	for _, a := range w.Actors {
		if a.Mon != nil && (a.Kind == KWolf || a.Kind == KAlpha) {
			a.Removed = true // and no wolf about to keep them on their feet
		}
	}
	day := float64(int(w.Clock/1440)) * 1440
	run := func(hour float64, secs float64) {
		w.Clock = day + hour*60
		for i := 0; i < int(secs*60); i++ {
			w.Tick++
			w.updateWildlife(1.0 / 60)
		}
	}
	standing := wildFrame(deer)
	run(12.75, 20)
	if !deer.Wild.lying || deer.Moving || !boar.Wild.lying || boar.Moving {
		who := ""
		if wa := deer.Wild.Watch; wa != nil {
			who = fmt.Sprintf("%s %v %.0f tiles", wa.Name, wa.Kind, dist(wa.X, wa.Y, deer.X, deer.Y)/TS)
		}
		t.Fatalf("midday: deer lying %v (flee %.1f mood %d moving %v, watching %s), boar lying %v", deer.Wild.lying, deer.Wild.fleeT, deer.Wild.Mood, deer.Moving, who, boar.Wild.lying)
	}
	if dist(deer.X, deer.Y, deer.Wild.HomeX, deer.Wild.HomeY) > 2*TS {
		t.Fatal("the deer bedded down away from its lying-up place")
	}
	if lying := wildFrame(deer); lying == nil || lying.H >= standing.H {
		t.Fatal("a deer lying down drawn standing")
	}
	// dusk: the deer's up and feeding; after dark the boar's out
	run(19.5, 5)
	if deer.Wild.lying {
		t.Fatal("still bedded down at dusk")
	}
	run(22, 5)
	if boar.Wild.lying {
		t.Fatal("a boar lying up after dark")
	}
	// lying at midday, a step too close and it's up and away
	run(12.75, 20)
	if !deer.Wild.lying {
		t.Fatal("not bedded down again")
	}
	w.Teleport(p, m, deer.X+TS, deer.Y)
	up := false
	for i := 0; i < 60*6 && !up; i++ {
		w.Tick++
		w.updateWildlife(1.0 / 60)
		up = !wildLying(deer)
	}
	if !up {
		t.Fatal("lay there with someone standing over it")
	}
}

// Winter coats (FIXES §68): in the cold months a deer, a rabbit and a boar
// are drawn in their winter coats, and out of them again in spring.
func TestWinterCoats(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	m := w.Over
	p := w.Player
	for _, k := range []WildKind{WildDeer, WildRabbit, WildBoar} {
		a := w.SpawnWild(m, p.X+6*TS, p.Y, k)
		a.Dir = DirLeft
		for w.Season() == 3 {
			w.DayOffset++
		}
		w.updateWildlife(1.0 / 60)
		summer := wildFrame(a)
		for w.Season() != 3 {
			w.DayOffset++
		}
		w.updateWildlife(1.0 / 60)
		if !a.Wild.winter {
			t.Fatalf("a %s not in its winter coat in winter", wildSpeciesList[k].Noun)
		}
		a.Dir = DirLeft
		winter := wildFrame(a)
		same := winter.W == summer.W && winter.H == summer.H
		for i := range winter.Pix {
			if same && winter.Pix[i] != summer.Pix[i] {
				same = false
			}
		}
		if same {
			t.Fatalf("a %s looks the same in winter", wildSpeciesList[k].Noun)
		}
		a.Removed = true
	}
}
