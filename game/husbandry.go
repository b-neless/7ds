package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Husbandry: the farm animals are lines, not props. Every sheep, goat and
// hen has a sex, a birthday, a mother and a father, and inherited traits
// (the ecology's Genes: fertility shows as eggs, milk and twins, coat as
// the weight of a fleece, size as a sturdy beast). A ewe with a ram in the
// flock is tupped in autumn and lambs in spring; a nanny with a billy kids
// the same way; a hen with a cockerel about sometimes goes broody instead of
// laying and hatches chicks. The young follow their mothers, grow up in a
// year (a hen in half that), and the old die. Gil keeps his flock and his
// hens to what his pasture and his corn will feed and takes the rest to
// market; your own animals are yours to keep, sell or breed from, and the
// traits you breed for are the traits their young get. The herdbook keeps
// every animal's line.

// stockDef: a farm species' life.
type stockDef struct {
	Lifespan, Maturity float64 // years
	Gestation          int     // days carried, or sat on
	Litter             [2]int
	MateSeason         int // the season she takes the male
	Male, Female       string
	Young              string
}

var stockDefs = map[PetKind]*stockDef{
	PetSheep: {Lifespan: 11, Maturity: 1, Gestation: 18, Litter: [2]int{1, 2}, MateSeason: 2, Male: "ram", Female: "ewe", Young: "lamb"},
	PetGoat:  {Lifespan: 12, Maturity: 1, Gestation: 18, Litter: [2]int{1, 3}, MateSeason: 2, Male: "billy", Female: "nanny", Young: "kid"},
	PetHen:   {Lifespan: 7, Maturity: 0.5, Gestation: 3, Litter: [2]int{2, 4}, MateSeason: -1, Male: "cockerel", Female: "hen", Young: "chick"},
}

// HerdRec: an animal in the herdbook.
type HerdRec struct {
	LID            int
	Kind           PetKind
	Name           string `json:",omitempty"`
	Sex            uint8
	Born           int // day index + 1 (0: grown before the book began)
	Died           int `json:",omitempty"` // day index + 1
	Fate           string
	Mother, Father int `json:",omitempty"`
	Gen            int `json:",omitempty"`
	Genes          Genes
}

// stockOf: a farm animal's book entry (made if it has none: an animal from
// before the herdbook, grown, of unknown parents).
func (w *World) stockOf(a *Actor) *HerdRec {
	p := a.Pet
	if stockDefs[p.Kind] == nil {
		return nil
	}
	if p.LID != 0 {
		if h := w.herd(p.LID); h != nil {
			return h
		}
	}
	w.NextLID++
	p.LID = w.NextLID
	r := e.NewRand(uint64(p.LID)*0x9e3779b97f4a7c15 + w.Seed)
	g := func() float32 { return float32(clamp32(float32(0.5+(r.Float()+r.Float()+r.Float()-1.5)*0.25), 0, 1)) }
	h := &HerdRec{LID: p.LID, Kind: p.Kind, Name: p.PetName, Sex: p.Sex, Fate: "alive",
		Genes: Genes{Size: g(), Speed: g(), Fertility: g(), Resist: g(), Coat: g(), Bold: g()}}
	if p.Born == 0 {
		// grown when the book began: an age to match
		sd := stockDefs[p.Kind]
		age := sd.Maturity + r.Float()*sd.Lifespan*0.45
		p.Born = w.dayIndex() - int(age*DaysPerYear) + 1
	}
	h.Born = p.Born
	p.Genes = h.Genes
	w.Herdbook = append(w.Herdbook, h)
	return h
}

func (w *World) herd(lid int) *HerdRec {
	for i := len(w.Herdbook) - 1; i >= 0; i-- {
		if w.Herdbook[i].LID == lid {
			return w.Herdbook[i]
		}
	}
	return nil
}

// stockAge: years old.
func (w *World) stockAge(p *Pet) float64 {
	if p.Born == 0 {
		return 2
	}
	return float64(w.dayIndex()-(p.Born-1)) / DaysPerYear
}

