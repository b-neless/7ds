package game

import (
	"fmt"
	"math"
)

// Fouling. It's possible to foul a person, an animal or someone's things
// on purpose; it's never shown, never funny, and never without
// consequence. A person fouled is disgusted and furious, backs away,
// demands you answer for it, goes to wash, trusts you far less and
// remembers it, and the Wardens count it an assault. An animal fouled is
// frightened: a horse kicks and bolts, a dog bites, the rest scatter, and
// it trusts you less. Things fouled must be scrubbed clean with a flask of
// water before they're fit again (a fouled well isn't fit to drink from
// for days), food in a fouled store is spoilt, and whoever sees it reacts
// as they would to any filthy act.

// FoulTarget: whatever's in front of you.
func (w *World) FoulTarget(p *Actor) string {
	pd := p.P
	if pd == nil {
		return ""
	}
	if pd.Relief < 30 && pd.Bowel < 30 {
		return "You don't need to."
	}
	if t := w.gestureTarget(p); t != nil {
		return w.foulPerson(p, t)
	}
	if an := w.animalAhead(p); an != nil {
		return w.foulAnimal(p, an)
	}
	if o := w.objectAhead(p); o != nil {
		return w.foulObject(p, o)
	}
	return "There's nothing there."
}

func (w *World) foulPerson(p, t *Actor) string {
	n := t.NPC
	r := n.R(p.ID)
	p.P.relievedAll()
	r.Aff = math.Max(-100, r.Aff-30)
	r.Trust = math.Max(-100, r.Trust-25)
	n.Emo.Anger, n.Emo.Embarrass = 1, 0.6
	n.Remember(w, MemAssault, p.ID, 0.8, "fouled me")
	w.CrimeEvent(p, CrimeAssault, nil, t)
	t.Say(pickAmb(w, "You— you're disgusting! You'll answer for this!", "Get away from me! Wardens!"), 3.5)
	// away to wash
	if well := w.nearestOfKind(t, OWell); well != nil {
		act := newAct(ActFlee, "going to wash", goTo(well.Map, well.X, well.Y+TS), use(AnIdle, HNone, 10, nil))
		n.Act = nil
		w.SetActivity(t, act)
	}
	w.nuisanceSeen(p, rpStreet, nil, "over "+firstName(t.Name), false)
	return "You foul " + firstName(t.Name) + ". It is a vile thing to have done."
}

func (w *World) foulAnimal(p, an *Actor) string {
	name := an.Name
	switch {
	case an.Horse != nil:
		an.Horse.Bond = math.Max(0, an.Horse.Bond-25)
		w.Damage(an, p, 8, p.X-an.X, p.Y-an.Y, 120, false)
		name = an.Name
		w.Toast(an.Name+" kicks out and bolts.", 0xffb0a0)
	case an.Pet != nil:
		an.Pet.Trust = math.Max(0, an.Pet.Trust-30)
		an.Pet.Affection = math.Max(0, an.Pet.Affection-20)
		if an.Pet.Kind == PetDog {
			p.HP = math.Max(1, p.HP-5)
			w.Toast("The dog snaps at you and bites.", 0xffb0a0)
		}
		an.Pet.HurtDay = w.Day() + 1
		if an.Pet.PetName != "" {
			name = an.Pet.PetName
		}
	case an.Wild != nil:
		an.Wild.Wary = math.Min(1, an.Wild.Wary+0.5)
		an.Wild.from, an.Wild.fleeT = p, 8
	}
	p.P.relievedAll()
	// an owner's animal: the owner minds, if they see
	w.nuisanceSeen(p, rpStreet, nil, "over an animal", false)
	return fmt.Sprintf("You foul %s. It shies away from you in fright.", lower(name))
}

func (w *World) foulObject(p *Actor, o *Object) string {
	p.P.relievedAll()
	o.Foul = true
	switch o.Kind {
	case OWell:
		w.fouledWater = append(w.fouledWater, FouledSpot{Map: o.Map.ID, TX: o.TX, TY: o.TY, Day: w.Day()})
	case OPantry, OCrate, OChest, OBarkBox, OBundle, OFeedBin:
		for id, k := range o.Items {
			if Items[id] != nil && Items[id].Cat == CatFood {
				delete(o.Items, id)
				o.Items[ISpoiled] += k // nothing in there's fit to eat now
			}
		}
	}
	var b *Building
	if o.Bld >= 0 && o.Bld < len(w.Buildings) {
		b = w.Buildings[o.Bld]
	}
	charge := o.Owner != p && (b == nil || b.Owner != p)
	if charge {
		w.CrimeEvent(p, CrimeNuisance, o, nil)
	}
	w.nuisanceSeen(p, rpStreet, b, "over the "+lower(o.Label()), false)
	return "You foul the " + lower(o.Label()) + ". It'll want scrubbing clean before anyone can use it."
}

// ScrubClean: a fouled thing, scrubbed with a flask of water.
func (w *World) ScrubClean(a *Actor, o *Object) string {
	if !o.Foul {
		return "It's clean."
	}
	if !a.Inv.Take(IWater, 1) {
		return "It needs scrubbing with water. Bring a full flask."
	}
	a.Inv.Add(IEmptyFlask, 1)
	o.Foul = false
	if o.Kind == OWell {
		keep := w.fouledWater[:0]
		for _, f := range w.fouledWater {
			if !(f.Map == o.Map.ID && f.TX == o.TX && f.TY == o.TY) {
				keep = append(keep, f)
			}
		}
		w.fouledWater = keep
	}
	a.PlayAnim(AnSweep, HNone, 1.5)
	return "You scrub it clean."
}

// scrubbable: a fouled thing that's scrubbed (not a brewing barrel, nor a
// bed, which have their own ways).
func scrubbable(o *Object) bool {
	return o.Foul && o.Kind != OBrewBarrel && o.Kind != OBed
}

// animalAhead: an animal right in front of you.
func (w *World) animalAhead(p *Actor) *Actor {
	fx, fy := dirVec(p.Dir)
	var best *Actor
	bd := 1.8 * TS
	for _, a := range w.Actors {
		if a == p || a.Removed || a.Map != p.Map || a.Horse == nil && a.Pet == nil && a.Wild == nil {
			continue
		}
		d := dist(a.X, a.Y, p.X, p.Y)
		if d < bd && (a.X-p.X)*fx+(a.Y-p.Y)*fy > -4 {
			best, bd = a, d
		}
	}
	return best
}

// objectAhead: a thing right in front of you.
func (w *World) objectAhead(p *Actor) *Object {
	fx, fy := dirVec(p.Dir)
	var best *Object
	bd := 1.4 * TS
	for _, o := range p.Map.Objects {
		if o.Hidden || o.Kind == OForage || o.Kind == OTree || o.Kind == OBush || o.Kind == OCampfire {
			continue
		}
		d := dist(o.X, o.Y, p.X+fx*TS*0.6, p.Y+fy*TS*0.6)
		if d < bd {
			best, bd = o, d
		}
	}
	return best
}

// nearestOfKind: the closest object of a kind on someone's map.
func (w *World) nearestOfKind(a *Actor, k ObjKind) *Object {
	var best *Object
	bd := math.MaxFloat64
	for _, o := range a.Map.Objects {
		if o.Kind == k && !o.Hidden {
			if d := dist(o.X, o.Y, a.X, a.Y); d < bd {
				best, bd = o, d
			}
		}
	}
	return best
}
