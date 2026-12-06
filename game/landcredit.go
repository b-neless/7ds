package game

import (
	"fmt"
	"math"
)

// Land on credit (LIFE §78). The village will sell one of its plots for a
// quarter down and the rest over four seasons, owed to the village chest.
// It's yours from the day you buy it (build on it, live on it), but the
// debt is kept: pay each season's share when it falls due (from the
// council's business with the elder, or it's taken from your purse if you
// have it); miss one and there's a season's grace with a reminder; miss
// that too and the plot goes back to the village, and what you've paid
// stays in the chest. The council won't sell on credit to someone who's
// let a plot go before.

func creditDown(pl *Plot) int    { return int(math.Ceil(float64(pl.Price) / 4)) }
func creditInstall(pl *Plot) int { return int(math.Ceil(float64(pl.Price-creditDown(pl)) / 4)) }

// BuyPlotOnCredit: a quarter down, the rest over four seasons.
func (w *World) BuyPlotOnCredit(pl *Plot) string {
	p := w.Player
	switch {
	case pl.Owner != 0:
		return "That plot's taken."
	case w.isMinor(p):
		return w.ageCan(p, "property")
	case p.P.Defaulted:
		return "The council won't sell to you on credit: you let a plot go back before."
	}
	down := creditDown(pl)
	if p.Coins < down {
		return fmt.Sprintf("You need %d coins down.", down)
	}
	for _, o := range w.Pol.Plots {
		if o.Owner == p.ID && o.Owes > 0 {
			return "Pay off the plot you owe on first."
		}
	}
	p.Coins -= down
	w.Pol.Chest += down
	pl.Owner, pl.Leased = p.ID, false
	pl.Owes = pl.Price - down
	pl.Install = creditInstall(pl)
	pl.PayDue = w.dayIndex() + DaysPerSeason
	pl.Paid = down
	w.placeStakes(pl)
	w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s bought %s from the village on credit.", p.Name, pl.Name), p.ID)
	return fmt.Sprintf("You buy %s on credit: %d down, and %d owed to the village, %d a season, the first %s. It's yours to build on now; keep up the payments or it goes back.", pl.Name, down, pl.Owes, pl.Install, w.whenDay(pl.PayDue))
}

// PayOnPlot: a payment toward a plot bought on credit.
func (w *World) PayOnPlot(pl *Plot) string {
	p := w.Player
	if pl.Owner != p.ID || pl.Owes <= 0 {
		return "You owe nothing on that."
	}
	pay := min(pl.Install, pl.Owes)
	if p.Coins < pay {
		return fmt.Sprintf("You need %d coins.", pay)
	}
	w.payPlot(pl, pay)
	if pl.Owes == 0 {
		return fmt.Sprintf("Paid in full: %s is yours outright.", pl.Name)
	}
	return fmt.Sprintf("Paid %d. %d still owed; the next payment %s.", pay, pl.Owes, w.whenDay(pl.PayDue))
}

func (w *World) payPlot(pl *Plot, pay int) {
	p := w.Player
	p.Coins -= pay
	w.Pol.Chest += pay
	pl.Owes -= pay
	pl.Paid += pay
	pl.PayDue = max(pl.PayDue, w.dayIndex()) + DaysPerSeason
	if pl.Owes == 0 {
		pl.Install, pl.PayDue = 0, 0
		w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s paid off %s.", p.Name, pl.Name), p.ID)
	}
}

// creditDay: payments falling due: taken from your purse if you have it,
// a season's grace if you haven't, then the plot goes back.
func (w *World) creditDay() {
	p := w.Player
	if p == nil || p.P == nil || w.Pol == nil {
		return
	}
	today := w.dayIndex()
	for _, pl := range w.Pol.Plots {
		if pl.Owner != p.ID || pl.Owes <= 0 || today < pl.PayDue {
			continue
		}
		pay := min(pl.Install, pl.Owes)
		switch {
		case p.Coins >= pay:
			w.payPlot(pl, pay)
			w.Toast(fmt.Sprintf("A season's payment on %s: %d coins to the village. %d still owed.", pl.Name, pay, pl.Owes), 0xd0d0a0)
		case today == pl.PayDue:
			w.Toast(fmt.Sprintf("A payment of %d on %s is due and you haven't it. The council gives you a season's grace.", pay, pl.Name), 0xffc080)
		case today >= pl.PayDue+DaysPerSeason:
			pl.Owner, pl.Owes, pl.Install, pl.PayDue = 0, 0, 0, 0
			w.removeStakes(pl)
			p.P.Defaulted = true
			w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s fell behind on %s, and it went back to the village.", p.Name, pl.Name), p.ID)
			w.Toast(fmt.Sprintf("You've missed the payments on %s: it's gone back to the village. What you paid stays in the chest.", pl.Name), 0xff9070)
		}
	}
}

// chestDay: once a week the council spends from the chest on what the
// village's works still need, bought from the store at its price.
func (w *World) chestDay() {
	vp := w.Pol
	if vp == nil || vp.Chest <= 0 || w.WeekDay() != 1 {
		return
	}
	wk := w.currentWork()
	store := w.BuildingByKind(BStore)
	if wk == nil || store == nil {
		return
	}
	d := workDefFor(wk.Key)
	for _, id := range wk.needs() {
		if wk.Have[id] >= d.Needs[id] || store.Stock[id] <= 0 {
			continue
		}
		price := max(1, Items[id].Price)
		if vp.Chest < price {
			continue
		}
		vp.Chest -= price
		store.Stock[id]--
		if k := w.ShopKeeper(store); k != nil {
			k.Coins += price
		}
		wk.Have[id]++
		return // one thing a week
	}
}