// grownStock: old enough to breed (and to be drawn full size).
func (w *World) grownStock(p *Pet) bool {
	sd := stockDefs[p.Kind]
	return sd == nil || w.stockAge(p) >= sd.Maturity
}

// husbandryDay: the farm animals' year (run each new day).
func (w *World) husbandryDay() {
	day := w.dayIndex()
	stock := map[PetKind][]*Actor{}
	for _, a := range w.pets() {
		if stockDefs[a.Pet.Kind] != nil {
			w.stockOf(a)
			stock[a.Pet.Kind] = append(stock[a.Pet.Kind], a)
		}
	}
	for _, kind := range []PetKind{PetSheep, PetGoat, PetHen} {
		sd := stockDefs[kind]
		for _, a := range stock[kind] {
			p := a.Pet
			if a.Removed {
				continue
			}
			age := w.stockAge(p)
			// old age
			if age > sd.Lifespan*0.75 && w.amb().Chance(dailyRisk(math.Min(0.99, 0.15+(age-sd.Lifespan*0.75)/(sd.Lifespan*0.35)))) {
				w.stockDies(a, "died of old age")
				continue
			}
			// births
			if p.Due != 0 && day >= p.Due-1 {
				w.stockBirth(a, stock[kind])
				continue
			}
			// mating
			if p.Sex == 0 && p.Due == 0 && w.grownStock(p) && !p.ill(w) && sd.MateSeason >= 0 && w.Season() == sd.MateSeason {
				if m := w.stockMate(a, stock[kind]); m != nil && w.amb().Chance(0.3*(0.6+0.8*float64(p.Genes.Fertility))) {
					p.Due, p.Sire = day+sd.Gestation+1, m.Pet.LID
				}
			}
		}
	}
	w.stockIllnessDay(stock)
	w.gilsMarket(stock)
	w.refreshYoung()
}

// refreshYoung: who's still small (drawn so, and named so).
func (w *World) refreshYoung() {
	for _, a := range w.pets() {
		if stockDefs[a.Pet.Kind] != nil {
			y := a.Pet.Born != 0 && !w.grownStock(a.Pet)
			if y != a.Pet.young {
				a.Pet.young = y
				if a.Pet.Owner == 0 || w.Player == nil || a.Pet.Owner != w.Player.ID {
					a.Name = w.stockTitle(a)
				}
			}
		}
	}
}

// stockMate: a grown male of hers, kept by the same keeper, near enough.
func (w *World) stockMate(f *Actor, herd []*Actor) *Actor {
	var best *Actor
	for _, m := range herd {
		if m.Removed || m.Pet.Sex != 1 || m.Pet.Owner != f.Pet.Owner || m.Map != f.Map || !w.grownStock(m.Pet) {
			continue
		}
		if dist(m.X, m.Y, f.X, f.Y) > 20*TS {
			continue
		}
		if best == nil || w.stockKin(f.Pet, best.Pet) && !w.stockKin(f.Pet, m.Pet) {
			best = m
		}
	}
	return best
}

// stockKin: parent and child, or brother and sister.
func (w *World) stockKin(a, b *Pet) bool {
	ha, hb := w.herd(a.LID), w.herd(b.LID)
	if ha == nil || hb == nil {
		return false
	}
	if ha.Mother == hb.LID || ha.Father == hb.LID || hb.Mother == ha.LID || hb.Father == ha.LID {
		return true
	}
	return ha.Mother != 0 && ha.Mother == hb.Mother
}

