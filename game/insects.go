package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Insects. Butterflies over the meadows, bees on the flowers, damselflies
// along the river, beetles under the trees at dusk, moths round the lamps
// and glow-worms in the summer grass, each in its season and its hour.
// Make a net at the workbench and swing it (use it from the hotbar) to
// catch them; each goes in a jar and in the Insects page of your log. Mira
// at the Archive will buy specimens for her collection, and pays best for
// the first of each kind.

type BugKind int

const (
	BugCabbageWhite BugKind = iota
	BugRedAdmiral
	BugBumblebee
	BugLadybird
	BugDamselfly
	BugStagBeetle
	BugMoth
	BugGlowWorm
	NumBugKinds
)

type bugSpecies struct {
	Name      string
	Item      ItemID
	Seasons   [4]bool
	From, To  float64 // hours it's about (To may wrap past midnight)
	Where     string  // "meadow", "flowers", "water", "trees", "lamps", "grass"
	Speed     float64
	Wary      float64 // 0..1: how hard to catch
	Flies     bool
	Body, Alt uint32
	Glow      bool
}

var bugSpeciesList = [NumBugKinds]bugSpecies{
	BugCabbageWhite: {"Cabbage white", IBugCabbageWhite, [4]bool{true, true, false, false}, 8, 18, "meadow", 34, 0.15, true, 0xf4f2ea, 0x3a3a3a, false},
	BugRedAdmiral:   {"Red admiral", IBugRedAdmiral, [4]bool{false, true, true, false}, 9, 17, "flowers", 40, 0.3, true, 0x2a2228, 0xd84a2a, false},
	BugBumblebee:    {"Bumblebee", IBugBumblebee, [4]bool{true, true, false, false}, 9, 17, "flowers", 30, 0.2, true, 0xe8b830, 0x2a2228, false},
	BugLadybird:     {"Ladybird", IBugLadybird, [4]bool{true, true, true, false}, 8, 18, "meadow", 10, 0.05, false, 0xd8302a, 0x1a1418, false},
	BugDamselfly:    {"Blue damselfly", IBugDamselfly, [4]bool{false, true, false, false}, 10, 18, "water", 56, 0.45, true, 0x3a8ad8, 0x1a3a6a, false},
	BugStagBeetle:   {"Stag beetle", IBugStagBeetle, [4]bool{false, true, false, false}, 18, 23, "trees", 8, 0.1, false, 0x4a2a1a, 0x2a1810, false},
	BugMoth:         {"Lamp moth", IBugMoth, [4]bool{true, true, true, false}, 20, 3, "lamps", 36, 0.35, true, 0xd8c8a8, 0x8a7a5a, false},
	BugGlowWorm:     {"Glow-worm", IBugGlowWorm, [4]bool{false, true, false, false}, 21, 2, "grass", 6, 0.05, false, 0x6a6a3a, 0xe8ff80, true},
}

func (sp *bugSpecies) about(h float64) bool {
	if sp.From <= sp.To {
		return h >= sp.From && h < sp.To
	}
	return h >= sp.From || h < sp.To
}

// Bug is one insect.
type Bug struct {
	Kind         BugKind
	HomeX, HomeY float64
	tx, ty       float64
	think        float64
	alt, base    float64 // height above the ground, for fliers
	fleeT        float64
}

func init() {
	for k := BugKind(0); k < NumBugKinds; k++ {
		sp := &bugSpeciesList[k]
		Items[sp.Item] = &ItemDef{Name: sp.Name, Cat: CatMisc, Price: 6 + int(sp.Wary*30), Desc: "A specimen in a stoppered jar. Mira at the Archive collects them."}
	}
	Items[IBugNet] = &ItemDef{Name: "Bug net", Cat: CatTool, Price: 12, Desc: "A muslin net on a hazel pole. Use it to catch insects."}
	ids := []ItemID{IBugNet}
	for k := range bugSpeciesList {
		ids = append(ids, bugSpeciesList[k].Item)
	}
	finishItems(ids...)
	Recipes = append(Recipes, Recipe{IBugNet, 1, StBench, map[ItemID]int{IWood: 1, IWheat: 2}, 1})
}

