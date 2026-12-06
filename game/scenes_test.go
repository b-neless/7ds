package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// TestAcceptanceScenes (LIFE §204) renders real in-engine scenes from
// ordinary game states (no painted stand-ins): EW_SCENES=<dir> writes them
// there as PNGs for inspection. Each scene is set up with the game's own
// systems: a real dance, real emotes, the forge's own strike window, a
// real tournament, a real campfire, the real rowboat.
func TestAcceptanceScenes(t *testing.T) {
	dir := os.Getenv("EW_SCENES")
	if dir == "" {
		t.Skip("set EW_SCENES=<dir> to render the acceptance scenes")
	}
	os.MkdirAll(dir, 0o755)
	shoot := func(g *Game, name string) {
		g.UI.reset()
		for i := 0; i < 3; i++ {
			g.Update()
		}
		g.W.Messages = nil // the morning's notices, read
		fb := e.NewImage(ScreenW, ScreenH)
		g.Draw(fb)
		if err := e.SavePNG(fb, filepath.Join(dir, name+".png")); err != nil {
			t.Fatal(err)
		}
	}
	fresh := func() *Game {
		g := NewGame(DefaultSettings(), t.TempDir(), nil)
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x5a3a24, Eye: 0x3a7bd5, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2a, Boots: 0x3a2a20}
		g.StartNew("Rowan", pd, 7)
		g.UI.reset()
		w := g.W
		w.SetWeather(WClear)
		w.Weather.Rain = 0
		return g
	}
	zoom := func(g *Game, z float64) { g.Cam.Zoom, g.Cam.TZoom = z, z }
	at := func(g *Game, hour float64) {
		w := g.W
		w.Clock = float64(int(w.Clock/1440))*1440 + hour*60
	}
	run := func(g *Game, n int) {
		for i := 0; i < n; i++ {
			g.Update()
			if g.UI.top() != nil && !g.UI.TopIs("craft") {
				g.UI.reset()
			}
		}
	}
	// 1. an ordinary morning on the square
	{
		g := fresh()
		w := g.W
		at(g, 12.2)
		if tav := w.BuildingByKind(BTavern); tav != nil {
			cx, cy := tav.Center()
			w.Teleport(w.Player, w.Over, cx, cy+6*TS)
		}
		run(g, 1200)
		shoot(g, "01_village_life")
	}
	// 2. a furnished home in the evening, its family in
	{
		g := fresh()
		w := g.W
		at(g, 19)
		var home *Building
		best := 0
		for _, b := range w.Buildings {
			if b.Kind != BHouse || len(b.Residents) < 2 {
				continue
			}
			n := 0
			for _, o := range b.Map.Objects {
				if o.Bld == b.ID {
					n++
				}
			}
			if n > best {
				home, best = b, n
			}
		}
		if home != nil {
			cx, cy := home.Center()
			w.Teleport(w.Player, home.Map, cx, cy+TS)
			t.Logf("home: %s, %d things in it", home.Name, best)
		}
		run(g, 900)
		zoom(g, 1.3)
		shoot(g, "02_furnished_home")
	}
	// 3. dancing at the Kettle
	{
		g := fresh()
		w := g.W
		at(g, 20)
		tav := w.BuildingByKind(BTavern)
		cx, cy := tav.Center()
		var crowd []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && a.Kind == KNPC && !isChild(a) && a.NPC.Role != RoleInnkeeper && len(crowd) < 6 {
				crowd = append(crowd, a)
			}
		}
		for i, a := range crowd {
			a.Sleeping, a.Seat, a.NPC.Act, a.Moving, a.AnimLock = false, nil, nil, false, 0
			w.Teleport(a, tav.Map, cx+float64(i%3)*TS-TS, cy+float64(i/3)*TS)
		}
		w.Teleport(w.Player, tav.Map, cx, cy+2*TS)
		for _, a := range crowd {
			a.NPC.Emo.Happy, a.NPC.Tipsy = 0.7, 0.3
		}
		lead := crowd[0]
		lead.NPC.Tr.Social, lead.NPC.Tr.Cheer = 1, 1
		lead.NPC.Dances = map[string]float64{"jig": 0.9}
		for i := 0; i < 400 && lead.Anim != AnJig; i++ {
			w.lastDance = -1000
			lead.AnimLock = 0
			w.villagersDance(lead)
		}
		dancing := 0
		for _, a := range crowd {
			if a.Anim == AnJig {
				dancing++
			}
		}
		t.Logf("dancing: %d of %d", dancing, len(crowd))
		for i := 0; i < 12; i++ {
			g.Update()
		}
		zoom(g, 1.5)
		shoot(g, "03_dancing")
	}
	// 4. feelings on faces: tears, anger, joy
	{
		g := fresh()
		w := g.W
		at(g, 14)
		p := w.Player
		var who []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && a.Kind == KNPC && !isChild(a) && len(who) < 3 {
				who = append(who, a)
			}
		}
		x, y := 0.0, 0.0
		for _, o := range w.Over.Objects {
			if o.Kind == OWell {
				x, y = o.X, o.Y+2*TS
				break
			}
		}
		w.Teleport(p, w.Over, x, y+TS)
		zoom(g, 2.2)
		for i := 0; i < 30; i++ {
			g.Update()
		}
		for i, a := range who {
			a.Sleeping, a.Seat, a.NPC.Act, a.Moving, a.Path = false, nil, nil, false, nil
			w.Teleport(a, w.Over, x+float64(i-1)*1.3*TS, y-0.3*TS)
			a.Dir = DirDown
		}
		for i, gs := range []Gesture{GCry, GAngry, GHappy} {
			if i < len(who) {
				w.doEmote(who[i], gs)
				who[i].Dir = DirDown
			}
		}
		g.UI.reset()
		w.Messages = nil
		fb := e.NewImage(ScreenW, ScreenH)
		for _, a := range who {
			a.Dir = DirDown
			a.AnimT = 0.3 // a moment into it
		}
		g.Draw(fb)
		e.SavePNG(fb, filepath.Join(dir, "04_emotions.png"))
	}
	// 5. at the forge, striking
	{
		g := fresh()
		w := g.W
		at(g, 11)
		p := w.Player
		p.Inv.Add(IIronIngot, 4)
		p.Inv.Add(IWood, 4)
		p.Inv.Add(IHammer, 1)
		for _, m := range w.MapList {
			for _, o := range m.Objects {
				if o.Kind == OAnvil && p.Map != m {
					w.Teleport(p, m, o.X, o.Y+TS)
				}
			}
		}
		for _, m := range w.MapList {
			for _, o := range m.Objects {
				if o.Kind == OAnvil && m == p.Map {
					cm := &CraftMenu{Obj: o, St: StAnvil}
					g.UI.open(cm)
					g.Update()
					for _, r := range cm.recs {
						if r.Out == ISword {
							cm.rec, cm.playing = r, true
						}
					}
				}
			}
		}
		for i := 0; i < 25; i++ {
			g.Update()
		}
		fb := e.NewImage(ScreenW, ScreenH)
		g.Draw(fb)
		e.SavePNG(fb, filepath.Join(dir, "05_crafting.png"))
	}
	// 6 and 7. a tournament: the crowd, and a bout
	{
		g := fresh()
		w := g.W
		d := tourneyDefOf("bouts")
		w.announceTourney(d, w.dayIndex()+1)
		tt := w.tourneyFor("bouts", w.dayIndex()+1)
		if tt != nil {
			for w.dayIndex() < tt.Day || w.Hour() < 9.5 {
				w.Weather.Kind, w.Weather.Rain = WClear, 0
				runMinutes(w, 10)
			}
			shot := false
			for i := 0; i < 600 && tt.State < 2; i++ {
				w.Weather.Kind, w.Weather.Rain = WClear, 0
				runMinutes(w, 1)
				if tt.State == 1 && !shot && w.Hour() > 10.3 {
					rx, ry := ringCentre()
					w.Teleport(w.Player, w.Over, rx, ry+3*TS)
					for i := 0; i < 240; i++ {
						g.Update()
					}
					shoot(g, "06_tournament_crowd")
					w.Teleport(w.Player, w.Over, rx+2*TS, ry+TS)
					zoom(g, 1.6)
					for i := 0; i < 90; i++ {
						g.Update()
					}
					shoot(g, "07_arena_combat")
					zoom(g, 1)
					shot = true
				}
			}
			if !shot {
				t.Log("the tournament never had a bout to show")
			}
		}
	}
	// 8. with the animals at the farm
	{
		g := fresh()
		w := g.W
		at(g, 9)
		var beast *Actor
		for _, a := range w.Actors {
			if a.Pet != nil && (a.Pet.Kind == PetGoat || a.Pet.Kind == PetSheep) {
				beast = a
				break
			}
		}
		if beast != nil {
			w.Teleport(w.Player, beast.Map, beast.X, beast.Y+1.2*TS)
			w.Player.FaceToward(beast.X, beast.Y)
			w.Player.PlayAnim(AnPat, HNone, 2)
		}
		zoom(g, 1.6)
		for i := 0; i < 20; i++ {
			g.Update()
		}
		shoot(g, "08_animals")
	}
	// 9. a campfire at dusk
	{
		g := fresh()
		w := g.W
		at(g, 20.5)
		p := w.Player
		p.Inv.Add(IFirewood, 6)
		lit := false
		if tx, ty := w.openMeadow(70, 40, 8, 4); tx >= 0 {
			for dx := 1; dx < 7 && !lit; dx++ {
				x, y := tileCenter(tx+dx, ty+1)
				w.Teleport(p, w.Over, x, y)
				for _, d := range []int{DirDown, DirRight, DirLeft, DirUp} {
					p.Dir = d
					if msg := w.BuildCampfire(p); strings.Contains(msg, "catches") {
						lit = true
						w.Teleport(p, w.Over, x+TS, y+0.6*TS)
						p.Dir = DirLeft
						break
					}
				}
			}
		}
		if !lit {
			t.Log("no fire would light")
		}
		zoom(g, 1.5)
		for i := 0; i < 120; i++ {
			g.Update()
		}
		shoot(g, "09_campfire")
	}
	// 10. out on the river in the rowboat
	{
		g := fresh()
		w := g.W
		at(g, 15)
		p := w.Player
		if bs := w.boats(); len(bs) > 0 {
			b := bs[0]
			bx, by := int(b.X)/TS, int(b.Y)/TS
			for r := 1; r <= 3; r++ {
				done := false
				for _, d := range [][2]int{{0, -r}, {0, r}, {r, 0}, {-r, 0}} {
					if w.Over.Walkable(bx+d[0], by+d[1]) {
						x, y := tileCenter(bx+d[0], by+d[1])
						w.Teleport(p, w.Over, x, y)
						done = true
						break
					}
				}
				if done {
					break
				}
			}
			p.FaceToward(b.X, b.Y)
			t.Logf("boat: %s", w.Board(p, b))
		}
		run(g, 60)
		shoot(g, "10_transport")
	}
	// 11. the chapel and the houses round it
	{
		g := fresh()
		w := g.W
		at(g, 16)
		if ch := w.BuildingByKind(BChapel); ch != nil {
			cx, cy := ch.Center()
			w.Teleport(w.Player, w.Over, cx, cy+7*TS)
		}
		run(g, 300)
		zoom(g, 0.7)
		for i := 0; i < 10; i++ {
			g.Update()
		}
		shoot(g, "11_architecture")
	}
}

