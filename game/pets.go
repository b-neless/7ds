package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Strays and pets. A scruffy dog haunts the square, a cat keeps watch by the
// Gilded Kettle's door and a fox lives where the fields meet the woods. None
// of them trusts a stranger. Bring food they like once a day and trust grows;
// after a few days the animal decides it is yours. A pet follows you through
// doors and over the valley, waits where you tell it, goes home on command,
// guards you from wolves (dogs and foxes), and brings small finds when it is
// well fed and fond of you. Leave it hungry for days and it drifts away.

type PetKind int

const (
	PetDog PetKind = iota
	PetCat
	PetFox
	PetHen
	PetGoat
	PetSheep
	NumPetKinds
)

type PetMode int

const (
	PetFollow PetMode = iota
	PetStay
	PetHome
)

var petModeNames = [...]string{"following you", "staying put", "waiting at home"}

type petSpecies struct {
	Noun   string // also the art slug: pet_<noun>_<dir>_<frame>
	Stray  string // what it's called before it has a name
	Likes  []ItemID
	Days   int     // days of feeding before it trusts you
	Speed  float64 // walking speed
	Wary   float64 // how close a stranger without food may come
	Guards bool
	Dmg    float64
	HP     float64
	Names  []string
	Gifts  []ItemID
	Sound  string
	Coats  [][7]uint32 // classes 1 2 3 4 c C b
	// Livestock are kept, not tamed: they belong to someone from the start,
	// stay about their home, and lay.
	Livestock bool
}

var petSpeciesList = [NumPetKinds]petSpecies{
	PetDog: {Noun: "dog", Stray: "Stray dog", Likes: []ItemID{IStew, IFish, IBread, IPie}, Days: 3, Speed: 70, Wary: 34,
		Guards: true, Dmg: 7, HP: 40, Sound: "bark",
		Names: []string{"Bramble", "Biscuit", "Rook", "Pip", "Tansy", "Bodkin", "Hob", "Juniper"},
		Gifts: []ItemID{ISeeds, IStone, IFirewood, IFang},
		Coats: [][7]uint32{
			{0x5a3418, 0x8a5428, 0xb87a3c, 0xdca868, 0xf0dcb0, 0xc8a878, 0x3a2418},
			{0x18141c, 0x2c2630, 0x423a48, 0x625a6a, 0xc88a48, 0x9a6430, 0x18141c},
			{0x4a4a56, 0x6c6c7a, 0x9494a2, 0xc0c0cc, 0xeeeef2, 0xc4c4cc, 0x3a3a44},
		}},
	PetCat: {Noun: "cat", Stray: "Tavern cat", Likes: []ItemID{IFish, IMilk}, Days: 4, Speed: 62, Wary: 30,
		Sound: "meow", HP: 24,
		Names: []string{"Moss", "Saffron", "Thimble", "Ember", "Soot", "Wick", "Marigold", "Quill"},
		Gifts: []ItemID{IHerb, IFlowers, IFish},
		Coats: [][7]uint32{
			{0x8a3c14, 0xb85a1e, 0xe08434, 0xf6b064, 0xf8e8d0, 0xd8c0a0, 0x8a3c14},
			{0x3c4050, 0x5a6072, 0x7e8698, 0xa8b0c0, 0xe8e8ee, 0xc0c0cc, 0x3c4050},
			{0x1c1820, 0x2a2430, 0x3a3242, 0x564c60, 0xe8e4e0, 0xc0bcb8, 0x1c1820},
		}},
	PetFox: {Noun: "fox", Stray: "Wild fox", Likes: []ItemID{IFish, IPie, IApple, IHoney}, Days: 5, Speed: 76, Wary: 52,
		Guards: true, Dmg: 5, HP: 30, Sound: "yip",
		Names: []string{"Rust", "Copper", "Vesper", "Flick", "Sorrel", "Ash", "Tinder"},
		Gifts: []ItemID{IApple, IHoney, IHerb, IShard},
		Coats: [][7]uint32{
			{0x8a3010, 0xb84c14, 0xe0701c, 0xf8a040, 0xfaf4ea, 0xd8d0c4, 0x2a1e1e},
		}},
	PetHen: {Noun: "hen", Stray: "Hen", Likes: []ItemID{IWheat, ISeeds}, Days: 1, Speed: 34, HP: 10, Sound: "cluck", Livestock: true,
		Names: []string{"Henrietta", "Pecks", "Dot", "Clover", "Duchess", "Pip", "Speckle", "Mabel"},
		Coats: [][7]uint32{
			{0x9a9488, 0xc8c2b4, 0xf0ece2, 0xffffff, 0xe0d8c8, 0xb8b0a0, 0x6a5a3a},
			{0x6a3a18, 0x9a5a28, 0xc07a3a, 0xe0a060, 0xe8c8a0, 0xc0a078, 0x5a3a1a},
		}},
	PetGoat: {Noun: "goat", Stray: "Goat", Likes: []ItemID{ICarrot, ICabbage, IWheat, IApple}, Days: 1, Speed: 40, HP: 30, Sound: "bleat", Livestock: true,
		Names: []string{"Clover", "Nettle", "Bramble", "Tilly", "Hazel", "Juniper", "Old Meg", "Bess"},
		Coats: [][7]uint32{
			{0x8a8478, 0xb8b2a6, 0xdcd8ce, 0xf4f2ec, 0xece6d8, 0xc0b8a8, 0x4a4038}, // white
			{0x5a3418, 0x7a4a24, 0xa86a38, 0xd09858, 0xf0e8d8, 0xc8bca8, 0x2a1e14}, // brown
			{0x1a161c, 0x2a2430, 0x3e3644, 0x5a5262, 0xd8d0c4, 0xa8a094, 0x100c10}, // black
		}},
	PetSheep: {Noun: "sheep", Stray: "Sheep", Likes: []ItemID{IWheat, ICabbage, ICarrot, IApple}, Days: 1, Speed: 30, HP: 26, Sound: "baa", Livestock: true,
		Names: []string{"Dolly", "Bramble", "Wisp", "Clover", "Nell", "Sooty", "Maud", "Fern"},
		Coats: [][7]uint32{
			{0x9a9488, 0xc4beb0, 0xe6e2d8, 0xfaf8f2, 0xece6d8, 0xc0b8a8, 0x2a2422}, // white, black-faced
			{0xa08a60, 0xc8b088, 0xe4d2ac, 0xf6ead0, 0xece0c8, 0xc8b898, 0x3a2e24}, // cream
			{0x18141a, 0x2a2428, 0x3e363a, 0x564c50, 0xc8c0b8, 0x9a9088, 0x100c0e}, // the black sheep
		}},
}

