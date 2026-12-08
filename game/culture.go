package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Cultures (WORLD BIRTH §18). Each kingdom has its own ways, worked out
// from what it is: the country its capital stands in (heat, cold, marsh,
// hills, forest), how it's ruled, and its own name. Its ways show in:
//
//   - how its people dress: their dyes, and long robes in hot countries or
//     a priest-ruled one, cloaks and coats in cold ones;
//   - how its towns are built: timber and plaster, stone, logs, brick, or
//     sun-dried daub under palm thatch;
//   - what its children are named: each kind of country its own sounds;
//   - how a stranger is greeted, and how babies are carried.
//
// Nothing is a recolouring alone: a desert town of daub and thatch, its
// people in robes with names of their own, is unlike a timber-and-plaster
// market town of the plains or a log town of the pine woods.

// Culture: one kingdom's ways.
type Culture struct {
	Kingdom string
	Family  string // the kind of country it grew in: south, north, marsh, hills, plains, jungle, ash
	Dress   []uint32
	Robes   bool
	Cloaks  bool
	Wall    int // 0 timber and plaster, 1 stone, 2 timber logs and planks, 3 brick, 4 sun-dried daub
	WallC   []uint32
	Roof    int // 0 shingle, 1 thatch, 2 slate
	RoofC   []uint32
	Greet   string
	Carry   string
	Staple  ItemID // what a household eats day to day, bought at the market (staples.go)
	CoSleep bool   // a baby sleeps in with its mother, not in a cradle of its own
}

var cultureCache = map[string]*Culture{}

// cultureOf: a kingdom's ways ("" or unknown: the valley's own plains ways).
func (w *World) cultureOf(kingdom string) *Culture {
	key := fmt.Sprint(w.Seed, ":", kingdom)
	if c := cultureCache[key]; c != nil {
		return c
	}
	c := &Culture{Kingdom: kingdom, Family: "plains"}
	var k *Kingdom
	if w.Realm != nil {
		k = w.Realm.K(kingdom)
	}
	if k != nil {
		if cap := w.Realm.S(k.Capital); cap != nil {
			switch uint8(cap.Biome) {
			case RBDesert, RBSavanna:
				c.Family = "south"
			case RBSnow, RBTundra, RBPine:
				c.Family = "north"
			case RBMarsh, RBCoast, RBSea:
				c.Family = "marsh"
			case RBHills, RBMountain:
				c.Family = "hills"
			case RBJungle:
				c.Family = "jungle"
			case RBAshland, RBHollow:
				c.Family = "ash"
			}
		}
	}
	h := func(s string) float64 { return hash01(kingdom + ":" + s) }
	c.Staple = map[string]ItemID{"south": IFlatbread, "north": ISmokedFish, "marsh": IEelStew, "hills": IOatcakes,
		"jungle": IPlantainCake, "ash": IRootBake}[c.Family]
	if c.Staple == INone {
		c.Staple = IBread
	}
	c.CoSleep = c.Family == "south" || c.Family == "jungle" || c.Family == "north" // (the north under the same furs)
	switch c.Family {
	case "south":
		c.Dress = []uint32{0xe8dcc0, 0xd8a840, 0x3a4a8a, 0xc06a30, 0xf0ece0, 0x8a3a2a}
		c.Robes, c.Wall, c.Roof = true, 4, 1
		c.WallC = []uint32{0xd8b884, 0xe0c494, 0xcaa070, 0xe8d4a8}
		c.RoofC = []uint32{0xb89a5a, 0xa88a4a, 0xc8a868}
		c.Greet, c.Carry = "Peace on your road.", "wrapped against the mother in a long cloth"
	case "north":
		c.Dress = []uint32{0x4a3a2e, 0x6a5a48, 0x3a4a5a, 0x8a2a2a, 0x5a6a5a, 0xc8b89a}
		c.Cloaks, c.Wall, c.Roof = true, 2, 2
		c.WallC = []uint32{0x6a4a34, 0x5a3e2a, 0x7a5a3e}
		c.RoofC = []uint32{0x4a4e58, 0x3e424c, 0x5a5048}
		c.Greet, c.Carry = "Warm hearth to you.", "bundled in furs on the back"
	case "marsh":
		c.Dress = []uint32{0x4a6a7a, 0x8a9a8a, 0x3a5a4a, 0xb8a888, 0x6a7a9a, 0x5a4a3a}
		c.Wall, c.Roof = 0, 1
		c.WallC = []uint32{0xe0dcc8, 0xd8d0b8, 0xccc8b0}
		c.RoofC = []uint32{0x9a8a5a, 0x8a7a4a, 0xa89868}
		c.Greet, c.Carry = "Dry feet to you.", "in a sling at the hip"
	case "hills":
		c.Dress = []uint32{0x7a5a3a, 0x5a6a3a, 0x8a3a3a, 0x9a8a6a, 0x4a4a5a, 0xa87a4a}
		c.Wall, c.Roof = 1, 2
		c.WallC = []uint32{0xb8b0a0, 0xa8a090, 0xc8c0ae}
		c.RoofC = []uint32{0x4a5060, 0x5a5e6a, 0x6a5a4a}
		c.Greet, c.Carry = "Good ground under you.", "swaddled on a cradleboard"
	case "jungle":
		c.Dress = []uint32{0xd84a2a, 0x2a8a5a, 0xe0b830, 0x3a5ab8, 0xf0e8d0, 0xa83a8a}
		c.Robes, c.Wall, c.Roof = h("robe") < 0.5, 2, 1
		c.WallC = []uint32{0xb08a5a, 0xa07a4a, 0xc09a6a}
		c.RoofC = []uint32{0x8a8a3a, 0x7a7a2e, 0x9a9a4a}
		c.Greet, c.Carry = "May the rains be kind to you.", "in a sling on the back"
	case "ash":
		c.Dress = []uint32{0x3a3a42, 0x5a4a4a, 0x7a3a2a, 0x8a8a8e, 0x2e2e34, 0xa8784a}
		c.Cloaks, c.Wall, c.Roof = true, 1, 2
		c.WallC = []uint32{0x6a6468, 0x5a5458, 0x7a7478}
		c.RoofC = []uint32{0x3a3a42, 0x2e2e36, 0x4a4248}
		c.Greet, c.Carry = "May the ground stay still for you.", "held close under a cloak"
	default:
		c.Dress = append([]uint32(nil), ClothColors...)
		c.Wall, c.Roof = 0, 0
		if h("thatch") < 0.5 {
			c.Roof = 1
		}
		c.WallC = []uint32{0xeadfc4, 0xf0e6cc, 0xe0d4b8, 0xf4ead8}
		c.RoofC = []uint32{0xb4503c, 0x8a5a3a, 0x9a4a32, 0xc8a050}
		c.Greet, c.Carry = "Good day to you.", "in arms"
	}
	if k != nil {
		switch k.Gov {
		case "theocracy":
			c.Robes = true // the faithful dress plainly and long
		case "clanholds":
			c.Cloaks = true
		case "merchant league":
			// rich dyes from the trade
			c.Dress = append(c.Dress, 0x7a2a8a, 0xc8962e)
		}
	}
	cultureCache[key] = c
	return c
}