func paintBugIcon(m *Img, id ItemID) bool {
	if id == IBugNet {
		m.Line(2, 14, 9, 7, e.Hex(0x8a5a32))
		m.FillEllipse(8, 1, 7, 7, e.Hex(0xf0ece0))
		m.FillEllipse(9, 2, 5, 5, e.Hex(0xd8d4c8))
		return true
	}
	for k := range bugSpeciesList {
		sp := &bugSpeciesList[k]
		if sp.Item != id {
			continue
		}
		// a stoppered jar with the creature inside
		m.FillRect(4, 3, 8, 12, e.Hex(0xc8dce0))
		m.FillRect(5, 4, 6, 10, e.Hex(0xe0eef0))
		m.FillRect(5, 1, 6, 2, e.Hex(0x8a5a32))
		m.FillEllipse(6, 7, 4, 4, e.Hex(sp.Body))
		m.Set(7, 8, e.Hex(sp.Alt))
		if sp.Flies {
			m.Set(5, 7, e.Hex(sp.Alt))
			m.Set(10, 7, e.Hex(sp.Alt))
		}
		return true
	}
	return false
}

// bugHaunts: the overworld squares each kind of place offers, worked out
// once a day (trees fall, lamps get built).
type bugHaunts struct {
	day                   int
	flowers, trees, lamps []pt
	meadow, water         []pt
}

func (w *World) haunts() *bugHaunts {
	if w.bugHaunt != nil && w.bugHaunt.day == w.dayIndex() {
		return w.bugHaunt
	}
	m := w.Over
	h := &bugHaunts{day: w.dayIndex()}
	near := map[ObjKind]map[pt]bool{OFlowers: {}, OTree: {}}
	for _, o := range m.Objects {
		switch o.Kind {
		case OFlowers, OTree:
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					near[o.Kind][pt{o.TX + dx, o.TY + dy}] = true
				}
			}
		case OLamp:
			h.lamps = append(h.lamps, pt{int(o.X), int(o.Y)})
		}
	}
	for ty := 3; ty < m.H-3; ty++ {
		for tx := 3; tx < m.W-3; tx++ {
			if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 {
				continue
			}
			t := m.At(tx, ty)
			q := pt{tx, ty}
			if t == TGrass {
				h.meadow = append(h.meadow, q)
				if near[OFlowers][q] {
					h.flowers = append(h.flowers, q)
				}
				if near[OTree][q] {
					h.trees = append(h.trees, q)
				}
			} else if !t.IsWater() && (m.At(tx+1, ty).IsWater() || m.At(tx-1, ty).IsWater() || m.At(tx, ty+1).IsWater() || m.At(tx, ty-1).IsWater()) {
				h.water = append(h.water, q)
			}
		}
	}
	w.bugHaunt = h
	return h
}

// bugSpot: somewhere this kind likes, or false.
func (w *World) bugSpot(k BugKind) (float64, float64, bool) {
	sp := &bugSpeciesList[k]
	h := w.haunts()
	r := w.amb()
	var from []pt
	switch sp.Where {
	case "lamps":
		if len(h.lamps) == 0 {
			return 0, 0, false
		}
		l := h.lamps[r.Intn(len(h.lamps))]
		return float64(l.X), float64(l.Y) - 6, true
	case "meadow", "grass":
		from = h.meadow
	case "flowers":
		from = h.flowers
	case "water":
		from = h.water
	case "trees":
		from = h.trees
	}
	if len(from) == 0 {
		return 0, 0, false
	}
	q := from[r.Intn(len(from))]
	x, y := tileCenter(q.X, q.Y)
	return x, y, true
}