// Pet is an animal's state; Owner 0 means it is still a stray.
type Pet struct {
	Kind       PetKind
	Coat       int
	Owner      int
	PetName    string // the name you gave it ("" until tamed)
	Trust      float64
	Affection  float64
	FedDay     int
	PetDay     int
	HurtDay    int
	Gift       ItemID
	Mode       PetMode
	StayMap    *Map
	StayX      float64
	StayY      float64
	HomeX      float64 // a stray's haunt
	HomeY      float64
	HomeMap    *Map
	MilkDay    int     // goats: the day she was last milked
	Loose      bool    // goats: got out and gone looking for food
	YardX      float64 // goats: where her yard is
	YardY      float64
	Shorn      bool  // sheep: fleece off (shearing to the autumn regrowth)
	Ill        int   // the day (index+1) an illness passes; 0 well (medicine.go)
	IllK       uint8 // which illness
	IllTreated bool
	// farm animals' lines (husbandry.go)
	Sex       uint8 // 0 female, 1 male
	Born      int   // day index + 1 (0: grown, age unknown till the herdbook takes it)
	LID       int   // its herdbook number
	Genes     Genes
	Due, Sire int // young due (day index + 1), and their father's LID
	young     bool

	thinkT, biteT, fleeT, idleT, lagT, growlT float64
	target                                    *Actor
	fetch                                     *fetchGame
	FetchDay, Fetches                         int // games of fetch today
}

func (p *Pet) species() *petSpecies { return &petSpeciesList[p.Kind] }

// amb is the dice for ambient systems, kept apart from the world's main
// stream so adding an animal or a boat doesn't reshuffle everyone's day.
func (w *World) amb() *e.Rand {
	if w.ambRng == nil {
		w.ambRng = e.NewRand(w.Seed*0x9E3779B97F4A7C15 + 0x5bd1e995)
	}
	return w.ambRng
}

func pickAmb(w *World, opts ...string) string { return opts[w.amb().Intn(len(opts))] }

// SpawnPet puts an animal into the world.
func (w *World) SpawnPet(m *Map, x, y float64, kind PetKind, coat int) *Actor {
	sp := &petSpeciesList[kind]
	a := &Actor{ID: w.NewID(), Name: sp.Stray, Kind: KPet, Map: m, X: x, Y: y, Speed: sp.Speed, Inv: NewInv(), Size: 5}
	a.MaxHP = sp.HP
	a.HP = a.MaxHP
	a.Dir = DirDown
	a.Pet = &Pet{Kind: kind, Coat: coat % len(sp.Coats), HomeX: x, HomeY: y, HomeMap: m, Affection: 0.6}
	w.Actors = append(w.Actors, a)
	return a
}

// spawnStrays places the valley's three animals at their haunts.
func (w *World) spawnStrays(m *Map) {
	near := func(tx, ty int) (float64, float64, bool) {
		for r := 0; r < 6; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					x, y := tx+dx, ty+dy
					if m.In(x, y) && m.Walkable(x, y) && m.BldAt(x, y) < 0 && !m.At(x, y).IsWater() {
						cx, cy := tileCenter(x, y)
						return cx, cy, true
					}
				}
			}
		}
		return 0, 0, false
	}
	// the dog: the edge of the square, where scraps fall from the stalls
	if x, y, ok := near(53, 47); ok {
		w.SpawnPet(m, x, y, PetDog, w.amb().Intn(len(petSpeciesList[PetDog].Coats)))
	}
	// the cat: by the Gilded Kettle's door
	if tv := w.BuildingByKind(BTavern); tv != nil && len(tv.Doors) > 0 {
		ox, oy := tv.Outside()
		if x, y, ok := near(ox+2, oy+1); ok {
			w.SpawnPet(m, x, y, PetCat, 0)
		}
	}
	// the fox: grass with trees close by, well away from the square and dens
	best, bd := pt{-1, -1}, 1e9
	for ty := 4; ty < m.H-4; ty += 2 {
		for tx := 4; tx < m.W-4; tx += 2 {
			if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || m.At(tx, ty) != TGrass {
				continue
			}
			ds := math.Hypot(float64(tx)-60, float64(ty)-45.5)
			if ds < 20 || ds > 30 {
				continue
			}
			den := false
			for _, d := range []pt{{8, 10}, {104, 12}, {100, 76}, {6, 72}} {
				if math.Hypot(float64(tx-d.X), float64(ty-d.Y)) < 18 {
					den = true
				}
			}
			if den {
				continue
			}
			trees := 0
			for _, o := range m.Objects {
				if o.Kind == OTree && math.Abs(o.X/TS-float64(tx)) < 4 && math.Abs(o.Y/TS-float64(ty)) < 4 {
					trees++
				}
			}
			if trees < 2 {
				continue
			}
			score := math.Abs(ds-24) - float64(trees)*0.5
			if score < bd {
				bd, best = score, pt{tx, ty}
			}
		}
	}
	if best.X >= 0 {
		x, y := tileCenter(best.X, best.Y)
		w.SpawnPet(m, x, y, PetFox, 0)
	}
}

