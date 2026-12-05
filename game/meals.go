package game

import (
	"fmt"
	"math"
)

// A good meal stays with you. Proper cooked food (not a loaf or an apple
// eaten on the hoof) leaves you well fed for half a day, and what you ate
// matters: a stew or a roast is hearty (you get your wind back faster); a
// hot broth or soup warms you through on a cold day; a pie, a tart or a
// cake sweetens your temper (people warm to you); and a fish supper keeps
// your mind on the water (fish bite sooner). Only one at a time: the
// latest meal is the one you feel.

type mealKind int

const (
	mealNone mealKind = iota
	mealHearty
	mealWarming
	mealSweet
	mealFishy
)

var mealNames = map[mealKind]string{mealHearty: "hearty", mealWarming: "warmed through", mealSweet: "sweet-tempered", mealFishy: "fish-minded"}
var mealHelps = map[mealKind]string{mealHearty: "stamina comes back faster", mealWarming: "the cold bites less", mealSweet: "people warm to you", mealFishy: "fish bite sooner"}

// mealOf: what a dish does for you, if anything.
func mealOf(id ItemID) mealKind {
	switch id {
	case IStew, IRabbitStew, IRoastVenison, IRoastBoar, IHarvestBake, IOmelette:
		return mealHearty
	case IPottage, IBeanBroth, IForagerStew:
		return mealWarming
	case IPie, IPumpkinPie, IStrawberryTart, IHazelCake, IBramblePudding, ISweetPlait:
		return mealSweet
	case IChowder, ISalmonPie, ISmokedEel:
		return mealFishy
	}
	return mealNone
}

// MealBuff is how you're feeling after your last proper meal.
type MealBuff struct {
	Kind  mealKind
	Until float64 // game clock
}

const mealHours = 12

// ateMeal: a proper meal settles in.
func (w *World) ateMeal(a *Actor, id ItemID) string {
	k := mealOf(id)
	if k == mealNone || a.P == nil {
		return ""
	}
	a.P.Meal = &MealBuff{Kind: k, Until: w.Clock + mealHours*60}
	return fmt.Sprintf("Well fed: %s (%s).", mealNames[k], mealHelps[k])
}

// meal: the buff you're under now, if any.
func (w *World) meal(a *Actor) mealKind {
	if a == nil || a.P == nil || a.P.Meal == nil {
		return mealNone
	}
	if w.Clock >= a.P.Meal.Until {
		a.P.Meal = nil
		return mealNone
	}
	return a.P.Meal.Kind
}

// mealStamina: how much faster your wind comes back.
func (w *World) mealStamina(a *Actor) float64 {
	if w.meal(a) == mealHearty {
		return 1.4
	}
	return 1
}

// mealWarmth: cold you don't feel.
func (w *World) mealWarmth(a *Actor) float64 {
	if w.meal(a) == mealWarming {
		return 2.5
	}
	return 0
}

// mealCharm: a sweet temper shows.
func (w *World) mealCharm(a *Actor) float64 {
	if w.meal(a) == mealSweet {
		return 1.1
	}
	return 1
}

// mealBite: how long a fish takes to bite, scaled.
func (w *World) mealBite(a *Actor) float64 {
	if w.meal(a) == mealFishy {
		return 0.7
	}
	return 1
}

// mealLine: for the character sheet and HUD.
func (w *World) mealLine(a *Actor) string {
	k := w.meal(a)
	if k == mealNone {
		return ""
	}
	left := math.Max(0, (a.P.Meal.Until-w.Clock)/60)
	return fmt.Sprintf("Well fed, %s: %s (%.0fh)", mealNames[k], mealHelps[k], math.Ceil(left))
}
