package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Goats. Gil will sell you a nanny goat to keep in your yard beside the
// hens. Feed her once a day (wheat, carrots, cabbage or apples) and she
// has milk for you: milk her once a day while she's being fed. Three jugs
// in a preserving crock make a round of cheese in two days. Goats are
// goats: leave one hungry for a couple of days and she's apt to get out
// and go looking for her own dinner down the lane. Find her, feed her,
// and she'll trot home.

const goatPrice = 60

func init() {
	Items[ICheese] = &ItemDef{Name: "Goat's cheese", Cat: CatFood, Price: 20, Food: 30, Desc: "A small round of soft cheese, made from your goat's milk."}
	finishItems(ICheese)
	artisanRules = append(artisanRules, artisanRule{In: IMilk, N: 3, Out: ICheese, OutN: 1, Days: 2, Words: "cheese"})
}

func paintGoatIcon(m *Img, id ItemID) bool {
	if id != ICheese {
		return false
	}
	m.FillEllipse(1, 5, 14, 9, e.Hex(0xf0e8d0))
	m.FillEllipse(1, 4, 14, 6, e.Hex(0xfaf6ea))
	m.Line(8, 4, 13, 9, e.Hex(0xd8ccb0)) // a slice cut away
	m.Set(4, 7, e.Hex(0xe0d4b8))
	return true
}

// goatMilkable: fed today or yesterday, and not milked yet today.
func (w *World) goatMilkable(p *Pet) bool {
	if p.Sex == 1 || p.Born != 0 && !w.grownStock(p) {
		return false // a billy, or a kid
	}
	return p.Kind == PetGoat && p.FedDay > 0 && w.Day()-p.FedDay <= 1 && p.MilkDay != w.Day() && !p.Loose && !p.ill(w)
}

// MilkGoat: a jug of milk, two in the flush of spring and summer.
func (w *World) MilkGoat(pl, a *Actor) string {
	p := a.Pet
	if !w.goatMilkable(p) {
		return ""
	}
	n := 1
	if w.Season() <= 1 {
		n = 2
	}
	if p.Genes.Fertility > 0.68 {
		n++ // a good milker
	}
	p.MilkDay = w.Day()
	pl.Inv.Add(IMilk, n)
	pl.PlayAnim(AnFarm, HNone, 1.6)
	a.FaceToward(pl.X, pl.Y)
	w.Sound("bleat", a)
	return fmt.Sprintf("You milk %s: %s.", p.PetName, itemCount(IMilk, n))
}

// FeedGoat: her daily feed, from your pack. Finds a loose goat her way home.
func (w *World) FeedGoat(pl, a *Actor) string {
	p := a.Pet
	if p.FedDay == w.Day() && !p.Loose {
		return p.PetName + " has had her feed today."
	}
	f := petFood(pl.Inv, p)
	if f == INone {
		return p.PetName + " butts your empty hand. Goats eat wheat, carrots, cabbage or apples."
	}
	pl.Inv.Take(f, 1)
	p.FedDay = w.Day()
	w.Sound("bleat", a)
	food := strings.ToLower(Items[f].Name)
	if p.Loose {
		p.Loose = false
		p.HomeMap, p.HomeX, p.HomeY = w.Over, p.YardX, p.YardY
		if hb := w.petHome(); hb != nil {
			p.HomeMap = hb.Map
		}
		a.HasGoal = false
		return fmt.Sprintf("%s takes the %s from your hand, then trots off home as if nothing happened.", p.PetName, food)
	}
	return fmt.Sprintf("%s munches the %s. She'll have milk for you.", p.PetName, food)
}

// BuyGoat: Gil sells a nanny goat to anyone with a yard.
func (w *World) BuyGoat(p *Actor) string {
	b := w.petHome()
	if b == nil || b.Kind == BTavern {
		return "A goat needs a yard. Get yourself a house first, or she'll be in your bed."
	}
	n := 0
	for _, a := range w.PlayerPets() {
		if a.Pet.Kind == PetGoat {
			n++
		}
	}
	if n >= 2 {
		return "Two goats is plenty. Three and they'll have the roof off."
	}
	if p.Coins < goatPrice {
		return fmt.Sprintf("%d coins for a good milker. Come back when you have it.", goatPrice)
	}
	ox, oy := b.Outside()
	x, y := tileCenter(ox-2-n, oy+2)
	if !b.Map.Walkable(int(x)/TS, int(y)/TS) {
		x, y = tileCenter(ox+1, oy+2)
	}
	p.Coins -= goatPrice
	if gil := w.ByName["Gil Barrow"]; gil != nil {
		gil.Coins += goatPrice
	}
	sp := &petSpeciesList[PetGoat]
	g := w.SpawnPet(b.Map, x, y, PetGoat, w.amb().Intn(len(sp.Coats)))
	g.Pet.Owner = p.ID
	g.Pet.PetName = sp.Names[w.amb().Intn(len(sp.Names))]
	g.Name = g.Pet.PetName
	g.Pet.YardX, g.Pet.YardY = x, y
	w.Sound("bleat", g)
	return "That's " + g.Pet.PetName + ". Feed her once a day (wheat, carrots, cabbage, apples) and milk her once a day. Mind your gate: she's clever."
}

// goatDay: a hungry goat goes looking for her dinner.
func (w *World) goatDay(a *Actor, since int) {
	p := a.Pet
	pl := w.Player
	if p.Owner == 0 || pl == nil || p.Owner != pl.ID || p.Loose || since < 2 || !w.amb().Chance(0.6) {
		return
	}
	m := a.Map
	if m == nil || m.Indoor {
		return
	}
	// somewhere green a little way off
	for tries := 0; tries < 30; tries++ {
		tx := int(p.YardX)/TS + w.amb().Intn(25) - 12
		ty := int(p.YardY)/TS + w.amb().Intn(19) - 9
		if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || m.At(tx, ty) != TGrass {
			continue
		}
		if abs(tx-int(p.YardX)/TS)+abs(ty-int(p.YardY)/TS) < 7 {
			continue
		}
		p.Loose = true
		p.HomeX, p.HomeY = tileCenter(tx, ty)
		a.HasGoal = false
		w.sendLetter(Mail{From: "Gil Barrow", Subject: "Your goat", Body: fmt.Sprintf("Saw your %s nosing about where she oughtn't, away from your yard. Hungry, I'd say. Take her something and she'll follow you home.", p.PetName), Sign: "Gil"})
		return
	}
}