func findPetKind(w *World, k PetKind) *Actor {
	for _, a := range w.pets() {
		if a.Pet.Kind == k {
			return a
		}
	}
	return nil
}

func (w *World) pets() []*Actor {
	var out []*Actor
	for _, a := range w.Actors {
		if a.Pet != nil && !a.Removed {
			out = append(out, a)
		}
	}
	return out
}

// PlayerPets are the animals that have chosen the player.
func (w *World) PlayerPets() []*Actor {
	var out []*Actor
	if w.Player == nil {
		return out
	}
	for _, a := range w.pets() {
		if a.Pet.Owner == w.Player.ID {
			out = append(out, a)
		}
	}
	return out
}

// petFood is the food from the inventory the animal would take, best first.
func petFood(inv *Inventory, p *Pet) ItemID {
	if inv == nil {
		return INone
	}
	for _, id := range p.species().Likes {
		if inv.Count(id) > 0 {
			return id
		}
	}
	return INone
}

func likesList(p *Pet) string {
	var names []string
	for _, id := range p.species().Likes {
		names = append(names, strings.ToLower(Items[id].Name))
	}
	if len(names) > 1 {
		return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
	}
	return strings.Join(names, "")
}

func petLabel(a *Actor) string {
	p := a.Pet
	if p.Owner != 0 && p.PetName != "" {
		return p.PetName
	}
	return "the " + strings.ToLower(a.Name)
}

// petInteractLabel is the prompt shown when facing an animal.
func (w *World) petInteractLabel(a *Actor) string {
	p := a.Pet
	pl := w.Player
	if p.Kind == PetGoat {
		switch {
		case p.Owner != pl.ID:
			return w.keeperName(p) + "'s goat"
		case p.Loose && petFood(pl.Inv, p) != INone:
			return "Coax " + p.PetName + " home with food"
		case w.goatMilkable(p):
			return "Milk " + p.PetName
		case p.FedDay != w.Day() && petFood(pl.Inv, p) != INone:
			return "Feed " + p.PetName
		}
		return p.PetName + " the goat"
	}
	if p.Kind == PetSheep {
		if p.Owner != pl.ID {
			return w.keeperName(p) + "'s sheep"
		}
		if !p.Shorn && pl.Inv.Count(IShears) > 0 {
			return "Shear " + p.PetName
		}
		return p.PetName + " the sheep"
	}
	if p.species().Livestock {
		switch {
		case p.Owner != pl.ID:
			return w.keeperName(p) + "'s hen"
		case p.FedDay != w.Day() && petFood(pl.Inv, p) != INone:
			return "Scatter grain for " + p.PetName
		}
		return p.PetName + " the hen"
	}
	if p.Owner == pl.ID {
		return p.PetName
	}
	if p.Owner != 0 {
		return a.Name
	}
	if p.FedDay == w.Day() {
		return a.Name + " (fed today)"
	}
	if f := petFood(pl.Inv, p); f != INone {
		return "Offer " + strings.ToLower(Items[f].Name) + " to " + petLabel(a)
	}
	return a.Name
}

// FeedPet offers the best liked food. It returns what happened and whether
// the animal has just been tamed.
func (w *World) FeedPet(pl, a *Actor) (string, bool) {
	p := a.Pet
	sp := p.species()
	day := w.Day()
	if p.FedDay == day {
		if p.Owner == pl.ID {
			return p.PetName + " has eaten today and only sniffs at it.", false
		}
		return "It has eaten today. Come back tomorrow.", false
	}
	f := petFood(pl.Inv, p)
	if f == INone {
		return fmt.Sprintf("%s eyes your empty hands. It might take %s.", capFirst(petLabel(a)), likesList(p)), false
	}
	pl.Inv.Take(f, 1)
	p.FedDay = day
	a.FaceToward(pl.X, pl.Y)
	if pl == w.Player {
		w.hobby("animals", 1) // a child who loves animals (BIRTH §111)
	}
	w.Emit(a.Map, PHeart, a.X, a.Y-14, 10, 3, 0xff7090)
	w.Sound(sp.Sound, a)
	gain := 1/float64(sp.Days) + 0.02
	if f == sp.Likes[0] {
		gain += 0.1
	}
	food := strings.ToLower(Items[f].Name)
	if p.Owner == pl.ID {
		p.Affection = math.Min(1, p.Affection+0.2)
		return fmt.Sprintf("%s wolfs down the %s.", p.PetName, food), false
	}
	p.Trust = math.Min(1, p.Trust+gain)
	if p.Trust >= 1 {
		w.tamePet(pl, a)
		return fmt.Sprintf("The %s eats the %s, then sits at your feet and won't leave. It has decided you're its person.", sp.Noun, food), true
	}
	switch {
	case p.Trust < 0.4:
		return fmt.Sprintf("The %s snatches the %s and backs off to eat it, watching you.", sp.Noun, food), false
	case p.Trust < 0.75:
		return fmt.Sprintf("The %s takes the %s from your hand. It lets you come a little closer.", sp.Noun, food), false
	}
	return fmt.Sprintf("The %s eats the %s and leans against your leg. Nearly there.", sp.Noun, food), false
}

func (w *World) tamePet(pl, a *Actor) {
	p := a.Pet
	sp := p.species()
	p.Owner = pl.ID
	p.Trust = 1
	p.Affection = 0.6
	p.Mode = PetFollow
	if p.PetName == "" {
		p.PetName = sp.Names[w.amb().Intn(len(sp.Names))]
	}
	a.Name = p.PetName
	w.Emit(a.Map, PHeart, a.X, a.Y-14, 10, 8, 0xff7090)
}

