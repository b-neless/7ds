package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The effects behind the Seven Threads' moves (threads.go): each one a
// real thing done to the world.

// lastProj: the projectile just loosed.
func (w *World) lastProj() *Projectile {
	if len(w.Projs) == 0 {
		return nil
	}
	return w.Projs[len(w.Projs)-1]
}

// steerProj: a seeking bolt turns toward its owner's mark (or whoever is
// nearest ahead).
func (w *World) steerProj(pr *Projectile, dt float64) {
	t := pr.Owner.markTarget
	if t == nil || t.Removed || t.KO || t.Map != pr.Map {
		t = nil
		bd := 8.0 * TS
		for _, a := range w.Actors {
			if a == pr.Owner || a.Map != pr.Map || a.Removed || a.KO || pr.hit[a] || allyOf(pr.Owner, a) && a.Mon == nil {
				continue
			}
			if d := dist(a.X, a.Y, pr.X, pr.Y); d < bd {
				t, bd = a, d
			}
		}
	}
	if t == nil {
		return
	}
	sp := math.Hypot(pr.VX, pr.VY)
	dx, dy := t.X-pr.X, t.Y-12-pr.Y
	l := math.Hypot(dx, dy) + 0.01
	k := math.Min(1, dt*5)
	pr.VX += (dx/l*sp - pr.VX) * k
	pr.VY += (dy/l*sp - pr.VY) * k
}

func soundFor(pw *PowerDef) string {
	switch pw.Aff[0] {
	case AffEmber:
		return "fire"
	case AffFrost:
		return "ice"
	case AffGale:
		return "whoosh"
	case AffStone:
		return "rumble"
	case AffSpark:
		return "zap"
	case AffRadiance:
		return "light"
	}
	return "zap"
}

// breakNear: walls and objects with strength in the blast take it.
func (w *World) breakNear(m *Map, x, y, r float64) {
	for _, o := range m.Objects {
		if o.Hidden || o.MaxHP <= 0 || dist(o.X, o.Y, x, y) > r+TS {
			continue
		}
		o.HP -= 30
		w.Emit(m, PDebris, o.X, o.Y-8, 2, 6, 0xa08a6a)
		if o.HP <= 0 && o.Kind == ORockWall {
			o.Hidden = true
		}
	}
}

// sunUp: daylight enough to draw on.
func (w *World) sunUp(a *Actor) bool {
	return a.Map != nil && !a.Map.Indoor && !a.Map.Under && w.Daylight() > 0.5
}

// fearAround: those near lose their nerve.
func (w *World) fearAround(a *Actor, r, dur float64) {
	for _, t := range w.targetsIn(a, a.X, a.Y, r) {
		if !w.spares(a, t) {
			w.frighten(a, t, dur)
		}
	}
}

// frighten: someone loses their nerve before the caster.
func (w *World) frighten(a, t *Actor, dur float64) {
	w.addFx(t, "fear", dur, 1, a)
	if t.Mon != nil {
		t.Mon.State, t.Mon.T = MRecover, dur
	}
	if t.Wild != nil {
		t.Wild.from, t.Wild.fleeT = a, dur
	}
}

// holdsNerve: whether someone stands up to a pressing presence (OVERPOWER:
// courage, experience and their own magic resist it; it never commands).
func (w *World) holdsNerve(a, t *Actor, mv *MoveDef) bool {
	if t.NPC == nil {
		return t.P != nil // you decide for yourself
	}
	resist := 0.6*t.NPC.Tr.Brave + 0.3*t.NPC.Magic.Potential
	if t.NPC.Role == RoleWarden {
		resist += 0.2
	}
	return hash01(fmt.Sprintf("nerve:%d:%d:%d", a.ID, t.ID, w.Tick/60)) < resist
}

// moveBy: blinks, dashes and leaps.
func (w *World) magicMove(a *Actor, mv *MoveDef, ax, ay float64) (string, bool) {
	switch mv.Kit {
	case "dash":
		a.Cb.Dodge = 0.25 + 0.1*mv.A
		a.Cb.DX, a.Cb.DY = ax*(1+mv.A*0.4), ay*(1+mv.A*0.4)
		a.Iframe = math.Max(a.Iframe, 0.25)
		a.PlayAnim(AnDodge, HNone, 0.3)
		w.Emit(a.Map, PDust, a.X, a.Y, 2, 8, 0xfff080)
		w.Sound("whoosh", a)
		return "", true
	case "leap":
		a.Cb.Dodge = 0.45
		a.Cb.DX, a.Cb.DY = ax*2.2, ay*2.2
		a.Iframe = math.Max(a.Iframe, 0.4)
		w.addFx(a, "featherstep", 2, 1, a)
		w.Emit(a.Map, PDust, a.X, a.Y, 2, 12, 0xe0f0e8)
		w.Sound("whoosh", a)
		return "", true
	}
	// blink: the furthest clear spot along the way, up to A tiles
	best := -1.0
	for d := mv.A; d >= 1; d -= 0.5 {
		x, y := a.X+ax*d*TS, a.Y+ay*d*TS
		tx, ty := int(x)/TS, int(y)/TS
		if a.Map.In(tx, ty) && a.Map.Walkable(tx, ty) && a.Map.Block[ty*a.Map.W+tx] == 0 && !a.Map.At(tx, ty).IsWater() {
			best = d
			break
		}
	}
	if best < 0 {
		return "There's nowhere clear to go.", false
	}
	w.Emit(a.Map, PMagic, a.X, a.Y-12, 6, 12, 0xd0c0ff)
	w.Teleport(a, a.Map, a.X+ax*best*TS, a.Y+ay*best*TS)
	w.Emit(a.Map, PMagic, a.X, a.Y-12, 6, 12, 0xd0c0ff)
	w.Sound("zap", a)
	return "", true
}

