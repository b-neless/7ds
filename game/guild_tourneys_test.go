package game

import (
	"strings"
	"testing"
)

// A realm guild can hold a valley contest (LIFE §52): its factor comes up
// the road the day before, puts up the guild's purse and judges the day;
// the champion is offered a place, and writing to the guild then admits
// you without its usual bar and without the first season's dues. The
// factor goes home after.
func TestGuildHoldsAContest(t *testing.T) {
	old := guildHoldChance
	guildHoldChance = 1
	defer func() { guildHoldChance = old }()
	w := newTestWorld(t)
	var g *Guild
	for _, x := range w.KnownGuilds() {
		if x.Kind == "masons" || x.Kind == "merchants" {
			g = x
		}
	}
	if g == nil {
		var seat string
		for _, s := range w.Realm.Settlements {
			if s.Known && !s.Home && (s.Kind == "town" || s.Kind == "city") {
				seat = s.Name
				break
			}
		}
		g = &Guild{Name: "the Brotherhood of the Keystone", Kind: "masons", Seat: seat, Members: 40, Rep: 50, Founded: StartYear - 50}
		w.Realm.Guilds = append(w.Realm.Guilds, g)
	}
	d := tourneyDefOf("craftfair")
	w.announceTourney(d, w.dayIndex()+1)
	tt := w.tourneyFor("craftfair", w.dayIndex()+1)
	if tt.Guild == "" {
		t.Fatal("no guild took it")
	}
	g = w.guildNamed(tt.Guild)
	f := w.tOrg(tt)
	if f == nil || f.NPC == nil || f.NPC.Title != "Factor" || !strings.Contains(f.NPC.Bio, g.Name) {
		t.Fatal("the guild didn't send a factor to hold it")
	}
	if f.Removed || f.NPC.Away != "" || f.Map != w.Over {
		t.Fatal("the factor isn't in the valley the day before")
	}
	if tt.Gold <= 0 {
		t.Fatal("no purse from the guild")
	}
	found := false
	for _, n := range w.Notices {
		found = found || strings.Contains(n, "Held this year by "+tt.Guild)
	}
	if !found {
		t.Fatal("the notice doesn't say who holds it")
	}
	// the day: you show your work, the factor marks it
	p := w.Player
	p.Coins = 50
	if msg := w.Register(tt); !tt.entered(p.ID) {
		t.Fatalf("couldn't enter: %s", msg)
	}
	pm, px, py := w.presentSpot(tt)
	for i := 0; i < 3*24*60 && w.judgedTurn(p, "craft") == nil && tt.State < 2; i++ {
		w.Weather.Kind, w.Weather.Rain = WClear, 0
		runMinutes(w, 1)
		if tt.State == 1 {
			w.Teleport(p, pm, px, py+TS)
		}
	}
	jx, jy := w.judgeSpot(tt)
	if dist(f.X, f.Y, jx, jy) > 4*TS {
		lbl := ""
		if f.NPC.Act != nil {
			lbl = f.NPC.Act.Label
		}
		t.Fatalf("the factor isn't at the judge's table: at %.0f,%.0f map %s act %q sleeping %v removed %v state %d", f.X/TS, f.Y/TS, f.Map.ID, lbl, f.Sleeping, f.Removed, tt.State)
	}
	p.Inv.Add(IIronShield, 1) // something fine to show
	if msg := w.ShowCraft(IIronShield); !strings.Contains(msg, "marks it") {
		t.Fatalf("not marked: %q", msg)
	}
	finishContest(w, tt)
	if tt.State != 2 {
		t.Fatal("it didn't finish")
	}
	// the champion is offered a place; if it wasn't you, the valley hears
	if tt.Champion != p.ID {
		c := w.actorByID(tt.Champion)
		if c == nil || c.NPC == nil || !strings.Contains(c.NPC.BrightWhy, g.Name) {
			t.Fatal("the guild made the champion no offer")
		}
		w.crownChampion(tt, p.ID) // and again with you as champion, for the offer
	}
	if !w.guildOfferStands(g.Name) {
		t.Fatal("no offer from the guild")
	}
	// write to take it up: in without the bar or the dues
	p.P.Skills = map[string]float64{}
	if ok, _ := w.guildBar(g.Kind); ok && g.Kind == "masons" {
		t.Fatal("test wants you short of the guild's bar")
	}
	p.Coins = 10
	if msg := w.WriteLetter(g.Name, false); !strings.Contains(msg, "caravan") {
		t.Fatalf("couldn't write: %s", msg)
	}
	coins := p.Coins
	p.P.Letters[len(p.P.Letters)-1].Arrive = w.dayIndex() + 1 // the caravan's quick this time
	for i := 0; i < 3 && p.P.Guild == nil; i++ {
		runMinutes(w, 1440)
	}
	if p.P.Guild == nil || p.P.Guild.Name != g.Name {
		t.Fatal("the place wasn't given")
	}
	if coins-p.Coins >= guildDues[g.Kind] {
		t.Fatal("dues were taken for the first season")
	}
	if p.P.GuildOffer != "" {
		t.Fatal("the offer's still open after it was taken")
	}
	// and the factor's gone home
	if !f.Removed || f.NPC.Away == "" {
		t.Fatal("the factor never went home")
	}
}