// PetAnimal gives a pet (or a trusting stray) a scratch behind the ears.
func (w *World) PetAnimal(pl, a *Actor) string {
	p := a.Pet
	sp := p.species()
	if p.Owner != pl.ID && p.Trust < 0.5 {
		return fmt.Sprintf("The %s shies away from your hand.", sp.Noun)
	}
	w.Emit(a.Map, PHeart, a.X, a.Y-14, 10, 3, 0xff7090)
	w.Sound(sp.Sound, a)
	if p.PetDay == w.Day() {
		return capFirst(petLabel(a)) + " leans into your hand."
	}
	p.PetDay = w.Day()
	if p.Owner == pl.ID {
		p.Affection = math.Min(1, p.Affection+0.05)
		if pl.P != nil {
			pl.P.Needs.Energy = math.Min(100, pl.P.Needs.Energy+4)
		}
	}
	switch p.Kind {
	case PetCat:
		return capFirst(petLabel(a)) + " purrs and butts your hand with its head. You feel a little lighter."
	case PetFox:
		return capFirst(petLabel(a)) + " chitters and flops onto its back. You feel a little lighter."
	}
	return capFirst(petLabel(a)) + " thumps its tail and licks your wrist. You feel a little lighter."
}

// SetPetMode tells a pet to follow, stay or go home.
func (w *World) SetPetMode(a *Actor, mode PetMode) string {
	p := a.Pet
	switch mode {
	case PetStay:
		p.Mode, p.StayMap, p.StayX, p.StayY = PetStay, a.Map, a.X, a.Y
		a.HasGoal = false
		return p.PetName + " sits and waits."
	case PetHome:
		if b := w.petHome(); b == nil {
			return "You have no home for " + p.PetName + " to go to."
		}
		p.Mode = PetHome
		return p.PetName + " trots off home."
	}
	p.Mode = PetFollow
	return p.PetName + " falls in at your heel."
}

// petHome is where the player's animals wait: their house, a spouse's
// house, or the inn while a room is paid for.
func (w *World) petHome() *Building {
	pl := w.Player
	if pl == nil {
		return nil
	}
	for _, b := range w.Buildings {
		if b.Owner == pl && b.Kind != BTavern && b.Map != nil && !b.Map.Indoor {
			return b
		}
	}
	if b := w.homeOfSpouse(pl); b != nil {
		return b
	}
	if pl.P != nil && pl.P.RentDays > 0 {
		return w.BuildingByKind(BTavern)
	}
	return nil
}

func petAffectionWord(p *Pet) string {
	switch {
	case p.Affection >= 0.8:
		return "devoted to you"
	case p.Affection >= 0.5:
		return "fond of you"
	case p.Affection >= 0.25:
		return "restless and hungry"
	}
	return "thinking of wandering off"
}

func (w *World) petFedText(p *Pet) string {
	d := w.Day() - p.FedDay
	switch {
	case p.FedDay == 0:
		return "Not fed yet"
	case d == 0:
		return "Fed today"
	case d == 1:
		return "Fed yesterday"
	}
	return fmt.Sprintf("Not fed for %d days", d)
}

// ---------------------------------------------------------------------------
// Behaviour

func (w *World) updatePets(dt float64) {
	pl := w.Player
	if pl == nil {
		return
	}
	for _, a := range w.Actors {
		if a.Pet == nil || a.Removed {
			continue
		}
		a.AnimT += dt
		if a.HurtT > 0 {
			a.HurtT -= dt
		}
		w.applyKnockback(a, dt)
		p := a.Pet
		p.thinkT -= dt
		p.biteT -= dt
		p.fleeT -= dt
		p.growlT -= dt
		if p.species().Livestock {
			w.petWander(a, dt)
		} else if p.Owner == pl.ID {
			w.updateOwnedPet(a, pl, dt)
		} else {
			w.updateStray(a, pl, dt)
		}
		if a.Moving {
			p.idleT = 0
		} else {
			p.idleT += dt
		}
	}
}

func (w *World) updateStray(a, pl *Actor, dt float64) {
	p := a.Pet
	sp := p.species()
	if a.Map != pl.Map || pl.Removed {
		w.petWander(a, dt)
		return
	}
	d := dist(a.X, a.Y, pl.X, pl.Y)
	food := petFood(pl.Inv, p) != INone && p.FedDay != w.Day()
	switch {
	case p.fleeT > 0 || (!food && d < sp.Wary*(1-p.Trust*0.6) && p.Trust < 0.6):
		// keep away from strangers
		if p.fleeT <= 0 {
			p.fleeT = 1.2
		}
		dx, dy := a.X-pl.X, a.Y-pl.Y
		n := math.Max(1, math.Hypot(dx, dy))
		a.HasGoal = false
		w.moveBy(a, dx/n*sp.Speed*1.3*dt, dy/n*sp.Speed*1.3*dt)
		a.Moving = true
		a.Dir = dirFromVec(dx, dy)
		if dist(a.X, a.Y, p.HomeX, p.HomeY) > 8*TS {
			p.fleeT = 0 // don't run out of its own patch
		}
	case food && d < 90:
		// interested: hold still, or come over if it already half trusts you
		a.Dir = dirFromVec(pl.X-a.X, pl.Y-a.Y)
		if p.Trust >= 0.25 && d > 22 {
			if p.thinkT <= 0 || !a.HasGoal {
				w.GoTo(a, a.Map, pl.X+(a.X-pl.X)/d*18, pl.Y+(a.Y-pl.Y)/d*12)
				p.thinkT = 0.6
			}
			w.Navigate(a, dt, sp.Speed*0.8)
			a.Dir = dirFromVec(pl.X-a.X, pl.Y-a.Y)
		} else {
			a.HasGoal = false
			a.Moving = false
		}
	default:
		w.petWander(a, dt)
	}
}

