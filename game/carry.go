package game

import (
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Carrying and gripping, in the style of action RPGs where a defeated
// opponent can be picked up. Anyone can:
//   - pick up a light prop (crate, barrel, sack, hay, stool, potted plant),
//     carry it in both arms, set it down or throw it;
//   - grip a downed (knocked-out) person: after a short, interruptible
//     hold, choose to carry them over the shoulder, tie them up (needs
//     rope), help them up, or finish them (a grave crime, and switchable
//     off in settings);
//   - carried or tied people struggle when they come to and may break free.
// Carrying slows you down according to strength. Witnesses react: carrying
// an innocent, unconscious person is kidnapping; handing a wanted outlaw to
// the Wardens earns their bounty and puts them in the cells, where they stay.

func carriable(o *Object) bool {
	switch o.Kind {
	case OCrate, OBarrel, OSack, OHay, OStool, OPlant:
		return !o.Hidden
	}
	if o.Placed && !o.Hidden && o.Kind != OBed && o.Kind != OBookshelf && o.Kind != OShelf && o.Kind != OPond && o.Kind != OFishTub {
		return true // your own furniture: rearrange it as you like
	}
	return false
}

func (w *World) carrySpeed(a *Actor) float64 {
	if a.hasFx("carry") {
		return 0.95 // Greater Strength: loads feel light
	}
	k := 0.72
	if a.CarryingActor != nil {
		k = 0.62
		if carryingLittle(a) {
			k = 0.9 // a cat or a hen
			if a.CarryingActor.NPC != nil {
				k = 0.8 // a child
			}
		}
	}
	if a.Big {
		k += 0.25
	}
	if a.P != nil {
		k += math.Min(0.15, a.P.Vigor/400)
	}
	return math.Min(1, k)
}

// gripState is the player's grip channel in progress.
type gripState struct {
	target *Actor
	t      float64
}

const gripTime = 1.5

// updateGrip handles the Grip key: props are picked up and set down at once;
// gripping a person needs a short uninterrupted hold.
func (g *Game) updateGrip(dt float64) {
	w := g.W
	a := w.Player
	in := g.In
	if g.grip != nil {
		gs := g.grip
		if a.HurtT > 0 || gs.target.Removed || !gs.target.KO || dist(a.X, a.Y, gs.target.X, gs.target.Y) > 44 || !in.Held(e.AGrip) {
			if gs.t < gripTime {
				w.Toast("Grip broken.", 0xffb080)
			}
			g.grip = nil
			return
		}
		gs.t += dt
		a.SetAnim(AnWork, HNone)
		if gs.t >= gripTime {
			g.grip = nil
			g.UI.open(&GripMenu{T: gs.target})
		}
		return
	}
	g.gripHint = ""
	switch {
	case a.Pillion != nil:
		g.gripHint = "[" + keyOf(e.AGrip) + "] Let " + firstName(a.Pillion.Name) + " down"
	case a.Hauling != nil:
		g.gripHint = "[" + keyOf(e.AGrip) + "] Set down · [J] Throw"
		if a.Hauling.Placed {
			g.gripHint += " · [" + keyOf(e.AUse) + "] Pack up"
		}
	case a.CarryingActor != nil:
		g.gripHint = "[" + keyOf(e.AGrip) + "] Put " + firstName(a.CarryingActor.Name) + " down"
		if carryingLittle(a) {
			g.gripHint = "[" + keyOf(e.AGrip) + "] Set " + littleName(a.CarryingActor) + " down"
		}
	default:
		fx, fy := dirVec(a.Dir)
		px, py := a.X+fx*18, a.Y+fy*14
		for _, t := range w.Actors {
			if t != a && t.Map == a.Map && !t.Removed && t.KO && t.CarriedBy == nil && t.Sheet != nil && dist(px, py, t.X, t.Y) < 40 {
				g.gripHint = "[" + keyOf(e.AGrip) + "] Hold to grip " + firstName(t.Name)
				break
			}
		}
		if g.gripHint == "" {
			if t := w.littleAhead(a); t != nil {
				g.gripHint = "[" + keyOf(e.AGrip) + "] Pick up " + littleName(t)
			}
		}
		if g.gripHint == "" {
			for _, o := range a.Map.Objects {
				if carriable(o) && dist(px, py, o.X, o.Y-6) < 34 {
					g.gripHint = "[" + keyOf(e.AGrip) + "] Pick up " + strings.ToLower(o.Label())
					break
				}
			}
		}
	}
	if !in.Pressed(e.AGrip) {
		return
	}
	in.Consume(e.AGrip)
	switch {
	case a.Pillion != nil:
		w.Toast(w.LetDown(a, false), 0xe0e0e0)
		return
	case a.Hauling != nil:
		w.DropProp(a, false)
		return
	case a.CarryingActor != nil:
		if carryingLittle(a) {
			if a.Riding != nil {
				// not dropped from the saddle: down together
				w.Dismount(a)
			}
			w.SetDownLittle(a)
			return
		}
		w.DropActor(a)
		return
	}
	if t := w.littleAhead(a); t != nil {
		if msg := w.LiftLittle(a, t); msg != "" {
			w.Toast(msg, 0xf0e0c0)
		}
		return
	}
	fx, fy := dirVec(a.Dir)
	px, py := a.X+fx*18, a.Y+fy*14
	// a downed person in reach?
	var best *Actor
	bd := 40.0
	for _, t := range w.Actors {
		if t == a || t.Map != a.Map || t.Removed || !t.KO || t.CarriedBy != nil || t.Sheet == nil {
			continue
		}
		if d := dist(px, py, t.X, t.Y); d < bd {
			best, bd = t, d
		}
	}
	if best != nil {
		g.grip = &gripState{target: best}
		w.Float(a.Map, best.X, best.Y-30, "Gripping...", 0xffe0a0)
		return
	}
	var prop *Object
	bd = 34
	for _, o := range a.Map.Objects {
		if !carriable(o) {
			continue
		}
		if d := dist(px, py, o.X, o.Y-6); d < bd {
			prop, bd = o, d
		}
	}
	if prop != nil {
		w.PickUpProp(a, prop)
		return
	}
	w.Toast("There's nobody and nothing here to take hold of.", 0xd0d0d0)
}

func (w *World) PickUpProp(a *Actor, o *Object) {
	if a.Hauling != nil || a.CarryingActor != nil {
		return
	}
	if o.Bld >= 0 && o.Bld < len(w.Buildings) {
		b := w.Buildings[o.Bld]
		if b.Owner != nil && b.Owner != a && !b.Public {
			w.CrimeEvent(a, CrimeTheft, o, nil)
		}
	}
	for _, s := range o.Spots {
		if s.Res != nil {
			return // someone is using it
		}
	}
	w.HideObject(o)
	a.Hauling = o
	a.Held = HNone
	w.Sound("pickup", a)
}

// DropProp sets a carried prop down (or throws it) in front of the carrier.
func (w *World) DropProp(a *Actor, throw bool) {
	o := a.Hauling
	if o == nil {
		return
	}
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	reach := 1
	if throw {
		reach = 4
	}
	lx, ly := tx, ty
	for i := 1; i <= reach; i++ {
		nx, ny := tx+int(fx)*i, ty+int(fy)*i
		if !a.Map.Walkable(nx, ny) || a.Map.BldAt(nx, ny) != a.Map.BldAt(tx, ty) {
			break
		}
		lx, ly = nx, ny
		if throw {
			cx, cy := tileCenter(nx, ny)
			for _, t := range w.Actors {
				if t != a && t.Map == a.Map && !t.Removed && dist(t.X, t.Y, cx, cy) < 22 {
					w.Damage(a, t, 10, fx, fy, 160, false)
				}
			}
		}
	}
	if lx == tx && ly == ty && !throw {
		w.Toast("No room to set it down.", 0xffb080)
		return
	}
	a.Hauling = nil
	if throw && (o.Kind == OCrate || o.Kind == OBarrel) && w.Rng.Chance(0.5) {
		cx, cy := tileCenter(lx, ly)
		w.Emit(a.Map, PDebris, cx, cy-8, 10, 16, 0x9a6a3a)
		w.Sound("hit", a)
		for id, n := range o.Items {
			a.Inv.Add(id, n)
		}
		w.RemoveObject(o)
		w.Float(a.Map, cx, cy-24, "Smash!", 0xffd080)
		w.CrimeEvent(a, CrimeVandal, o, nil)
		return
	}
	o.TX, o.TY = lx, ly
	o.X = float64(lx*TS) + TS/2
	o.Y = float64((ly + 1) * TS)
	o.Bld = a.Map.BldAt(lx, ly)
	w.ShowObject(o)
	if throw {
		w.Emit(a.Map, PDust, o.X, o.Y, 4, 10, 0xb0a090)
		w.Sound("hit", a)
	}
}

// CarryActor lifts a downed person over the shoulder.
func (w *World) CarryActor(a, t *Actor) {
	if a.Hauling != nil || a.CarryingActor != nil || t.CarriedBy != nil {
		return
	}
	w.StandUp(t)
	a.CarryingActor = t
	t.CarriedBy = a
	if t.NPC != nil {
		t.NPC.Act = nil
	}
	if a == w.Player && t.NPC != nil && t.NPC.Bounty == 0 && t.Mon == nil {
		// carrying off an innocent person
		w.CrimeEventVictim(a, CrimeKidnap, t)
	}
}

// DropActor lays a carried person down in front of the carrier. Dropping a
// wanted outlaw inside the Warden Post hands them over.
func (w *World) DropActor(a *Actor) {
	t := a.CarryingActor
	if t == nil {
		return
	}
	a.CarryingActor = nil
	t.CarriedBy = nil
	fx, fy := dirVec(a.Dir)
	t.X, t.Y = a.X+fx*16, a.Y+fy*12
	if !a.Map.Walkable(int(t.X)/TS, int(t.Y)/TS) {
		t.X, t.Y = a.X, a.Y
	}
	t.Map = a.Map
	if b := w.BuildingAt(a.Map, a.X, a.Y); b != nil && b.Kind == BWarden && t.NPC != nil {
		w.HandIn(a, t)
	}
}

// HandIn gives a carried person to the Wardens.
func (w *World) HandIn(by, t *Actor) {
	n := t.NPC
	if n.Bounty > 0 || n.Faction == "outlaw" {
		reward := max(n.Bounty, 15)
		by.Coins += reward
		w.JailNPC(t, 3*1440, "handed in by "+firstName(by.Name))
		w.Toast("The Wardens take "+firstName(t.Name)+" into custody. Bounty: "+itoa(reward)+" gold.", 0xa0e0ff)
		w.ChronicleKind(HCrime, 2, firstName(by.Name)+" brought "+t.Name+" to justice at the Warden Post.", by.ID, t.ID)
		return
	}
	w.Toast("The Wardens frown: \"What has "+firstName(t.Name)+" done?\"", 0xffc080)
}

// JailNPC puts a person in the cells for a sentence (game minutes). The
// sentence persists across saves; they come out when it ends.
func (w *World) JailNPC(t *Actor, minutes float64, why string) {
	n := t.NPC
	if n == nil {
		return
	}
	post := w.BuildingByKind(BWarden)
	if post == nil {
		return
	}
	n.Jailed = true
	n.JailUntil = w.Clock + minutes
	n.Act = nil
	t.KO = false
	t.Restrained = false
	t.HP = math.Max(t.HP, t.MaxHP*0.5)
	x, y := tileCenter(88, 41)
	w.Teleport(t, post.Map, x, y)
	n.Remember(w, MemArrested, -1, 0.9, "jailed: "+why)
	w.Say("%s jailed (%s)", t.Name, why)
}

func (w *World) updateJailed(a *Actor) bool {
	n := a.NPC
	if n == nil || !n.Jailed {
		return false
	}
	if w.Clock >= n.JailUntil {
		n.Jailed = false
		n.Bounty = 0
		post := w.BuildingByKind(BWarden)
		if post != nil {
			x, y := post.Outside()
			px, py := tileCenter(x, y+1)
			w.Teleport(a, post.Map, px, py)
		}
		a.Say("Free at last.", 3)
		w.Say("%s was released from the cells", a.Name)
		if n.Sentenced {
			n.Sentenced = false
			w.PostNotice("Day " + itoa(w.Day()) + ": " + a.Name + " has served their time and is released.")
		}
		return false
	}
	// pace the cell
	if a.NPC.Act == nil && w.Rng.Chance(0.002) {
		a.Say(pickStr(w, "Let me out!", "...", "I'll be good, I swear.", "How long now?"), 3)
	}
	return true
}

// Restrain ties a downed person's hands. Needs rope.
func (w *World) Restrain(a, t *Actor) string {
	if a.Inv.Count(IRope) == 0 {
		return "You need a coil of rope."
	}
	a.Inv.Take(IRope, 1)
	t.Restrained = true
	if a == w.Player && t.NPC != nil && t.NPC.Bounty == 0 {
		w.CrimeEventVictim(a, CrimeKidnap, t)
	}
	return "You bind " + firstName(t.Name) + "'s hands."
}

// HelpUp revives a downed person (and unties them).
func (w *World) HelpUp(a, t *Actor) string {
	t.KO = false
	t.KOT = 0
	t.Restrained = false
	t.HP = math.Max(t.HP, t.MaxHP*0.35)
	if t.NPC != nil {
		t.NPC.Act = nil
		t.NPC.Remember(w, MemHelped, a.ID, 0.6, "helped me up when I was down")
		t.NPC.R(a.ID).Aff += 12
		t.NPC.R(a.ID).Trust += 8
	}
	t.Say("Thank you...", 3)
	return "You help " + firstName(t.Name) + " to their feet."
}

// Finish kills a downed person. Death is permanent and recorded.
func (w *World) Finish(a, t *Actor) string {
	if t.NPC != nil && t.NPC.Immortal {
		return firstName(t.Name) + " will not die."
	}
	victimInnocent := t.NPC != nil && t.NPC.Bounty == 0 && t.NPC.Faction != "outlaw"
	if a == w.Player && victimInnocent {
		w.CrimeEventVictim(a, CrimeMurder, t)
	}
	w.KillActor(t, "slain by "+a.Name, a)
	return t.Name + " is dead."
}

// KillActor ends a life permanently: the person is removed from the world,
// their death is recorded in history, and those close to them remember it.
func (w *World) KillActor(t *Actor, cause string, by *Actor) {
	if t.CarriedBy != nil {
		t.CarriedBy.CarryingActor = nil
		t.CarriedBy = nil
	}
	if t.Mon != nil {
		w.knockOut(by, t)
		return
	}
	t.HP = 0
	t.KO = false
	t.Removed = true
	w.StandUp(t)
	w.releaseSpots(t)
	n := t.NPC
	if n == nil {
		return
	}
	n.Dead = true
	n.DeathCause = cause
	n.DeathDay = w.dayIndex()
	w.leaveHome(t)        // no longer one of the household (family_care.go)
	w.bereavementHelp(t)  // kin and neighbours help those left with young children (bereavement.go)
	w.keeperGone(t)       // their workplace stands vacant (work_change.go)
	w.holderDied(t)       // the Awakening goes with them (threads_npc.go)
	w.rulerDied(t, cause) // a crown passes (royals.go)
	w.childBereaved(t)    // a child of the family loses them (childgrief.go)
	if by != nil && by != t && (by.P != nil || by.NPC != nil) {
		w.lawEvent("kill", by, t) // by their own hand (threads_laws.go)
	}
	n.Act = nil
	w.leaveRemains(t)
	byID := []int{t.ID}
	if by != nil {
		byID = append(byID, by.ID)
	}
	w.ChronicleKind(HDeath, 3, t.Name+" died: "+cause+".", byID...)
	w.Say("%s died (%s)", t.Name, cause)
	ev := w.NewEvent(EvDeath, by, t, w.placeName(t.X, t.Y), 0.9, by == w.Player)
	for _, o := range w.Actors {
		if o.NPC == nil || o == t || o.NPC.Dead {
			continue
		}
		r := o.NPC.Rel[t.ID]
		close := r != nil && (r.Aff > 30 || r.Family)
		if close || o.NPC.Spouse == t.ID || o.NPC.Parents[0] == t.ID || o.NPC.Parents[1] == t.ID {
			o.NPC.Knows[ev.ID] = true
			o.NPC.Remember(w, MemGrief, t.ID, 1, "lost "+firstName(t.Name))
			o.NPC.Emo.Sad = math.Min(1, o.NPC.Emo.Sad+0.8)
		}
		if o.NPC.Spouse == t.ID {
			o.NPC.Spouse = 0
		}
	}
	for _, b := range w.Buildings {
		if b.Owner == t {
			w.Inherit(t, b)
		}
	}
	w.scheduleFuneral(t)
}

// Inherit passes a dead person's property to their spouse or eldest child.
func (w *World) Inherit(dead *Actor, b *Building) {
	n := dead.NPC
	var heir *Actor
	if n.Spouse != 0 {
		heir = w.actorByID(n.Spouse)
	}
	if heir == nil {
		for _, c := range n.Children {
			if h := w.actorByID(c); h != nil && !h.Removed {
				heir = h
				break
			}
		}
	}
	if heir == nil {
		// a child they took in and raised inherits as their own would
		// (NO PREDETERMINED LIFE §27); their birth family stays theirs too
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Guardian == dead.ID && !a.Removed && !a.NPC.Dead {
				heir = a
				break
			}
		}
		if p := w.Player; heir == nil && p != nil && p.P != nil && p.P.Guardian == dead.ID {
			heir = p
		}
	}
	b.Owner = heir
	if heir != nil {
		heir.Coins += dead.Coins
		w.ChronicleKind(HBusiness, 2, heir.Name+" inherited "+b.Name+" from "+dead.Name+".", heir.ID, dead.ID)
	} else {
		w.ChronicleKind(HBusiness, 2, b.Name+" stands empty after the death of "+dead.Name+".", dead.ID)
	}
}

