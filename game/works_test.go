package game

import (
	"strings"
	"testing"
)

func TestVillageWorks(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	count := func(k ObjKind) int {
		n := 0
		for _, o := range w.Over.Objects {
			if o.Kind == k && !o.Hidden {
				n++
			}
		}
		return n
	}
	wk := w.currentWork()
	if wk == nil || wk.Key != "lamps" {
		t.Fatal("the first project should be the road lamps")
	}
	if msg := w.GiveToWorks(p); !strings.Contains(msg, "nothing") {
		t.Fatalf("gave without the goods: %q", msg)
	}
	lamps := count(OLamp)
	p.Inv.Add(IIronIngot, 6)
	p.Inv.Add(IFirewood, 6)
	msg := w.GiveToWorks(p)
	if !wk.Done || !strings.Contains(msg, "everything") || p.Inv.Count(IIronIngot) != 2 {
		t.Fatalf("giving everything didn't finish it: %q", msg)
	}
	if count(OLamp) != lamps+4 || len(wk.Placed) != 4 {
		t.Fatalf("lamps built: %d (placed %d)", count(OLamp)-lamps, len(wk.Placed))
	}
	thanked := false
	for _, m := range p.P.Post {
		thanked = thanked || strings.Contains(m.Body, "in your debt")
	}
	if !thanked {
		t.Fatal("the elder didn't write to thank you")
	}
	if next := w.currentWork(); next == nil || next.Key != "benches" {
		t.Fatal("the next project didn't begin")
	}
	// villagers chip in by themselves
	benches := count(OBench)
	for i := 0; i < 120 && !w.currentWorkIs("well"); i++ {
		w.worksDay()
	}
	if !w.currentWorkIs("well") || count(OBench) != benches+2 {
		t.Fatal("the village never finished the benches on its own")
	}
	gave := false
	for _, n := range w.Notices {
		gave = gave || strings.Contains(n, "gave") && strings.Contains(n, "benches")
	}
	if !gave {
		t.Fatal("no notices of who gave what")
	}
	// the shrine blesses whoever stops to pray
	for !w.currentWorkIs("shrine") {
		cw := w.currentWork()
		for id, n := range workDefFor(cw.Key).Needs {
			cw.Have[id] = n
		}
		w.finishWork(cw)
	}
	sh := w.currentWork()
	for id, n := range workDefFor(sh.Key).Needs {
		sh.Have[id] = n
	}
	w.finishWork(sh)
	var shrine *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OShrine {
			shrine = o
		}
	}
	if shrine == nil || w.objectAction(p, shrine) != "Pray at the shrine" {
		t.Fatal("no shrine to pray at")
	}
	res := p.P.Resolve
	w.UseObject(p, shrine)
	if p.P.Resolve <= res {
		t.Fatal("praying at the shrine did nothing")
	}
	res = p.P.Resolve
	w.UseObject(p, shrine)
	if p.P.Resolve != res {
		t.Fatal("the shrine blesses twice a day")
	}
	// it all survives a save
	l := count(OLamp)
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	if count(OLamp) != l || !w.currentWorkIs("flowers") {
		t.Fatalf("works after loading: %d lamps (want %d), current %v", count(OLamp), l, w.currentWork())
	}
}
