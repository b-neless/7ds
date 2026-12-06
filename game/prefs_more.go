package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Remembering the rest of what you like (LIFE §155), alongside foods and
// dislikes (prefs.go, sharing.go).
//
// Favourite animals. Tell a friend you love horses, or ducks, or the hens,
// and they remember. Now and then a good friend asks you to come and see
// them this evening, where they really are (Gil's horses, the sheep, the
// ducks on the Wend); and a friend bringing you something may have carved
// you a little one of your own.
//
// Sleeping. Tell a friend how you like to sleep: by the fire or away from
// it, with an extra blanket, up early or lying in. Ask a good friend to
// put you up for the night and they lay a pallet in their house as they
// know you like it, and wake you when you like to be woken; a night as
// you like it rests you better than one that isn't. Say how you sleep
// while you're staying and they'll move things round.

// ---- favourite animals

type animalFav struct {
	Key, One string
	Words    []string
	What     string  // the invitation to see them
	Hour     float64 // when
	Spot     func(w *World) (*Map, float64, float64, bool)
}

var animalFavs = []animalFav{
	{"horses", "horse", []string{"horse", "horses", "pony", "ponies", "foal", "foals", "mare", "mares"}, "a look at Gil's horses", 17.5, horseSpot},
	{"dogs", "dog", []string{"dog", "dogs", "hound", "hounds", "puppy", "puppies"}, "a walk to see the dog", 18, petSpot(PetDog)},
	{"cats", "cat", []string{"cat", "cats", "kitten", "kittens"}, "a look for the cat", 18, petSpot(PetCat)},
	{"sheep", "sheep", []string{"sheep", "lamb", "lambs", "ewe", "ewes"}, "a look at the sheep", 17.5, petSpot(PetSheep)},
	{"goats", "goat", []string{"goat", "goats", "billy", "nanny"}, "a look at the goats", 17.5, petSpot(PetGoat)},
	{"hens", "hen", []string{"hen", "hens", "chicken", "chickens", "chicks"}, "a look at the hens", 17.5, petSpot(PetHen)},
	{"foxes", "fox", []string{"fox", "foxes", "vixen"}, "a dusk watch for the fox", 20, petSpot(PetFox)},
	{"ducks", "duck", []string{"duck", "ducks", "ducklings", "mallard", "mallards"}, "feeding the ducks on the Wend", 18, duckSpot},
	{"owls", "owl", []string{"owl", "owls"}, "", 0, nil},
	{"deer", "deer", []string{"deer", "stag", "stags", "fawn", "fawns"}, "", 0, nil},
	{"hedgehogs", "hedgehog", []string{"hedgehog", "hedgehogs"}, "", 0, nil},
	{"rabbits", "rabbit", []string{"rabbit", "rabbits", "hare", "hares"}, "", 0, nil},
}

func animalByKey(k string) *animalFav {
	for i := range animalFavs {
		if animalFavs[i].Key == k {
			return &animalFavs[i]
		}
	}
	return nil
}

// words: what was said, as plain lower-case words.
func words(s string) map[string]bool {
	out := map[string]bool{}
	for _, f := range strings.Fields(strings.ToLower(s)) {
		out[strings.Trim(f, ".,!?;:'\"")] = true
	}
	return out
}

// animalIn: the animal named, if any.
func animalIn(said string) *animalFav {
	ws := words(said)
	for i := range animalFavs {
		for _, wd := range animalFavs[i].Words {
			if ws[wd] {
				return &animalFavs[i]
			}
		}
	}
	return nil
}

// TellAnimal: telling a friend the animal you love.
func (w *World) TellAnimal(npc *Actor, said string) string {
	af := animalIn(said)
	if af == nil {
		return ""
	}
	npc.NPC.KnowsAnimal = af.Key
	if p := w.Player; p != nil && p.P != nil {
		p.P.FavAnimal = af.Key
	}
	return pickAmb(w, capFirst(af.Key)+"? I'll remember that.", "A soft spot for "+af.Key+", eh? Me too, a bit.", capFirst(af.Key)+". Noted. I'll keep an eye out for them for you.")
}