// passage: to a place you know well (a building in your codex, or home),
// with whoever's beside you up to the move's number.
func (w *World) passage(a *Actor, mv *MoveDef) (string, bool) {
	var dest *Building
	if a.passTo != "" {
		for _, b := range w.Buildings {
			if b.Name == a.passTo && b.Map == w.Over {
				dest = b
			}
		}
		a.passTo = ""
	}
	if dest == nil {
		switch {
		case a.P != nil:
			if a == w.Player {
				dest = w.playerHouse()
			}
			if dest == nil {
				dest = w.homeOfParents(a)
			}
		case a.NPC != nil:
			dest = a.NPC.Home
		}
	}
	if dest == nil || dest.Map != w.Over {
		return "You don't know anywhere well enough to go to.", false
	}
	if a.Map == w.Over && dist(a.X, a.Y, float64(dest.X*TS), float64(dest.Y*TS)) < 6*TS {
		return "You're there already.", false
	}
	dx, dy := dest.DoorTile(0)
	x, y := tileCenter(dx, dy+1)
	// who goes too: someone they were asked to take, then those beside them
	// who trust them, up to the move's number, and the horses of either
	var party []*Actor
	if t := a.passWith; t != nil && t.Map == a.Map && dist(t.X, t.Y, a.X, a.Y) < 2.5*TS {
		party = append(party, t)
	}
	for _, t := range w.targetsIn(a, a.X, a.Y, 2*TS) {
		if len(party) >= int(mv.A) {
			break
		}
		if t != a.passWith && t.NPC != nil && t.Kind == KNPC && t.NPC.R(a.ID).Aff > 20 {
			party = append(party, t)
		}
	}
	for _, t := range w.Actors {
		if t.Horse != nil && t.Map == a.Map && dist(t.X, t.Y, a.X, a.Y) < 3*TS {
			for _, o := range append([]*Actor{a}, party...) {
				if o.P != nil && t.Horse.Owner == o.ID {
					party = append(party, t)
					break
				}
			}
		}
	}
	w.Emit(a.Map, PRing, a.X, a.Y, 0, 1, 0xd0c0ff)
	w.Teleport(a, w.Over, x, y)
	for i, t := range party {
		w.Teleport(t, w.Over, x+float64(i%3-1)*TS, y+TS)
		if t.NPC != nil {
			t.NPC.Act = nil
		}
	}
	w.Emit(w.Over, PRing, x, y, 0, 1, 0xd0c0ff)
	w.Sound("zap", a)
	msg := fmt.Sprintf("The world folds, and you're at %s.", dest.Display())
	if n := len(party); n > 0 && a.P != nil {
		msg = fmt.Sprintf("The world folds, and you and %d others are at %s.", n, dest.Display())
	}
	return msg, true
}

// snatch: a loose thing on the ground to your hand.
func (w *World) snatch(a *Actor, mv *MoveDef, ax, ay float64) (string, bool) {
	var best *Object
	bd := mv.B * TS
	for _, o := range a.Map.Objects {
		if o.Hidden || o.Kind != OItem {
			continue
		}
		dx, dy := o.X-a.X, o.Y-a.Y
		d := math.Hypot(dx, dy)
		if d < bd && (dx*ax+dy*ay)/(d+0.01) > 0.3 {
			best, bd = o, d
		}
	}
	if best == nil {
		return "There's nothing loose to snatch.", false
	}
	id := ItemID(best.Var)
	if best.Owner != nil && best.Owner != a && best.Owner.NPC != nil {
		// taking what's someone else's by magic is still taking it
		w.CrimeEvent(a, CrimeTheft, best, best.Owner)
	}
	w.Emit(a.Map, PDust, best.X, best.Y, 2, 8, 0xe0f0e8)
	w.PickUpItem(a, best)
	return fmt.Sprintf("The %s flies to your hand.", lower(Items[id].Name)), true
}