// broody: one of the hens sits instead of laying (spring and summer, with
// a cockerel about). Returns true if she's sitting.
func (w *World) broody(a *Actor) bool {
	p := a.Pet
	if p.Kind != PetHen || p.Sex != 0 || !w.grownStock(p) {
		return false
	}
	if p.Due != 0 {
		return true // sitting tight
	}
	if w.Season() > 1 || !w.amb().Chance(0.04) {
		return false
	}
	var herd []*Actor
	for _, b := range w.pets() {
		if b.Pet.Kind == PetHen {
			herd = append(herd, b)
		}
	}
	m := w.stockMate(a, herd)
	if m == nil {
		return false
	}
	p.Due, p.Sire = w.dayIndex()+stockDefs[PetHen].Gestation+1, m.Pet.LID
	return true
}

// stockBirth: her young are born (or hatch) beside her.
func (w *World) stockBirth(mother *Actor, herd []*Actor) {
	p := mother.Pet
	sd := stockDefs[p.Kind]
	sire := w.herd(p.Sire)
	dam := w.herd(p.LID)
	p.Due, p.Sire = 0, 0
	if dam == nil {
		return
	}
	r := w.amb()
	n := sd.Litter[0] + r.Intn(sd.Litter[1]-sd.Litter[0]+1)
	if p.Genes.Fertility < 0.35 && n > sd.Litter[0] {
		n--
	}
	inbred := sire != nil && (dam.Mother == sire.LID || dam.Father == sire.LID || sire.Mother == dam.LID || dam.Mother != 0 && dam.Mother == sire.Mother)
	if inbred && n > 1 {
		n--
	}
	names := []string{}
	for i := 0; i < n; i++ {
		x, y := mother.X+r.FRange(-14, 14), mother.Y+r.FRange(4, 12)
		if !mother.Map.Walkable(int(x)/TS, int(y)/TS) {
			x, y = mother.X, mother.Y
		}
		coat := p.Coat
		if sire != nil && r.Chance(0.4) {
			for _, b := range herd {
				if b.Pet.LID == sire.LID {
					coat = b.Pet.Coat
				}
			}
		}
		y0 := w.SpawnPet(mother.Map, x, y, p.Kind, coat)
		q := y0.Pet
		q.Owner, q.HomeX, q.HomeY, q.HomeMap = p.Owner, p.HomeX, p.HomeY, p.HomeMap
		q.YardX, q.YardY = p.YardX, p.YardY
		q.Sex = uint8(r.Intn(2))
		q.Born = w.dayIndex() + 1
		q.Shorn = true // nothing to shear on a lamb
		w.NextLID++
		q.LID = w.NextLID
		g := w.inheritStock(dam, sire)
		if inbred {
			g.Size = clamp32(g.Size-0.1, 0, 1)
			g.Resist = clamp32(g.Resist-0.15, 0, 1)
		}
		q.Genes = g
		h := &HerdRec{LID: q.LID, Kind: p.Kind, Sex: q.Sex, Born: q.Born, Fate: "alive", Mother: dam.LID, Genes: g}
		if sire != nil {
			h.Father = sire.LID
			h.Gen = max(dam.Gen, sire.Gen) + 1
		} else {
			h.Gen = dam.Gen + 1
		}
		q.PetName = w.stockName(p.Kind, q.Sex)
		h.Name = q.PetName
		q.young = true
		y0.Name = w.stockTitle(y0)
		w.Herdbook = append(w.Herdbook, h)
		names = append(names, q.PetName)
	}
	who := mother.Pet.PetName
	if w.Player != nil && p.Owner == w.Player.ID {
		w.Toast(fmt.Sprintf("%s has had %s!", who, plural(n, "a "+sd.Young, fmt.Sprintf("%d %ss", n, sd.Young))), 0xffe0c0)
	} else if p.Kind == PetSheep {
		w.PostNotice(fmt.Sprintf("Day %d: lambs on Gil's meadow: %s has had %s.", w.Day(), who, plural(n, "one", "twins")))
	}
}

