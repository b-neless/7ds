package game

import (
	"testing"

	e "github.com/b-neless/7ds/engine"
)

func worldWith(t *testing.T, seed uint64, c WorldConditions) *World {
	t.Helper()
	pendingConditions = c
	w := GenerateWorld(seed)
	w.SpawnRoster()
	return w
}

// LIFE §167–169: the kind of world chosen at creation: realm size,
// peoples, magic, disasters and temper really change the world; it's kept
// in the save; a harsh world's people are as sensible as ever.
func TestWorldConditions(t *testing.T) {
	def := worldWith(t, 41, DefaultConditions())
	if def.Realm.W != 80 || def.Realm.H != 48 || len(def.Realm.Kingdoms) != 5 {
		t.Fatalf("the standard realm: %dx%d, %d kingdoms", def.Realm.W, def.Realm.H, len(def.Realm.Kingdoms))
	}
	vast := DefaultConditions()
	vast.Size = 2
	wv := worldWith(t, 41, vast)
	if wv.Realm.W <= 80 || len(wv.Realm.Kingdoms) != 7 || len(wv.Realm.Settlements) <= len(def.Realm.Settlements) {
		t.Fatalf("the vast realm: %dx%d, %d kingdoms, %d places", wv.Realm.W, wv.Realm.H, len(wv.Realm.Kingdoms), len(wv.Realm.Settlements))
	}
	small := DefaultConditions()
	small.Size = 0
	if ws := worldWith(t, 41, small); ws.Realm.W >= 80 {
		t.Fatal("the compact realm isn't smaller")
	}
	if pendingConditions != DefaultConditions() {
		t.Fatal("one world's conditions leaked into the next")
	}
	// peaceful against harsh: the same realm, a century on
	wars := func(temper int) int {
		c := DefaultConditions()
		c.Temper = temper
		w := worldWith(t, 41, c)
		w.Prehistory(100)
		return len(w.Realm.Wars)
	}
	if p, h := wars(0), wars(2); p >= h {
		t.Fatalf("peaceful %d wars, harsh %d", p, h)
	}
	// disasters
	dry := func(d int) int {
		c := DefaultConditions()
		c.Disasters = d
		w := worldWith(t, 41, c)
		n := 0
		for y := 0; y < 200; y++ {
			if w.droughtYear(StartYear + y) {
				n++
			}
		}
		return n
	}
	if r, f := dry(0), dry(2); r >= f {
		t.Fatalf("rare %d droughts, frequent %d", r, f)
	}
	// magic: the gifted are commoner
	gifted := func(m int) float64 {
		c := DefaultConditions()
		c.Magic = m
		w := worldWith(t, 41, c)
		sum := 0.0
		for i := 0; i < 400; i++ {
			sum += w.rollMagic(Human).Potential
		}
		return sum / 400
	}
	if r, c := gifted(0), gifted(2); r >= c {
		t.Fatalf("rare magic %.2f, common %.2f", r, c)
	}
	// peoples
	hum := DefaultConditions()
	hum.Peoples = 1
	humans, rng := 0, e.NewRand(5)
	for i := 0; i < 200; i++ {
		if hum.newcomerRace(rng) == Human {
			humans++
		}
	}
	if humans < 170 {
		t.Fatalf("a mostly human world sent %d humans of 200", humans)
	}
	// light detail thinks for people away from you less often
	if s, o := (WorldConditions{Detail: 1, Set: true}).farEvery(); s != 2 || o != 8 {
		t.Fatal("light detail is the same as full")
	}
	// kept with the world
	harsh := DefaultConditions()
	harsh.Temper, harsh.Disasters = 2, 2
	pendingConditions = harsh
	g := newTestGame(t)
	if g.W.cond() != harsh {
		t.Fatal("the world isn't the kind asked for")
	}
	sd, err := g.buildSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.loadSave(sd); err != nil {
		t.Fatal(err)
	}
	if g.W.cond() != harsh {
		t.Fatal("the world's kind was lost in the save")
	}
	// a harsh world's people still look after themselves
	w := g.W
	var plain *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == w.Over && !a.Sleeping && a.NPC.Role != RoleWarden && !a.NPC.Companion && a.NPC.Tr.Brave <= 0.7 && !isChild(a) && a.NPC.Role != RoleChild {
			plain = a
			break
		}
	}
	if plain != nil {
		wolf := w.SpawnWolf(w.Over, plain.X+3*TS, plain.Y, false, false, true)
		for i := 0; i < 3; i++ {
			w.Broadcast(&Stimulus{Kind: StMonster, Map: w.Over, X: wolf.X, Y: wolf.Y, Radius: 10 * TS, Actor: wolf, Severity: 1})
		}
		if plain.NPC.Act == nil || plain.NPC.Act.Kind != ActFlee {
			t.Fatal("in a harsh world, someone stood still for a wolf")
		}
	}
}

// LIFE §170: different seeds make genuinely different worlds.
func TestUniqueWorlds(t *testing.T) {
	a, b := worldWith(t, 101, DefaultConditions()), worldWith(t, 202, DefaultConditions())
	same := 0
	for i := range a.Realm.Biome {
		if a.Realm.Biome[i] == b.Realm.Biome[i] {
			same++
		}
	}
	if same > len(a.Realm.Biome)*9/10 {
		t.Fatal("the same geography")
	}
	names := func(w *World) map[string]bool {
		m := map[string]bool{}
		for _, s := range w.Realm.Settlements {
			if !s.Home && s.Name != "Kingsbridge" {
				m[s.Name] = true
			}
		}
		return m
	}
	na, nb := names(a), names(b)
	shared := 0
	for n := range na {
		if nb[n] {
			shared++
		}
	}
	if shared > len(na)/4 {
		t.Fatal("the same settlements")
	}
	if a.Realm.Kingdoms[1].Ruler == b.Realm.Kingdoms[1].Ruler || a.Realm.Kingdoms[1].Name == b.Realm.Kingdoms[1].Name {
		t.Fatal("the same rulers")
	}
	ga, gb := "", ""
	for _, g := range a.Realm.Guilds {
		ga += g.Name
	}
	for _, g := range b.Realm.Guilds {
		gb += g.Name
	}
	if ga == gb {
		t.Fatal("the same institutions")
	}
	ha, hb := "", ""
	for _, h := range a.History {
		ha += h.Text
	}
	for _, h := range b.History {
		hb += h.Text
	}
	if ha == hb {
		t.Fatal("the same history")
	}
	// the rare ones: who in the valley has the strongest gift
	gifted := func(w *World) (string, float64) {
		best, bp := "", -1.0
		for _, x := range w.Actors {
			if x.NPC != nil && x.NPC.Magic.Potential > bp {
				best, bp = x.Name, x.NPC.Magic.Potential
			}
		}
		return best, bp
	}
	an, ap := gifted(a)
	bn, bp := gifted(b)
	if an == bn && ap == bp {
		t.Fatal("the same gifted few")
	}
}