// lightNear: lamps, candles, hearths and campfires close by catch. Says
// what was lit ("" if nothing).
func (w *World) lightNear(a *Actor, x, y float64) string {
	what := ""
	for _, o := range a.Map.Objects {
		if o.Hidden || o.Lit || dist(o.X, o.Y, x, y) > 1.5*TS {
			continue
		}
		if o.Kind == OLamp || o.Kind == OCandle || o.Kind == OHearth || o.Kind == OCampfire || o.Kind == OFireRing {
			o.Lit = true
			if what == "" {
				what = fmt.Sprintf("The %s catches.", lower(objName(o)))
			}
		}
	}
	if b := w.BuildingAt(a.Map, x, y); b != nil && !b.HearthLit && a.Map.Indoor {
		b.HearthLit = true
		if what == "" {
			what = "The hearth catches."
		}
	}
	return what
}

// preserveFood: cold keeps what you carry from turning for a few days, and
// the stores of your house too if it's cast there (spoilage.go). A
// practitioner asked to do it does it for you.
func (w *World) preserveFood(a *Actor) {
	t := a
	if a.castFoe != nil && a.castFoe.P != nil {
		t = a.castFoe
	}
	if t.P == nil {
		return
	}
	t.P.ColdKept = w.dayIndex() + 2
	if h := w.playerHouse(); t == w.Player && h != nil && w.BuildingAt(a.Map, a.X, a.Y) == h {
		t.P.HomeCold = w.dayIndex() + 3
	}
}

// fillFlasks: empty flasks in hand fill with clean water.
func (w *World) fillFlasks(a *Actor, n int) int {
	got := 0
	for got < n && a.Inv.Count(IEmptyFlask) > 0 {
		a.Inv.Take(IEmptyFlask, 1)
		a.Inv.Add(IWater, 1)
		got++
	}
	return got
}

// waterCropsNear: crops close by watered for the day.
func (w *World) waterCropsNear(a *Actor, r float64) int {
	n := 0
	for _, o := range a.Map.Objects {
		if o.Kind == OCrop && !o.Hidden && !o.Lit && dist(o.X, o.Y, a.X, a.Y) < r+TS {
			o.Lit = true
			n++
		}
	}
	return n
}

// growNear: crops close by grow by some days' worth (and are watered).
func (w *World) growNear(a *Actor, days, r float64) int {
	n := 0
	for _, o := range a.Map.Objects {
		if o.Kind != OCrop || o.Hidden || dist(o.X, o.Y, a.X, a.Y) > r+TS {
			continue
		}
		o.Lit, o.Fed = true, true
		if days >= 1 {
			o.Growth = math.Min(3, o.Growth+days)
			if int(o.Growth) != o.Stage {
				o.Stage = int(o.Growth)
				o.Art = cropArt(o.Var, o.Stage)
			}
		}
		n++
	}
	return n
}

// digAt: stone in front of you comes away as stone to carry.
func (w *World) digAt(a *Actor, x, y float64) {
	for _, o := range a.Map.Objects {
		if o.Hidden || dist(o.X, o.Y, x, y) > TS {
			continue
		}
		if o.Kind == ORock || o.Kind == ORockWall {
			o.Hidden = true
			a.Inv.Add(IStone, 2)
			w.Toast("The stone lifts away. (+2 stone)", 0xd0c0a0)
			return
		}
	}
	if t := a.Map.At(int(x)/TS, int(y)/TS); a.P != nil && (t == TGrass || t == TDirt) {
		a.Inv.Add(IStone, 1)
		w.Toast("Earth turns over, and a stone comes up. (+1 stone)", 0xd0c0a0)
	}
}

// callWeather: the sky changes, for a time.
func (w *World) callWeather(a *Actor, mv *MoveDef) (string, bool) {
	if a.Map.Indoor || a.Map.Under {
		return "There's no sky in here.", false
	}
	wt := w.Weather
	switch mv.St {
	case "rain":
		w.SetWeather(WRain)
		wt.Rain = math.Max(wt.Rain, 0.5)
	case "storm":
		w.SetWeather(WStorm)
		wt.Rain, wt.Wind = math.Max(wt.Rain, 0.8), math.Max(wt.Wind, 0.8)
	case "clear":
		if wt.Kind == WStorm || wt.Kind == WRain {
			w.SetWeather(WClear)
			wt.Rain, wt.Snow = 0, 0
		} else {
			w.SetWeather(WStorm)
		}
	case "snow", "blizzard":
		w.SetWeather(WRain)
		wt.ForceSnow = true
		wt.Rain = map[string]float64{"snow": 0.4, "blizzard": 1}[mv.St]
		if mv.St == "blizzard" {
			for _, f := range w.Fires {
				if f.Map == a.Map {
					f.Life = 0
				}
			}
		}
	}
	if !wt.Forced || w.magicSkyT > 0 {
		wt.Forced = true
		w.magicSkyT = 120 // game minutes until the sky goes its own way
	} // (weather set by the realm's keeper stays as they set it)
	if mv.has("extinguish") || mv.has("freeze") {
		w.envAt(a, mv, a.X, a.Y, 6*TS) // small fires out, water about frozen
	}
	w.Emit(a.Map, PMagic, a.X, a.Y-30, 20, 20, 0xc0d0e0)
	return fmt.Sprintf("The sky answers: %s.", map[string]string{"rain": "rain begins", "storm": "a storm breaks", "clear": "the weather turns", "snow": "snow falls", "blizzard": "a blizzard howls in"}[mv.St]), true
}

