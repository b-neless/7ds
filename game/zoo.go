package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// A park of kept animals. Put up a park sign by your pens and the animals
// in pens within sight of it are on show. Set what it costs to come in, or
// let people in free. Villagers with an idle hour and a curious turn walk
// out to see them: they pay at the sign if they think it worth it, stand at
// the fence watching, and say what they think, which goes round. Young
// animals, variety and anything rare draw them; hungry, thirsty or frantic
// animals and a stiff fee put them off, and a bad name keeps them away.
// Empty the box at the sign for the takings.

func init() {
	Items[IParkSign] = &ItemDef{Name: "Park sign", Cat: CatMaterial, Price: 6, Desc: "A painted board on a post. Set it up by your pens and people will come to see your animals."}
	finishItems(IParkSign)
	outdoorKits = append(outdoorKits, IParkSign)
	Recipes = append(Recipes, Recipe{IParkSign, 1, StBench, map[ItemID]int{IWood: 2}, 1})
}

func paintParkSignIcon(m *Img, id ItemID) bool {
	if id != IParkSign {
		return false
	}
	m.FillRect(7, 6, 2, 9, e.Hex(0x6a4a2a))
	m.FillRect(2, 2, 12, 6, e.Hex(0xc8a860))
	m.HLine(4, 11, 4, e.Hex(0x3a6a3a))
	m.Set(5, 5, e.Hex(0x8a3a2a))
	return true
}

// Park: the animals on show, and what people think of them.
type Park struct {
	SignX, SignY int
	Fee          int
	Till         int // coins in the box
	Visits       int
	Rating       float64 // what people say: 0 shameful .. 1 a wonder
	Remarks      []string
	Keeper       *Keeper `json:",omitempty"`
}

const parkReach = 24 // tiles from the sign that count as the park

var parkFees = []int{0, 1, 2, 5}

// parkAnimals: the kept animals in pens near the sign.
func (w *World) parkAnimals() []*Captive {
	pk := w.Park
	if pk == nil {
		return nil
	}
	var out []*Captive
	for _, c := range w.Captives {
		if c.PenX >= 0 && math.Hypot(float64(c.PenX-pk.SignX), float64(c.PenY-pk.SignY)) <= parkReach {
			out = append(out, c)
		}
	}
	return out
}

// parkLook: what there is to see, and how the animals are.
type parkLook struct {
	n, kinds, young, rare int
	birds                 int     // kept birds in cages and aviaries by the sign (birdcage.go)
	stress, want          float64 // mean stress; share hungry or thirsty
}

func (w *World) parkLooks() parkLook {
	var l parkLook
	ec := w.Eco
	kinds := map[uint8]bool{}
	for _, c := range w.parkAnimals() {
		an := ec.Animal(c.Rec)
		if an == nil || !an.alive() {
			continue
		}
		l.n++
		kinds[an.Sp] = true
		if an.ageYears(ec.Day) < Species[an.Sp].Maturity {
			l.young++
		}
		if st := ec.BeastStatus(int(an.Sp)); strings.HasPrefix(st, "Endangered") || strings.HasPrefix(st, "Scarce") || strings.HasPrefix(st, "Extinct") {
			l.rare++
		}
		if _, gone := ec.Gone["wild:"+Species[an.Sp].Key]; gone {
			l.rare += 2
		}
		l.stress += c.Stress
		if c.Hungry > 0 || c.Thirst > 0 {
			l.want++
		}
	}
	l.kinds = len(kinds)
	// kept birds by the sign are on show too
	bk := map[int]bool{}
	for _, o := range w.parkBirds() {
		kept := keptBirds(o)
		for _, sp := range kept {
			bk[sp] = true
		}
		l.n += len(kept)
		l.birds += len(kept)
		if o.Stage > 0 || o.Items[cageWaterKey] == 0 {
			l.want += float64(len(kept)) // hungry, cold or thirsty
		}
	}
	l.kinds += len(bk)
	if l.n > 0 {
		l.stress /= float64(l.n)
		l.want /= float64(l.n)
	}
	return l
}

// parkAppeal: how much a park draws people, 0..1.
func (w *World) parkAppeal() float64 {
	if w.Park == nil {
		return 0
	}
	l := w.parkLooks()
	if l.n == 0 {
		return 0
	}
	a := 0.25 + 0.08*math.Min(4, float64(l.n)) + 0.1*float64(l.kinds) + 0.08*math.Min(3, float64(l.young)) + 0.2*math.Min(2, float64(l.rare))
	a -= 0.4*l.stress + 0.4*l.want
	return clampF(a*(0.5+w.Park.Rating), 0, 1)
}