// followCarriers keeps carried people on their carrier's shoulder and lets
// them struggle free once they wake.
func (w *World) followCarriers(dt float64) {
	for _, a := range w.Actors {
		t := a.CarryingActor
		if t == nil {
			continue
		}
		if a.Removed || a.KO {
			a.CarryingActor = nil
			t.CarriedBy = nil
			continue
		}
		t.X, t.Y, t.Map = a.X, a.Y-1, a.Map
		if !t.KO && !t.Restrained && !t.Cuddled {
			// awake: struggle
			str := 0.25
			if t.Big {
				str = 0.5
			}
			if a.P != nil {
				str -= a.P.Vigor / 300
			}
			if w.Rng.Chance(math.Max(0.02, str) * dt) {
				a.CarryingActor = nil
				t.CarriedBy = nil
				t.X += 18
				t.Say(pickStr(w, "Let go of me!", "Put me down!", "Help! Help!"), 3)
				if a == w.Player {
					w.Toast(firstName(t.Name)+" wriggles free!", 0xffb080)
				}
			}
		}
	}
	for _, t := range w.Actors {
		if t.Restrained && !t.KO && t.CarriedBy == nil && t.NPC != nil {
			// tied up: struggle slowly with the ropes
			if w.Rng.Chance(0.004 * dt) {
				t.Restrained = false
				t.Say("Finally... the knots gave!", 3)
			}
		}
	}
}