// TestAcceptanceScenesAbroad: the towns abroad, walked (LIFE §22, §38, §39,
// §84): a town's market square, a colosseum's stands, and a stop on the
// road. Rendered like the others (EW_SCENES=docs/acceptance).
func TestAcceptanceScenesAbroad(t *testing.T) {
	dir := os.Getenv("EW_SCENES")
	if dir == "" {
		t.Skip("set EW_SCENES=<dir> to render the acceptance scenes")
	}
	os.MkdirAll(dir, 0o755)
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	pd := NewPlayerData()
	pd.Look = Look{Race: Human, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x5a3a24, Eye: 0x3a7bd5, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2a, Boots: 0x3a2a20}
	g.StartNew("Rowan", pd, 7)
	w := g.W
	w.SetWeather(WClear)
	w.Weather.Rain = 0
	w.arenasSet()
	p := w.Player
	w.Clock = float64(int(w.Clock/1440))*1440 + 11*60
	shoot := func(name string) {
		for i := 0; i < 240; i++ {
			g.Update()
			g.UI.reset()
		}
		w.Messages = nil
		fb := e.NewImage(ScreenW, ScreenH)
		g.Draw(fb)
		if err := e.SavePNG(fb, filepath.Join(dir, name+".png")); err != nil {
			t.Fatal(err)
		}
	}
	var town, city *Settlement
	for _, s := range w.Realm.Settlements {
		switch {
		case s.Home || s.Abandoned:
		case s.Kind == "town" && town == nil && w.econ().Markets[s.Name] != nil:
			town = s
		case s.Kind == "city" && city == nil && s.Arena == "colosseum":
			city = s
		}
	}
	if city == nil {
		for _, k := range w.Realm.Kingdoms {
			if c := w.Realm.S(k.Capital); c != nil && !c.Home && c.Kind == "city" {
				city = c
				c.Arena = "colosseum" // as a rich, settled crown would raise
				break
			}
		}
	}
	// 12. a market town's square, people about
	if town != nil {
		p.P.Away = town.Name
		w.parkPlayer()
		w.WalkTown()
		m := p.Map
		x0, y0 := m.W/2-7, w.townMarketRow(m)
		w.Teleport(p, m, float64((x0+7)*TS), float64((y0+4)*TS))
		shoot("12_town_square")
		w.leaveStreets()
	}
	// 13. a colosseum, from a seat in the stands
	if city != nil {
		p.P.Away = city.Name
		w.parkPlayer()
		w.WalkTown()
		for _, o := range p.Map.Objects {
			if o.Name == "Seat in the stands" {
				p.X, p.Y = o.X, o.Y+TS
				w.UseObject(p, o)
				break
			}
		}
		shoot("13_colosseum")
		w.StandUp(p)
		w.leaveStreets()
	}
	// 14. the night's stop on a busy road: the inn and its stables
	for _, sv := range w.services() {
		if sv.Kind != "coach" {
			continue
		}
		rt := w.route(sv.From, sv.To)
		rt.Built = nil
		for _, x := range roadside {
			rt.Built = append(rt.Built, x.name)
		}
		p.P.Away = sv.From
		w.beginJourney(sv)
		j := p.P.Journey
		for d := 0; d < len(j.Stops); d++ {
			j.Day = d
			if strings.Contains(w.roadsideStop(j), "stables") {
				break
			}
		}
		w.WalkRoadside()
		shoot("14_roadside_stop")
		w.leaveStreets()
		p.P.Journey = nil
		break
	}
	// 15. a ferry's landing, waiting for the crossing
	for _, sv := range w.services() {
		if sv.Kind != "ferry" {
			continue
		}
		p.P.Away = sv.From
		w.parkPlayer()
		w.beginJourney(sv)
		w.WalkRoadside()
		p.Y += 2 * TS
		shoot("15_ferry_landing")
		w.leaveStreets()
		break
	}
}
