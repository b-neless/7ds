package game

import (
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// bedRoom: a small room with one bed of a kind, and the valley's grown-ups
// to sleep in it.
func bedRoom(t *testing.T, kind int, double bool) (*Game, *World, *Object, []*Actor) {
	t.Helper()
	g := newbornGame(t)
	w := g.W
	m := NewMap("bedroom", "A bedroom", 10, 8, TFloorWood)
	m.Indoor = true
	w.AddMap(m)
	o := w.bed(m, 4, 3, double, 0x3c6eb8)
	o.bedKind = int8(kind + 1)
	var grown []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.Sheet != nil && !a.Removed && a.Sheet.Look.Baby == 0 && !isChild(a) && len(grown) < 2 {
			grown = append(grown, a)
		}
	}
	return g, w, o, grown
}

// skinAt: how many of an image's pixels are this person's skin.
func skinIn(img *Img, skin uint32, y0, y1 int) int {
	n := 0
	for y := max(0, y0); y < min(img.H, y1); y++ {
		for x := 0; x < img.W; x++ {
			if img.At(x, y)&0xffffff == skin&0xffffff && img.At(x, y)>>24 > 0 {
				n++
			}
		}
	}
	return n
}

// Sleeping looks like sleeping (FIXES §1, §5, §27; ART §25-27): the head
// on the pillow with the eyes closed, the shoulders below it, the body under
// the blanket (nothing of them shows below its edge but their hands on the
// covers), and the sleeper drawn with the bed, never as a head on its own.
// In every kind of bed, single and double, two sleepers side by side apart.
func TestSleepingInBed(t *testing.T) {
	for kind := 0; kind < NumBedKinds; kind++ {
		for _, double := range []bool{false, true} {
			if double && (kind == BedChild || kind == BedCot) {
				continue
			}
			g, w, o, grown := bedRoom(t, kind, double)
			n := len(o.Spots)
			if n != map[bool]int{false: 1, true: 2}[double] {
				t.Fatalf("%s: %d sleeping places", bedKindNames[kind], n)
			}
			for i := 0; i < n; i++ {
				a := grown[i]
				w.Teleport(a, o.Map, o.X, o.Y+TS)
				a.NPC.Act = nil
				w.SitOn(a, o, i)
				a.bedIn = 0 // already settled
				a.Sleeping = true
				if !w.inBedDrawn(a) {
					t.Fatalf("%s: a sleeper isn't drawn with their bed", bedKindNames[kind])
				}
			}
			img, _, _ := g.bedComposite(o)
			l := layoutOf(kind, double)
			extra := img.H - l.h
			for i := 0; i < n; i++ {
				a := grown[i]
				skin := e.Hex(a.Sheet.Look.Skin)
				sh := w.shapeOf(a, l, i, phLying)
				head := skinIn(img, skin, extra+l.pillowTop-4, extra+sh.top+2)
				if head < 2 {
					t.Fatalf("%s: no face on the pillow (%d skin pixels)", bedKindNames[kind], head)
				}
				below := skinIn(img, skin, extra+sh.top+8, img.H)
				if below > 0 {
					t.Fatalf("%s: %d pixels of the sleeper show below the blanket's edge", bedKindNames[kind], below)
				}
			}
			if double {
				if d := l.slots[1] - l.slots[0]; d < 14 {
					t.Fatalf("%s: two sleepers %d px apart", bedKindNames[kind], d)
				}
			}
			// an empty bed is still a bed: pillow, blanket, frame
			for i := 0; i < n; i++ {
				w.StandUp(grown[i])
			}
			empty, _, _ := g.bedComposite(o)
			if empty.Pix == nil || skinIn(empty, e.Hex(grown[0].Sheet.Look.Skin), 0, empty.H) > 0 {
				t.Fatalf("%s: someone's still drawn in an empty bed", bedKindNames[kind])
			}
		}
	}
}

// Into bed and out again (FIXES §6, §7): someone gets in by sitting on the
// edge and lying down, not by appearing asleep; getting up, they sit up and
// stretch, and stand still a moment before going anywhere.
func TestIntoBedAndOut(t *testing.T) {
	_, w, o, grown := bedRoom(t, BedPlain, false)
	a := grown[0]
	w.Teleport(a, o.Map, o.X, o.Y+TS)
	a.NPC.Act = nil
	w.SitOn(a, o, 0)
	if ph, _ := w.bedPhase(a); ph != phSitEdge {
		t.Fatalf("getting into bed began at phase %d, not sitting on the edge", ph)
	}
	if w.inBedDrawn(a) {
		t.Fatal("sitting on the edge, they're drawn lying down")
	}
	w.Clock += bedSitT + 0.01
	if ph, _ := w.bedPhase(a); ph != phLieDown {
		t.Fatalf("then phase %d, not lying down", ph)
	}
	w.Clock += bedLieT
	if ph, _ := w.bedPhase(a); ph != phLying || !w.inBedDrawn(a) {
		t.Fatalf("then phase %d, not lying in bed", ph)
	}
	// awake, still in bed: sitting up against the headboard
	a.Sleeping = false
	if ph, _ := w.bedPhase(a); ph != phSitUp {
		t.Fatalf("awake in bed: phase %d, not sitting up", ph)
	}
	// up: a stretch, standing still a moment
	w.StandUp(a)
	if a.holdT <= 0 || a.bedOut != w.Clock {
		t.Fatal("got out of bed without a stretch")
	}
	x0, y0 := a.X, a.Y
	w.GoTo(a, a.Map, a.X+3*TS, a.Y)
	for i := 0; i < 20; i++ {
		w.Navigate(a, tick, a.Speed)
	}
	if a.X != x0 || a.Y != y0 {
		t.Fatal("set off before the stretch was over")
	}
	for i := 0; i < 600 && a.X == x0; i++ {
		w.Clock += w.gameMinutes(tick)
		w.Navigate(a, tick, a.Speed)
	}
	if a.X == x0 {
		t.Fatal("never set off after the stretch")
	}
}

// A baby in a cradle is drawn lying in it: their face on its pillow, the
// blanket over them, nothing of them anywhere else (FIXES §5, §29).
func TestBabyInTheCradle(t *testing.T) {
	g := newbornGame(t)
	w := g.W
	p := w.Player
	cr := w.cradleObject(p.Map, int(p.X)/TS+2, int(p.Y)/TS)
	if c := p.CarriedBy; c != nil {
		w.DropActor(c)
	}
	w.Teleport(p, cr.Map, cr.X, cr.Y)
	w.SitOn(p, cr, 0)
	p.Sleeping = true
	if !inCradleDrawn(p) {
		t.Fatal("a baby in the cradle is drawn on their own")
	}
	img, _, _ := g.cradleComposite(cr)
	skin := e.Hex(p.Sheet.Look.Skin)
	if skinIn(img, skin, 0, 9) < 4 {
		t.Fatal("no little face on the cradle's pillow")
	}
	empty, _, _ := g.cradleComposite(w.cradleObject(p.Map, int(p.X)/TS-2, int(p.Y)/TS))
	if skinIn(empty, skin, 0, empty.H) > 0 {
		t.Fatal("a baby in an empty cradle")
	}
}