// petSpot: where an animal of this kind is about, if one is.
func petSpot(k PetKind) func(w *World) (*Map, float64, float64, bool) {
	return func(w *World) (*Map, float64, float64, bool) {
		var best *Actor
		for _, a := range w.Actors {
			if a.Pet != nil && a.Pet.Kind == k && !a.Removed && a.Map == w.Over && (best == nil || a.ID < best.ID) {
				best = a
			}
		}
		if best == nil {
			return nil, 0, 0, false
		}
		return w.Over, best.X + TS, best.Y, true
	}
}

// horseSpot: a horse in the valley, or Gil's yard where his are.
func horseSpot(w *World) (*Map, float64, float64, bool) {
	for _, a := range w.Actors {
		if a.Kind == KHorse && !a.Removed && a.Map == w.Over && (w.Player == nil || w.Player.Riding != a) {
			return w.Over, a.X + TS, a.Y, true
		}
	}
	if w.ByName["Gil Barrow"] != nil {
		x, y := tileCenter(40, 62)
		return w.Over, x, y, true
	}
	return nil, 0, 0, false
}

// duckSpot: the bank nearest the ducks, while they're on the river.
func duckSpot(w *World) (*Map, float64, float64, bool) {
	var duck *Actor
	for _, a := range w.Actors {
		if a.Wild != nil && a.Wild.Kind == WildDuck && !a.Removed && (duck == nil || a.ID < duck.ID) {
			duck = a
		}
	}
	if duck == nil {
		return nil, 0, 0, false
	}
	bd, bx, by := 1e18, 0.0, 0.0
	for _, b := range w.paddleBanks() {
		x, y := tileCenter(b.bx, b.by)
		if d := dist(x, y, duck.X, duck.Y); d < bd {
			bd, bx, by = d, x, y
		}
	}
	if bd > 1e17 {
		return nil, 0, 0, false
	}
	return w.Over, bx, by, true
}

// animalInvite: the invitation to see the animal you love, if they know
// it and the animal's about.
func (w *World) animalInvite(a *Actor) *invitation {
	af := animalByKey(a.NPC.KnowsAnimal)
	if af == nil || af.Spot == nil {
		return nil
	}
	m, x, y, ok := af.Spot(w)
	if !ok {
		return nil
	}
	place := w.placeName(x, y)
	return &invitation{What: af.What, Place: place, Hour: af.Hour,
		Spot:  func(w *World, a *Actor) (*Map, float64, float64, bool) { return m, x, y, true },
		Likes: func(w *World, a *Actor) bool { return true }}
}

// carvingGift: a friend who knows the animal you love may have carved you
// one; true if they have.
func (w *World) carvingGift(a *Actor) bool {
	n := a.NPC
	af := animalByKey(n.KnowsAnimal)
	p := w.Player
	if af == nil || p.P == nil || hash01(fmt.Sprintf("carve%d:%d", a.ID, w.dayIndex())) > 0.4 {
		return false
	}
	p.Inv.Add(ICarving, 1)
	p.P.Keepsakes = append(p.P.Keepsakes, fmt.Sprintf("a little %s, carved for you by %s (%s)", af.One, a.Name, w.DateString()))
	w.Toast(fmt.Sprintf("%s gives you a little wooden %s they've carved. \"I know you love %s.\"", firstName(a.Name), af.One, af.Key), 0xffe0c0)
	return true
}

// LookAtKeepsakes: turning the carvings over, and who made them.
func (w *World) LookAtKeepsakes(p *Actor) string {
	ks := p.P.Keepsakes
	if len(ks) == 0 {
		return "A little wooden carving. You don't remember who made it."
	}
	if len(ks) > 3 {
		ks = ks[len(ks)-3:]
	}
	return "You turn them over in your hands: " + strings.Join(ks, "; ") + "."
}

