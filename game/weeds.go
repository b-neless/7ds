package game

import (
	"math"
)

// Weeds and the hoe (WORLD §140). Whatever you sow comes up with weeds
// beside it, faster in the growing months: left, they choke it and it
// grows slower; past a point they take half its growth. A hoe (a flint
// blade bound across a haft, made by hand) clears a square's weeds in a
// few strokes; pulling them by hand gets most of them and takes it out of
// you. Kept with the crop in saves.

func init() {
	Items[IHoe] = &ItemDef{Name: "Flint hoe", Cat: CatTool, Price: 5, Desc: "A flint blade bound across a haft. Carried, it clears the weeds from your crops in a few strokes."}
	finishItems(IHoe)
	Recipes = append(Recipes, Recipe{IHoe, 1, StHand, map[ItemID]int{IFlint: 1, IStraightBranch: 1, ICord: 1}, 3})
	handTools[IHoe] = []ItemID{IScraper, IDagger, IOldKnife}
	handCat[IHoe] = "Primitive tools"
}

// weedRate: how fast the weeds come up, by the season.
func (w *World) weedRate() float64 {
	return []float64{0.25, 0.3, 0.15, 0}[w.Season()]
}

// weedChoke: what the weeds leave of a crop's growth (a few seedlings of
// them do no harm; a square overrun loses half).
func weedChoke(weeds float64) float64 {
	return 1 - 0.5*math.Min(1, math.Max(0, weeds-0.5)/0.5)
}

// weedsDay: each morning, the weeds come up round what you've sown.
func (w *World) weedsDay(o *Object) {
	if !o.Planted || o.Stage >= 3 {
		return
	}
	o.Weeds = math.Min(1.5, o.Weeds+w.weedRate())
}

// Weed: clearing a square of your crop.
func (w *World) Weed(p *Actor, o *Object) string {
	if o.Owner != p || o.Weeds < 0.1 {
		return "Nothing to weed."
	}
	p.SetAnim(AnFarm, HNone)
	if p.Inv.Count(IHoe) > 0 {
		o.Weeds = 0
		w.hobby("garden", 0.2)
		return "A few strokes of the hoe and the weeds are out, roots and all."
	}
	o.Weeds = math.Max(0, o.Weeds-0.7)
	p.St = math.Max(0, p.St-15)
	if p.P != nil {
		p.P.Needs.Hygiene = math.Max(0, p.P.Needs.Hygiene-5)
	}
	return "You pull the weeds by hand, on your knees in the dirt. Most of them. (A hoe would make short work of it.)"
}

// weedWord: for the crop's label.
func weedWord(o *Object) string {
	switch {
	case o.Weeds >= 1:
		return "choked with weeds"
	case o.Weeds >= 0.4:
		return "weedy"
	}
	return ""
}
