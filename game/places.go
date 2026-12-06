package game

import (
	"fmt"
	"math"
	"strings"
)

// Places and seasons, comfort and quarrels. Everyone has a favourite
// place: a fishing spot, a bench in the square, the edge of the woods, the
// riverside sand, the high ground, the tavern or the archive, and they
// go there of their own accord and will tell you about it. Everyone has a
// season they love and one they don't, and it shows in their mood and
// what they say. People keep out of smoke and away from a bad smell, and
// the shy leave a crowded tavern. In the heat the animals find shade as
// people do, and in the cold people go and warm themselves at a fire.
// People who live together have small, ordinary disagreements now and
// then (the window, supper, the mess, money, noise, plans, whose turn it
// is) and make it up.

// ---- favourite places

type favPlace struct {
	Kind, Words string
	X, Y        float64
}

// favouritePlace: where someone likes to go, worked out once from the
// places there are and who they are.
func (w *World) favouritePlace(a *Actor) *favPlace {
	n := a.NPC
	if n == nil || w.Over == nil {
		return nil
	}
	if n.FavKind != "" {
		return &favPlace{Kind: n.FavKind, Words: favWords[n.FavKind], X: n.FavX, Y: n.FavY}
	}
	var cands []favPlace
	m := w.Over
	for _, o := range m.Objects {
		if o.Hidden {
			continue
		}
		switch o.Kind {
		case OFishSpot:
			cands = append(cands, favPlace{"fishing", "", o.X, o.Y + TS})
		case OBench:
			if o.Bld < 0 {
				cands = append(cands, favPlace{"bench", "", o.X, o.Y + TS})
			}
		}
	}
	for _, b := range w.Buildings {
		if b.Map != m {
			continue
		}
		cx, cy := b.Center()
		switch b.Kind {
		case BTavern:
			cands = append(cands, favPlace{"tavern", "", cx, cy})
		case BLibrary:
			cands = append(cands, favPlace{"library", "", cx, cy})
		case BChapel:
			cands = append(cands, favPlace{"chapel", "", cx, cy})
		}
	}
	// a clearing, the sand and the high ground: sample the valley
	for i := 0; i < 400 && len(cands) < 60; i++ {
		tx := 4 + int(hash01(fmt.Sprintf("fx%d.%d", w.Seed, i))*float64(m.W-8))
		ty := 4 + int(hash01(fmt.Sprintf("fy%d.%d", w.Seed, i))*float64(m.H-8))
		if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 {
			continue
		}
		x, y := tileCenter(tx, ty)
		switch t := m.At(tx, ty); {
		case t == TSand && waterNear(m, tx, ty, 2) > 0:
			cands = append(cands, favPlace{"beach", "", x, y})
		case t == TPlateau:
			cands = append(cands, favPlace{"view", "", x, y})
		case t == TGrass && treesNear(w, m, tx, ty, 3) >= 5 && treesNear(w, m, tx, ty, 1) == 0:
			cands = append(cands, favPlace{"clearing", "", x, y})
		}
	}
	if len(cands) == 0 {
		return nil
	}
	// a fisher likes fishing spots, a scholar the archive, the devout the
	// chapel, the merry the tavern, everyone else what suits them
	score := func(c favPlace) float64 {
		s := hash01(fmt.Sprintf("fav%d.%d.%s.%.0f", w.Seed, a.ID, c.Kind, c.X))
		switch c.Kind {
		case "fishing":
			s += boolf(n.Role == RoleFisher) * 2
		case "library":
			s += n.Tr.Curious + boolf(n.Role == RoleScholar)*2
		case "chapel":
			s += n.Tr.Pious
		case "tavern":
			s += n.Tr.Social*0.6 + n.Tr.Cheer*0.4
		case "view", "clearing":
			s += n.Tr.Curious*0.5 + (1-n.Tr.Social)*0.5
		}
		hx, hy := a.X, a.Y
		if n.Home != nil {
			hx, hy = n.Home.Center()
		}
		return s - dist(hx, hy, c.X, c.Y)/(80*TS)
	}
	best := cands[0]
	for _, c := range cands[1:] {
		if score(c) > score(best) {
			best = c
		}
	}
	n.FavKind, n.FavX, n.FavY = best.Kind, best.X, best.Y
	best.Words = favWords[best.Kind]
	return &best
}