// bugsAbout: the insects of this season and hour, topped up as they come
// and go (every game quarter-hour).
func (w *World) bugsAbout() {
	h := w.Hour()
	count := [NumBugKinds]int{}
	for _, a := range w.Actors {
		if a.Bug == nil || a.Removed {
			continue
		}
		sp := &bugSpeciesList[a.Bug.Kind]
		if !sp.Seasons[w.Season()] || !sp.about(h) || w.Weather.Raining() && sp.Flies {
			a.Removed = true // gone to roost
			continue
		}
		count[a.Bug.Kind]++
	}
	for k := BugKind(0); k < NumBugKinds; k++ {
		sp := &bugSpeciesList[k]
		if !sp.Seasons[w.Season()] || !sp.about(h) || w.Weather.Raining() && sp.Flies {
			continue
		}
		want := 4
		if sp.Wary >= 0.3 {
			want = 3
		}
		for count[k] < want {
			x, y, ok := w.bugSpot(k)
			if !ok {
				break
			}
			w.SpawnBug(w.Over, x, y, k)
			count[k]++
		}
	}
}

func (w *World) SpawnBug(m *Map, x, y float64, k BugKind) *Actor {
	a := &Actor{ID: w.NewID(), Name: bugSpeciesList[k].Name, Kind: KBug, Map: m, X: x, Y: y, Inv: NewInv(), Size: 2}
	a.MaxHP, a.HP = 1, 1
	a.Bug = &Bug{Kind: k, HomeX: x, HomeY: y, tx: x, ty: y}
	if bugSpeciesList[k].Flies {
		a.Bug.base = 10
		if bugSpeciesList[k].Where == "lamps" {
			a.Bug.base = 34 // round the lamp's head
		}
		a.Bug.alt = a.Bug.base
	}
	w.Actors = append(w.Actors, a)
	return a
}

// updateBugs: flutter, wander, scatter from a swung net.
func (w *World) updateBugs(dt float64) {
	p := w.Player
	for _, a := range w.Actors {
		b := a.Bug
		if b == nil || a.Removed {
			continue
		}
		if p == nil || a.Map != p.Map || dist(a.X, a.Y, p.X, p.Y) > 22*TS {
			continue // far away: hold still
		}
		sp := &bugSpeciesList[b.Kind]
		a.AnimT += dt
		b.think -= dt
		b.fleeT -= dt
		if b.think <= 0 {
			b.think = 0.8 + w.amb().Float()*2.5
			rng := 2.0
			if !sp.Flies {
				rng = 0.6
			}
			if sp.Where == "lamps" {
				rng = 0.8
			}
			b.tx = b.HomeX + w.amb().FRange(-rng, rng)*TS
			b.ty = b.HomeY + w.amb().FRange(-rng, rng)*TS
		}
		speed := sp.Speed
		if b.fleeT > 0 {
			speed *= 2.2
		}
		dx, dy := b.tx-a.X, b.ty-a.Y
		if d := math.Hypot(dx, dy); d > 2 {
			step := math.Min(d, speed*dt)
			a.X += dx / d * step
			a.Y += dy / d * step
			a.Moving = true
			a.Dir = dirFromVec(dx, dy)
		} else {
			a.Moving = false
		}
		if sp.Flies {
			b.alt = b.base + math.Sin(a.AnimT*3+float64(a.ID))*4
		}
	}
}

// SwingNet: the player sweeps the net in front of them.
func (w *World) SwingNet(p *Actor) string {
	p.PlayAnim(AnAttack, HStaff, 0.4)
	fx, fy := dirVec(p.Dir)
	cx, cy := p.X+fx*20, p.Y+fy*16-4
	var best *Actor
	bd := 22.0
	for _, a := range w.Actors {
		if a.Bug == nil || a.Removed || a.Map != p.Map {
			continue
		}
		if d := dist(a.X, a.Y, cx, cy); d < bd {
			best, bd = a, d
		}
	}
	if best == nil {
		return w.NetShallows(p) // no insect: sweep the shallows for little fish
	}
	sp := &bugSpeciesList[best.Bug.Kind]
	chance := 0.95 - sp.Wary + p.P.Skill("insects")/200
	if p.P.Sneaking {
		chance += 0.1
	}
	if !w.amb().Chance(math.Min(0.97, chance)) {
		best.Bug.fleeT = 1.5
		best.Bug.think = 0
		best.Bug.HomeX += fx * TS * 2
		best.Bug.HomeY += fy * TS * 2
		return "The " + strings.ToLower(sp.Name) + " slips away."
	}
	best.Removed = true
	p.Inv.Add(sp.Item, 1)
	logCatch(p, sp.Item, 1)
	p.P.GrowSkill("insects", 0.8)
	w.Float(p.Map, p.X, p.Y-40, "+"+sp.Name, 0xc0e0a0)
	w.Sound("pickup", p)
	return ""
}