// petWander ambles about its haunt (or where it was told to stay).
func (w *World) petWander(a *Actor, dt float64) {
	p := a.Pet
	sp := p.species()
	hm, hx, hy := p.HomeMap, p.HomeX, p.HomeY
	if hm == nil {
		hm = a.Map
	}
	if a.Map != hm {
		w.Teleport(a, hm, hx, hy)
	}
	if a.HasGoal {
		if w.Navigate(a, dt, sp.Speed*0.5) || a.PathFail {
			a.HasGoal = false
			p.thinkT = 3 + w.amb().Float()*5
		}
		return
	}
	a.Moving = false
	if p.thinkT <= 0 {
		p.thinkT = 3 + w.amb().Float()*5
		if w.shadeForAnimals(a) {
			return // out of the sun
		}
		if w.amb().Chance(0.6) {
			// a stray keeps to the street; it doesn't wander indoors
			gx, gy := hx+w.amb().FRange(-3.5, 3.5)*TS, hy+w.amb().FRange(-2.5, 2.5)*TS
			if a.Map.BldAt(int(gx)/TS, int(gy)/TS) < 0 || p.Owner != 0 {
				w.GoTo(a, a.Map, gx, gy)
			}
		}
	}
}

func (w *World) updateOwnedPet(a, pl *Actor, dt float64) {
	p := a.Pet
	sp := p.species()
	// a gift, laid at your feet
	if p.Gift != INone && a.Map == pl.Map && dist(a.X, a.Y, pl.X, pl.Y) < 30 && !pl.Removed {
		pl.Inv.Add(p.Gift, 1)
		w.Toast(fmt.Sprintf("%s drops something at your feet: %s.", p.PetName, strings.ToLower(Items[p.Gift].Name)), 0xffd8a0)
		w.Sound("pickup", pl)
		p.Gift = INone
	}
	if w.updateFetch(a, pl, dt) {
		return
	}
	switch p.Mode {
	case PetStay:
		if p.StayMap != nil && a.Map != p.StayMap {
			w.Teleport(a, p.StayMap, p.StayX, p.StayY)
		}
		if dist(a.X, a.Y, p.StayX, p.StayY) > 6 {
			if !a.HasGoal {
				w.GoTo(a, a.Map, p.StayX, p.StayY)
			}
			w.Navigate(a, dt, sp.Speed)
		} else {
			a.HasGoal, a.Moving = false, false
		}
		return
	case PetHome:
		b := w.petHome()
		if b == nil {
			p.Mode = PetFollow
			break
		}
		cx, cy := b.Center()
		if a.Map != b.Map {
			w.Teleport(a, b.Map, cx, cy)
		}
		if dist(a.X, a.Y, cx, cy) > 2*TS {
			if !a.HasGoal || p.thinkT <= 0 {
				w.GoTo(a, b.Map, cx, cy)
				p.thinkT = 2
			}
			w.Navigate(a, dt, sp.Speed)
			if a.PathFail {
				// can't find the way: it knows the house, just appear there
				w.Teleport(a, b.Map, cx, cy)
				a.HasGoal = false
			}
		} else {
			a.HasGoal, a.Moving = false, false
		}
		return
	}
	// following; a pet waits on the bank while you're out in a boat
	if pl.InBoat != nil {
		a.HasGoal, a.Moving = false, false
		return
	}
	if a.Map != pl.Map {
		// through the door behind you, a moment later
		p.lagT += dt
		if p.lagT > 0.7 {
			p.lagT = 0
			fx, fy := dirVec(pl.Dir)
			w.Teleport(a, pl.Map, pl.X-fx*14, pl.Y-fy*10)
			a.HasGoal = false
		}
		return
	}
	p.lagT = 0
	d := dist(a.X, a.Y, pl.X, pl.Y)
	if d > 18*TS {
		fx, fy := dirVec(pl.Dir)
		w.Teleport(a, pl.Map, pl.X-fx*20, pl.Y-fy*14)
		a.HasGoal = false
		return
	}
	if sp.Guards && a.HP > a.MaxHP*0.3 && p.HurtDay != w.Day() && w.petGuard(a, pl, dt) {
		return
	}
	speed := sp.Speed
	if d > 4*TS || pl.Riding != nil {
		speed = math.Max(speed*1.7, pl.Speed*1.1)
	}
	if d > 2.2*TS {
		if !a.HasGoal || p.thinkT <= 0 {
			w.GoTo(a, a.Map, pl.X, pl.Y)
			p.thinkT = 0.5
		}
		w.Navigate(a, dt, speed)
		if a.PathFail && d > 6*TS {
			fx, fy := dirVec(pl.Dir)
			w.Teleport(a, pl.Map, pl.X-fx*14, pl.Y-fy*10)
			a.HasGoal = false
		}
	} else if d > 1.2*TS && a.HasGoal {
		w.Navigate(a, dt, speed)
	} else {
		a.HasGoal, a.Moving = false, false
		if p.idleT > 0.5 {
			a.Dir = dirFromVec(pl.X-a.X, pl.Y-a.Y)
		}
	}
}