// GripMenu offers what to do with a gripped, downed person.
type GripMenu struct {
	T *Actor
	l list
}

func (m *GripMenu) Name() string { return "grip" }
func (m *GripMenu) Update(g *Game) bool {
	w := g.W
	a := w.Player
	fin := "Finish them"
	m.l.items = []string{"Carry over your shoulder", "Tie them up (rope)", "Help them up", fin, "Leave them"}
	m.l.off = []bool{false, a.Inv.Count(IRope) == 0, false, !g.Set.AllowFinish, false}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-100, 168, 220, 15
	c := m.l.update(g)
	msg := ""
	switch c {
	case 0:
		w.CarryActor(a, m.T)
	case 1:
		msg = w.Restrain(a, m.T)
	case 2:
		msg = w.HelpUp(a, m.T)
	case 3:
		msg = w.Finish(a, m.T)
	case 4, -2:
	default:
		return false
	}
	if msg != "" {
		w.Toast(msg, 0xe0e0e0)
	}
	return true
}
func (m *GripMenu) Draw(g *Game, fb *Img) {
	panel(fb, ScreenW/2-112, 140, 236, 108)
	fb.Text(ScreenW/2-100, 150, "You have "+firstName(m.T.Name)+" in your grip.", uiSel, 1)
	m.l.draw(fb, uiInk)
}

