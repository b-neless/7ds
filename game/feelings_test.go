package game

import (
	"testing"
)

// LIFE §10, §11: villagers' own feelings show in what they do, unprompted:
// anger, embarrassment, nerves, sadness, suspicion, pride, and puzzlement
// after misunderstanding you.
func TestFeelingsShowUnprompted(t *testing.T) {
	w := newTestWorld(t)
	a := villager(w)
	cases := []struct {
		name string
		set  func(n *NPC)
		want []Anim
	}{
		{"anger", func(n *NPC) { n.Emo.Anger = 0.9 }, []Anim{AnAngry, AnCrossArms}},
		{"embarrassment", func(n *NPC) { n.Emo.Embarrass = 0.8 }, []Anim{AnShy}},
		{"fear", func(n *NPC) { n.Emo.Fear = 0.8 }, []Anim{AnNervous}},
		{"sadness", func(n *NPC) { n.Emo.Sad = 0.9 }, []Anim{AnSad, AnSigh}},
		{"suspicion", func(n *NPC) { n.Emo.Suspicion = 0.9 }, []Anim{AnCrossArms}},
		{"pride", func(n *NPC) { n.Emo.Confidence, n.Emo.Happy = 0.9, 0.8 }, []Anim{AnProud}},
		{"puzzlement", func(n *NPC) { n.misT = w.Clock - 1 }, []Anim{AnConfused, AnShrug}},
	}
	for _, c := range cases {
		n := a.NPC
		n.Emo = Emotions{}
		n.misT = 0
		n.Act, n.Conv = nil, nil
		n.Needs[NEnergy] = 90
		n.StretchDay = w.Day() + 1
		n.Low = 0
		c.set(n)
		got := false
		for i := 0; i < 400 && !got; i++ {
			a.AnimLock, a.Anim, a.Sleeping, a.Moving, a.Seat = 0, AnIdle, false, false, nil
			n.gestT = -1000
			w.ambientGesture(a)
			for _, an := range c.want {
				got = got || a.Anim == an
			}
		}
		if !got {
			t.Errorf("%s never showed (last %v)", c.name, a.Anim)
		}
	}
}

// LIFE §13: the wedding has its dance (the couple lead it in the chapel
// yard and the guests join), and Longnight has its Lantern round about the
// fire.
func TestDancesAtWeddingsAndHolyDays(t *testing.T) {
	w := newTestWorld(t)
	tobin, hettie := w.ByName["Tobin Reed"], w.ByName["Hettie Crumb"]
	tobin.NPC.Spouse, hettie.NPC.Spouse = 0, 0
	w.Marry(tobin, hettie)
	c := w.Ceremonies[0]
	w.Clock = float64(c.Day-w.DayOffset)*1440 + 10.9*60
	ch := w.chapel()
	danced := map[int]bool{}
	for i := 0; i < 160; i++ {
		runMinutes(w, 1)
		for _, id := range append(append([]int{}, c.Who...), c.Guests...) {
			if a := w.actorByID(id); a != nil && (a.Anim == AnCourtly || a.Anim == AnRound || a.Anim == AnJig || a.Anim == AnDance || a.Anim == AnStamp) && w.BuildingAt(a.Map, a.X, a.Y) != ch {
				danced[id] = true
			}
		}
	}
	if !danced[tobin.ID] || !danced[hettie.ID] {
		t.Fatalf("the couple didn't lead the dance (danced: %v)", danced)
	}
	if len(danced) < 4 {
		t.Fatalf("only %d danced at the wedding", len(danced))
	}
	if !knows(w.dancesOf(tobin), "step") && w.favouriteDance(tobin, "wedding") == nil {
		t.Fatal("the couple don't know the wedding dance after dancing it")
	}
	t.Logf("%d danced at the wedding", len(danced))
}

func TestLanternRoundOnLongnight(t *testing.T) {
	w := newTestWorld(t)
	for w.Season() != 3 || w.SeasonDay() != festivalDay {
		w.Clock += 1440
	}
	w.Clock = float64(int(w.Clock/1440))*1440 + 16.5*60
	w.SetWeather(WClear)
	w.Weather.Forced = true
	runMinutes(w, 20)
	fire := w.longnightFire()
	if !w.Festival || fire == nil {
		t.Fatal("no Longnight fire")
	}
	var near []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC && !isChild(a) && len(near) < 6 {
			a.Sleeping, a.Seat, a.NPC.Act, a.Moving = false, nil, nil, false
			w.Teleport(a, fire.Map, fire.X+float64(len(near)%3-1)*TS, fire.Y+TS+float64(len(near)/3)*TS)
			near = append(near, a)
		}
	}
	near[0].NPC.Dances = map[string]float64{"lantern": 0.9}
	round := 0
	for i := 0; i < 2000 && round < 2; i++ {
		for _, a := range near {
			a.AnimLock = 0
			a.Anim = AnIdle
		}
		w.lastDance = -1000
		w.longnightTick()
		round = 0
		for _, a := range near {
			if a.Anim == danceByKey("lantern").An {
				round++
			}
		}
	}
	if round < 2 {
		t.Fatalf("no Lantern round at the Longnight fire (%d dancing)", round)
	}
}