// petGuard: a dog or fox goes for anything hunting its person.
func (w *World) petGuard(a, pl *Actor, dt float64) bool {
	p := a.Pet
	sp := p.species()
	t := p.target
	if t == nil || t.Removed || t.HP <= 0 || t.Map != a.Map || dist(t.X, t.Y, pl.X, pl.Y) > 7*TS {
		t = nil
		bd := 5.0 * TS
		for _, m := range w.Actors {
			if m.Mon == nil || m.Removed || m.HP <= 0 || m.Map != a.Map {
				continue
			}
			if d := dist(m.X, m.Y, pl.X, pl.Y); d < bd {
				bd, t = d, m
			}
		}
		if t != nil && p.target != t {
			w.Sound("growl", a)
			if p.growlT <= 0 {
				w.Toast(fmt.Sprintf("%s growls and goes for the %s!", p.PetName, strings.ToLower(t.Name)), 0xffc080)
				p.growlT = 20
			}
		}
		p.target = t
	}
	if t == nil {
		return false
	}
	dx, dy := t.X-a.X, t.Y-a.Y
	d := math.Hypot(dx, dy)
	a.Dir = dirFromVec(dx, dy)
	a.HasGoal = false
	if d > 14 {
		step := math.Min(d-12, sp.Speed*1.8*dt)
		w.moveBy(a, dx/d*step, dy/d*step)
		a.Moving = true
		return true
	}
	a.Moving = false
	if p.biteT <= 0 {
		p.biteT = 0.9
		w.Damage(a, t, sp.Dmg*w.amb().FRange(0.85, 1.15), dx/d, dy/d, 70, false)
		w.Sound(sp.Sound, a)
	}
	return true
}

// petsDay runs at dawn: wounds heal, strays forget a stranger who stopped
// coming, hungry pets grow restless and fed ones bring finds.
func (w *World) petsDay() {
	day := w.Day()
	for _, a := range w.pets() {
		p := a.Pet
		sp := p.species()
		a.HP = a.MaxHP
		since := day - p.FedDay
		if p.Kind == PetGoat {
			w.goatDay(a, since)
			continue
		}
		if p.Kind == PetSheep {
			w.sheepDay(a)
			continue
		}
		if sp.Livestock {
			w.layEgg(a, since)
			continue
		}
		if p.Owner == 0 {
			if p.Trust > 0 && since >= 3 {
				p.Trust = math.Max(0, p.Trust-0.1)
			}
			continue
		}
		if since >= 3 {
			p.Affection -= 0.12
		}
		if p.Affection <= 0 {
			name := p.PetName
			p.Owner, p.Trust, p.Affection, p.Mode, p.Gift = 0, 0.3, 0.6, PetFollow, INone
			a.Name = sp.Stray
			a.HasGoal = false
			w.Toast(fmt.Sprintf("%s hasn't been fed in days and has gone back to fend for itself.", name), 0xffa0a0)
			w.PostNotice(fmt.Sprintf("Day %d: %s the %s was seen scavenging again. It looked thin.", day, name, sp.Noun))
			continue
		}
		if p.Affection >= 0.5 && since <= 1 && p.Gift == INone && w.amb().Chance(0.35) {
			p.Gift = sp.Gifts[w.amb().Intn(len(sp.Gifts))]
			if p.Kind == PetDog && w.amb().Chance(0.05) {
				p.Gift = IRing // dug up from somewhere
			}
		}
	}
}

// petNear is an animal of b's close at heel, if any.
func (w *World) petNear(b *Actor) *Actor {
	for _, a := range w.pets() {
		if a.Pet.Owner == b.ID && !a.Pet.species().Livestock && a.Map == b.Map && dist(a.X, a.Y, b.X, b.Y) < 3*TS {
			return a
		}
	}
	return nil
}

// petRemark is what a villager says about the animal at your heel.
func (w *World) petRemark(npc, pet *Actor) string {
	p := pet.Pet
	name := p.PetName
	if npc.NPC != nil && npc.NPC.Role == RoleChild {
		return pickAmb(w, "Is that "+name+"? Can I pet "+name+"? Please?", "Your "+p.species().Noun+" is the best!")
	}
	switch p.Kind {
	case PetCat:
		if npc.NPC != nil && npc.NPC.Role == RoleInnkeeper {
			return "So that's where my mouser went. Treat " + name + " well, mind."
		}
		return pickAmb(w, "A cat that picks a person. Lucky you.", "Hello, "+name+". Aren't you grand.", "That cat looks at me like I owe it money.")
	case PetFox:
		return pickAmb(w, "Is that a fox? Following you? Keep it off my hens.", "Never seen a tame fox. You've a way with creatures.", "Hello, "+name+". Sharp little face.")
	}
	if npc.NPC != nil && npc.NPC.Role == RoleWarden {
		return "Good dog, that. Keeps an eye out. Like me."
	}
	return pickAmb(w, "And who's this? Hello, "+name+"!", "That stray's filled out since you took it in.", "Good dog. Good "+name+".")
}

// ---------------------------------------------------------------------------
// Art: authored frames in assets/animals.pxl (or art/ PNGs named the same).

var petFrameCache = map[string]*Img{}

func petPalette(p *Pet, collar bool) pxlPalette {
	sp := p.species()
	c := sp.Coats[p.Coat%len(sp.Coats)]
	pal := pxlPalette{'1': e.Hex(c[0]), '2': e.Hex(c[1]), '3': e.Hex(c[2]), '4': e.Hex(c[3]),
		'c': e.Hex(c[4]), 'C': e.Hex(c[5]), 'b': e.Hex(c[6]),
		'e': e.Hex(0x1c1626), 'g': e.Hex(0xffffff), 'n': e.Hex(0x2a2228), 'p': e.Hex(0xe08a8a), 't': e.Hex(0xe05a64),
		'r': e.Hex(0xc83838), 'R': e.Hex(0x8a2424), 'm': e.Hex(0xe8c048), 'y': e.Hex(0xe8b830), 'h': e.Hex(0x9a8a70)}
	if !collar {
		pal['r'], pal['R'], pal['m'] = pal['2'], pal['1'], pal['2']
	}
	return pal
}

// petFrameIndex picks stand / walk / sit.
func petFrameIndex(a *Actor) int {
	if a.Moving {
		return [4]int{0, 1, 0, 2}[int(a.AnimT*8)%4]
	}
	if a.Pet.species().Livestock {
		if int(a.AnimT*1.6)%3 == 0 {
			return 3 // peck, peck
		}
		return 0
	}
	if a.Pet.idleT > 2.5 || a.Pet.Mode == PetStay && a.Pet.Owner != 0 {
		return 3
	}
	return 0
}

