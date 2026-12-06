package game

import (
	"fmt"
	"math"
	"sort"
)

// Your own land, among others (LIFE §103). A plot you own can be let: a
// villager who wants ground (a farmer, a woodcutter, a household short of
// garden) takes it for a season's rent, keeps a garden on it you can see,
// and pays you each season from their own purse until either of you ends
// it or they can't pay. And land brings quarrels: now and then the
// household nearest your plot disputes where its bounds run, and it goes
// to the elder (or, if that's you, the council) like any quarrel; find
// against you and the plot loses a strip on their side, the stakes moved.
// You can always settle it with them first, for a few coins and a
// handshake.

func tenantRent(pl *Plot) int { return max(2, pl.Rent*4/5) }

// wouldRent: a villager who'd take your plot, and can pay.
func (w *World) wouldRent(pl *Plot) *Actor {
	var c []*Actor
	for _, a := range w.householdHeads() {
		n := a.NPC
		if n.Dead || a.Coins < tenantRent(pl)*2 || n.R(w.Player.ID).Aff < 10 {
			continue
		}
		taken := false
		for _, o := range w.pol().Plots {
			taken = taken || o.Tenant == a.ID
		}
		if taken {
			continue
		}
		switch n.Role {
		case RoleFarmer, RoleWoodcutter, RoleHerbalist, RoleCook, RoleBaker:
			c = append(c, a)
		}
	}
	sort.Slice(c, func(i, j int) bool { return c[i].ID < c[j].ID })
	if len(c) == 0 {
		return nil
	}
	return c[int(hash01(fmt.Sprintf("tenant:%s:%d", pl.Name, w.dayIndex()))*float64(len(c)))%len(c)]
}

// LetPlot: a tenant for your plot.
func (w *World) LetPlot(pl *Plot) string {
	p := w.Player
	if pl.Owner != p.ID || pl.Leased {
		return "It isn't yours to let."
	}
	if pl.Tenant != 0 {
		return "It's let already."
	}
	t := w.wouldRent(pl)
	if t == nil {
		return "Nobody in the valley wants it just now, or can pay for it. Ask again another day."
	}
	rent := tenantRent(pl)
	t.Coins -= rent
	p.Coins += rent
	pl.Tenant, pl.TRent, pl.TDue = t.ID, rent, w.dayIndex()+DaysPerSeason
	w.tenantGarden(pl, true)
	t.NPC.R(p.ID).Aff = math.Min(100, t.NPC.R(p.ID).Aff+3)
	w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s let %s to %s.", p.Name, pl.Name, t.Name), p.ID, t.ID)
	return fmt.Sprintf("%s takes %s for %d a season, and pays the first season now. They'll keep a garden on it.", t.Name, pl.Name, rent)
}

// EndTenancy: the tenant goes.
func (w *World) EndTenancy(pl *Plot) string {
	if pl.Tenant == 0 {
		return "Nobody rents it."
	}
	name := w.nameOf(pl.Tenant)
	pl.Tenant, pl.TRent, pl.TDue = 0, 0, 0
	w.tenantGarden(pl, false)
	return fmt.Sprintf("You end %s's tenancy; the garden comes up and the plot's yours alone again.", name)
}

// tenantGarden: the tenant's beds on the plot, while it's let.
func (w *World) tenantGarden(pl *Plot, on bool) {
	m := w.Over
	for _, o := range append([]*Object(nil), m.Objects...) {
		if o.Name == "A tenant's garden" && o.TX >= pl.X && o.TX < pl.X+pl.W && o.TY >= pl.Y && o.TY < pl.Y+pl.H {
			w.RemoveObject(o)
		}
	}
	if !on {
		return
	}
	for _, c := range [][2]int{{pl.X + 2, pl.Y + 2}, {pl.X + 4, pl.Y + 2}} {
		if c[0] < pl.X+pl.W-1 && w.objAtTile(m, c[0], c[1]) == nil && m.Walkable(c[0], c[1]) {
			o := w.put(m, OProp, c[0], c[1], 0, 0, single(PaintCrop(2, 3), 16, 30))
			o.Name = "A tenant's garden"
			o.Flat = true
		}
	}
}