func init() {
	Items[ICarving] = &ItemDef{Name: "Little carving", Cat: CatMisc, Price: 3, Desc: "A little wooden animal. Friends who know which one you love may carve you one; you can whittle your own with a blade and a stick of wood. Use it to remember who made which, or give it to a child, who'll treasure it."}
	finishItems(ICarving)
	Recipes = append(Recipes, Recipe{ICarving, 1, StHand, map[ItemID]int{IWood: 1}, 3})
	handTools[ICarving] = []ItemID{IScraper, IDagger, IOldKnife}
	handCat[ICarving] = "Recreation"
}

func paintPrefsIcon(m *Img, id ItemID) bool {
	if id != ICarving {
		return false
	}
	wood, dark := e.Hex(0xc89a68), e.Hex(0x8a5a32)
	m.FillEllipse(4, 6, 8, 5, wood) // a body
	m.FillEllipse(10, 3, 4, 4, wood)
	m.Set(12, 4, e.Hex(0x2a1a10))
	for _, x := range []int{5, 10} {
		m.VLine(x, 10, 13, dark)
	}
	m.FillRect(2, 13, 12, 1, dark) // a little base
	return true
}

// ---- how you like to sleep

var sleepWays = []struct {
	Key   string
	Words []string
	Not   string // its opposite, forgotten when this is said
}{
	{"warm", []string{"by the fire", "near the fire", "by the hearth", "near the hearth", "sleep cold", "feel the cold"}, "cool"},
	{"cool", []string{"away from the fire", "sleep hot", "too warm", "window open", "cool room", "sleep cool"}, "warm"},
	{"blanket", []string{"extra blanket", "another blanket", "more blankets", "a blanket", "heavy blanket"}, ""},
	{"early", []string{"up early", "early riser", "wake me early", "up at dawn", "wake me at dawn"}, "late"},
	{"late", []string{"lie in", "sleep late", "sleep in", "late riser", "let me sleep"}, "early"},
}

// TellSleep: telling a friend how you like to sleep. If you're stopping
// with them tonight, they rearrange things there and then.
func (w *World) TellSleep(npc *Actor, said string) string {
	s := " " + strings.ToLower(said) + " "
	n := npc.NPC
	p := w.Player
	var got []string
	for _, sw := range sleepWays {
		for _, wd := range sw.Words {
			if strings.Contains(s, wd) {
				if n.KnowsSleep == nil {
					n.KnowsSleep = map[string]bool{}
				}
				if p.P.SleepWay == nil {
					p.P.SleepWay = map[string]bool{}
				}
				n.KnowsSleep[sw.Key] = true
				p.P.SleepWay[sw.Key] = true
				if sw.Not != "" {
					delete(n.KnowsSleep, sw.Not)
					delete(p.P.SleepWay, sw.Not)
				}
				got = append(got, sw.Key)
				break
			}
		}
	}
	if len(got) == 0 {
		return ""
	}
	if g := p.P.Guest; g != nil && g.Host == npc.ID {
		w.makeUpBed(npc, g)
		return "I'll remember. Here, let me move your things: " + w.bedWords(npc, g) + "."
	}
	return pickAmb(w, "I'll remember that, if you ever stop with us.", "Noted. Should you ever need a bed, I'll know.", "Good to know. I'll remember.")
}

// GuestStay: a night at a friend's.
type GuestStay struct {
	Host    int
	Day     int // the evening it began
	Map     string
	X, Y    float64
	Warm    bool // by the fire
	Cool    bool // away from it
	Blanket bool
	Early   bool
	Late    bool
}

const guestBedVar = -8

// guestBed: the pallet laid for you, if there is one.
func (w *World) guestBed() *Object {
	g := w.Player.P.Guest
	if g == nil {
		return nil
	}
	m := w.Maps[g.Map]
	if m == nil {
		return nil
	}
	for _, o := range m.Objects {
		if o.Kind == OBedroll && o.Var == guestBedVar {
			return o
		}
	}
	return nil
}