// magicSkyTick: magical weather fades back to the season's own.
func (w *World) magicSkyTick(dm float64) {
	if w.magicSkyT <= 0 {
		return
	}
	w.magicSkyT -= dm
	if w.magicSkyT <= 0 {
		w.magicSkyT = 0
		w.Weather.Forced, w.Weather.ForceSnow = false, false
		w.Weather.next = 30 // and the season's own weather comes back
	}
}

// lightField: magical light, or dark. Illuminate gives a steady light
// that goes with you; Dim puts out the lamps and candles about a point and
// leaves whoever's in it hard to see; Lightless Domain does that widely,
// and those caught in it can't see to fight.
func (w *World) lightField(a *Actor, mv *MoveDef, x, y float64) string {
	if mv.St == "light" {
		w.addFx(a, "glow", mv.Dur, mv.B, a)
		w.Emit(a.Map, PStar, a.X, a.Y-20, 10, 12, 0xfff0c0)
		return ""
	}
	if mv.St == "darkness" {
		x, y = a.X, a.Y
	}
	r := mv.B * TS
	out := 0
	for _, o := range a.Map.Objects {
		if o.Lit && !o.Hidden && dist(o.X, o.Y, x, y) < r && (o.Kind == OLamp || o.Kind == OCandle) {
			o.Lit = false
			out++
		}
	}
	for _, t := range w.Actors {
		if t.Map != a.Map || t.Removed || t.KO || dist(t.X, t.Y, x, y) > r {
			continue
		}
		w.addFx(t, "fade", mv.Dur, 1, a) // hard to see, in the dark
		if mv.St == "darkness" && t != a {
			w.addFx(t, "blind", math.Min(mv.Dur, 8), 1, a)
		}
	}
	for i := 0; i < 3; i++ {
		w.Emit(a.Map, PMist, x, y, 4, 10, 0x101018)
	}
	if out > 0 {
		return fmt.Sprintf("The light about there dies (%d lamps and candles out).", out)
	}
	return ""
}

// soundMagic: sounds made, or stilled.
func (w *World) soundMagic(a *Actor, mv *MoveDef, x, y float64) {
	switch mv.St {
	case "decoy", "decoy2", "chorus":
		n := map[string]int{"decoy": 1, "decoy2": 2, "chorus": 5}[mv.St]
		for i := 0; i < n; i++ {
			sx, sy := x+float64(i%3-1)*2*TS, y+float64(i/3)*2*TS
			w.Broadcast(&Stimulus{Kind: StShout, Map: a.Map, X: sx, Y: sy, Radius: 8 * TS, Actor: a, Severity: 0.4}) // heard there, not here
			w.Emit(a.Map, PNote, sx, sy, 8, 2, 0xe0e0ff)
		}
	case "hush":
		w.addFx(a, "hush", mv.Dur, 1, a)
	default:
		for _, t := range w.targetsIn(a, a.X, a.Y, mv.B*TS) {
			w.addFx(t, "silence", mv.Dur, 1, a)
		}
		w.addFx(a, "hush", mv.Dur, 1, a)
	}
}

// commandCreatures: small creatures calm, scatter, or follow.
func (w *World) commandCreatures(a *Actor, mv *MoveDef) (string, bool) {
	n := 0
	for _, t := range w.targetsIn(a, a.X, a.Y, mv.B*TS) {
		if t.Wild == nil && t.Pet == nil && t.Bug == nil {
			continue
		}
		if mv.St == "calm" && n == 1 {
			break // Gentle Command: one small creature
		}
		n++
		switch mv.St {
		case "calm", "tame":
			if t.Wild != nil {
				t.Wild.Wary = 0
				t.Wild.fleeT = 0
				t.Wild.from = nil
				t.Wild.tx, t.Wild.ty = a.X, a.Y
			}
			if mv.St == "tame" {
				w.addFx(t, "tamed", 120, float64(a.ID), a)
			}
			w.Emit(t.Map, PHeart, t.X, t.Y-14, 6, 2, 0xff8aa0)
		case "scatter":
			if t.Wild != nil {
				t.Wild.from, t.Wild.fleeT = a, 6
			}
		}
	}
	if n == 0 {
		return "There are no creatures near enough.", false
	}
	return "", true
}

// addSwarm: insects gathered and driven over a point.
func (w *World) addSwarm(a *Actor, x, y float64, mv *MoveDef) {
	for _, t := range w.targetsIn(a, x, y, mv.B*TS) {
		if w.spares(a, t) {
			continue
		}
		w.addFx(t, "poison", mv.Dur, mv.A*0.5, a)
		if t.Wild != nil {
			t.Wild.from, t.Wild.fleeT = a, mv.Dur
		}
	}
	for i := 0; i < 12; i++ {
		w.Emit(a.Map, PFirefly, x+(hash01(fmt.Sprint("sw", w.Tick, i))-0.5)*mv.B*TS, y+(hash01(fmt.Sprint("sw2", w.Tick, i))-0.5)*mv.B*TS, 12, 1, 0x302818)
	}
}

