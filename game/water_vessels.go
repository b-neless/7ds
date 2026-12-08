package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Water vessels and rain water (WORLD §147, §148). Water has volume and
// weight here as far as it matters in a day: a leather flask holds a
// drink; a fired clay jar six; a wooden bucket ten; a rain butt in the yard
// forty. Full jars and buckets are heavy: carrying them slows you. Fill
// them at a well (clean), at the river, a lake or a pond (as safe as that
// water is), or from the butt (rain water, clean enough); the butt fills
// only from the sky, a little for a shower and a lot for a downpour, and
// in summer it slowly dries if it doesn't rain. Water carried is used
// where it's wanted: a trough, a bird bath, a cage's dish, or poured into
// your flasks (a well's or the butt's clean, the river's still river
// water) or into the butt. (A cooking pot's boiling of river water is at
// the campfire and the stove.)

const (
	bucketHolds = 10
	jarHolds    = 6
	buttHolds   = 40
)

func init() {
	def := func(id ItemID, name string, price int, desc string) {
		Items[id] = &ItemDef{Name: name, Cat: CatMaterial, Price: price, Desc: desc}
	}
	def(IBucket, "Bucket", 4, "A wooden bucket with a rope handle. Holds ten drinks' worth: fill it at a well, the river or a rain butt, and carry water where it's wanted. Heavy full.")
	def(IBucketWater, "Bucket of well water", 4, "A full bucket of clean water: for a trough, a bird bath, a cage's dish, your flasks or the rain butt. Heavy: it slows you.")
	def(IBucketRiver, "Bucket of river water", 4, "A full bucket from the river or a pond. Fine for beasts and birds; boil it before you drink it. Heavy: it slows you.")
	def(IWaterJar, "Water jar", 3, "A fired clay jar with a stopper. Holds six drinks' worth. Lighter than a bucket full.")
	def(IJarWater, "Jar of well water", 3, "A clay jar full of clean water. A little heavy.")
	def(IJarRiver, "Jar of river water", 3, "A clay jar full of river water: boil it before you drink it. A little heavy.")
	def(IWaterButt, "Rain butt", 10, "A barrel to stand in the yard under the open sky: the rain fills it, up to forty drinks' worth of clean rain water. Put it up in build mode.")
	finishItems(IBucket, IBucketWater, IBucketRiver, IWaterJar, IJarWater, IJarRiver, IWaterButt)
	outdoorKits = append(outdoorKits, IWaterButt)
	Recipes = append(Recipes,
		Recipe{IBucket, 1, StBench, map[ItemID]int{IWood: 2, IRope: 1}, 1},
		Recipe{IWaterButt, 1, StBench, map[ItemID]int{IWood: 4, IIronIngot: 1}, 2},
		Recipe{IWaterJar, 1, StCampfire, map[ItemID]int{IClay: 3}, 2}, // fired in the embers
	)
}

// vessel: what a full one is, empty, and how much it holds.
type vessel struct {
	empty, clean, river ItemID
	holds               int
	weight              float64 // the slowing, full
}

var vessels = []vessel{
	{IBucket, IBucketWater, IBucketRiver, bucketHolds, 0.12},
	{IWaterJar, IJarWater, IJarRiver, jarHolds, 0.06},
}

// waterLoad: how much full buckets and jars slow you (a walk's worth).
func waterLoad(a *Actor) float64 {
	if a.Inv == nil {
		return 1
	}
	v := 1.0
	for _, vs := range vessels {
		n := a.Inv.Count(vs.clean) + a.Inv.Count(vs.river)
		v -= vs.weight * float64(min(n, 3))
	}
	return math.Max(0.55, v)
}

// fillVessels: every empty bucket and jar filled, clean or not.
func fillVessels(a *Actor, clean bool) int {
	n := 0
	for _, vs := range vessels {
		k := a.Inv.Count(vs.empty)
		if k == 0 {
			continue
		}
		a.Inv.Take(vs.empty, k)
		if clean {
			a.Inv.Add(vs.clean, k)
		} else {
			a.Inv.Add(vs.river, k)
		}
		n += k
	}
	return n
}

// carriedWater: a full bucket or jar of yours, poured out for something
// that needs at least `need` of it (the biggest first). Returns how much
// it held, and whether it was clean.
func carriedWater(a *Actor, need int) (int, bool, bool) {
	for _, vs := range vessels {
		if vs.holds < need {
			continue
		}
		for _, id := range []ItemID{vs.river, vs.clean} {
			if a.Inv.Count(id) > 0 {
				a.Inv.Take(id, 1)
				a.Inv.Add(vs.empty, 1)
				return vs.holds, id == vs.clean, true
			}
		}
	}
	return 0, false, false
}

// buttNear: a rain butt with water in it, close enough to carry from.
func (w *World) buttNear(m *Map, tx, ty int, need int) *Object {
	for _, o := range m.Objects {
		if o.Kind == OWaterButt && !o.Hidden && o.Stage >= need && math.Hypot(float64(o.TX-tx), float64(o.TY-ty)) < 12 {
			return o
		}
	}
	return nil
}

// waterFor: water for something at (tx, ty) that needs `need` of it: a
// well or open water near enough to carry from; a rain butt near (drawn
// down); or a full bucket or jar you're carrying (emptied). How, in words.
func (w *World) waterFor(a *Actor, m *Map, tx, ty, need int) (bool, string) {
	if nearWater(m, tx, ty) {
		return true, ""
	}
	if b := w.buttNear(m, tx, ty, need); b != nil {
		b.Stage -= need
		return true, "from the rain butt"
	}
	if a != nil && a.Inv != nil {
		if _, _, ok := carriedWater(a, need); ok {
			return true, "from what you carried"
		}
	}
	return false, ""
}