// nameSounds: each kind of country's own sounds for its children's names
// (invented, not any real tongue's names).
var nameSounds = map[string][3][]string{
	"south":  {{"Am", "Sa", "Ka", "Zu", "Ra", "Na", "Te", "Ish", "Ha", "Ja"}, {"ar", "im", "a", "el", "ur", "ad", ""}, {"a", "i", "ir", "an", "et", "im", "ul"}},
	"north":  {{"Bra", "Hal", "Ser", "Tor", "Ey", "Gun", "Ul", "Ran", "Vis", "Ost"}, {"", "e", "i", "a"}, {"d", "ka", "ik", "rid", "olf", "un", "va"}},
	"marsh":  {{"Mer", "Lin", "Os", "Wen", "Cal", "Dew", "Bri", "Sel", "Tam"}, {"a", "e", "o", ""}, {"wyn", "el", "ith", "ow", "an", "a"}},
	"hills":  {{"Cad", "Bry", "Rho", "Gar", "Del", "Mor", "Tal", "Gwe"}, {"", "a", "e", "i"}, {"en", "ach", "ith", "wen", "ud", "on"}},
	"jungle": {{"Ta", "Ko", "Mi", "Lu", "Ne", "Pa", "Shi", "Yo"}, {"ri", "la", "no", "ki", "ma"}, {"a", "o", "e", "in", "u"}},
	"ash":    {{"Kor", "Vel", "Drax", "Mar", "Sil", "Ush", "Tev"}, {"", "a", "o"}, {"en", "ra", "ix", "eth", "un", "a"}},
}

// cultureName: a given name of a kingdom's own kind (the plains' and the
// valley's are the old names everyone knows).
func (w *World) cultureName(kingdom string, rng *e.Rand) string {
	c := w.cultureOf(kingdom)
	s, ok := nameSounds[c.Family]
	if !ok {
		return givenNames[rng.Intn(len(givenNames))]
	}
	n := s[0][rng.Intn(len(s[0]))] + s[1][rng.Intn(len(s[1]))] + s[2][rng.Intn(len(s[2]))]
	return strings.Title(strings.ToLower(n))
}

// dressFor: a person's look dressed in their kingdom's way.
func (c *Culture) dressFor(l Look, r *e.Rand) Look {
	if c == nil || len(c.Dress) == 0 {
		return l
	}
	l.C1 = c.Dress[r.Intn(len(c.Dress))]
	l.C2 = c.Dress[r.Intn(len(c.Dress))]
	if c.Robes && !l.Child {
		l.Top = TopRobe
	}
	if c.Cloaks && !l.Child && r.Chance(0.7) {
		l.Cape, l.CapeC = true, c.Dress[r.Intn(len(c.Dress))]
	}
	return l
}

// buildStyle: a town building in its kingdom's way (its walls and roof).
func (c *Culture) buildStyle(st BStyle) BStyle {
	if c == nil || len(c.WallC) == 0 {
		return st
	}
	if st.Wall == 1 && c.Wall != 1 && c.Wall != 4 {
		return st // a chapel, a court: stone wherever they are
	}
	// (picked by the building's own seed, so a town's layout is the same
	// whatever its ways)
	st.Wall = c.Wall
	st.WallC = c.WallC[int(st.Seed%7919)%len(c.WallC)]
	st.Roof = c.Roof
	st.RoofC = c.RoofC[int(st.Seed/7919%7919)%len(c.RoofC)]
	if c.Wall == 4 {
		st.Shutters, st.Flowers = 0, false // daub walls, open windows
	}
	return st
}