// CrimeEventVictim registers a crime against a person.
func (w *World) CrimeEventVictim(a *Actor, k CrimeKind, v *Actor) { w.CrimeEvent(a, k, nil, v) }

// moveObj shifts a one-tile object to another tile.
func (w *World) moveObj(o *Object, tx, ty int) {
	if o.Solid() {
		w.setBlock(o, -1)
	}
	o.TX, o.TY = tx, ty
	o.X = float64(tx*TS) + TS/2
	o.Y = float64((ty + 1) * TS)
	o.Bld = o.Map.BldAt(tx, ty)
	if o.Solid() {
		w.setBlock(o, 1)
	}
}

// shopReachable: every spot in a public building can be walked to from
// its door.
func (w *World) shopReachable(b *Building) bool {
	if len(b.Doors) == 0 {
		return true
	}
	ox, oy := b.Outside()
	for _, o := range b.Map.Objects {
		if o.Bld != b.ID || o.Hidden {
			continue
		}
		for i := range o.Spots {
			x, y := o.SpotPos(i)
			if w.FindPath(nil, b.Map, ox, oy, int(x)/TS, int(y)/TS, nil) == nil {
				return false
			}
		}
	}
	return true
}

// clearShopFloors moves a crate, barrel or sack that walls off part of a
// shop (an older save's layout, or one carried in) to a tile where it
// doesn't.
func (w *World) clearShopFloors() {
	for _, b := range w.Buildings {
		if !b.Public || w.shopReachable(b) {
			continue
		}
		var movable []*Object
		for _, o := range b.Map.Objects {
			if o.Bld == b.ID && carriable(o) && o.TW <= 1 && o.TH <= 1 {
				movable = append(movable, o)
			}
		}
	fix:
		for _, o := range movable {
			ox, oy := o.TX, o.TY
			for y := b.Y + 2; y < b.Y+b.H-1; y++ {
				for x := b.X + 1; x < b.X+b.W-1; x++ {
					if !b.Map.Walkable(x, y) || w.objAtTile(b.Map, x, y) != nil || b.Map.BldAt(x, y) != b.ID {
						continue
					}
					w.moveObj(o, x, y)
					if w.shopReachable(b) {
						break fix
					}
					w.moveObj(o, ox, oy)
				}
			}
		}
	}
}