// landDay: rent from tenants, and now and then a boundary quarrel.
func (w *World) landDay() {
	p := w.Player
	vp := w.pol()
	if p == nil || p.P == nil || vp == nil {
		return
	}
	today := w.dayIndex()
	for _, pl := range vp.Plots {
		if pl.Owner != p.ID {
			continue
		}
		if pl.Tenant != 0 && today >= pl.TDue {
			t := w.actorByID(pl.Tenant)
			switch {
			case t == nil || t.NPC == nil || t.NPC.Dead:
				w.EndTenancy(pl)
			case t.Coins >= pl.TRent:
				t.Coins -= pl.TRent
				p.Coins += pl.TRent
				pl.TDue = today + DaysPerSeason
				w.Toast(fmt.Sprintf("%s pays the season's rent on %s: %d coins.", firstName(t.Name), pl.Name, pl.TRent), 0xd0d0a0)
			default:
				name := t.Name
				w.EndTenancy(pl)
				w.Toast(fmt.Sprintf("%s can't pay the rent on %s and gives it up.", name, pl.Name), 0xffc080)
			}
		}
		if pl.Leased || hash01(fmt.Sprintf("bounds:%s:%d", pl.Name, today)) > 0.012 {
			continue
		}
		w.boundaryQuarrel(pl)
	}
}

// neighbourOf: the household nearest a plot.
func (w *World) neighbourOf(pl *Plot) *Actor {
	cx, cy := tileCenter(pl.X+pl.W/2, pl.Y+pl.H/2)
	var best *Actor
	bd := 14.0 * TS
	for _, a := range w.householdHeads() {
		if a.NPC.Home == nil || a.NPC.Home.Map != w.Over || a.ID == w.Player.ID {
			continue
		}
		hx, hy := a.NPC.Home.Center()
		if d := dist(hx, hy, cx, cy); d < bd {
			best, bd = a, d
		}
	}
	return best
}

// boundaryQuarrel: the neighbour disputes where your bounds run.
func (w *World) boundaryQuarrel(pl *Plot) *Dispute {
	vp := w.pol()
	for _, d := range vp.Disputes {
		if !d.Settled && d.Plot == pl.Name {
			return nil
		}
	}
	nb := w.neighbourOf(pl)
	if nb == nil || pl.W <= 4 {
		return nil
	}
	vp.NextID++
	d := &Dispute{ID: vp.NextID, A: nb.ID, B: w.Player.ID, What: "where the bounds of " + pl.Name + " run", Day: w.dayIndex(), Deadline: w.dayIndex() + 7, Plot: pl.Name}
	vp.Disputes = append(vp.Disputes, d)
	nb.NPC.R(w.Player.ID).Aff -= 3
	w.Toast(fmt.Sprintf("%s says your stakes on %s are a yard into their ground, and has taken it to the elder. Settle it with them, or it'll be judged in a week.", nb.Name, pl.Name), 0xffc080)
	return d
}

// boundaryRuling: found for the neighbour, a strip of the plot is theirs.
func (w *World) boundaryRuling(d *Dispute, forID int) {
	if forID != d.A {
		return
	}
	for _, pl := range w.pol().Plots {
		if pl.Name == d.Plot && pl.W > 4 {
			w.removeStakes(pl)
			pl.W--
			if pl.Owner != 0 {
				w.placeStakes(pl)
			}
			if pl.Owner == w.Player.ID {
				w.Toast(fmt.Sprintf("The ruling went against you: %s loses a strip to %s, and the stakes are moved.", pl.Name, w.nameOf(d.A)), 0xff9070)
			}
		}
	}
}

// boundaryWith: an open quarrel between you and this neighbour.
func (w *World) boundaryWith(a *Actor) *Dispute {
	for _, d := range w.pol().Disputes {
		if !d.Settled && d.Plot != "" && d.A == a.ID {
			return d
		}
	}
	return nil
}

// SettleBoundary: a few coins and a handshake, before it's judged.
func (w *World) SettleBoundary(a *Actor) string {
	d := w.boundaryWith(a)
	p := w.Player
	if d == nil {
		return "There's nothing between you."
	}
	if p.Coins < 5 {
		return "\"Five coins and we'll say no more about it.\" You haven't five."
	}
	p.Coins -= 5
	a.Coins += 5
	d.Settled, d.For, d.By = true, p.ID, p.ID
	a.NPC.R(p.ID).Aff = math.Min(100, a.NPC.R(p.ID).Aff+4)
	w.PostNotice(fmt.Sprintf("Day %d: %s and %s settled between themselves where the bounds of %s run.", w.Day(), a.Name, p.Name, d.Plot))
	return "\"Five coins and the stakes stay where they are. Done.\" You shake on it."
}
