package game

import (
	"math"

	e "github.com/b-neless/7ds/engine"
)

// The Old King of the Wend. Every fisher in the valley has a story about
// the great pike in the deep pools: seen at dawn in autumn, never landed.
// Fish from a boat over deep water at first light in autumn and, once in a
// long while, it bites. There's only the one. Land it and the valley talks
// of nothing else; give it to Marta and it goes up over the bar at the
// Kettle, where everyone can see it, for good.

func init() {
	d := &ItemDef{Name: "The Old King", Cat: CatMisc, Price: 300, Desc: "The great pike of the Wend, longer than your arm. There's only ever been the one."}
	Items[ILegendPike] = d
	finishItems(ILegendPike)
}

func paintLegendIcon(m *Img, id ItemID) bool {
	if id != ILegendPike {
		return false
	}
	m.FillEllipse(0, 5, 14, 6, e.Hex(0x4a6a3a))
	m.FillEllipse(1, 7, 12, 3, e.Hex(0xc8d0a0))
	m.FillRect(13, 5, 3, 6, e.Hex(0x3a5a2a))
	m.Set(2, 6, e.Hex(0x101010))
	m.Set(4, 5, e.Hex(0xe0c040))
	return true
}

// legendBites: dawn, autumn, deep water from a boat, and not yet caught.
func (w *World) legendBites(a *Actor) bool {
	if w.LegendCaught || a.InBoat == nil || w.Season() != 2 {
		return false
	}
	h := w.Hour()
	if h < 5 || h >= 7.5 {
		return false
	}
	if a.Map.At(int(a.X)/TS, int(a.Y)/TS) != TDeep {
		return false
	}
	return w.amb().Chance(0.04 + math.Min(0.04, a.P.Skill("fishing")/1000))
}

// landLegend: the catch of a lifetime.
func (w *World) landLegend(a *Actor) {
	w.LegendCaught = true
	a.Inv.Add(ILegendPike, 1)
	w.AddFame(5)
	w.ChronicleKind(HPlayer, 3, a.Name+" landed the Old King of the Wend, the great pike no one had ever caught.", a.ID)
	w.Toast("The line nearly takes your arm off... It's the Old King of the Wend!", 0xffe070)
	w.PostNotice("Day " + itoa(w.Day()) + ": " + a.Name + " has landed the Old King of the Wend! Come and see!")
	for _, o := range w.Actors {
		if o.NPC != nil && o.NPC.Role == RoleFisher && !o.NPC.Dead {
			r := o.NPC.R(a.ID)
			r.Respect = math.Min(100, r.Respect+15)
			r.Aff = math.Min(100, r.Aff+5)
		}
	}
}

// HangTheKing: Marta puts it up over the bar.
func (w *World) HangTheKing(marta *Actor) string {
	p := w.Player
	if p.Inv.Count(ILegendPike) == 0 {
		return ""
	}
	p.Inv.Take(ILegendPike, 1)
	w.LegendHung = true
	w.hangLegend()
	r := marta.NPC.R(p.ID)
	r.Aff = math.Min(100, r.Aff+10)
	w.AddFame(2)
	return "Marta whistles. \"Over the bar, where everyone can see it. Drinks on the house, the night you caught it. Well. One drink.\""
}

// hangLegend: the trophy over the Kettle's bar.
func (w *World) hangLegend() {
	t := w.BuildingByKind(BTavern)
	if t == nil {
		return
	}
	c := w.objIn(t, OCounter)
	if c == nil {
		return
	}
	for _, o := range t.Map.Objects {
		if o.Kind == OTrophy {
			return
		}
	}
	m := e.NewImage(34, 14)
	m.FillRect(0, 2, 34, 10, e.Hex(0x7a5232))
	m.FillEllipse(2, 3, 26, 8, e.Hex(0x4a6a3a))
	m.FillEllipse(4, 6, 22, 4, e.Hex(0xc8d0a0))
	m.FillRect(27, 3, 5, 8, e.Hex(0x3a5a2a))
	m.Set(5, 5, e.Hex(0x101010))
	m.Outline(cOutline)
	o := w.put(t.Map, OTrophy, c.TX, c.TY, 0, 0, nativeArt(8, 35, paintTrophyN()))
	o.Name = "The Old King of the Wend, landed by " + w.Player.Name
}