// beginForm / endForm: a shapeshift. While it lasts you're drawn as the
// beast, move and hit as it does (fxSpeed, fxMight), and, as a wolf, have
// no words.
func (w *World) beginForm(a *Actor, form string, dur float64) {
	for k := range a.Fx {
		if strings.HasPrefix(k, "form:") {
			delete(a.Fx, k) // one shape at a time
		}
	}
	w.addFx(a, "form:"+form, dur, 1, a)
	w.Emit(a.Map, PMagic, a.X, a.Y-14, 6, 16, 0xa0c080)
	w.Float(a.Map, a.X, a.Y-40, strings.ToUpper(form[:1])+form[1:]+" form", 0xc0e0a0)
	a.Talking = nil
}

func (w *World) endForm(a *Actor) {
	w.Emit(a.Map, PMagic, a.X, a.Y-14, 6, 10, 0xa0c080)
}

// formOf: the beast someone is just now ("" if their own shape).
func formOf(a *Actor) string {
	for k := range a.Fx {
		if strings.HasPrefix(k, "form:") {
			return k[5:]
		}
	}
	return ""
}

var formSheets = map[string]*WolfSheet{}

// formSheet: the look of a shape taken. A wolf in a coat unlike the
// valley's grey wolves (with the thread's colour in its eyes), so folk can
// tell; a bear, great and dark brown.
func formSheet(form string, eye uint32) *WolfSheet {
	key := fmt.Sprintf("%s:%06x", form, eye)
	if s := formSheets[key]; s != nil {
		return s
	}
	var ws *WolfSheet
	switch form {
	case "bear":
		base := NewWolfSheet(0x5e3c24, 0x3a2414, 0x281810, false)
		ws = &WolfSheet{}
		for d := 0; d < 4; d++ {
			for f := 0; f < 6; f++ {
				ws.frames[d][f] = scaleNearest(base.frames[d][f], 1.45)
			}
		}
	default:
		ws = NewWolfSheet(0xa08a68, 0x6a5840, eye, false)
	}
	formSheets[key] = ws
	return ws
}

// scaleNearest: an image made k times the size, pixel for pixel.
func scaleNearest(src *Img, k float64) *Img {
	W, H := int(float64(src.W)*k+0.5), int(float64(src.H)*k+0.5)
	out := e.NewImage(W, H)
	for y := 0; y < H; y++ {
		sy := min(src.H-1, int(float64(y)/k))
		for x := 0; x < W; x++ {
			out.Set(x, y, src.At(min(src.W-1, int(float64(x)/k)), sy))
		}
	}
	return out
}

// dispelNear: magic on people (but skip) and the land about a point
// undone.
func (w *World) dispelNear(a *Actor, x, y, r float64, skip *Actor) int {
	n := 0
	for _, t := range w.Actors {
		if t == skip || t.Map != a.Map || len(t.Fx) == 0 || dist(t.X, t.Y, x, y) > r {
			continue
		}
		for k := range t.Fx {
			if lawPenaltyKey(k) {
				continue // a Law's judgement isn't undone by ordinary magic
			}
			delete(t.Fx, k)
			n++
		}
		w.endForm(t)
		t.Invisible = 0
	}
	if w.magicSkyT > 0 && r >= 6*TS {
		w.magicSkyT = 0.01
		n++
	}
	return n
}

// enchantHeld: your weapon (or, failing that, armour) imbued.
func (w *World) enchantHeld(a *Actor, mv *MoveDef) (string, bool) {
	if a.P == nil && a.castFoe != nil && a.castFoe.P != nil {
		// an enchanter's service: what the customer holds
		c := a.castFoe
		id := c.P.Weapon
		if id == INone || c.Inv.Count(id) == 0 {
			return "There's nothing in your hand to enchant.", false
		}
		until := 0.0
		if !mv.has("permanent") {
			until = w.absMinute() + math.Max(mv.Dur, 600)
		}
		c.P.Enchant = &Enchant{Item: id, Bonus: mv.A, Until: until}
		w.Emit(c.Map, PStar, c.X, c.Y-16, 6, 14, 0xd0b0ff)
		return fmt.Sprintf("Your %s takes the enchantment.", lower(Items[id].Name)), true
	}
	if a.P == nil {
		return "", false
	}
	if mv.has("materials") && a.Inv.Count(IShard) == 0 {
		return "This enchantment needs a crystal shard to hold it.", false
	}
	id := a.P.Weapon
	if id == INone || a.Inv.Count(id) == 0 {
		id = a.P.Equip[SlotBody]
	}
	if id == INone {
		return "You've nothing in hand or on your back to enchant.", false
	}
	if mv.has("materials") {
		a.Inv.Take(IShard, 1)
	}
	until := 0.0
	if !mv.has("permanent") {
		until = w.absMinute() + mv.Dur
	}
	a.P.Enchant = &Enchant{Item: id, Bonus: mv.A, Until: until}
	w.Emit(a.Map, PStar, a.X, a.Y-16, 6, 14, 0xd0b0ff)
	kind := "for a while"
	if until == 0 {
		kind = "for good"
	}
	return fmt.Sprintf("Your %s takes the enchantment, %s.", lower(Items[id].Name), kind), true
}