// makeUpBed: where the pallet goes, by what they know of you.
func (w *World) makeUpBed(host *Actor, g *GuestStay) {
	n := host.NPC
	h := n.Home
	g.Warm, g.Cool = n.KnowsSleep["warm"], n.KnowsSleep["cool"]
	g.Blanket, g.Early, g.Late = n.KnowsSleep["blanket"], n.KnowsSleep["early"], n.KnowsSleep["late"]
	// the floor tiles of the house, nearest the hearth first
	var hearth *Object
	for _, o := range h.Map.Objects {
		if o.Bld == h.ID && (o.Kind == OHearth || o.Kind == OStove) && !o.Hidden {
			hearth = o
			break
		}
	}
	cx, cy := h.Center()
	if hearth != nil {
		cx, cy = hearth.X, hearth.Y+TS
	}
	type spot struct {
		x, y, d float64
	}
	var spots []spot
	for ty := h.Y + 1; ty < h.Y+h.H-1; ty++ {
		for tx := h.X + 1; tx < h.X+h.W-1; tx++ {
			if !h.Map.Walkable(tx, ty) || w.objAtTile(h.Map, tx, ty) != nil {
				continue
			}
			x, y := tileCenter(tx, ty)
			spots = append(spots, spot{x, y, dist(x, y, cx, cy)})
		}
	}
	if len(spots) == 0 {
		g.X, g.Y = h.Center()
	} else {
		sort.SliceStable(spots, func(i, j int) bool { return spots[i].d < spots[j].d })
		s := spots[len(spots)/2] // somewhere in the middle of the room
		switch {
		case g.Warm:
			s = spots[0]
		case g.Cool:
			s = spots[len(spots)-1]
		}
		g.X, g.Y = s.x, s.y
	}
	g.Map = h.Map.ID
	if o := w.guestBed(); o != nil {
		w.RemoveObject(o)
	}
	w.layGuestBed(h.Map, g)
}

// layGuestBed: the pallet itself.
func (w *World) layGuestBed(m *Map, g *GuestStay) *Object {
	o := &Object{Kind: OBedroll, Map: m, X: g.X, Y: g.Y + 8, TX: int(g.X) / TS, TY: int(g.Y) / TS, Bld: -1, Var: guestBedVar}
	o.Art = single(PaintBedroll(), 14, 9)
	o.Flat = true
	o.Name = "Your bed for the night"
	o.addSpot(0, -8, DirDown, SpSleep)
	return w.AddObject(o)
}

// bedWords: the arrangement, in words.
func (w *World) bedWords(host *Actor, g *GuestStay) string {
	var bits []string
	switch {
	case g.Warm:
		bits = append(bits, "a pallet by the fire, as you like it")
	case g.Cool:
		bits = append(bits, "a pallet away from the fire, where it's cool")
	default:
		bits = append(bits, "a pallet on the floor")
	}
	if g.Blanket {
		bits = append(bits, "an extra blanket")
	}
	switch {
	case g.Early:
		bits = append(bits, "and I'll wake you at first light")
	case g.Late:
		bits = append(bits, "and I'll let you lie in")
	}
	return strings.Join(bits, ", ")
}

// canPutUp: whether they'd have you to stay, or why not.
func (w *World) canPutUp(host *Actor) string {
	n := host.NPC
	p := w.Player
	r := n.R(p.ID)
	switch {
	case n.Home == nil:
		return "\"I've no house to put you up in, I'm afraid.\""
	case p.P.Guest != nil && p.P.Guest.Host != host.ID:
		return "\"Aren't you stopping somewhere already tonight?\""
	case p.P.Guest != nil:
		return "\"You're stopping with us already! Your bed's made.\""
	case r.Aff < 40 && !r.Family && n.Spouse != p.ID:
		return "\"Stay the night? I don't know you well enough for that.\""
	case w.Hour() < 17 && w.Hour() > 4:
		return "\"Ask me this evening, and we'll see.\""
	}
	return ""
}

