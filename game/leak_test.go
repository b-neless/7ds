package game

import (
	"runtime"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// Making a new world (a load, a new game) lets the old one go: global
// caches keyed by the old maps and art used to keep every world ever made
// alive, a few hundred megabytes a time.
func TestWorldsDontLeak(t *testing.T) {
	heap := func() uint64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	make1 := func() {
		g := newTestGame(t)
		fb := e.NewImage(ScreenW, ScreenH)
		for i := 0; i < 3; i++ {
			g.Update()
			g.Draw(fb)
		}
		x, y := tileCenter(16, 40)
		g.W.FindPath(nil, g.W.Over, 60, 45, int(x)/TS, int(y)/TS, nil)
	}
	make1()
	base := heap()
	for i := 0; i < 6; i++ {
		make1()
	}
	if grown := int64(heap()) - int64(base); grown > 120<<20 {
		t.Fatalf("six more worlds grew the heap by %d MB", grown>>20)
	}
}