// enchantMight: the bonus an enchanted weapon gives (1 = none).
func (w *World) enchantMight(a *Actor) float64 {
	if a == nil || a.P == nil || a.P.Enchant == nil {
		return 1
	}
	en := a.P.Enchant
	if en.Until > 0 && w.absMinute() > en.Until {
		a.P.Enchant = nil
		return 1
	}
	if en.Item != a.P.Weapon {
		return 1
	}
	return 1 + en.Bonus
}

// mindMagic: presence, fear, and memory.
func (w *World) mindMagic(a *Actor, mv *MoveDef, ax, ay float64) (string, bool) {
	switch mv.St {
	case "awe":
		for _, t := range w.targetsIn(a, a.X, a.Y, mv.B*TS) {
			if t.NPC != nil {
				t.NPC.R(a.ID).Respect += 3
			}
		}
		return "", true
	case "fear":
		// Pressure: one person, who may hold their nerve
		t := w.aimTarget(a, ax, ay, mv.B*TS)
		if t == nil {
			return "There's no one there to press on.", false
		}
		if w.holdsNerve(a, t, mv) {
			return fmt.Sprintf("%s feels it, and holds their ground.", firstName(t.Name)), true
		}
		w.frighten(a, t, mv.Dur)
		return "", true
	case "fear2":
		// Sovereign Pressure: everyone near, each by their own courage
		held := 0
		for _, t := range w.targetsIn(a, a.X, a.Y, mv.B*TS) {
			if w.spares(a, t) {
				continue
			}
			if w.holdsNerve(a, t, mv) {
				held++
				continue
			}
			w.frighten(a, t, mv.Dur)
		}
		if held > 0 {
			return fmt.Sprintf("The pressure rolls out from you. %d hold their ground.", held), true
		}
		return "", true
	}
	t := w.aimTarget(a, ax, ay, mv.B*TS)
	if t == nil || t.NPC == nil {
		return "There's no one there to reach.", false
	}
	n := t.NPC
	switch mv.St {
	case "forget1", "forget":
		lim := 1
		if mv.St == "forget" {
			lim = 99
		}
		keep := n.Mem[:0]
		gone := 0
		for _, m := range n.Mem {
			if m.Who == a.ID && gone < lim && (m.Kind == MemTheft || m.Kind == MemAssault || m.Kind == MemInsult || m.Kind == MemThreat) {
				gone++
				if t.P == nil {
					n.Forgot = append(n.Forgot, *m)
				}
				continue
			}
			keep = append(keep, m)
		}
		n.Mem = keep
		if gone == 0 {
			return fmt.Sprintf("%s holds nothing against you to veil.", firstName(t.Name)), true
		}
		return fmt.Sprintf("Something goes out of %s's eyes. They've forgotten.", firstName(t.Name)), true
	case "restore":
		if len(n.Forgot) == 0 {
			return fmt.Sprintf("%s's memory is whole.", firstName(t.Name)), true
		}
		for i := range n.Forgot {
			m := n.Forgot[i]
			n.Mem = append(n.Mem, &m)
		}
		n.Forgot = nil
		return fmt.Sprintf("%s blinks. It all comes back.", firstName(t.Name)), true
	}
	return "", true
}

// assessByPower: Discrimination's readings, and Awakening's sight.
func (w *World) assessByPower(a *Actor, mv *MoveDef, ax, ay float64) (string, bool) {
	t := w.aimTarget(a, ax, ay, mv.B*TS)
	if t == nil {
		return "There's no one there to look at.", false
	}
	name := firstName(t.Name)
	pot, aff, awake := w.potentialOf(t)
	pw := w.powerOf(t)
	switch mv.St {
	case "presence":
		s := "ordinary"
		switch {
		case w.ValorOf(t) > 120:
			s = "formidable"
		case w.ValorOf(t) > 70:
			s = "capable"
		}
		mag := "no magic about them"
		if awake {
			mag = "the hum of working magic"
		} else if pot >= 0.12 {
			mag = "something asleep in them"
		}
		return fmt.Sprintf("%s: %s, with %s.", name, s, mag), true
	case "ability":
		if pw == nil || !awake {
			return fmt.Sprintf("%s has no power at work.", name), true
		}
		return fmt.Sprintf("%s's power is %s (%s), %d of its three moves in reach.", name, pw.Name, AffNames[aff], w.moveStage(t)), true
	case "deep":
		if pw == nil || !awake {
			return fmt.Sprintf("%s: no working magic. Potential %s.", name, potentialWords(pot)), true
		}
		return fmt.Sprintf("%s: %s, thread %s, potential %s, reserve %.0f of %.0f. Limits: %s.", name, pw.Name, AffNames[aff], potentialWords(pot), t.MP, t.MaxMP, pw.Limits), true
	case "potential":
		if pot < 0.12 {
			return fmt.Sprintf("%s: no dormant potential. Nothing to wake.", name), true
		}
		if awake {
			return fmt.Sprintf("%s is already awake: %s.", name, AffNames[aff]), true
		}
		return fmt.Sprintf("%s: %s potential in the %s, asleep. It could be woken.", name, potentialWords(pot), AffNames[aff]), true
	}
	return "", true
}