var favWords = map[string]string{
	"fishing":  "a bend in the river where the fish rise of an evening",
	"bench":    "a bench where you can watch the world go by",
	"tavern":   "the Kettle, by the fire, of an evening",
	"library":  "the Archive, among the old books",
	"chapel":   "the chapel, when it's quiet",
	"beach":    "the strip of sand by the water",
	"view":     "the high ground, where you can see the whole valley",
	"clearing": "a clearing in the woods where nobody goes",
}

// planFavourite: off to their favourite place for a while.
func (w *World) planFavourite(a *Actor) *Activity {
	f := w.favouritePlace(a)
	if f == nil {
		return nil
	}
	return newAct(ActStroll, "at their favourite spot", goTo(w.Over, f.X, f.Y), useTick(AnIdle, HNone, 30, func(w *World, a *Actor, dm float64) {
		a.NPC.Needs[NFun] = math.Min(100, a.NPC.Needs[NFun]+dm*0.3)
		a.NPC.Needs[NComfort] = math.Min(100, a.NPC.Needs[NComfort]+dm*0.1)
	}, nil))
}

// favouriteTalk: telling you where they like to go.
func (w *World) favouriteTalk(a *Actor) string {
	f := w.favouritePlace(a)
	if f == nil {
		return "Home, mostly."
	}
	return "My favourite place? " + strings.ToUpper(f.Words[:1]) + f.Words[1:] + ". I go when I can."
}

// ---- seasons

var seasonWords = []string{"spring", "summer", "autumn", "winter"}

// seasonLikes: the season someone loves, and the one they don't.
func (w *World) seasonLikes(a *Actor) (int, int) {
	h := hash01(fmt.Sprintf("season%d.%d", w.Seed, a.ID))
	love := int(h*4) % 4
	hate := (love + 1 + int(hash01(fmt.Sprintf("season2%d.%d", w.Seed, a.ID))*3)) % 4
	return love, hate
}

var seasonReasons = map[int][2]string{
	0: {"everything's coming up green and the lambs are out", "the mud never ends and the rain gets in everywhere"},
	1: {"long evenings by the river and the hay's in", "the heat, and the flies"},
	2: {"the apples, the colours on the trees, and a fire again at night", "everything dying back and the dark coming on"},
	3: {"snow on the hills, sledging, and a warm hearth", "the roads are bad and the cold gets in your bones"},
}

// seasonTalk: what they think of the season.
func (w *World) seasonTalk(a *Actor) string {
	love, hate := w.seasonLikes(a)
	now := w.Season()
	switch now {
	case love:
		return "Ah, " + seasonWords[now] + "'s my favourite. " + strings.ToUpper(seasonReasons[now][0][:1]) + seasonReasons[now][0][1:] + "."
	case hate:
		return "I can't wait for " + seasonWords[now] + " to be over. " + strings.ToUpper(seasonReasons[now][1][:1]) + seasonReasons[now][1][1:] + "."
	}
	return fmt.Sprintf("It's %s. I like %s best, myself: %s.", seasonWords[now], seasonWords[love], seasonReasons[love][0])
}

// seasonMood: a little brighter in the season they love, a little lower in
// the one they don't.
func (w *World) seasonMood(a *Actor) float64 {
	love, hate := w.seasonLikes(a)
	switch w.Season() {
	case love:
		return 0.06
	case hate:
		return -0.06
	}
	return 0
}

// ---- keeping comfortable