// SetParkSign: the sign goes up, and the park with it.
func (w *World) setParkSign(o *Object) {
	if w.Park == nil {
		w.Park = &Park{Rating: 0.5}
	}
	w.Park.SignX, w.Park.SignY = o.TX, o.TY
	o.Art = nativeArt(5, 15, paintParkSignN())
}

// planParkVisit: an hour at the park.
func (w *World) planParkVisit(a *Actor) *Activity {
	pk := w.Park
	animals := w.parkAnimals()
	cages := w.parkBirds()
	if pk == nil || len(animals)+len(cages) == 0 {
		return nil
	}
	if pk.Fee > 0 && a.Coins < pk.Fee+3 {
		return nil
	}
	sx, sy := tileCenter(pk.SignX, pk.SignY+1)
	// a place at the fence of one of the pens, or in front of a cage
	var vx, vy float64
	var ok bool
	if i := w.Rng.Intn(len(animals) + len(cages)); i < len(animals) {
		vx, vy, ok = w.penViewpoint(animals[i])
	} else {
		vx, vy, ok = w.cageViewpoint(cages[i-len(animals)])
	}
	if !ok {
		return nil
	}
	paid := false
	act := newAct(ActLeisure, "visiting the animals", goTo(w.Over, sx, sy), fxS(func(w *World, a *Actor) bool {
		if pk.Fee > 0 {
			if a.Coins < pk.Fee {
				return false
			}
			a.Coins -= pk.Fee
			pk.Till += pk.Fee
			paid = true
		}
		return true
	}), goTo(w.Over, vx, vy), useTick(AnIdle, HNone, 25+w.Rng.Float()*20, func(w *World, a *Actor, dm float64) {
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.05) {
			a.Say(w.parkChatter(), 2.6)
		}
	}, func(w *World, a *Actor) bool {
		w.parkVerdict(a, paid)
		return true
	}))
	return act
}

// penViewpoint: a spot just outside a pen's fence, looking in.
func (w *World) penViewpoint(c *Captive) (float64, float64, bool) {
	m := w.Over
	tiles := w.enclosure(m, c.PenX, c.PenY)
	if tiles == nil {
		return 0, 0, false
	}
	in := map[int]bool{}
	for _, i := range tiles {
		in[i] = true
	}
	var spots [][2]int
	for _, i := range tiles {
		x, y := i%m.W, i/m.W
		for _, d := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
			fx, fy := x+d[0], y+d[1] // the fence
			ox, oy := fx+d[0], fy+d[1]
			if in[fy*m.W+fx] || !m.In(ox, oy) || in[oy*m.W+ox] {
				continue
			}
			if m.Walkable(ox, oy) && m.Block[oy*m.W+ox] == 0 && !m.At(ox, oy).IsWater() {
				spots = append(spots, [2]int{ox, oy})
			}
		}
	}
	if len(spots) == 0 {
		return 0, 0, false
	}
	s := spots[w.Rng.Intn(len(spots))]
	x, y := tileCenter(s[0], s[1])
	return x, y, true
}

// parkChatter: what people say watching.
func (w *World) parkChatter() string {
	l := w.parkLooks()
	switch {
	case l.want > 0.3:
		return pickAmb(w, "Has anyone fed these?", "That one's all bones.", "Poor things. No water.")
	case l.stress > 0.6:
		return pickAmb(w, "It keeps running at the fence.", "They're frightened half to death.", "Not happy, are they.")
	case l.young > 0:
		return pickAmb(w, "Look at the little ones!", "Oh, there's babies!", "That one's no bigger than my hand.")
	case l.rare > 0:
		return pickAmb(w, "I've never seen one so close.", "You don't see those any more.", "There's none left in the woods, they say.")
	case l.birds > 0 && w.amb().Chance(0.5):
		return pickAmb(w, "Hark at that one singing.", "Look how bright its breast is.", "They come right up to you, the little things.")
	}
	return pickAmb(w, "Isn't it sweet.", "Look at it go.", "They seem settled enough.")
}