func potentialWords(p float64) string {
	switch {
	case p >= 0.85:
		return "exceptional"
	case p >= 0.6:
		return "strong"
	case p >= 0.35:
		return "ordinary"
	case p >= 0.12:
		return "slight"
	}
	return "none"
}

// potentialOf: anyone's magical potential, thread and whether it's awake.
func (w *World) potentialOf(t *Actor) (float64, Affinity, bool) {
	switch {
	case t.P != nil:
		pot := map[int]float64{giftStrong: 0.8, giftModest: 0.5, giftFaint: 0.25, giftNone: 0}[t.P.Gift]
		if t.P.Potential > 0 {
			pot = t.P.Potential
		}
		return pot, t.P.Aff, t.P.Gift != giftNone && t.P.awake()
	case t.NPC != nil:
		m := t.NPC.Magic
		aff := Affinity(max(0, m.Affinity))
		return m.Potential, aff, m.Awake
	}
	return 0, 0, false
}

// awakenBy: the Awakening holder's gift: a dormant potential woken.
func (w *World) awakenBy(a *Actor, mv *MoveDef, ax, ay float64) (string, bool) {
	t := w.aimTarget(a, ax, ay, mv.B*TS)
	if t == nil {
		return "There's no one beside you.", false
	}
	pot, aff, awake := w.potentialOf(t)
	if awake {
		return fmt.Sprintf("%s is already awake.", firstName(t.Name)), false
	}
	if t.KO || t.Sleeping {
		return fmt.Sprintf("%s has to be awake and willing for this.", firstName(t.Name)), false
	}
	if t.NPC != nil && t.NPC.R(a.ID).Aff < -10 {
		return fmt.Sprintf("%s won't let you near enough to try.", firstName(t.Name)), false
	}
	if pot < 0.12 {
		return fmt.Sprintf("There's nothing in %s to wake.", firstName(t.Name)), true
	}
	if pot < 0.25 && mv.St != "greater" {
		return fmt.Sprintf("%s's potential is too faint to wake this way. It would take the greater art.", firstName(t.Name)), true
	}
	switch {
	case t.P != nil:
		t.P.WakeLessons = 99
		t.P.MagicKnown = true
		w.magicLog(t, fmt.Sprintf("%s woke your gift with the Awakening.", firstName(a.Name)))
		if t.P.Power == 0 {
			t.P.Power = choosePower(aff, fmt.Sprint("p", t.ID))
		}
		if t == w.Player {
			w.Toast(fmt.Sprintf("Something opens in you. The %s is awake: %s.", AffNames[aff], powerOfID(t.P.Power).Name), AffColor[aff])
		}
	case t.NPC != nil:
		t.NPC.Magic.Awake = true
		t.NPC.Magic.Stage = 1
		if t.NPC.Magic.Power == 0 {
			t.NPC.Magic.Power = choosePower(aff, fmt.Sprint("n", t.ID))
		}
		t.NPC.Remember(w, MemHelped, a.ID, 0.9, "woke the magic in me")
		w.ChronicleKind(HDiscovery, 1, fmt.Sprintf("%s woke the %s in %s.", a.Name, AffNames[aff], t.Name), a.ID, t.ID)
	}
	w.Emit(t.Map, PStar, t.X, t.Y-16, 10, 30, AffColor[aff])
	return fmt.Sprintf("%s's gift wakes.", firstName(t.Name)), true
}

// detectLife: the living things about, felt. Life Pulse counts them;
// Living Trace says what they are and which way the nearest of each lies;
// Great Life Survey does that across the country about, and leaves them
// marked for a while (seen through cover, glowing faintly to you).
func (w *World) detectLife(a *Actor, mv *MoveDef) (string, bool) {
	type kin struct {
		n       int
		nearest *Actor
		d       float64
	}
	seen := map[string]*kin{}
	for _, t := range w.targetsIn(a, a.X, a.Y, mv.B*TS) {
		kind := "people"
		switch {
		case t.Wild != nil:
			kind = beastPlural(wildSpeciesList[t.Wild.Kind].Noun)
		case t.Wolf != nil || t.Kind == KWolf:
			kind = "wolves"
		case t.Mon != nil:
			kind = "something hostile"
		case t.Pet != nil:
			kind = "kept beasts"
		case t.Bug != nil:
			continue
		}
		if t.hasFx("invis") {
			delete(t.Fx, "invis")
			t.Invisible = 0 // a living thing can't hide from this
		}
		k := seen[kind]
		if k == nil {
			k = &kin{d: 1e18}
			seen[kind] = k
		}
		k.n++
		if d := dist(t.X, t.Y, a.X, a.Y); d < k.d {
			k.nearest, k.d = t, d
		}
		if mv.St == "survey" {
			w.addFx(t, "revealed", 60, 1, a)
		}
	}
	if len(seen) == 0 {
		return "Nothing living, close by.", true
	}
	kinds := make([]string, 0, len(seen))
	total := 0
	for k, v := range seen {
		kinds = append(kinds, k)
		total += v.n
	}
	sort.Strings(kinds)
	if mv.St == "life" {
		return fmt.Sprintf("You feel %d living things about you.", total), true
	}
	var parts []string
	for _, k := range kinds {
		v := seen[k]
		parts = append(parts, fmt.Sprintf("%d %s (nearest %s, %d paces)", v.n, k, compassWord(v.nearest.X-a.X, v.nearest.Y-a.Y), int(v.d/TS*1.3)))
	}
	return "You feel: " + strings.Join(parts, "; ") + ".", true
}

