package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Tables laid for meals (FIXES §21). Whoever sits down to eat at a table
// has a bowl and a cup set before them on the board, at their own place,
// on the near or the far side as they sit; when they've eaten and got up,
// it's cleared. A table nobody's eating at is bare.

// diner: someone sat eating at a table: how far along it from its middle
// (in art pixels), and whether on its near side (facing away from us).
type diner struct {
	dx   int
	near bool
}

// tableDiners: who's eating at this table now.
func (w *World) tableDiners(o *Object) []diner {
	if o.Map == nil {
		return nil
	}
	img := o.Art.scaled().Frames[0]
	half := float64(img.W) / 2
	var out []diner
	for _, a := range w.Actors {
		if a.Map != o.Map || a.Removed || a.Seat == nil || a.Anim != AnSitEat && a.Anim != AnEat && a.Anim != AnSitDrink {
			continue
		}
		dx := a.X - o.X
		dy := a.Y - o.Y
		if math.Abs(dx) > half+TS || math.Abs(dy) > 1.6*TS {
			continue
		}
		out = append(out, diner{dx: int(math.Round(dx)), near: dy > 0})
	}
	return out
}

// laidTable: the table's own picture with places set for those eating.
func laidTable(base *Art, ds []diner) *Art {
	src := base.Frames[0]
	m := src.Clone()
	clay := hueRamp(0xc89a6a)
	stew := e.Hex(0x7a4a2a)
	pewter := hueRamp(0x9a9aa4)
	for _, d := range ds {
		x := src.W/2 + d.dx/2 - 2
		y := 2 // the far side
		if d.near {
			y = 7
		}
		x = max(1, min(src.W-6, x))
		// a bowl, with its stew
		m.HLine(x, x+3, y, clay[rLight])
		m.HLine(x+1, x+2, y, stew)
		m.HLine(x, x+3, y+1, clay[rBase])
		m.HLine(x+1, x+2, y+2, clay[rShade])
		// a cup beside it
		m.VLine(x+5, y-1, y+1, pewter[rBase])
		m.Set(x+5, y-1, pewter[rLight])
	}
	return nativeArt(base.OX, base.OY, m)
}

// laidKey: a key for the cache of a table with its places set.
func laidKey(ds []diner) string {
	s := ""
	for _, d := range ds {
		s += fmt.Sprintf("%d%v;", d.dx/4, d.near)
	}
	return s
}