// inheritStock: each trait between the parents', now and then something new.
func (w *World) inheritStock(dam, sire *HerdRec) Genes {
	r := w.amb()
	s := dam.Genes
	if sire != nil {
		s = sire.Genes
	}
	mix := func(a, b float32) float32 {
		t := float32(r.Float())
		return clamp32(a*t+b*(1-t)+float32(r.FRange(-0.06, 0.06)), 0, 1)
	}
	d := dam.Genes
	return Genes{Size: mix(d.Size, s.Size), Speed: mix(d.Speed, s.Speed), Fertility: mix(d.Fertility, s.Fertility),
		Resist: mix(d.Resist, s.Resist), Coat: mix(d.Coat, s.Coat), Bold: mix(d.Bold, s.Bold)}
}

// stockName: a name for one of the farm's young.
func (w *World) stockName(k PetKind, sex uint8) string {
	names := petSpeciesList[k].Names
	if sex == 1 {
		names = []string{"Duke", "Hob", "Barley", "Rufus", "Tom", "Ned", "Ash", "Brock"}
	}
	used := map[string]bool{}
	for _, a := range w.pets() {
		used[a.Pet.PetName] = true
	}
	for i := 0; i < 40; i++ {
		n := names[w.amb().Intn(len(names))]
		if i > 20 {
			n += " " + []string{"the Younger", "II", "Little"}[i%3]
		}
		if !used[n] {
			return n
		}
	}
	return names[0]
}

// stockTitle: what an animal is called on the map.
func (w *World) stockTitle(a *Actor) string {
	p := a.Pet
	sd := stockDefs[p.Kind]
	if sd == nil {
		return a.Name
	}
	if p.PetName != "" && p.Owner != 0 && w.Player != nil && p.Owner == w.Player.ID {
		return p.PetName
	}
	if !w.grownStock(p) {
		return capFirst(sd.Young)
	}
	return capFirst(map[uint8]string{0: sd.Female, 1: sd.Male}[p.Sex])
}

// stockDies: an animal's end, written in the book.
func (w *World) stockDies(a *Actor, fate string) {
	a.Removed = true
	if h := w.herd(a.Pet.LID); h != nil {
		h.Died, h.Fate = w.dayIndex()+1, fate
	}
	if w.Player != nil && a.Pet.Owner == w.Player.ID {
		w.Toast(fmt.Sprintf("%s has %s.", a.Pet.PetName, fate), 0xd0c0b0)
		w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s's %s %s %s.", w.Player.Name, a.Pet.species().Noun, a.Pet.PetName, fate), w.Player.ID)
	} else if a.Pet.Kind == PetSheep && a.Pet.PetName != "" {
		w.PostNotice(fmt.Sprintf("Day %d: Gil's old %s %s %s.", w.Day(), stockDefs[a.Pet.Kind].Female, a.Pet.PetName, fate))
	}
}

// gilsMarket: Gil keeps what his meadow and corn will feed. In autumn he
// takes the surplus to the Kingsbridge market: young rams first, then the
// oldest ewes; spare cockerels and the oldest hens go the same way.
func (w *World) gilsMarket(stock map[PetKind][]*Actor) {
	if w.Season() != 2 || w.SeasonDay() != 9 {
		return
	}
	gil := w.ByName["Gil Barrow"]
	caps := map[PetKind]int{PetSheep: 10, PetHen: 6}
	sold := []string{}
	for _, k := range []PetKind{PetSheep, PetHen} {
		// everything of his on the farm counts against what it'll feed,
		// lambs born this very morning too; but nobody sells a beast
		// under a week old, so an older one goes in its place
		var mine []*Actor
		newborn := 0
		for _, a := range w.pets() {
			if a.Pet.Kind != k || a.Removed || !(a.Pet.Owner == 0 || gil != nil && a.Pet.Owner == gil.ID) {
				continue
			}
			if a.Pet.Born > w.dayIndex()-7 {
				newborn++
				continue
			}
			mine = append(mine, a)
		}
		males := 0
		for _, a := range mine {
			if a.Pet.Sex == 1 {
				males++
			}
		}
		for len(mine)+newborn > caps[k] && len(mine) > 0 {
			// the spare male, the youngest of them; else the oldest female
			pick := -1
			for i, a := range mine {
				if a.Pet.Sex == 1 && males > 1 && (pick < 0 || a.Pet.Born > mine[pick].Pet.Born) {
					pick = i
				}
			}
			if pick < 0 {
				for i, a := range mine {
					if a.Pet.Sex == 0 && (pick < 0 || a.Pet.Born < mine[pick].Pet.Born) {
						pick = i
					}
				}
			}
			if pick < 0 {
				break
			}
			a := mine[pick]
			if a.Pet.Sex == 1 {
				males--
			}
			w.stockDies(a, "gone to the Kingsbridge market")
			if gil != nil {
				gil.Coins += map[PetKind]int{PetSheep: 25, PetHen: 4}[k]
			}
			sold = append(sold, stockDefs[k].Female)
			mine = append(mine[:pick], mine[pick+1:]...)
		}
	}
	if len(sold) > 0 {
		w.PostNotice(fmt.Sprintf("Day %d: Gil took %d of his beasts to the Kingsbridge market.", w.Day(), len(sold)))
	}
}