// rainButtsHour: each game hour, the rain fills the butts; in summer with
// no rain they slowly dry.
func (w *World) rainButtsHour() {
	for _, m := range w.MapList {
		if m.Indoor || m.Under {
			continue
		}
		for _, o := range m.Objects {
			if o.Kind != OWaterButt || o.Hidden {
				continue
			}
			switch {
			case w.Weather.Rain > 0.05:
				o.Stage = min(buttHolds, o.Stage+int(math.Ceil(w.Weather.Rain*4)))
			case w.Season() == 1 && o.Stage > 0 && int(w.Hour()) == 14:
				o.Stage-- // a hot afternoon takes a little
			}
		}
	}
}

// buttAction: what using the butt does.
func (w *World) buttAction(a *Actor, o *Object) string {
	switch {
	case o.Stage == 0 && (a.Inv.Count(IBucketWater)+a.Inv.Count(IBucketRiver) > 0):
		return "Pour your bucket into the rain butt"
	case o.Stage == 0:
		return "Look in the rain butt"
	case a.Inv.Count(IEmptyFlask)+a.Inv.Count(IBucket)+a.Inv.Count(IWaterJar) > 0:
		return "Fill up from the rain butt"
	}
	return "Drink from the rain butt"
}

// useButt: drinking from it, filling from it, or pouring into it.
func (w *World) useButt(a *Actor, o *Object) string {
	switch w.buttAction(a, o) {
	case "Pour your bucket into the rain butt":
		n, _, _ := carriedWater(a, bucketHolds)
		o.Stage = min(buttHolds, o.Stage+n)
		return "You pour the bucket in."
	case "Look in the rain butt":
		return "Dry. It wants rain."
	case "Fill up from the rain butt":
		var got []string
		if k := min(a.Inv.Count(IEmptyFlask), o.Stage); k > 0 {
			a.Inv.Take(IEmptyFlask, k)
			a.Inv.Add(IWater, k)
			o.Stage -= k
			got = append(got, fmt.Sprintf("%d %s", k, plural(k, "flask", "flasks")))
		}
		for _, vs := range vessels {
			for a.Inv.Count(vs.empty) > 0 && o.Stage >= vs.holds {
				a.Inv.Take(vs.empty, 1)
				a.Inv.Add(vs.clean, 1)
				o.Stage -= vs.holds
				got = append(got, "a "+lower(Items[vs.empty].Name))
			}
		}
		if len(got) == 0 {
			return "There isn't enough in it to fill those."
		}
		a.SetAnim(AnFarm, HBucket)
		return "You fill " + joinAnd(got) + " with rain water."
	}
	if a.P != nil {
		a.P.Needs.Thirst = math.Min(100, a.P.Needs.Thirst+40)
	}
	o.Stage--
	return "You dip a hand in and drink. Rain water, soft and cold."
}

// waterButtArt: the butt, the water in it showing if there's much.
func waterButtArt(level int) *Art {
	full := level * 3 / buttHolds // 0..3
	return furnCached(fmt.Sprint("waterbutt", full), func() *Art { return nativeArt(6, 15, paintWaterButtN(full)) })
}

// paintWaterButtN: a hooped barrel standing open to the sky.
func paintWaterButtN(full int) *Img {
	m := e.NewImage(13, 16)
	wd := hueRamp(0x8a5a32)
	m.FillRect(1, 3, 11, 13, wd[rBase])
	m.VLine(2, 4, 14, wd[rLight])
	m.VLine(10, 4, 14, wd[rShade])
	for _, y := range []int{5, 12} {
		m.HLine(1, 11, y, e.Hex(0x4a4a54)) // the hoops
	}
	// the open top: dark inside, water showing as it fills
	m.FillEllipse(1, 1, 11, 4, wd[rDark])
	if full > 0 {
		water := hueRamp(0x4a7ab0)
		m.FillEllipse(2, 2, 9, 2, water[rBase])
		if full >= 2 {
			m.HLine(4, 7, 2, water[rLight])
		}
	}
	outlineOpaque(m, wd[rOut])
	return m
}

// paintWaterVesselIcon: buckets and jars, empty or full.
func paintWaterVesselIcon(m *Img, id ItemID) {
	water := e.Hex(0x5a8ac0)
	murky := e.Hex(0x6a8a6a)
	switch id {
	case IBucket, IBucketWater, IBucketRiver:
		wd := hueRamp(0x9a6a3a)
		m.FillRect(3, 6, 10, 8, wd[rBase])
		m.VLine(4, 6, 13, wd[rLight])
		m.HLine(3, 12, 8, e.Hex(0x4a4a54))
		m.Line(3, 6, 8, 2, wd[rDark]) // the handle
		m.Line(8, 2, 12, 6, wd[rDark])
		switch id {
		case IBucketWater:
			m.HLine(4, 11, 6, water)
		case IBucketRiver:
			m.HLine(4, 11, 6, murky)
		}
	case IWaterJar, IJarWater, IJarRiver:
		cl := hueRamp(0xb07a4a)
		m.FillEllipse(3, 4, 10, 11, cl[rBase])
		m.VLine(5, 6, 12, cl[rLight])
		m.FillRect(6, 2, 4, 3, cl[rDark])
		switch id {
		case IJarWater:
			m.FillRect(7, 2, 2, 1, water)
		case IJarRiver:
			m.FillRect(7, 2, 2, 1, murky)
		}
	case IWaterButt:
		wd := hueRamp(0x8a5a32)
		m.FillRect(3, 3, 10, 12, wd[rBase])
		m.HLine(3, 12, 6, e.Hex(0x4a4a54))
		m.HLine(3, 12, 12, e.Hex(0x4a4a54))
		m.FillEllipse(3, 1, 10, 4, wd[rDark])
	}
}