// ambientAvoid: stepping out of smoke or away from a stink, leaving a
// crush, warming up at a fire.
func (w *World) ambientAvoid(a *Actor) {
	n := a.NPC
	if n == nil || a.Sleeping || a.Seat != nil || n.Conv != nil || w.Clock-n.avoidT < 40 {
		return
	}
	if n.Act != nil && (n.Act.Kind == ActWork || n.Act.Kind == ActCeremony || n.Act.Kind == ActFlee || n.Act.Kind == ActRespond || !n.Act.Interruptible) {
		return // (a promise kept, like guiding someone, isn't dropped for a whiff of smoke)
	}
	say := func(lines ...string) {
		if a.BubbleT <= 0 {
			a.Say(pickAmb(w, lines...), 2)
		}
	}
	away := func(fx, fy float64) {
		dx, dy := a.X-fx, a.Y-fy
		d := math.Max(1, math.Hypot(dx, dy))
		tx, ty := a.X+dx/d*4*TS, a.Y+dy/d*4*TS
		if a.Map.Walkable(int(tx)/TS, int(ty)/TS) {
			n.avoidT = w.Clock
			w.SetActivity(a, newAct(ActWander, "getting out of the way", goTo(a.Map, tx, ty), waitS(5)))
		}
	}
	// smoke
	for _, o := range a.Map.Objects {
		if (o.Kind == OCampfire || o.Kind == OFire) && !o.Hidden && dist(o.X, o.Y, a.X, a.Y) < 1.6*TS {
			say("*cough* The smoke!", "Ugh, it's blowing right at me.")
			away(o.X, o.Y)
			return
		}
		if (o.Kind == OMuck || o.Kind == OCarcass || o.Kind == ORemains) && !o.Hidden && dist(o.X, o.Y, a.X, a.Y) < 1.5*TS && o.Kind != ORemains {
			say("Phew! What a stink.", "*wrinkles nose*")
			away(o.X, o.Y)
			return
		}
	}
	// a crush in the tavern, for the shy
	if b := w.BuildingAt(a.Map, a.X, a.Y); b != nil && b.Kind == BTavern && n.Tr.Social < 0.3 {
		crowd := 0
		for _, o := range w.Actors {
			if o.NPC != nil && !o.Removed && w.BuildingAt(o.Map, o.X, o.Y) == b {
				crowd++
			}
		}
		if crowd >= 10 {
			n.avoidT = w.Clock
			say("Too many people. I'm off home.", "It's a crush in here.")
			if act := w.planGoHome(a, 40); act != nil {
				w.SetActivity(a, act)
			}
		}
	}
}

// coldOutside: cold enough to want a fire.
func (w *World) coldOutside() bool {
	return w.Season() == 3 || w.Season() == 2 && w.IsNight() || w.Weather.Snow > 0.3
}

// planWarmUp: go and warm your hands at a fire or a hearth.
func (w *World) planWarmUp(a *Actor) *Activity {
	var best *Object
	bd := 40.0 * TS
	for _, m := range []*Map{a.Map, w.Over} {
		for _, o := range m.Objects {
			if o.Hidden || !(o.Kind == OCampfire || o.Kind == OHearth) || !w.heatOn(o) {
				continue
			}
			if d := dist(o.X, o.Y, a.X, a.Y); m == a.Map && d < bd {
				best, bd = o, d
			}
		}
	}
	if best == nil {
		return nil
	}
	x, y := best.X, best.Y+1.6*TS
	return newAct(ActRelax, "warming by the fire", goTo(best.Map, x, y), &Step{Kind: SFace, X: best.X, Y: best.Y},
		useTick(AnIdle, HNone, 25, func(w *World, a *Actor, dm float64) {
			a.NPC.Needs[NComfort] = math.Min(100, a.NPC.Needs[NComfort]+dm*0.4)
		}, nil))
}