// parkVerdict: how the visit went, and what they'll tell people.
func (w *World) parkVerdict(a *Actor, paid bool) {
	pk := w.Park
	l := w.parkLooks()
	sat := 0.35 + 0.08*math.Min(4, float64(l.n)) + 0.08*float64(l.kinds) + 0.1*math.Min(2, float64(l.young)) + 0.15*math.Min(2, float64(l.rare))
	sat -= 0.6*l.stress + 0.7*l.want
	if paid {
		sat -= 0.03 * float64(pk.Fee)
	}
	sat = clampF(sat, 0, 1)
	pk.Visits++
	pk.Rating += (sat - pk.Rating) * 0.2
	var line string
	switch {
	case l.want > 0.3:
		line = "the animals are hungry and thirsty; it's a shame"
	case l.stress > 0.6:
		line = "the poor creatures are frightened out of their wits"
	case sat > 0.75 && l.rare > 0:
		line = "there's a creature you'll not see in the wild any more; worth every penny"
	case sat > 0.7:
		line = "a lovely hour; the animals are well kept"
	case sat > 0.45:
		line = "pleasant enough"
	case paid && pk.Fee >= 2:
		line = "not worth what it costs"
	default:
		line = "not much to see"
	}
	pk.Remarks = append(pk.Remarks, fmt.Sprintf("Day %d, %s: %s.", w.Day(), a.Name, line))
	if len(pk.Remarks) > 10 {
		pk.Remarks = pk.Remarks[len(pk.Remarks)-10:]
	}
}

// parkScore: how keen someone is to go, for their leisure choice.
func (w *World) parkScore(a *Actor) float64 {
	pk := w.Park
	if pk == nil || w.IsNight() || w.Weather.Rain > 0.4 {
		return -1
	}
	appeal := w.parkAppeal()
	if appeal <= 0 {
		return -1
	}
	s := 6 + appeal*45 + a.NPC.Tr.Curious*18 - float64(pk.Fee)*4
	if a.NPC.Role == RoleChild {
		s += 15
	}
	return s
}

// ParkMenu: the sign: the fee, the box, what people say.
type ParkMenu struct {
	Sign *Object
	l    list
	msg  string
}

func (m *ParkMenu) Name() string { return "park" }

func (m *ParkMenu) Update(g *Game) bool {
	w := g.W
	pk := w.Park
	if pk == nil {
		return true
	}
	fee := "Admission: free"
	if pk.Fee > 0 {
		fee = fmt.Sprintf("Admission: %d %s", pk.Fee, plural(pk.Fee, "coin", "coins"))
	}
	keep := fmt.Sprintf("Take on a keeper (%d coins a day)", keeperWage)
	if pk.Keeper != nil {
		keep = "Let the keeper go"
	}
	m.l.items = []string{fee + " (change it)", fmt.Sprintf("Empty the box (%d coins)", pk.Till), keep, "Done"}
	m.l.off = []bool{false, pk.Till == 0, false, false}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-112, 246, 224, 13
	switch m.l.update(g) {
	case 0:
		for i, f := range parkFees {
			if f == pk.Fee {
				pk.Fee = parkFees[(i+1)%len(parkFees)]
				break
			}
		}
		m.msg = ""
	case 1:
		w.Player.Coins += pk.Till
		m.msg = fmt.Sprintf("You tip %d coins out of the box.", pk.Till)
		pk.Till = 0
	case 2:
		m.msg = w.HireKeeper()
	case 3, -2:
		return true
	}
	return false
}

func (m *ParkMenu) Draw(g *Game, fb *Img) {
	w := g.W
	pk := w.Park
	x0, y0, W, H := ScreenW/2-150, 70, 300, 250
	panel(fb, x0, y0, W, H)
	l := w.parkLooks()
	name := "a shameful place"
	switch {
	case pk.Rating > 0.8:
		name = "a wonder"
	case pk.Rating > 0.6:
		name = "well thought of"
	case pk.Rating > 0.4:
		name = "middling"
	case pk.Rating > 0.25:
		name = "poorly thought of"
	}
	lines := []string{fmt.Sprintf("Your animal park: %d %s on show, %d %s. %d visitors so far; it's %s.",
		l.n, plural(l.n, "animal", "animals"), l.kinds, plural(l.kinds, "kind", "kinds"), pk.Visits, name)}
	lines = append(lines, w.keeperLine())
	if len(pk.Remarks) == 0 {
		lines = append(lines, "Nobody's been yet.")
	}
	for i := len(pk.Remarks) - 1; i >= 0 && i >= len(pk.Remarks)-5; i-- {
		lines = append(lines, pk.Remarks[i])
	}
	if m.msg != "" {
		lines = append(lines, m.msg)
	}
	y := y0 + 10
	for _, para := range lines {
		for _, ln := range e.Wrap(para, W-24) {
			if y > 236 {
				break
			}
			fb.Text(x0+12, y, ln, uiInk, 1)
			y += 10
		}
	}
	m.l.draw(fb, uiInk)
}