func petFrame(a *Actor) *Img {
	p := a.Pet
	sp := p.species()
	dir := a.Dir
	f := petFrameIndex(a)
	dn, flip := "left", false
	switch dir {
	case DirDown:
		dn = "down"
	case DirUp:
		dn = "up"
	case DirRight:
		flip = true
	}
	collar := p.Owner != 0 && !sp.Livestock
	noun := sp.Noun
	if p.Kind == PetSheep && p.Shorn {
		noun = "sheepshorn" // thin and leggy without her fleece
	}
	young := p.young
	key := fmt.Sprintf("%s/%d/%s/%d/%v/%v/%v", noun, p.Coat, dn, f, flip, collar, young)
	if img, ok := petFrameCache[key]; ok {
		return img
	}
	base := "pet_" + noun + "_" + dn + "_"
	var spr *pxlSprite
	if dir == DirRight {
		// a sheet may give right-facing frames of its own
		if spr = pxl("pet_" + noun + "_right_" + itoa(f)); spr != nil {
			flip = false
		}
	}
	if spr == nil {
		spr = pxl(base + itoa(f))
	}
	if spr == nil {
		spr = pxl(base + "0")
	}
	var img *Img
	if spr != nil {
		// trimmed to the painted pixels, so a padded sheet cell stands on
		// its paws exactly like the built-in drawing
		x0, y0, x1, y1 := spr.w, spr.h, -1, -1
		for y := 0; y < spr.h; y++ {
			for x := 0; x < spr.w; x++ {
				if spr.px[y*spr.w+x] != '.' {
					x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
				}
			}
		}
		if x1 < 0 {
			x0, y0, x1, y1 = 0, 0, spr.w-1, spr.h-1
		}
		img = e.NewImage(x1-x0+1, y1-y0+1)
		ox := -x0
		if flip {
			ox = -(spr.w - 1 - x1)
		}
		drawPxl(img, spr, ox, -y0, petPalette(p, collar), false, flip)
	} else {
		img = e.NewImage(12, 10)
		img.FillEllipse(1, 1, 10, 8, petPalette(p, collar)['3']|0xff000000)
		img.Outline(cOutline)
	}
	if young {
		img = shrinkImg(img, 0.68)
	}
	petFrameCache[key] = img
	return img
}

func capFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// ---------------------------------------------------------------------------
// Saving

type PetSave struct {
	Kind      PetKind
	Coat      int
	Name      string `json:",omitempty"`
	Owner     int    `json:",omitempty"`
	Trust     float64
	Affection float64
	FedDay    int    `json:",omitempty"`
	PetDay    int    `json:",omitempty"`
	HurtDay   int    `json:",omitempty"`
	Gift      ItemID `json:",omitempty"`
	Mode      PetMode
	Shorn     bool `json:",omitempty"`
	Map       string
	X, Y      float64
	StayMap   string `json:",omitempty"`
	StayX     float64
	StayY     float64
	HomeMap   string
	HomeX     float64
	HomeY     float64
	MilkDay   int     `json:",omitempty"`
	Loose     bool    `json:",omitempty"`
	YardX     float64 `json:",omitempty"`
	YardY     float64 `json:",omitempty"`
	Sex       uint8   `json:",omitempty"`
	Born      int     `json:",omitempty"`
	LID       int     `json:",omitempty"`
	Genes     *Genes  `json:",omitempty"`
	Due       int     `json:",omitempty"`
	Sire      int     `json:",omitempty"`
	Ill       int     `json:",omitempty"`
	IllK      uint8   `json:",omitempty"`
	IllDosed  bool    `json:",omitempty"`
}

func (w *World) savePets() []PetSave {
	out := []PetSave{}
	for _, a := range w.pets() {
		p := a.Pet
		s := PetSave{Kind: p.Kind, Coat: p.Coat, Name: p.PetName, Owner: p.Owner, Trust: p.Trust, Affection: p.Affection,
			FedDay: p.FedDay, PetDay: p.PetDay, HurtDay: p.HurtDay, Gift: p.Gift, Mode: p.Mode,
			Map: a.Map.ID, X: a.X, Y: a.Y, StayX: p.StayX, StayY: p.StayY, HomeX: p.HomeX, HomeY: p.HomeY,
			MilkDay: p.MilkDay, Loose: p.Loose, YardX: p.YardX, YardY: p.YardY, Shorn: p.Shorn,
			Sex: p.Sex, Born: p.Born, LID: p.LID, Due: p.Due, Sire: p.Sire, Ill: p.Ill, IllK: p.IllK, IllDosed: p.IllTreated}
		if p.LID != 0 {
			g := p.Genes
			s.Genes = &g
		}
		if p.StayMap != nil {
			s.StayMap = p.StayMap.ID
		}
		if p.HomeMap != nil {
			s.HomeMap = p.HomeMap.ID
		}
		out = append(out, s)
	}
	return out
}