// compassWord: which way, as a point of the compass.
func compassWord(dx, dy float64) string {
	ang := math.Atan2(-dy, dx) // up the screen is north
	i := int(math.Floor(ang/(math.Pi/4)+0.5)+8) % 8
	return []string{"east", "north-east", "north", "north-west", "west", "south-west", "south", "south-east"}[i]
}

// truthSense: what Lie Sense tells you of a story you're being told. A
// culprit asked about their own crime lies knowingly (hearsay.go), and
// that's felt; Clear Discernment also tells you when a story someone
// believes has the wrong person in it.
func (w *World) truthSense(ev *Event, teller *Actor) string {
	p := w.Player
	if p == nil || teller == nil || teller.NPC == nil || ev == nil || !p.hasFx("truth") && !p.hasFx("truth2") {
		return ""
	}
	if ev.Crime && ev.Who == teller.ID {
		return " (You feel it like a cold draught: that's a lie.)"
	}
	if h := teller.NPC.hearsay(ev.ID); p.hasFx("truth2") && h != nil && h.Blame != 0 && ev.Who != 0 {
		return " (They believe it, but it isn't so: someone else did it.)"
	}
	if p.hasFx("truth2") {
		return " (It rings true.)"
	}
	return ""
}

// fxNotice: how much of a stimulus's reach is left when magic is on the
// one who caused it, or on the one who'd notice it.
func fxNotice(a *Actor, st *Stimulus) float64 {
	k := 1.0
	if src := st.Actor; src != nil {
		if st.NeedLOS {
			if src.Invisible > 0 && src.hasFx("invis") {
				k *= 0.15 // True Transparency: only very close
			}
			if src.hasFx("fade") {
				k *= 0.5
			}
		} else if src.hasFx("hush") {
			k *= 0.3 // Quiet Steps: little sound to hear
		}
	}
	if st.NeedLOS && a.hasFx("blind") {
		k *= 0.2
	}
	return k
}

// tamedTick: a wild creature soothed by Beast Bond walks at its tamer's
// heel for a while, unafraid, and goes back to its own life after.
func (w *World) tamedTick(a *Actor, dt float64) bool {
	f := a.fx("tamed")
	if f == nil {
		return false
	}
	o := w.actorByID(f.Src)
	if o == nil || o.Removed || o.KO || o.Map != a.Map {
		delete(a.Fx, "tamed")
		return false
	}
	wl := a.Wild
	wl.fleeT, wl.from, wl.Wary = 0, nil, 0
	fx, fy := dirVec(o.Dir)
	tx, ty := o.X-fx*24+12, o.Y-fy*18
	dx, dy := tx-a.X, ty-a.Y
	if d := math.Hypot(dx, dy); d > 10 {
		step := math.Min(d, 100*dt)
		w.moveBy(a, dx/d*step, dy/d*step)
		a.Moving = true
		a.Dir = dirFromVec(dx, dy)
	}
	return true
}

// beastPlural: more than one of a creature.
func beastPlural(n string) string {
	switch {
	case strings.HasSuffix(n, "deer"), strings.HasSuffix(n, "sheep"), strings.HasSuffix(n, "fish"):
		return n
	case strings.HasSuffix(n, "x"), strings.HasSuffix(n, "s"), strings.HasSuffix(n, "ch"), strings.HasSuffix(n, "sh"):
		return n + "es"
	case strings.HasSuffix(n, "y") && !strings.HasSuffix(n, "ey"):
		return n[:len(n)-1] + "ies"
	}
	return n + "s"
}

// storyClaim: how a story someone tells stands, for anything that feels
// lies (Truthsense, Lie Sense): a culprit telling of their own deed lies;
// someone passing on a story that blames the wrong person is mistaken.
// Returns "" (it only marks the claim).
func (w *World) storyClaim(ev *Event, teller *Actor) string {
	if ev == nil || teller == nil || teller.NPC == nil {
		return ""
	}
	if ev.Crime && ev.Who == teller.ID {
		w.claim(teller, VLie)
	} else if h := teller.NPC.hearsay(ev.ID); h != nil && h.Blame != 0 && ev.Who != 0 {
		w.claim(teller, VMistaken)
	}
	return ""
}