// stockLine: what you can tell of a farm animal by looking.
func (w *World) stockLine(a *Actor) string {
	p := a.Pet
	sd := stockDefs[p.Kind]
	h := w.stockOf(a)
	if sd == nil || h == nil {
		return ""
	}
	what := sd.Female
	if p.Sex == 1 {
		what = sd.Male
	}
	age := w.stockAge(p)
	var s string
	switch {
	case !w.grownStock(p):
		s = "a " + sd.Young
	case age < 1.5:
		s = "a young " + what
	default:
		s = fmt.Sprintf("%s of %d", aOrAn(what), int(age))
	}
	var line []string
	if h.Mother != 0 {
		if m := w.herd(h.Mother); m != nil && m.Name != "" {
			par := "out of " + m.Name
			if f := w.herd(h.Father); f != nil && f.Name != "" {
				par += " by " + f.Name
			}
			line = append(line, par)
		}
	}
	g := p.Genes
	switch p.Kind {
	case PetHen:
		if g.Fertility > 0.68 {
			line = append(line, "a good layer")
		} else if g.Fertility < 0.32 {
			line = append(line, "a poor layer")
		}
	case PetGoat:
		if g.Fertility > 0.68 {
			line = append(line, "a good milker")
		}
	case PetSheep:
		if g.Coat > 0.7 {
			line = append(line, "a heavy fleece")
		} else if g.Coat < 0.3 {
			line = append(line, "a thin fleece")
		}
	}
	if g.Size > 0.72 {
		line = append(line, "big-boned")
	}
	if p.ill(w) {
		line = append(line, "sick with "+p.illName())
	}
	if p.Due != 0 {
		if p.Kind == PetHen {
			line = append(line, "sitting on eggs")
		} else {
			line = append(line, "in "+map[PetKind]string{PetSheep: "lamb", PetGoat: "kid"}[p.Kind])
		}
	}
	if len(line) > 0 {
		s += ", " + strings.Join(line, ", ")
	}
	return s
}

// shrinkImg: a young animal is drawn smaller.
func shrinkImg(src *Img, k float64) *Img {
	w, h := max(2, int(float64(src.W)*k)), max(2, int(float64(src.H)*k))
	out := e.NewImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.Set(x, y, src.At(x*src.W/w, y*src.H/h))
		}
	}
	return out
}

// stockNoun: "hen", "cockerel", "lamb", ...
func stockNoun(p *Pet, w *World) string {
	sd := stockDefs[p.Kind]
	if sd == nil {
		return p.species().Noun
	}
	if !w.grownStock(p) {
		return sd.Young
	}
	if p.Sex == 1 {
		return sd.Male
	}
	return sd.Female
}

// stockPrice: what Gil gives for a beast of yours.
func stockPrice(p *Pet) int {
	base := map[PetKind]int{PetHen: 10, PetGoat: 30, PetSheep: 25}[p.Kind]
	return base + int(float64(base)*0.6*float64(p.Genes.Fertility+p.Genes.Size-1))
}