var bugImgCache = map[string]*Img{}

// bugFrame: a few pixels, wings beating.
func bugFrame(a *Actor) *Img {
	b := a.Bug
	sp := &bugSpeciesList[b.Kind]
	f := 0
	if sp.Flies {
		f = int(a.AnimT*14) % 2
	} else if sp.Glow {
		f = int(a.AnimT*1.5) % 2
	}
	key := fmt.Sprintf("%d/%d", b.Kind, f)
	if img, ok := bugImgCache[key]; ok {
		return img
	}
	body, alt := e.Hex(sp.Body), e.Hex(sp.Alt)
	var img *Img
	switch {
	case sp.Flies && (b.Kind == BugCabbageWhite || b.Kind == BugRedAdmiral || b.Kind == BugMoth):
		img = e.NewImage(7, 5)
		if f == 0 {
			img.FillRect(0, 0, 3, 3, body)
			img.FillRect(4, 0, 3, 3, body)
			img.Set(1, 1, alt)
			img.Set(5, 1, alt)
		} else {
			img.FillRect(1, 1, 2, 2, body)
			img.FillRect(4, 1, 2, 2, body)
		}
		img.FillRect(3, 1, 1, 4, e.Hex(0x2a2228))
	case b.Kind == BugDamselfly:
		img = e.NewImage(9, 4)
		img.FillRect(1, 2, 8, 1, body)
		if f == 0 {
			img.FillRect(2, 0, 2, 2, e.Hex(0xd8e8f0))
			img.FillRect(5, 0, 2, 2, e.Hex(0xd8e8f0))
		}
	case b.Kind == BugBumblebee:
		img = e.NewImage(5, 4)
		img.FillEllipse(0, 1, 5, 3, body)
		img.Set(2, 2, alt)
		if f == 0 {
			img.Set(1, 0, e.Hex(0xe8f0f8))
			img.Set(3, 0, e.Hex(0xe8f0f8))
		}
	default:
		img = e.NewImage(4, 3)
		img.FillEllipse(0, 0, 4, 3, body)
		if sp.Glow && f == 0 {
			img.Set(1, 1, alt)
			img.Set(2, 1, alt)
		} else {
			img.Set(1, 1, alt)
		}
	}
	bugImgCache[key] = img
	return img
}

// sellInsects: Mira buys specimens for the Archive, paying double for a
// kind she hasn't got.
func (w *World) SellInsects(mira *Actor) string {
	p := w.Player
	pd := p.P
	total, n := 0, 0
	var first []string
	for k := range bugSpeciesList {
		sp := &bugSpeciesList[k]
		c := p.Inv.Count(sp.Item)
		if c == 0 {
			continue
		}
		price := Items[sp.Item].Price
		if pd.PostOnce["bugs:"+sp.Name] == 0 {
			w.markPost("bugs:"+sp.Name, w.today1())
			first = append(first, strings.ToLower(sp.Name))
			total += price
		}
		if _, r := w.markDonated(sp.Item); r > 0 {
			total += r // the first of each goes in the cabinet
		}
		p.Inv.Take(sp.Item, c)
		total += price * c
		n += c
	}
	if n == 0 {
		return "Bring me insects, and I'll pay for them. Butterflies, beetles, moths; whatever's flying."
	}
	p.Coins += total
	mira.NPC.R(p.ID).Respect = math.Min(100, mira.NPC.R(p.ID).Respect+float64(len(first)))
	msg := fmt.Sprintf("%d specimens for the Archive. Here's %d gold.", n, total)
	if len(first) > 0 {
		msg = fmt.Sprintf("Oh! A %s! I didn't have one. %s", first[0], msg)
	}
	w.Sound("coin", nil)
	return msg
}

func (p *Actor) hasInsects() bool {
	for k := range bugSpeciesList {
		if p.Inv.Count(bugSpeciesList[k].Item) > 0 {
			return true
		}
	}
	return false
}