// shadeForAnimals: in the heat, beasts find shade near where they keep.
func (w *World) shadeForAnimals(a *Actor) bool {
	if !w.hot() || a.Map != w.Over || !w.amb().Chance(0.6) {
		return false
	}
	x, y, _, ok := w.shadeSpot(a, 8*TS)
	if !ok {
		return false
	}
	w.GoTo(a, a.Map, x, y)
	return true
}

// ---- small disagreements

var quarrels = []struct{ A, B string }{
	{"You left the window open again. It's freezing.", "It was stuffy! I can't breathe in here."},
	{"Not stew again.", "Then you cook tomorrow."},
	{"Look at the state of this floor!", "I'll sweep it later. Later!"},
	{"How much did you spend at market?", "Less than you did on ale."},
	{"Must you clatter about so early?", "Some of us have work to go to."},
	{"I thought we were going to Kingsbridge this spring.", "We can't afford it, and you know it."},
	{"Whose turn is it to fetch the water?", "Yours. It's always yours, somehow."},
}

// householdsDay: now and then, a small quarrel at home, and making up.
func (w *World) householdsDay() {
	for _, b := range w.Buildings {
		if len(b.Residents) < 2 {
			continue
		}
		var adults []*Actor
		for _, r := range b.Residents {
			if r.NPC != nil && !isChild(r) && !r.NPC.Dead && !r.Removed {
				adults = append(adults, r)
			}
		}
		if len(adults) < 2 {
			continue
		}
		x, y := adults[0], adults[1]
		// yesterday's quarrel made up
		if x.NPC.QuarrelDay == w.Day() {
			x.NPC.R(y.ID).Aff = math.Min(100, x.NPC.R(y.ID).Aff+2)
			y.NPC.R(x.ID).Aff = math.Min(100, y.NPC.R(x.ID).Aff+2)
		}
		temper := (x.NPC.Tr.Temper + y.NPC.Tr.Temper) / 2
		chance := 0.05 + 0.1*temper
		pick := int(hash01(fmt.Sprintf("q%d.%d.%d", w.Seed, b.ID, w.Day())) * float64(len(quarrels)))
		if b.Dirt > 0.3 {
			chance += 0.1
			pick = 2 // the floor, as ever
		}
		if hash01(fmt.Sprintf("qq%d.%d.%d", w.Seed, b.ID, w.Day())) >= chance {
			continue
		}
		q := quarrels[pick%len(quarrels)]
		x.NPC.R(y.ID).Aff = math.Max(-100, x.NPC.R(y.ID).Aff-2)
		y.NPC.R(x.ID).Aff = math.Max(-100, y.NPC.R(x.ID).Aff-2)
		x.NPC.QuarrelDay = w.Day() + 1
		x.NPC.LastQuarrel = q.A + " / " + q.B
		// heard, if you're there
		if p := w.Player; p != nil && w.BuildingAt(p.Map, p.X, p.Y) == b && !x.Sleeping && !y.Sleeping {
			x.Say(q.A, 3)
			y.Say(q.B, 3)
		}
	}
}

// airQuarrel: today's small quarrel, aired of an evening if you're there
// to hear it.
func (w *World) airQuarrel(a *Actor) {
	n := a.NPC
	if n == nil || n.QuarrelDay != w.Day()+1 || n.quarrelSaid || n.LastQuarrel == "" || a.Sleeping {
		return
	}
	h := w.Hour()
	p := w.Player
	if h < 17 || h > 21.5 || p == nil || n.Home == nil || w.BuildingAt(a.Map, a.X, a.Y) != n.Home || w.BuildingAt(p.Map, p.X, p.Y) != n.Home {
		return
	}
	for _, o := range n.Home.Residents {
		if o == a || o.NPC == nil || o.Sleeping || w.BuildingAt(o.Map, o.X, o.Y) != n.Home {
			continue
		}
		parts := strings.SplitN(n.LastQuarrel, " / ", 2)
		if len(parts) == 2 {
			a.Say(parts[0], 3)
			o.Say(parts[1], 3)
			n.quarrelSaid = true
		}
		return
	}
}