func (w *World) loadPets(ps []PetSave) {
	// the saved animals replace the ones a fresh world starts with
	for _, a := range w.pets() {
		a.Removed = true
	}
	keep := w.Actors[:0]
	for _, a := range w.Actors {
		if a.Pet == nil || !a.Removed {
			keep = append(keep, a)
		}
	}
	w.Actors = keep
	for _, s := range ps {
		if s.Kind < 0 || s.Kind >= NumPetKinds {
			continue
		}
		m := w.Maps[s.Map]
		if m == nil {
			m = w.Over
		}
		a := w.SpawnPet(m, s.X, s.Y, s.Kind, s.Coat)
		p := a.Pet
		p.PetName, p.Owner, p.Trust, p.Affection = s.Name, s.Owner, s.Trust, s.Affection
		p.FedDay, p.PetDay, p.HurtDay, p.Gift, p.Mode = s.FedDay, s.PetDay, s.HurtDay, s.Gift, s.Mode
		p.StayMap, p.StayX, p.StayY = w.Maps[s.StayMap], s.StayX, s.StayY
		p.HomeX, p.HomeY = s.HomeX, s.HomeY
		p.MilkDay, p.Loose, p.YardX, p.YardY, p.Shorn = s.MilkDay, s.Loose, s.YardX, s.YardY, s.Shorn
		p.Sex, p.Born, p.LID, p.Due, p.Sire = s.Sex, s.Born, s.LID, s.Due, s.Sire
		p.Ill, p.IllK, p.IllTreated = s.Ill, s.IllK, s.IllDosed
		if s.Genes != nil {
			p.Genes = *s.Genes
		}
		if hm := w.Maps[s.HomeMap]; hm != nil {
			p.HomeMap = hm
		}
		if p.Owner != 0 && p.PetName != "" {
			a.Name = p.PetName
		}
	}
}

// ---- hens

// layEgg: a hen fed yesterday nearly always lays; in spring and summer one
// scratching about for herself sometimes does. The player's hens leave the
// egg where they roost; other folk's go into their keeper's crate.
func (w *World) layEgg(a *Actor, since int) {
	p := a.Pet
	w.stockOf(a)
	if p.Sex == 1 || !w.grownStock(p) || w.broody(a) || p.ill(w) {
		return // a cockerel, a chick, a hen sitting on her clutch, or a sick one
	}
	chance := 0.0
	switch {
	case since <= 1 && p.FedDay > 0:
		chance = 0.9
	case w.Season() <= 1:
		chance = 0.4
	}
	if !w.amb().Chance(chance * (0.7 + 0.6*float64(p.Genes.Fertility))) {
		return
	}
	if w.Player != nil && p.Owner == w.Player.ID {
		m := a.Map
		tx, ty := int(a.X)/TS, int(a.Y)/TS
		for r := 0; r < 3; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					x, y := tx+dx, ty+dy
					if m.Walkable(x, y) && m.BldAt(x, y) < 0 && !w.objAt(m, x, y) {
						o := w.put(m, OForage, x, y, 0, 0, forageSprite(IEgg))
						o.Var, o.Name = int(IEgg), Items[IEgg].Name
						return
					}
				}
			}
		}
		return
	}
	if keeper := w.actorByID(p.Owner); keeper != nil && regionOf(keeper) != "" {
		// a household's hens out in the realm: into their own pantry (liveanimals.go)
		if st := w.homeStore(keeper); st != nil {
			if st.Items == nil {
				st.Items = map[ItemID]int{}
			}
			st.Items[IEgg]++
		}
		return
	}
	if crate := w.objNamedKind(w.Over, OCrate, 32, 59); crate != nil && crate.Items != nil {
		crate.Items[IEgg]++
	}
}

// keeperName: who a hen belongs to (the farm's, if nobody in particular).
func (w *World) keeperName(p *Pet) string {
	if p.Owner != 0 {
		if a := w.actorByID(p.Owner); a != nil {
			return firstName(a.Name)
		}
	}
	return "Gil"
}

// placeFarmHens lets Gil's hens out at the farmhouse.
func (w *World) placeFarmHens(m *Map) {
	gil := w.ByName["Gil Barrow"]
	var farm *Building
	for _, b := range w.Buildings {
		if b.Kind == BFarmhouse && b.Map == m {
			farm = b
		}
	}
	if farm == nil {
		return
	}
	ox, oy := farm.Outside()
	n := 0
	for r := 1; r < 5 && n < 4; r++ {
		for _, d := range [][2]int{{r, 1}, {-r, 1}, {r, 2}, {-r, 2}} {
			x, y := ox+d[0], oy+d[1]
			if n < 4 && m.Walkable(x, y) && m.BldAt(x, y) < 0 {
				cx, cy := tileCenter(x, y)
				h := w.SpawnPet(m, cx, cy, PetHen, n%2)
				h.Pet.PetName = petSpeciesList[PetHen].Names[n]
				if n == 3 {
					h.Pet.Sex, h.Pet.PetName = 1, "Duke" // three hens and the farm cockerel
				}
				if gil != nil {
					h.Pet.Owner = gil.ID
				}
				n++
			}
		}
	}
}

// BuyHen: Gil sells a laying hen to anyone with a home and a garden.
func (w *World) BuyHen(p *Actor) string {
	b := w.petHome()
	if b == nil || b.Kind == BTavern {
		return "A hen needs a yard to scratch about in. Get yourself a house first."
	}
	hens := 0
	for _, a := range w.PlayerPets() {
		if a.Pet.Kind == PetHen {
			hens++
		}
	}
	if hens >= 6 {
		return "Six is plenty for one yard. Any more and they'll be roosting on your roof."
	}
	const price = 25
	if p.Coins < price {
		return "Twenty-five coins for a good layer. Come back when you have it."
	}
	ox, oy := b.Outside()
	x, y := tileCenter(ox+1+hens%3, oy+1+hens/3)
	p.Coins -= price
	if gil := w.ByName["Gil Barrow"]; gil != nil {
		gil.Coins += price
	}
	h := w.SpawnPet(b.Map, x, y, PetHen, w.amb().Intn(2))
	h.Pet.Owner = p.ID
	h.Pet.PetName = petSpeciesList[PetHen].Names[w.amb().Intn(len(petSpeciesList[PetHen].Names))]
	h.Name = h.Pet.PetName
	w.Sound("cluck", h)
	return "There you are: " + h.Pet.PetName + ", a fine layer. Scatter her some grain each day and she'll keep you in eggs. She'll scratch about your yard."
}