// StayTheNight: a good friend puts you up.
func (w *World) StayTheNight(host *Actor) string {
	if why := w.canPutUp(host); why != "" {
		return why
	}
	p := w.Player
	day := w.dayIndex()
	if w.Hour() <= 4 {
		day-- // the small hours belong to the night before
	}
	g := &GuestStay{Host: host.ID, Day: day}
	p.P.Guest = g
	w.makeUpBed(host, g)
	host.NPC.R(p.ID).Fam = math.Min(100, host.NPC.R(p.ID).Fam+3)
	known := len(host.NPC.KnowsSleep) > 0
	s := "Of course. There's " + w.bedWords(host, g) + "."
	if !known {
		s += " If you've a way you like to sleep, say so, and I'll remember."
	}
	return "\"" + s + "\" (" + firstName(host.Name) + "'s house)"
}

// guestWake: when your host wakes you.
func (g *GuestStay) wakeHour() float64 {
	switch {
	case g.Early:
		return 5.5
	case g.Late:
		return 8.5
	}
	return 6.5
}

// wakeAsGuest: how the night went, by how they'd laid things for you
// against how you've said you like to sleep; breakfast with them; the
// pallet goes away.
func (w *World) wakeAsGuest(p *Actor, o *Object) string {
	pd := p.P
	g := pd.Guest
	host := w.actorByID(g.Host)
	way := pd.SleepWay
	rest := 90.0
	var note string
	cold := w.Season() == 3 || w.Season() == 2
	switch {
	case way["warm"] && g.Warm, way["cool"] && g.Cool:
		rest, note = 100, "You slept like a log, just as you like it."
	case way["warm"] && !g.Warm && cold && !g.Blanket:
		rest, note = 78, "A chilly night, a long way from the fire."
	case way["cool"] && g.Warm:
		rest, note = 78, "Too hot by the fire: you tossed and turned."
	default:
		note = "A fair night on a pallet on a friend's floor."
	}
	if way["blanket"] && g.Blanket {
		rest = math.Min(100, rest+5)
	}
	if way["early"] && g.Late || way["late"] && g.Early {
		rest -= 6
		note += " And woken at the wrong hour."
	}
	pd.Needs.Energy = math.Min(pd.Needs.Energy, rest)
	if host != nil && host.NPC != nil && !host.NPC.Dead {
		r := host.NPC.R(p.ID)
		r.Fam = math.Min(100, r.Fam+5)
		r.Aff = math.Min(100, r.Aff+2)
		// breakfast at their table, out of their own larder
		for _, id := range sortedIDs(host.Inv.Items) {
			if it := Items[id]; it != nil && it.Cat == CatFood && it.Food > 0 && host.Inv.Count(id) > 0 && !host.NPC.hatedFood(id) {
				host.Inv.Take(id, 1)
				pd.Needs.Hunger = math.Min(100, pd.Needs.Hunger+float64(it.Food))
				note += fmt.Sprintf(" %s gives you %s for breakfast.", firstName(host.Name), aOrAn(lower(it.Name)))
				break
			}
		}
	}
	w.endStay()
	return note
}

// endStay: the pallet's taken up.
func (w *World) endStay() {
	if o := w.guestBed(); o != nil {
		if w.Player.Seat == o {
			w.StandUp(w.Player)
		}
		w.RemoveObject(o)
	}
	w.Player.P.Guest = nil
}

// guestDay: a stay that's over (you never slept) is cleared away by noon
// the next day.
func (w *World) guestDay() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Guest == nil {
		return
	}
	if w.dayIndex() > p.P.Guest.Day+1 || w.dayIndex() == p.P.Guest.Day+1 && w.Hour() >= 12 {
		w.endStay()
	}
}

// restoreGuestBed: after a load, the pallet's still there.
func (w *World) restoreGuestBed() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Guest == nil || w.guestBed() != nil {
		return
	}
	if m := w.Maps[p.P.Guest.Map]; m != nil {
		w.layGuestBed(m, p.P.Guest)
	}
}