// spareStock: your own young beasts Gil would buy (bred in your yard; at
// most four offered at a time, the youngest first).
func (w *World) spareStock() []*Actor {
	var out []*Actor
	for _, a := range w.PlayerPets() {
		if stockDefs[a.Pet.Kind] != nil {
			if h := w.herd(a.Pet.LID); h != nil && h.Mother != 0 && w.stockAge(a.Pet) < 2 {
				out = append(out, a)
			}
		}
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Pet.Born > out[j-1].Pet.Born; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	if len(out) > 4 {
		out = out[:4]
	}
	return out
}

// SellStock: one of your beasts goes to Gil.
func (w *World) SellStock(p, a *Actor) string {
	if a.Removed || a.Pet.Owner != p.ID {
		return "That one isn't yours to sell."
	}
	price := stockPrice(a.Pet)
	gil := w.ByName["Gil Barrow"]
	if gil != nil && gil.Coins < price {
		return "I haven't the coin for it this week, I'm afraid."
	}
	if gil != nil {
		gil.Coins -= price
	}
	p.Coins += price
	name := a.Pet.PetName
	a.Pet.Owner = 0
	if gil != nil {
		a.Pet.Owner = gil.ID
	}
	// it goes to the farm and lives on there
	if farm := w.BuildingByKind(BFarmhouse); farm != nil {
		ox, oy := farm.Outside()
		x, y := tileCenter(ox+2, oy+2)
		a.Pet.HomeX, a.Pet.HomeY, a.Pet.HomeMap = x, y, farm.Map
		a.Pet.YardX, a.Pet.YardY = x, y
		a.HasGoal = false
		w.Teleport(a, farm.Map, x, y)
	}
	a.Name = w.stockTitle(a)
	if h := w.herd(a.Pet.LID); h != nil {
		h.Fate = "sold to Gil"
	}
	return fmt.Sprintf("Gil looks %s over, feels the legs and nods. %d coins. \"I'll see %s right.\"", name, price, map[uint8]string{0: "her", 1: "him"}[a.Pet.Sex])
}

// BuyMale: a cockerel or a billy, for breeding your own.
func (w *World) BuyMale(p *Actor, k PetKind) string {
	b := w.petHome()
	if b == nil || b.Kind == BTavern {
		return "Get yourself a house and a yard first."
	}
	for _, a := range w.PlayerPets() {
		if a.Pet.Kind == k && a.Pet.Sex == 1 && w.grownStock(a.Pet) {
			return "You've one already. Two and they'll fight."
		}
	}
	price := map[PetKind]int{PetHen: 15, PetGoat: goatPrice}[k]
	if p.Coins < price {
		return fmt.Sprintf("%d coins. Come back when you have it.", price)
	}
	p.Coins -= price
	if gil := w.ByName["Gil Barrow"]; gil != nil {
		gil.Coins += price
	}
	ox, oy := b.Outside()
	x, y := tileCenter(ox+2, oy+2)
	if !b.Map.Walkable(int(x)/TS, int(y)/TS) {
		x, y = tileCenter(ox+1, oy+2)
	}
	sp := &petSpeciesList[k]
	a := w.SpawnPet(b.Map, x, y, k, w.amb().Intn(len(sp.Coats)))
	a.Pet.Owner, a.Pet.Sex = p.ID, 1
	a.Pet.PetName = w.stockName(k, 1)
	a.Pet.YardX, a.Pet.YardY = x, y
	a.Name = a.Pet.PetName
	w.stockOf(a)
	w.Sound(sp.Sound, a)
	if k == PetHen {
		return "That's " + a.Pet.PetName + ". He'll crow you up at dawn, and with him about one of your hens may go broody in spring and sit on a clutch."
	}
	return "That's " + a.Pet.PetName + ". Keep him with your nanny and come autumn she'll take; kids in spring."
}
