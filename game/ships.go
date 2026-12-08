package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Seafaring households (WORLD BIRTH §5, §6, §7, §8, §9). A few households
// of the coast's towns and villages live by the sea trade: some days in a
// port (rooms ashore, a stall in its square), then aboard their ship and
// out over the water to the next port, faster than any cart, and so on
// round the coast. Aboard, the ship is their home: the deck, the mast, the
// hold's crates and barrels, their bedding under the sail; a child due at
// sea is born aboard, and grows up with the coast's ports and the water
// between. Sea passages are counted with the roads: people between places.

// seaName: a passage by sea between two ports, as somewhere people are.
func seaName(from, to string) string { return "the sea from " + from + " to " + to }

// onTheSea: whether a place is a passage by sea.
func onTheSea(place string) bool { return strings.HasPrefix(place, "the sea from ") }

// port: a settlement on the coast that ships put in at.
func port(s *Settlement) bool {
	return s != nil && uint8(s.Biome) == RBCoast && s.Kind != "hamlet" && !s.Home && !s.Abandoned
}

// tradesTravelling: a trade that goes from market to market (by road or by
// sea).
func tradesTravelling(work string) bool { return work == "trader" || work == "sailor" }

// seafaring: a household that sails.
func seafaring(hh []*Folk) bool {
	for _, f := range hh {
		if f.Work == "sailor" {
			return true
		}
	}
	return false
}

// seaDays: the days a passage takes, by the ports' distance.
func (w *World) seaDays(from, to string) int {
	fx, fy, ok1 := w.realmPos(from)
	tx, ty, ok2 := w.realmPos(to)
	if !ok1 || !ok2 {
		return 0
	}
	return max(1, (abs(fx-tx)+abs(fy-ty))/9)
}

// nextPort: where a ship goes on to from a port: one of the nearer ports,
// not the one it's in, the same choice for the same household on a day.
func (w *World) nextPort(from string, house, day int) string {
	fs := w.Realm.S(from)
	if fs == nil {
		return ""
	}
	type cand struct {
		name string
		sc   float64
	}
	var cs []cand
	for _, s := range w.Realm.Settlements {
		if s.Name == from || !port(s) {
			continue
		}
		d := float64(abs(s.X-fs.X) + abs(s.Y-fs.Y))
		if d > 60 {
			continue
		}
		cs = append(cs, cand{s.Name, d + hash01(fmt.Sprintf("searoute:%d:%d:%s", house, day, s.Name))*25})
	}
	if len(cs) == 0 {
		return ""
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].sc < cs[j].sc || cs[i].sc == cs[j].sc && cs[i].name < cs[j].name })
	return cs[0].name
}

// shipName: a household's ship's name, always the same.
func shipName(house int) string {
	a := []string{"Grey", "Bright", "Swift", "Patient", "Salt", "Morning", "Faithful", "Little", "Wandering", "Red"}
	n := []string{"Gull", "Heron", "Tern", "Otter", "Wave", "Star", "Lantern", "Petrel", "Hope", "Seal"}
	return "the " + a[int(hash01(fmt.Sprintf("shipa:%d", house))*10)%10] + " " + n[int(hash01(fmt.Sprintf("shipn:%d", house))*10)%10]
}

// layShip: a passage by sea, lived: the open water all round, and the
// household's ship on it: its deck, its mast and sail, its rails, the
// hold's crates and barrels, a lantern, and their bedding under the sail.
func (w *World) layShip(f *TownFacts, id string, homes []*LiveHome) *Map {
	s := &f.S
	r := w.townRng(s)
	W, H := 40, 24
	house := 0
	if len(homes) > 0 {
		house = homes[0].House
	}
	name := shipName(house)
	m := NewMap(id, capFirst(name)+", at sea for "+f.To, W, H, TDeep)
	m.Seed = uint32(r.Intn(1 << 30))
	m.Town = s.Name
	m.facAt = make([]int16, W*H)
	for i := range m.facAt {
		m.facAt[i] = -1
	}
	w.AddMap(m)
	// the hull: a long deck, narrowing to the bow (east)
	cx, cy := W/2, H/2
	for x := cx - 10; x <= cx+10; x++ {
		half := 3
		if x > cx+5 {
			half = 3 - (x-cx-5)*3/6
		}
		if x < cx-8 {
			half = 2
		}
		for y := cy - half; y <= cy+half; y++ {
			m.Set(x, y, TBridge)
		}
	}
	// the rails round it
	for x := cx - 10; x <= cx+10; x++ {
		for y := cy - 4; y <= cy+4; y++ {
			if m.At(x, y) == TBridge {
				continue
			}
			edge := false
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if m.In(x+d[0], y+d[1]) && m.At(x+d[0], y+d[1]) == TBridge {
					edge = true
				}
			}
			if edge {
				img := PaintFenceKind(fenceWorld)
				o := w.put(m, OFence, x, y, 1, 1, single(img, img.W/2, img.H-1))
				o.Name = "The rail"
			}
		}
	}
	mast := w.put(m, OProp, cx, cy-1, 1, 1, nativeArt(4, 47, paintMastN(math.Sin(float64(house)))))
	mast.Name = "The mast and sail"
	for i, p := range [][2]int{{cx - 8, cy - 1}, {cx - 7, cy + 1}, {cx - 8, cy + 1}} {
		if i == 2 {
			o := w.put(m, OBarrel, p[0], p[1], 1, 1, nativeArt(6, 15, paintBarrelN(true)))
			o.Name = "A water cask"
			continue
		}
		o := w.put(m, OCrate, p[0], p[1], 1, 1, nativeArt(7, 14, paintCrateN(uint32(i))))
		o.Name = "Cargo"
	}
	lamp := w.put(m, OLamp, cx+4, cy-2, 0, 0, lampArt())
	lamp.Name, lamp.Light, lamp.LightC, lamp.Lit = "The ship's lantern", 90, 0xffc070, true
	for i, h := range homes {
		if h.X == 0 && h.Y == 0 {
			h.X, h.Y = cx-4+i*2, cy+2
		}
	}
	m.townSpawn = [2]float64{float64(cx*TS + TS/2), float64((cy+1)*TS + TS/2)}
	return m
}

// paintMastN: a mast with its yard and the sail on it, native.
func paintMastN(lean float64) *Img {
	img := e.NewImage(18, 48)
	wood := woodDark
	img.FillRect(8, 2, 2, 46, wood[rBase])
	img.VLine(8, 2, 47, wood[rLight])
	img.HLine(1, 16, 6, wood[rShade]) // the yard
	sail := hueRamp(0xe8e0c8)
	for y := 7; y < 30; y++ {
		bulge := int(math.Round(math.Sin(float64(y-7)/23*math.Pi) * (2 + lean)))
		for x := 1; x <= 16; x++ {
			if x == 8 || x == 9 {
				continue
			}
			c := sail[rBase]
			switch {
			case x < 4+bulge/2:
				c = sail[rLight]
			case x > 13:
				c = sail[rShade]
			}
			img.Set(x, y, c)
		}
	}
	img.HLine(1, 16, 29, sail[rDark])
	outlineOpaque(img, wood[rOut])
	return img
}

// bySea: whether a household's journey between two places goes by sea.
func (w *World) bySea(fs []*Folk, to string) bool {
	return len(fs) > 0 && seafaring(fs) && port(w.Realm.S(fs[0].At)) && port(w.Realm.S(to))
}
