package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// RunScript drives the game without a window (headless tests, CI smoke runs
// and screenshot capture). shot(name) renders and saves the current frame.
func RunScript(g *Game, name string, shot func(string)) error {
	ticks := func(n int) {
		for i := 0; i < n; i++ {
			g.Update()
		}
	}
	press := func(a e.Action) {
		g.In.SetAction(a, true)
		g.Update()
		g.In.SetAction(a, false)
		g.Update()
	}
	switch name {
	case "title":
		ticks(120)
		shot("title")
	case "create":
		ticks(10)
		press(e.AConfirm)
		ticks(30)
		shot("create")
		if cm, ok := g.UI.top().(*CreateMenu); ok {
			for i, r := range []Race{Wildkin, Cinderkin, Wyrmblood} {
				cm.idx["Race"] = int(r)
				cm.idx["Skin"] = 0
				cm.dirty = true
				ticks(3)
				shot(fmt.Sprintf("create_race%d", i))
			}
			for i, f := range createFields {
				if f == "Magical gift" {
					cm.sel = i
				}
			}
			cm.idx["Magical gift"] = giftModest
			ticks(3)
			shot("create_gift")
		}
	case "tour", "day", "smoke":
		ticks(30)
		shot("00_title")
		press(e.AConfirm)
		ticks(20)
		shot("01_create")
		pd := NewPlayerData()
		pd.Race = Human
		pd.Aff = AffEmber
		pd.Background = 1
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220, Cape: true, CapeC: 0xb83c3c}
		g.StartNew("Rowan", pd, 4242)
		ticks(90)
		shot("02_wake_upstairs")
		g.UI.reset()
		w := g.W
		p := w.Player
		// walk downstairs into the taproom
		x, y := tileCenter(53, 31)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(60 * 4)
		shot("03_taproom_morning")
		x, y = tileCenter(58, 46)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(60 * 20)
		shot("04_square_morning")
		if name == "smoke" {
			return nil
		}
		x, y = tileCenter(75, 37)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(60 * 30)
		shot("05_forge")
		// fast-forward to evening
		for w.Hour() < 19.5 {
			w.Step(1.0 / 60)
		}
		x, y = tileCenter(54, 33)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(60 * 10)
		shot("06_tavern_evening")
		x, y = tileCenter(60, 46)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		for w.Hour() < 22.5 {
			w.Step(1.0 / 60)
		}
		ticks(60)
		shot("07_square_night")
		w.SetWeather(WRain)
		for i := 0; i < 60*90; i++ {
			w.Step(1.0 / 60)
		}
		ticks(30)
		shot("08_rain")
		x, y = tileCenter(8, 4)
		w.Teleport(p, w.Maps["mine"], x, y)
		g.Cam.init = false
		ticks(30)
		shot("09_mine")
		for _, l := range w.Log[max(0, len(w.Log)-60):] {
			fmt.Println(l)
		}
	case "vistas":
		// art-direction views of the village at different times and seasons
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220, Cape: true, CapeC: 0xb83c3c, Weapon: HSword}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		views := []struct {
			name   string
			tx, ty int
		}{
			{"v1_street", 44, 37}, {"v2_tavern", 54, 39}, {"v3_cliff_stairs", 61, 25}, {"v4_chapel", 68, 18},
			{"v5_bridge", 17, 47}, {"v6_farm", 29, 58}, {"v7_wilds", 100, 66}, {"v8_cottages", 70, 62},
		}
		for _, v := range views {
			x, y := tileCenter(v.tx, v.ty)
			w.Teleport(p, w.Over, x, y)
			g.Cam.init = false
			ticks(40)
			shot(v.name)
		}
		for _, o := range w.Over.Objects {
			if o.Kind == ORuin {
				w.Teleport(p, w.Over, o.X+10, o.Y+40)
				g.Cam.init = false
				ticks(40)
				shot("v11_ruins")
			}
		}
		for w.Hour() < 21.5 {
			w.Step(1.0 / 60)
		}
		x, y := tileCenter(54, 39)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(40)
		shot("v9_night")
		CurrentGroundPal = &palWinter
		CurrentSeason = 3
		BakeGround(w.Over)
		w.Weather.Snow = 0.8
		for w.Hour() > 12 || w.Hour() < 11 {
			w.Step(1.0 / 60)
		}
		x, y = tileCenter(44, 37)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(40)
		shot("v10_winter")
		CurrentGroundPal = &palSummer
		CurrentSeason = 1
		w.Weather.Snow = 0
	case "sin":
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		for w.Hour() < 11 {
			w.Step(1.0 / 60)
		}
		x, y := tileCenter(58, 46)
		w.Teleport(w.Player, w.Over, x, y)
		g.Cam.init = false
		ticks(20)
		g.openSin()
		for _, r := range "SIN\n" {
			g.In.Text = append(g.In.Text, r)
		}
		ticks(2)
		ticks(140)
		shot("s1_activation")
		ticks(120)
		g.Sin.cat = 0
		shot("s2_dashboard")
		for _, c := range []string{"/godmode on", "/give iron helm", "/npc spawn sylph 2", "/npc fate Gil ruler 3", "/weather snow"} {
			g.sinRun(c)
		}
		g.Sin.cat = 3
		g.Sin.npcSel = w.ByName["Elsie Ironvale"]
		ticks(2)
		shot("s3_person")
		g.Sin.npcSel = nil
		g.Sin.cat = 2
		ticks(2)
		shot("s4_godmode")
		g.Sin.cat = len(sinCats) - 1
		g.Sin.line = []rune("/npc set")
		ticks(2)
		shot("s5_console")
	case "craft":
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		var bench *Object
		for _, m := range w.Maps {
			for _, o := range m.Objects {
				if o.Kind == OWorkbench && bench == nil {
					bench = o
				}
			}
		}
		if bench == nil {
			return fmt.Errorf("no workbench")
		}
		w.Teleport(w.Player, bench.Map, bench.X, bench.Y+22)
		w.Player.FaceToward(bench.X, bench.Y)
		g.Cam.init = false
		ticks(30)
		shot("c1_workbench")
		w.Player.Inv.Add(IPelt, 3)
		w.Player.Inv.Add(IWood, 4)
		g.UI.open(&CraftMenu{Obj: bench, St: StBench})
		ticks(3)
		shot("c2_menu")
		cm := g.UI.top().(*CraftMenu)
		cm.rec, cm.playing, cm.t = Recipes[len(Recipes)-1], true, 0.1
		ticks(1)
		shot("c3_timing")
	case "talk":
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		for w.Hour() < 10.5 {
			w.Step(1.0 / 60)
		}
		marta := w.ByName["Marta Hollis"]
		w.Teleport(w.Player, marta.Map, marta.X, marta.Y+30)
		w.Player.FaceToward(marta.X, marta.Y)
		g.Cam.init = false
		ticks(20)
		tp := &TalkPanel{NPC: marta}
		g.UI.open(tp)
		ticks(2)
		for _, q := range []string{"Hello! Who are you?", "Where is Bram?", "Tell me about Elsie", "Any news?"} {
			tp.ask(g, q)
		}
		tp.line = []rune("what do you think of me")
		ticks(2)
		shot("t1_conversation")
		g.UI.reset()
		w.Player.Inv.Add(IIronHelm, 1)
		w.Player.Inv.Add(IChainShirt, 1)
		w.Player.Inv.Add(ITravelCloak, 1)
		w.Equip(w.Player, IIronHelm)
		w.Equip(w.Player, IChainShirt)
		w.Equip(w.Player, ITravelCloak)
		w.Player.P.GrowSkill("smithing", 6)
		w.Player.P.Injury.Leg = 3
		cm := &CharacterMenu{}
		g.UI.open(cm)
		ticks(2)
		shot("t2_character")
		cm.sel = 2
		g.In.Text = g.In.Text[:0]
		cm.opts = cm.candidates(w.Player, 2)
		cm.picking, cm.psel = true, 1
		ticks(1)
		shot("t3_character_pick")
		cm.picking = false
		w.Player.P.Injury.LostArmL = true
		w.Player.P.Prosthetic = true
		w.Player.P.Injury.Head = 5
		w.RefreshLook(w.Player)
		ticks(2)
		shot("t4_iron_arm")
	case "seedmaps":
		// a world's maps: the valley, all of it explored, and the realm
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		for i := range w.Over.Explored {
			w.Over.Explored[i] = true
		}
		for _, b := range w.Buildings {
			w.Player.P.Codex["place:"+b.Name] = true
		}
		g.UI.open(&MapMenu{})
		ticks(3)
		shot("sm0_valley_map")
		g.UI.reset()
		g.UI.open(&MapMenu{realm: true})
		ticks(3)
		shot("sm1_realm_map")
		g.UI.reset()
	case "realm":
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 22)
		g.UI.reset()
		w := g.W
		for i := 0; i < 4*DaysPerYear; i++ {
			w.Clock += 1440
			w.newDay()
		}
		for w.Hour() < 11 {
			w.Step(1.0 / 60)
		}
		g.Cam.init = false
		ticks(10)
		mm := &MapMenu{realm: true}
		g.UI.open(mm)
		ticks(2)
		shot("r1_realm_map")
		g.UI.reset()
		g.UI.open(&JournalMenu{})
		ticks(2)
		jm := g.UI.top().(*JournalMenu)
		jm.tab = 3
		ticks(2)
		shot("r2_chronicle")
		g.UI.reset()
		marta := w.ByName["Marta Hollis"]
		w.Teleport(w.Player, marta.Map, marta.X, marta.Y+30)
		g.Cam.init = false
		ticks(10)
		tp := &TalkPanel{NPC: marta}
		g.UI.open(tp)
		ticks(2)
		for _, q := range []string{"Any news from the kingdoms?", "Is there a war?", "Who rules Hearthmoor?"} {
			tp.ask(g, q)
		}
		ticks(2)
		shot("r3_realm_talk")
		g.UI.reset()
		var shelf *Object
		for _, o := range w.Over.Objects {
			if o.Kind == OBookshelf {
				shelf = o
			}
		}
		lm := &LibraryMenu{Obj: shelf}
		g.UI.open(lm)
		ticks(2)
		shot("r4_bookshelf")
		for _, b := range lm.books {
			if strings.HasPrefix(b.Title, "A Chronicle") || strings.HasPrefix(b.Title, "Herbs") {
				lm.book, lm.page = b, 0
			}
		}
		ticks(2)
		shot("r5_book")
	case "relics":
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 6)
		g.UI.reset()
		w := g.W
		for w.Hour() < 11 {
			w.Step(1.0 / 60)
		}
		n := 0
		for _, o := range w.Over.Objects {
			if o.Kind == OGlint || o.Kind == ORubble {
				w.Teleport(w.Player, w.Over, o.X+40, o.Y+10)
				g.Cam.init = false
				ticks(20)
				shot(fmt.Sprintf("x%d_%s", n, objNames[o.Kind]))
				n++
			}
		}
		for y := 40; y < w.Over.H-2; y++ {
			found := false
			for x := 2; x < 40; x++ {
				if !w.Over.At(x, y).IsWater() && w.Over.At(x, y).Walkable() && w.Over.At(x+1, y).IsWater() && w.Over.At(x+3, y).IsWater() {
					px, py := tileCenter(x, y)
					w.Teleport(w.Player, w.Over, px, py)
					for i := 0; i < 60; i++ {
						w.movePlayer(w.Player, 1.2, 0)
					}
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		g.Cam.init = false
		ticks(10)
		shot("x9_swimming")
	case "home":
		pd := NewPlayerData()
		pd.Look = Look{Race: Wildkin, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0xb06a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		pd.Race = Wildkin
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 13 {
			w.Step(1.0 / 60)
		}
		p.Coins = cottagePrice
		w.BuyCottage(w.ByName["Oswin Pell"])
		c := w.buildingNamed("Vacant Cottage")
		kits := []ItemID{IBedKit, ITableKit, IChairKit, IChestKit, IBookcaseKit, IRugKit, ILampKit, IPlantKit, IShelfKit, IStoolKit, IWashstandKit, IBathtubKit}
		k := 0
		for y := c.Y + 1; y < c.Y+c.H-2 && k < len(kits); y++ {
			for x := c.X + 1; x < c.X+c.W-1 && k < len(kits); x++ {
				cx, cy := tileCenter(x, y+1)
				w.Teleport(p, c.Map, cx, cy)
				p.Dir = DirUp
				p.Inv.Add(kits[k], 1)
				if w.PlaceKit(p, kits[k]) != "" && p.Inv.Count(kits[k]) == 0 {
					k++
				} else {
					p.Inv.Take(kits[k], 1)
				}
			}
		}
		cx, cy := tileCenter(c.X+c.W/2, c.Y+c.H-2)
		w.Teleport(p, c.Map, cx, cy)
		g.Cam.init = false
		ticks(30)
		shot("h1_home")
		// a winter evening: the stove cold, then a fire laid in it
		for w.Season() != 3 {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 20*60
		w.applySeason(true)
		if st := w.objIn(c, OStove); st != nil {
			sx, sy := st.SpotPos(0)
			w.Teleport(p, c.Map, sx+TS, sy+TS)
			p.Dir = DirLeft
		}
		w.Messages = nil
		g.Cam.init = false
		ticks(70)
		shot("h2_cold_stove")
		if st := w.objIn(c, OStove); st != nil {
			sx, sy := st.SpotPos(0)
			w.Teleport(p, c.Map, sx, sy)
		}
		p.Inv.Add(IFirewood, 2)
		p.Dir = DirUp
		g.UseItem(IFirewood)
		ticks(40)
		if st := w.objIn(c, OStove); st != nil {
			sx, sy := st.SpotPos(0)
			w.Teleport(p, c.Map, sx+TS, sy+TS)
			p.Dir = DirLeft
		}
		ticks(10)
		shot("h3_fire_in")
	case "horse":
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220, Cape: true, CapeC: 0x8a2a2a}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 11 {
			w.Step(1.0 / 60)
		}
		x, y := tileCenter(44, 58)
		w.Teleport(p, w.Over, x, y)
		p.Coins = horsePrice
		w.BuyHorse(w.ByName["Gil Barrow"])
		h := w.myHorse()
		h.X, h.Y = x+40, y
		g2 := w.SpawnHorse(w.Over, x-40, y+20, 2, "Smoke", 0)
		g2.Dir = DirDown
		g.Cam.init = false
		ticks(10)
		shot("hz1_horses")
		w.Mount(p, h)
		for i, d := range []int{DirLeft, DirDown, DirUp} {
			p.Dir = d
			ticks(3)
			shot(fmt.Sprintf("hz%d_riding", i+2))
		}
	case "settings":
		pd := NewPlayerData()
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		g.Set.Captions = true
		g.W.CaptionsOn = true
		ticks(5)
		g.W.Sound("howl", g.W.Player)
		g.W.Sound("bell", nil)
		ticks(2)
		shot("st0_captions")
		sm := &SettingsMenu{}
		g.UI.open(sm)
		ticks(2)
		shot("st1_settings")
		sm.cat = 3
		sm.l.sel = 2
		ticks(2)
		shot("st1b_settings_more")
		g.UI.reset()
		// large text
		g.Set.TextScale = 2
		w := g.W
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		marta := w.ByName["Marta Hollis"]
		w.Teleport(w.Player, marta.Map, marta.X, marta.Y+30)
		g.Cam.init = false
		ticks(10)
		tp := &TalkPanel{NPC: marta}
		g.UI.open(tp)
		ticks(2)
		tp.ask(g, "Hello! Who are you?")
		tp.ask(g, "Any news?")
		ticks(2)
		shot("st2_large_talk")
		g.UI.reset()
		marta.Say("Mind the step, love, it's been loose since spring.", 5)
		w.Toast("Discovered: The Gilded Kettle", 0xe0d0a0)
		ticks(3)
		shot("st3_large_bubble")
		var shelf *Object
		for _, o := range w.Over.Objects {
			if o.Kind == OBookshelf {
				shelf = o
			}
		}
		lm := &LibraryMenu{Obj: shelf}
		g.UI.open(lm)
		ticks(2)
		for _, b := range lm.books {
			if strings.HasPrefix(b.Title, "Herbs") {
				lm.book, lm.page = b, 0
			}
		}
		ticks(2)
		shot("st4_large_book")
		g.Set.TextScale = 1
	case "death":
		pd := NewPlayerData()
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		var love *Actor
		for _, x := range w.Actors {
			if x.NPC != nil && x.NPC.Spouse == 0 && x.NPC.Home != nil {
				if ok, _ := w.canRomance(x); ok {
					love = x
					break
				}
			}
		}
		w.MarryPlayer(love)
		kid := w.Birth(love, w.Player)
		kid.NPC.Born -= 30 * DaysPerYear
		w.comeOfAge(kid)
		w.checkDeeds()
		jm := &JournalMenu{tab: jtFamily}
		g.UI.open(jm)
		ticks(2)
		jm.l.sel = 1
		ticks(1)
		shot("d0_family")
		jm.tab = 5
		ticks(2)
		shot("d0_deeds")
		g.UI.reset()
		w.Player.P.Age = 70
		w.PlayerDies("old age")
		g.UI.open(&DeathMenu{})
		ticks(150)
		shot("d1_death")
	case "guilds":
		pd := NewPlayerData()
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		for i := 0; i < 30; i++ {
			w.Clock += 1440
			w.newDay()
		}
		w.deliverNews(w.dayIndex(), true)
		for _, gd := range w.KnownGuilds() {
			w.Player.P.Guild = &Membership{Name: gd.Name, Kind: gd.Kind, Seat: gd.Seat, Paid: 3}
			break
		}
		w.Player.Coins = 60
		ticks(90)
		g.UI.open(&NoticeMenu{})
		ticks(2)
		shot("g0_notices")
		g.UI.reset()
		gm := &GuildMenu{}
		g.UI.open(gm)
		ticks(2)
		if len(w.KnownGuilds()) > 1 {
			gm.msg = w.WriteLetter(w.KnownGuilds()[1].Name, false)
		}
		ticks(2)
		shot("g1_guilds")
		fmt.Println("known guilds", len(w.KnownGuilds()), "parties", len(w.KnownParties()), "all parties", len(w.Realm.Parties))
	case "festival":
		pd := NewPlayerData()
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for !(w.Season() == 1 && w.SeasonDay() == festivalDay) {
			w.Clock += 1440
			w.newDay()
		}
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		for w.Hour() < 13 {
			w.Step(1.0 / 60)
		}
		sx, sy, _, _ := w.raceRoute()
		w.Teleport(p, w.Over, sx, sy+20)
		g.Cam.init = false
		ticks(30)
		shot("f1_midsummer")
		w.EnterContest(w.festJudge())
		ticks(60)
		shot("f2_footrace")
		for !(w.Season() == 3 && w.SeasonDay() == festivalDay) {
			w.Clock += 1440
			w.newDay()
		}
		for w.Hour() < 19 {
			w.Weather.Rain = 0
			w.Step(1.0 / 60)
		}
		w.Teleport(p, w.Over, sx+70, sy+90)
		g.Cam.init = false
		ticks(30)
		shot("f3_longnight")
	case "vaults":
		pd := NewPlayerData()
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		w.Clock += 1440
		w.newDay()
		b := w.Maps["barrows"]
		for _, pt := range w.Over.Portals {
			if pt.To == b {
				x, y := tileCenter(pt.TX+2, pt.TY+2)
				w.Teleport(w.Player, w.Over, x, y)
			}
		}
		g.Cam.init = false
		ticks(20)
		shot("v1_steps")
		w.Teleport(w.Player, b, b.denX-40, b.denY)
		g.Cam.init = false
		ticks(20)
		shot("v2_vaults")
	case "rooms":
		// every building from inside, framed like an interior map
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 11 {
			w.Step(1.0 / 60)
		}
		for i, b := range w.Buildings {
			if b.Map != w.Over || len(b.Doors) == 0 {
				continue
			}
			dx, dy := b.DoorTile(0)
			x, y := tileCenter(dx, dy-1)
			w.Teleport(p, w.Over, x, y)
			p.Dir = DirUp
			g.Cam.init = false
			ticks(40)
			shot(fmt.Sprintf("r%02d_%s", i, artSlug(b.Name)))
		}
	case "cases":
		// a theft in the night, the case, the notes and an accusation
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		bakery := w.BuildingByKind(BBakery)
		bakery.Stock[IBread] += 6
		var thief, warden *Actor
		for _, a := range w.Actors {
			n := a.NPC
			if n == nil || n.Role == RoleChild {
				continue
			}
			if n.Role == RoleWarden && warden == nil {
				warden = a
			}
			if thief == nil && n.Role == RoleFisher {
				thief = a
			}
		}
		if thief == nil || warden == nil {
			return fmt.Errorf("no thief or warden")
		}
		cs := w.PettyTheft(thief, bakery)
		w.TakeCase(cs)
		for _, cl := range cs.Clues {
			if h := w.actorByID(cl.Holder); h != nil && h.NPC != nil {
				h.NPC.R(p.ID).Aff = 30
				w.AskAboutCase(cs, h)
			}
		}
		g.UI.open(&JournalMenu{tab: jtCases})
		ticks(3)
		shot("c1_case_notes")
		g.UI.reset()
		for _, a := range w.Actors {
			if a.NPC != nil && a.Kind == KNPC {
				w.learnBirthday(a)
			}
		}
		jm := &JournalMenu{tab: jtCalendar}
		g.UI.open(jm)
		ticks(2)
		jm.l.sel = 4
		ticks(1)
		shot("c0_calendar")
		g.UI.reset()
		w.Teleport(p, thief.Map, thief.X, thief.Y+30)
		p.FaceToward(thief.X, thief.Y)
		g.Cam.init = false
		ticks(20)
		g.UI.open(&Wheel{NPC: thief})
		ticks(3)
		shot("c2_accuse_option")
		g.accusing = thief
		g.UI.reset()
		g.UI.open(&Wheel{NPC: thief})
		ticks(3)
		shot("c3_confirm")
		fmt.Println("case:", cs.Place, "thief", thief.Name, "suspects", len(w.caseSuspects(cs, false)))
	case "boat":
		// the moored rowboat, rowing on the Wend, fishing from it, going ashore
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		bs := w.boats()
		if len(bs) == 0 {
			return fmt.Errorf("no boat")
		}
		b := bs[0]
		// stand on the bank beside it
		bx, by := int(b.X)/TS, int(b.Y)/TS
	bank:
		for r := 1; r <= 3; r++ {
			for _, d := range [][2]int{{0, -r}, {0, r}, {r, 0}, {-r, 0}} {
				if w.Over.Walkable(bx+d[0], by+d[1]) {
					x, y := tileCenter(bx+d[0], by+d[1])
					w.Teleport(p, w.Over, x, y)
					break bank
				}
			}
		}
		p.FaceToward(b.X, b.Y)
		g.Cam.init = false
		ticks(30)
		shot("b1_moored")
		fmt.Println("boarding:", w.Board(p, b))
		for _, d := range []e.Action{e.ALeft, e.ADown, e.ARight} {
			g.In.SetAction(d, true)
			ticks(40)
			g.In.SetAction(d, false)
			ticks(2)
			shot("b2_rowing_" + map[e.Action]string{e.ALeft: "left", e.ADown: "down", e.ARight: "right"}[d])
		}
		g.fishT = 3
		ticks(20)
		shot("b3_fishing")
		fmt.Println("in boat:", p.InBoat != nil, "at", int(p.X)/TS, int(p.Y)/TS)
		// the handcart: take hold, push it into the square, sell from it
		cs := w.carts()
		if len(cs) == 0 {
			return fmt.Errorf("no cart")
		}
		c := cs[0]
		g.fishT = 0
		w.Teleport(p, c.Map, c.X-30, c.Y)
		p.Dir = DirRight
		g.Cam.init = false
		ticks(20)
		shot("b4_cart_by_market")
		w.PushCart(p, c)
		for _, d := range []e.Action{e.ARight, e.ADown} {
			g.In.SetAction(d, true)
			ticks(45)
			g.In.SetAction(d, false)
		}
		ticks(2)
		shot("b5_pushing_cart")
		w.LetGo(p)
		c.Cart.Store.Items[ICarrot] = 5
		c.Cart.Store.Items[IApple] = 5
		g.UI.open(&CartMenu{Cart: c})
		ticks(3)
		shot("b6_cart_menu")
		g.UI.reset()
	case "wedding":
		// a wedding in the chapel, and a funeral in the yard
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		a, b := w.ByName["Tobin Reed"], w.ByName["Hettie Crumb"]
		a.NPC.Spouse, b.NPC.Spouse = 0, 0
		w.Marry(a, b)
		c := w.Ceremonies[len(w.Ceremonies)-1]
		w.Clock = float64(c.Day-w.DayOffset)*1440 + 10.4*60
		for w.Hour() < 11.6 {
			w.Step(1.0 / 60)
		}
		ch := w.chapel()
		cx, cy := ch.Center()
		w.Teleport(p, ch.Map, cx-40, cy+40)
		g.Cam.init = false
		ticks(30)
		shot("w1_wedding")
		nan := w.ByName["Nanette Fairweather"]
		w.KillActor(nan, "old age", nil)
		w.addGrave(nan)
		f := w.Ceremonies[len(w.Ceremonies)-1]
		w.Clock = float64(f.Day-w.DayOffset)*1440 + 14.8*60
		for w.Hour() < 15.6 {
			w.Step(1.0 / 60)
		}
		gx, gy := w.graveOf(f)
		w.Teleport(p, w.Over, gx-60, gy+30)
		g.Cam.init = false
		ticks(30)
		shot("w2_funeral")
	case "write":
		// the writing desk
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for _, n := range []string{"Hettie Crumb", "Gil Barrow", "Lark", "Marta Hollis", "Mira Venn"} {
			w.ByName[n].NPC.R(p.ID).Fam = 30
		}
		wm := &WriteMenu{}
		g.UI.open(wm)
		ticks(2)
		wm.to = w.ByName["Lark"]
		wm.msg = w.SendLetter(w.ByName["Hettie Crumb"], LNote)
		ticks(2)
		shot("l1_write_letter")
		g.UI.reset()
	case "hedgehog":
		// a summer dusk: a hedgehog snuffling in a garden, then rolled up
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != 1 {
			w.Clock += 1440
		}
		_, set := w.sunTimes()
		w.Clock = float64(int(w.Clock/1440))*1440 + (set+0.1)*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Cloud = 0
		w.Teleport(p, w.Over, 60*TS, 47*TS)
		var hog *Actor
		for i := 0; i < 120*60 && hog == nil; i++ {
			w.Step(1.0 / 60)
			for _, a := range w.Actors {
				if a.Wild != nil && a.Wild.Kind == WildHedgehog && !a.Removed {
					hog = a
				}
			}
		}
		if hog == nil {
			fmt.Println("no hedgehog")
			break
		}
		w.Teleport(p, w.Over, hog.X+3*TS, hog.Y+TS)
		p.Dir = DirLeft
		g.Cam.init = false
		hog.Wild.fleeT = 0
		ticks(40)
		shot("hh1_hedgehog")
		w.Teleport(p, w.Over, hog.X+TS, hog.Y)
		ticks(10)
		shot("hh2_rolled_up")
	case "naming":
		// a new baby named before the village at the chapel
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		elsie, bram := w.ByName["Elsie Ironvale"], w.ByName["Bram Ironvale"]
		w.Birth(elsie, bram)
		w.Clock = float64(int(w.Clock/1440))*1440 + float64(namingDelay)*1440 + 13.3*60
		w.SetWeather(WClear)
		w.Weather.Forced = true
		for w.Hour() < 14.25 {
			w.Step(1.0 / 60)
		}
		if ch := w.chapel(); ch != nil {
			x, y := ch.Center()
			w.Teleport(p, ch.Map, x+2*TS, y+2*TS)
			p.Dir = DirUp
		}
		g.Cam.init = false
		w.Messages = nil
		ticks(60)
		shot("nm1_naming")
	case "rumours":
		// an evening in the Kettle with your ears open, then the journal
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 1440 + 18.5*60
		marta, bram := w.ByName["Marta Hollis"], w.ByName["Bram Ironvale"]
		for _, txt := range []*Actor{bram, w.ByName["Dorrin Ashby"], p} {
			ev := w.NewEvent(EvHeroic, txt, nil, "north woods", 0.7, false)
			marta.NPC.Knows[ev.ID] = true
		}
		tav := w.BuildingByKind(BTavern)
		x, y := w.insidePoint(tav)
		w.Teleport(marta, tav.Map, x, y)
		w.Teleport(bram, tav.Map, x+TS, y)
		w.Teleport(p, tav.Map, x+TS/2, y+2*TS)
		p.P.Sneaking = true
		g.Cam.init = false
		for i := 0; i < 6 && len(p.P.Rumours) < 2; i++ {
			c := &Conv{A: marta, B: bram}
			w.buildConv(c)
			if c.Ev == nil {
				continue
			}
			for _, l := range c.Lines {
				l.Who.Say(l.Text, 3)
				ticks(20)
			}
			w.overhear(c)
		}
		ticks(10)
		shot("ru1_overheard")
		w.rumour(marta)
		w.Messages = nil
		g.UI.open(&JournalMenu{tab: jtRumours})
		ticks(4)
		shot("ru2_rumours_page")
	case "fishing":
		// a line in the Wend, a bite, a fish on, and the bestiary page
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		g.Set.SimpleFishing = false
		w.Clock = float64(int(w.Clock/1440))*1440 + 7*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		bx, by, wx, _, ok := w.bankIn(0)
		if !ok {
			return fmt.Errorf("no bank")
		}
		x, y := tileCenter(bx, by)
		w.Teleport(p, w.Over, x, y)
		p.Dir = DirRight
		if wx < bx {
			p.Dir = DirLeft
		}
		g.Cam.init = false
		p.Inv.Add(IWorm, 50)
		ticks(30)
		w.Messages = nil
		shot("fi0_bank")
		g.fishT = 30
		ticks(30)
		shot("fi1_float")
		for i := 0; i < 400 && g.fight == nil; i++ {
			g.fishT = 0.0001
			ticks(1)
		}
		if g.fight == nil {
			return fmt.Errorf("no bite")
		}
		shot("fi2_bite")
		g.In.SetAction(e.AInteract, true)
		ticks(1)
		g.In.SetAction(e.AInteract, true)
		for i := 0; i < 50 && g.fight != nil; i++ {
			ticks(1)
		}
		shot("fi3_reeling")
		for i := 0; i < 6000 && g.fight != nil; i++ {
			g.In.SetAction(e.AInteract, g.fight.Run <= 0 && g.fight.Tension < 0.75)
			p.St = p.MaxSt
			ticks(1)
		}
		g.In.SetAction(e.AInteract, false)
		ticks(2)
		shot("fi4_landed")
		for k, n := range p.P.Angling {
			fmt.Println("landed:", k, n.Best, "oz")
		}
		g.UI.open(&JournalMenu{tab: jtBestiary})
		ticks(2)
		m := g.UI.top().(*JournalMenu)
		for i, si := range m.beasts {
			if si < 0 && w.fishNote(Fishes[-1-si].Key) != nil {
				m.l.sel = i
			}
		}
		ticks(2)
		shot("fi5_bestiary")
	case "pond":
		// a stew pond marked out, half dug, filled and stocked, and its post
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 11*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		m := w.Over
		found := false
		for ty := 30; ty < m.H-6 && !found; ty++ {
			for tx := 20; tx < 40 && !found; tx++ {
				if m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) {
					continue
				}
				cx, cy := tileCenter(tx, ty)
				w.Teleport(p, m, cx, cy)
				p.Dir = DirDown
				_, _, why := w.pondSite(p)
				found = why == ""
			}
		}
		if !found {
			return fmt.Errorf("no pond site")
		}
		p.Inv.Add(IPondStakes, 1)
		p.Inv.Add(ISpade, 1)
		fmt.Println(w.MarkPond(p))
		pond := w.Ponds[0]
		g.Cam.init = false
		ticks(30)
		w.Messages = nil
		shot("po0_marked")
		for i := 0; i < pondDigSpits/2; i++ {
			p.St = p.MaxSt
			w.DigPond(p, pond)
		}
		w.placePond(pond)
		ticks(5)
		shot("po1_half_dug")
		for i := 0; i < pondDigSpits; i++ {
			p.St = p.MaxSt
			w.DigPond(p, pond)
		}
		for _, k := range []string{"tench", "roach", "carp"} {
			pond.water().Fish[fishIdx(k)] = FishStock{Adult: 8, Age: 4, Cond: 1}
		}
		w.Teleport(p, m, float64((pond.TX+1)*TS+TS/2), float64((pond.TY+pondH+1)*TS+TS/2))
		p.Dir = DirUp
		g.Cam.init = false
		ticks(30)
		w.Messages = nil
		shot("po2_pond")
		g.UI.open(&PondMenu{Pond: pond})
		ticks(2)
		shot("po3_pond_menu")
	case "pen":
		// a fenced pen with a gate, trough and hutch, and rabbits in it
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 11*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		m := w.Over
		ec := w.eco()
		px, py, found := 0, 0, false
		for y := 30; y < m.H-10 && !found; y++ {
			for x := 20; x < m.W-12 && !found; x++ {
				ok := true
				for yy := y - 1; yy <= y+4 && ok; yy++ {
					for xx := x - 1; xx <= x+6 && ok; xx++ {
						ok = m.At(xx, yy) == TGrass && m.Walkable(xx, yy) && m.BldAt(xx, yy) < 0 && w.objAtTile(m, xx, yy) == nil && !w.objAt(m, xx, yy)
					}
				}
				if ok {
					px, py, found = x, y, true
				}
			}
		}
		if !found {
			return fmt.Errorf("no room")
		}
		for yy := py - 1; yy <= py+4; yy++ {
			for xx := px - 1; xx <= px+6; xx++ {
				if xx > px-1 && xx < px+6 && yy > py-1 && yy < py+4 {
					continue
				}
				kit := IHurdle
				if yy == py-1 {
					kit = IPalisade
				}
				if yy == py+4 && xx == px+2 {
					kit = IGateKit
				}
				w.makePenPiece(m, kit, xx, yy)
			}
		}
		tr := w.makePenPiece(m, ITrough, px+4, py+1)
		tr.Stage, tr.Items[ICarrot] = 8, 6
		w.refreshPenPiece(tr)
		w.makePenPiece(m, IHutch, px, py)
		n := 0
		for _, a := range append([]*Animal(nil), ec.Animals...) {
			if n < 3 && a.alive() && Species[a.Sp].Key == "rabbit" {
				w.retireActorOf(a.ID)
				ec.Capture(a.ID)
				c := &Captive{Rec: a.ID, PenX: px + 1, PenY: py + 1, Since: w.Day(), Owner: p.ID}
				w.Captives = append(w.Captives, c)
				w.showCaptive(c)
				n++
			}
		}
		w.Teleport(p, m, float64((px+2)*TS+TS/2), float64((py+6)*TS+TS/2))
		p.Dir = DirUp
		g.Cam.init = false
		ticks(60)
		w.Messages = nil
		shot("pe0_pen")
		fmt.Println(strings.Join(w.penReport(m, px+1, py+1), " | "))
	case "fences":
		// the fence benchmark: two pens sharing a wall (T-junctions), every
		// kind of fence, gates shut and open, a garden paling with a
		// crossing, animals, the cottages and stalls nearby
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 11*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		m := w.Over
		ox, oy, found := 0, 0, false
		for y := 30; y < m.H-12 && !found; y++ {
			for x := 20; x < m.W-14 && !found; x++ {
				ok := true
				for yy := y; yy <= y+10 && ok; yy++ {
					for xx := x; xx <= x+12 && ok; xx++ {
						o := w.objAtTile(m, xx, yy)
						ok = m.At(xx, yy) == TGrass && m.Walkable(xx, yy) && m.BldAt(xx, yy) < 0 && (o == nil || o.Kind == OFlowers || o.Kind == OGrass)
					}
				}
				if ok {
					ox, oy, found = x, y, true
				}
			}
		}
		if !found {
			return fmt.Errorf("no room for the benchmark")
		}
		fmt.Println("benchmark at", ox, oy, "of", m.W, m.H)
		for _, o := range append([]*Object(nil), m.Objects...) {
			if (o.Kind == OFlowers || o.Kind == OGrass) && o.TX >= ox && o.TX <= ox+12 && o.TY >= oy && o.TY <= oy+10 {
				w.RemoveObject(o)
			}
		}
		put := func(id ItemID, x, y int) *Object {
			o := w.makePenPiece(m, id, ox+x, oy+y)
			w.refreshPenPiece(o)
			return o
		}
		for x := 0; x <= 6; x++ {
			put(IRailFence, x, 0)
			if x != 3 {
				put(IRailFence, x, 4)
			}
		}
		for y := 1; y <= 3; y++ {
			put(IRailFence, 0, y)
			put(IRailFence, 6, y)
		}
		put(IGateKit, 3, 4)
		for x := 7; x <= 11; x++ {
			put(IPalisade, x, 0)
		}
		for y := 0; y <= 4; y++ {
			put(IStoneWall, 12, y)
		}
		put(IPlankFence, 7, 4)
		put(IPlankFence, 8, 4)
		gate := put(IGateKit, 9, 4)
		gate.Stage = 1
		w.setBlock(gate, -1)
		put(IIronRailing, 10, 4)
		put(IIronRailing, 11, 4)
		for x := 0; x <= 6; x++ {
			put(IPicketFence, x, 8)
		}
		for y := 6; y <= 10; y++ {
			if y != 8 {
				put(IPicketFence, 3, y)
			}
		}
		for x := 8; x <= 11; x++ {
			put(IHurdle, x, 8)
		}
		put(IHutch, 1, 1)
		tr := put(ITrough, 4, 2)
		tr.Stage, tr.Items[ICarrot] = 8, 6
		w.refreshPenPiece(tr)
		ec := w.eco()
		n := 0
		for _, an := range append([]*Animal(nil), ec.Animals...) {
			if n < 4 && an.alive() && (Species[an.Sp].Key == "rabbit" || Species[an.Sp].Key == "hedgehog") {
				w.retireActorOf(an.ID)
				ec.Capture(an.ID)
				px, py := ox+1+n%2*7, oy+2
				c := &Captive{Rec: an.ID, PenX: px, PenY: py, Since: w.Day(), Owner: p.ID}
				w.Captives = append(w.Captives, c)
				w.showCaptive(c)
				n++
			}
		}
		w.Teleport(p, m, float64((ox+6)*TS+TS/2), float64((oy+6)*TS+TS/2))
		p.Dir = DirUp
		g.Cam.init = false
		ticks(60)
		w.Messages = nil
		shot("fb0_fences")
		CurrentSeason = 3
		ticks(2)
		shot("fb1_fences_winter")
		CurrentSeason = w.Season()
		w.ToggleGate(p, gate)
		ticks(2)
		shot("fb2_gate_shut")
	case "birds":
		// the birds in sight: by the houses, over the meadow, at the river
		// and in the woods, on a spring morning; then a few put up
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != 0 {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 8*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		m := w.Over
		// the spots: count trees, water and houses about each tile
		type spot struct{ x, y, trees, water, houses, grass int }
		best := map[string]spot{}
		score := map[string]func(s spot) int{
			"houses": func(s spot) int { return s.houses*4 + s.trees + s.grass/8 },
			"meadow": func(s spot) int { return s.grass - s.houses*30 - s.water*3 + min(s.trees, 6)*2 },
			"river":  func(s spot) int { return min(s.water, 40)*2 + s.grass/4 - s.houses*10 },
			"woods":  func(s spot) int { return s.trees*3 - s.houses*20 - s.water },
		}
		for y := 12; y < m.H-12; y += 3 {
			for x := 12; x < m.W-12; x += 3 {
				if !m.Walkable(x, y) || m.BldAt(x, y) >= 0 {
					continue
				}
				sp := spot{x: x, y: y}
				for yy := y - 6; yy <= y+6; yy++ {
					for xx := x - 9; xx <= x+9; xx++ {
						t := m.At(xx, yy)
						switch {
						case t.IsWater():
							sp.water++
						case m.BldAt(xx, yy) >= 0:
							sp.houses++
						case t == TGrass:
							sp.grass++
						}
					}
				}
				for _, o := range m.Objects {
					if o.Kind == OTree && abs(o.TX-x) <= 9 && abs(o.TY-y) <= 6 {
						sp.trees++
					}
				}
				for k, f := range score {
					if b, ok := best[k]; !ok || f(sp) > f(b) {
						best[k] = sp
					}
				}
			}
		}
		for i, k := range []string{"houses", "meadow", "river", "woods"} {
			sp := best[k]
			w.LiveBirds, w.lbFilled = nil, false
			w.Teleport(p, m, float64(sp.x*TS+TS/2), float64(sp.y*TS+TS/2))
			p.Dir = DirUp
			g.Cam.init = false
			ticks(300)
			w.Messages = nil
			fmt.Println(k, "at", sp.x, sp.y, w.liveBirdCensusLine())

			shot(fmt.Sprintf("bd%d_%s", i, k))
		}
		// walk at them: they go
		ticks(2)
		var near *LiveBird
		for _, b := range w.LiveBirds {
			if b.State != lbFly && b.State != lbSoar && (near == nil || dist(b.X, b.Y, p.X, p.Y) < dist(near.X, near.Y, p.X, p.Y)) {
				near = b
			}
		}
		if near != nil {
			w.Teleport(p, m, near.X+TS, near.Y+TS/2)
			ticks(12)
			shot("bd4_put_up")
		}
		// feeding: seed scattered, a table and a feeder by the houses
		{
			sp := best["meadow"]
			w.LiveBirds, w.lbFilled = nil, false
			w.Teleport(p, m, float64(sp.x*TS+TS/2), float64(sp.y*TS+TS/2))
			tx, ty := p.TileXY()
			var feeders []*Object
			for dy := 1; dy < 5 && len(feeders) < 2; dy++ {
				for dx := -3; dx <= 3 && len(feeders) < 2; dx += 3 {
					x, y := tx+dx, ty+dy
					if m.Walkable(x, y) && m.BldAt(x, y) < 0 && w.objAtTile(m, x, y) == nil {
						id := IBirdTable
						if len(feeders) == 1 {
							id = IHangingFeeder
						}
						o := w.makePenPiece(m, id, x, y)
						o.Items[IBirdSeed] = 6
						feeders = append(feeders, o)
					}
				}
			}
			p.Inv.Add(IBirdSeed, 2)
			p.Dir = DirDown
			w.Teleport(p, m, p.X, p.Y+2*TS)
			w.ScatterSeed(p)
			w.Teleport(p, m, p.X, p.Y-4*TS)
			ticks(60 * 50)
			fmt.Println("feeding", w.liveBirdCensusLine())
			shot("bd6_feeding")
		}
		// dusk: the owls
		w.Clock = float64(int(w.Clock/1440))*1440 + 21.5*60
		w.LiveBirds, w.lbFilled = nil, false
		sp := best["woods"]
		w.Teleport(p, m, float64(sp.x*TS+TS/2), float64(sp.y*TS+TS/2))
		ticks(200)
		fmt.Println("dusk", w.liveBirdCensusLine())
		shot("bd5_dusk")
	case "climb":
		// jumping a hurdle (in the air), up a tree, and the drop
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 10*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		m := w.Over
		// a lone tree with open grass round it
		var tree *Object
		for _, o := range m.Objects {
			if _, ok := climbable(o); !ok || o.Art.Plant == plantPine {
				continue
			}
			ok := true
			for _, q := range m.Objects {
				if q != o && q.Kind == OTree && abs(q.TX-o.TX) <= 6 && abs(q.TY-o.TY) <= 4 {
					ok = false
					break
				}
			}
			for dx := -5; dx <= 1 && ok; dx++ {
				ok = m.At(o.TX+dx, o.TY+1) == TGrass && m.Walkable(o.TX+dx, o.TY+1)
			}
			if ok {
				tree = o
				break
			}
		}
		if tree == nil {
			return fmt.Errorf("no tree")
		}
		w.makePenPiece(m, IHurdle, tree.TX-2, tree.TY+1)
		x, y := tileCenter(tree.TX-4, tree.TY+1)
		w.Teleport(p, m, x, y)
		p.Dir = DirRight
		g.Cam.init = false
		ticks(30)
		fmt.Println("jump:", w.Jump(p, true))
		ticks(9)
		shot("cl0_jump")
		ticks(60)
		p.Dir = DirUp
		x, y = tileCenter(tree.TX, tree.TY+1)
		w.Teleport(p, m, x, y)
		p.St = p.MaxSt
		msg := ""
		for k := 0; k < 10 && p.InTree == 0; k++ {
			msg = w.ClimbTree(p, tree)
			p.St = p.MaxSt
		}
		fmt.Println("climb:", msg)
		ticks(20)
		shot("cl1_up_the_tree")
		w.ClimbDown(p)
		// the mounts: a horse, a pony, a donkey (packed) and a mule
		{
			x, y := w.openMeadow(60, 40, 12, 5)
			cx, cy := tileCenter(x+5, y+3)
			w.Teleport(p, m, cx, cy)
			gil := w.ByName["Gil Barrow"]
			for k := mHorse; k <= mMule; k++ {
				p.Coins += mountKinds[k].Price
				w.BuyMount(gil, k)
			}
			i := 0
			for _, a := range w.Actors {
				if a.Horse != nil && a.Horse.Owner == p.ID {
					a.Map = m
					a.X, a.Y = cx-3*TS+float64(i)*2*TS, cy-TS
					a.Horse.HomeX, a.Horse.HomeY = a.X, a.Y
					a.Dir = DirLeft
					if a.Horse.Kind == mDonkey {
						a.Horse.Pack = true
					}
					i++
				}
			}
			g.Cam.init = false
			ticks(20)
			shot("cl4_mounts")
		}
		// the sinking mud by the river, and someone in it
		if ms := m.mireSpots(); len(ms) > 0 {
			c := ms[0][0]
			x, y := tileCenter(c[0], c[1]+2)
			w.Teleport(p, m, x, y)
			p.Dir = DirUp
			g.Cam.init = false
			ticks(30)
			shot("cl2_mud_ahead")
			x, y = tileCenter(c[0], c[1])
			w.Teleport(p, m, x, y)
			p.Sink = 0.7
			ticks(10)
			shot("cl3_in_the_mud")
		}
	case "wild":
		// a camp by the water: reeds and finds about, a lean-to, a fire,
		// the hand-made list, and kneeling to drink
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 17*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		m := w.Over
		for d := 0; d < 6; d++ {
			w.wildFindsDay()
		}
		var reed *Object
		for _, o := range m.Objects {
			if o.Name == "Reeds" && !o.Hidden {
				reed = o
				break
			}
		}
		if reed == nil {
			return fmt.Errorf("no reeds")
		}
		// a dry spot a few tiles back from the reeds
		tx, ty := reed.TX, reed.TY
		for r := 2; r < 8; r++ {
			found := false
			for _, d := range [][2]int{{0, r}, {r, 0}, {-r, 0}, {0, -r}} {
				x, y := reed.TX+d[0], reed.TY+d[1]
				if m.At(x, y) == TGrass && m.Walkable(x, y) && m.Walkable(x+3, y) && w.objAtTile(m, x, y) == nil && w.objAtTile(m, x+3, y) == nil && waterNear(m, x, y, 1) == 0 {
					tx, ty, found = x, y, true
					break
				}
			}
			if found {
				break
			}
		}
		w.makePenPiece(m, ILeanTo, tx, ty)
		w.placeCampfire(m, tx+3, ty, 6*60)
		x, y := tileCenter(tx+1, ty)
		w.Teleport(p, m, x+10, y)
		p.Dir = DirRight
		g.Cam.init = false
		ticks(30)
		shot("wi0_camp")
		x, y = tileCenter(reed.TX, reed.TY)
		w.Teleport(p, m, x, y+TS)
		p.Dir = DirUp
		g.Cam.init = false
		ticks(20)
		shot("wi1_reeds")
		for _, id := range []ItemID{IFibre, IReed, IFirewood, IFlint, IPlantFibre, IStraightBranch, IWithy, IDryGrass} {
			p.Inv.Add(id, 6)
		}
		p.Inv.Add(IEmptyFlask, 2)
		p.Inv.Add(IScraper, 1)
		p.Inv.Add(IWood, 2)
		g.UI.open(&CraftMenu{St: StHand})
		ticks(5)
		shot("wi2_by_hand")
		// the primitive tools shelf, a recipe that needs a tool
		cm := g.UI.top().(*CraftMenu)
		cm.cat = 2
		ticks(3)
		shot("wi2b_tools")
		cm.cat = 0
		cm.search = "cup"
		ticks(3)
		shot("wi2c_cup")
		g.UI.reset()
		// what the land leaves lying about, near the woods
		for _, o := range m.Objects {
			if o.Name == "Hazel shoots" && !o.Hidden {
				x, y := tileCenter(o.TX, o.TY+1)
				w.Teleport(p, m, x, y+6)
				p.Dir = DirUp
				g.Cam.init = false
				ticks(20)
				shot("wi2d_hazel")
				break
			}
		}
		// a camp made by hand, round the lean-to
		{
			used := map[[2]int]bool{}
			place := func(id ItemID, dx, dy int) *Object {
				for r := 0; r < 8; r++ {
					for yy := -r; yy <= r; yy++ {
						for xx := -r; xx <= r; xx++ {
							x, y := tx+dx+xx, ty+dy+yy
							if used[[2]int{x, y}] || !m.Walkable(x, y) || m.At(x, y) != TGrass || m.BldAt(x, y) >= 0 || w.objAtTile(m, x, y) != nil || w.objAt(m, x, y) {
								continue
							}
							used[[2]int{x, y}] = true
							return w.makePenPiece(m, id, x, y)
						}
					}
				}
				return nil
			}
			if o := place(ITentKit, -4, 0); o == nil {
				return fmt.Errorf("no room for the camp")
			}
			place(IWorkbenchKit, 1, -3)
			if rack := place(IDryRackKit, 6, -1); rack != nil {
				rack.Items[IFish] = 4
				rack.Art = single(paintDryRack(4), 18, 34)
			}
			if sign := place(ISignKit, -2, 3); sign != nil {
				sign.Name = "Rowan's camp"
			}
			place(ICairnKit, 7, 2)
			place(IReedMat, 2, 2)
			place(IBarkBox, 0, 3)
			place(IRainCoverKit, -7, 2)
			x, y := tileCenter(tx, ty+5)
			w.Teleport(p, m, x, y)
			p.Dir = DirUp
			g.Cam.init = false
			w.Messages = nil
			ticks(30)
			shot("wi2e_camp")
		}

		if sx, sy, sd, ok := func() (float64, float64, int, bool) {
			for dy := -6; dy <= 6; dy++ {
				for dx := -6; dx <= 6; dx++ {
					x, y := reed.TX+dx, reed.TY+dy
					if m.Walkable(x, y) && !m.At(x, y).IsWater() && m.At(x, y-1).IsWater() {
						cx, cy := tileCenter(x, y)
						return cx, cy, DirUp, true
					}
				}
			}
			return 0, 0, 0, false
		}(); ok {
			w.Teleport(p, m, sx, sy)
			p.Dir = sd
			p.P.Needs.Thirst = 40
			g.Cam.init = false
			ticks(10)
			if it := w.FindInteract(p); it != nil {
				wx, wy, _ := w.waterAhead(p)
				fmt.Println("at the water:", it.Label, "->", w.AtTheWater(p), "risk", w.waterRisk(m, wx, wy), "pond", m.pond != nil && m.pond[wy*m.W+wx], waterNear(m, wx, wy, 3))
			}
			ticks(10)
			shot("wi3_at_the_water")
		}
		// a privy beside a house
		if pv := w.ObjectsOf(m, OPrivy); len(pv) > 0 {
			o := pv[0]
			w.Teleport(p, m, o.X+TS, o.Y+TS)
			p.Dir = DirLeft
			p.P.Relief = 80
			g.Cam.init = false
			ticks(400)
			shot("wi4_privy")
			p.P.Relief = 0
		}
		// speaking aloud in the square
		{
			x, y := w.openMeadow(60, 40, 10, 6)
			px, py := tileCenter(x+2, y+3)
			w.Teleport(p, m, px, py)
			p.Dir = DirRight
			marta, bram := w.ByName["Marta Hollis"], w.ByName["Bram Ironvale"]
			w.Teleport(marta, m, px+3*TS, py)
			w.Teleport(bram, m, px+2*TS, py+TS)
			g.Cam.init = false
			ticks(5)
			bar := &SayBar{}
			g.UI.open(bar)
			ticks(2)
			_, l1 := w.SpeakAloud(p, "Marta, how are you?", VSay)
			_, l2 := w.SpeakAloud(p, "Does anyone know where Gil is?", VSay)
			bar.log = append(append(bar.log, l1...), l2...)
			bar.line = []rune("Bram, is the forge hot today")
			ticks(3)
			shot("wi5_speaking")
			g.UI.reset()
			// a cat in your arms, a baby in her mother's
			cat := w.SpawnPet(m, p.X+16, p.Y, PetCat, 0)
			cat.Pet.Owner, cat.Pet.Trust = p.ID, 60
			w.LiftLittle(p, cat)
			var mother, father *Actor
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Spouse != 0 && a.NPC.Pron == "she" && w.AgeOf(a) < 45 {
					mother, father = a, w.actorByID(a.NPC.Spouse)
					break
				}
			}
			if mother != nil && father != nil {
				baby := w.Birth(mother, father)
				w.Teleport(mother, m, p.X+3*TS, p.Y)
				w.Teleport(baby, m, p.X+3*TS, p.Y+8)
				mother.NPC.Act, mother.Sleeping = nil, false
				w.cuddleTick()
			}
			ticks(10)
			shot("wi6_carrying")
			w.SetDownLittle(p)
			// a goshawk on the fist, then flying
			p.Inv.Add(IGauntlet, 1)
			p.Coins += 100
			w.BuyHawk(1)
			ticks(5)
			shot("wi7_hawk_on_fist")
			p.P.Hawk.Stage = 4
			w.HawkDo("Cast her off")
			ticks(40)
			shot("wi8_hawk_flying")
		}
	case "build":
		// build mode: the panel, a fence going up beside another, and a
		// refusal with its reason
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 11*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		m := w.Over
		ox, oy, found := 0, 0, false
		for y := 30; y < m.H-8 && !found; y++ {
			for x := 20; x < m.W-10 && !found; x++ {
				ok := true
				for yy := y; yy <= y+5 && ok; yy++ {
					for xx := x; xx <= x+7 && ok; xx++ {
						o := w.objAtTile(m, xx, yy)
						ok = m.At(xx, yy) == TGrass && m.Walkable(xx, yy) && m.BldAt(xx, yy) < 0 && (o == nil || o.Kind == OFlowers || o.Kind == OGrass) && w.othersLand(p, m, xx, yy) == nil
					}
				}
				if ok {
					ox, oy, found = x, y, true
				}
			}
		}
		if !found {
			return fmt.Errorf("no room")
		}
		for _, o := range append([]*Object(nil), m.Objects...) {
			if (o.Kind == OFlowers || o.Kind == OGrass) && o.TX >= ox && o.TX <= ox+7 && o.TY >= oy && o.TY <= oy+5 {
				w.RemoveObject(o)
			}
		}
		p.Inv.Add(IRailFence, 6)
		p.Inv.Add(IHurdle, 4)
		p.Inv.Add(IHammer, 1)
		p.Inv.Add(IWood, 6)
		p.Inv.Add(IStone, 8)
		w.Teleport(p, m, float64((ox+3)*TS+TS/2), float64((oy+4)*TS+TS/2))
		p.Dir = DirUp
		bm := &BuildMenu{}
		g.UI.open(bm)
		ticks(2)
		bm.cat = 2
		for i, id := range bm.entries(g) {
			if id == IRailFence {
				bm.sel = i
			}
		}
		for x := 1; x <= 3; x++ {
			fmt.Println(g.BuildAt(IRailFence, ox+x, oy+1, DirDown))
		}
		fmt.Println(g.BuildAt(IStoneWall, ox+5, oy+1, DirDown))
		if g.skipTo > 0 {
			w.Clock = g.skipTo
			g.skipTo = 0
		}
		bm.cx, bm.cy = ox+4, oy+1
		g.Cam.init = false
		ticks(30)
		w.Messages = nil
		shot("bm0_build")
		// on the road
		for d := 1; d < 8; d++ {
			if t := m.At(ox+3, oy+4+d); t == TCobble || t == TDirt {
				bm.cx, bm.cy = ox+3, oy+4+d
				break
			}
		}
		bm.cx, bm.cy = ox+3, oy+3
		p.Inv.Take(IRailFence, p.Inv.Count(IRailFence))
		p.Inv.Take(IWood, p.Inv.Count(IWood))
		ticks(2)
		shot("bm1_missing")
		ok, why, _ := w.buildCheck(p, IRailFence, m, bm.cx, bm.cy)
		fmt.Println(ok, why)
	case "plans":
		// a cottage from plan to finished, and build mode's preview of one
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 11*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		m := w.Over
		d := prefabByKey("cottage")
		x, y, found := 0, 0, false
		for yy := 40; yy < m.H-d.H-3 && !found; yy++ {
			for xx := 30; xx < m.W-d.W-3 && !found; xx++ {
				if m.At(xx, yy) != TGrass {
					continue
				}
				p.X, p.Y = float64((xx+d.W/2)*TS+TS/2), float64((yy+d.H+2)*TS+TS/2)
				if ok, _ := w.planCheck(p, d, m, xx, yy); ok {
					x, y, found = xx, yy, true
				}
			}
		}
		if !found {
			return fmt.Errorf("nowhere to build")
		}
		w.Teleport(p, m, p.X, p.Y)
		p.Dir = DirUp
		bm := &BuildMenu{}
		g.UI.open(bm)
		ticks(2)
		bm.cat = 9
		bm.sel = 0
		bm.cx, bm.cy = x, y
		g.Cam.init = false
		ticks(30)
		w.Messages = nil
		shot("pl0_preview")
		fmt.Println(g.BuildAt(prefabEntry(0), x, y, DirDown))
		g.UI.reset()
		pj := w.Projects[0]
		pj.Have[IWood], pj.Have[IStone], pj.Have[IWheat] = 30, 16, 12
		ticks(2)
		shot("pl1_marked")
		for i, h := range []float64{6, 14, 12, 7.5} {
			w.work(pj, h, "Rowan")
			ticks(2)
			w.Messages = nil
			shot(fmt.Sprintf("pl%d_stage", i+2))
		}
		w.work(pj, 1, "Rowan")
		ticks(30)
		w.Messages = nil
		shot("pl6_done")
	case "arts":
		// a training post, and the journal's Arts page after some lessons
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 11*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		rhea := w.ByName["Captain Rhea Stonehart"]
		rhea.NPC.R(p.ID).Aff = 30
		lantern := styleByKey("lantern")
		for d := 0; d < 12; d++ {
			p.St, p.HP = p.MaxSt, p.MaxHP
			fmt.Println(g.TakeLesson(rhea, lantern))
			w.Clock = g.skipTo
			g.skipTo = 0
			g.skipDone()
			fmt.Println(w.Messages[len(w.Messages)-1].Text)
			w.Clock = float64(int(w.Clock/1440)+1)*1440 + 11*60
		}
		for _, a := range w.Actors {
			if a.NPC != nil && a.Kind == KNPC && a.NPC.Role == RoleInnkeeper {
				fmt.Println(w.AskAboutTeachers(a))
			}
		}
		m := w.Over
		px, py, found := 0, 0, false
		for y := 40; y < m.H-10 && !found; y++ {
			for x := 40; x < m.W-12 && !found; x++ {
				ok := true
				for yy := y - 2; yy <= y+2 && ok; yy++ {
					for xx := x - 3; xx <= x+3 && ok; xx++ {
						ok = m.At(xx, yy) == TGrass && m.Walkable(xx, yy) && m.BldAt(xx, yy) < 0 && w.objAtTile(m, xx, yy) == nil && !w.objAt(m, xx, yy)
					}
				}
				if ok {
					px, py, found = x, y, true
				}
			}
		}
		if !found {
			return fmt.Errorf("no room")
		}
		w.makePenPiece(m, ITrainingPost, px+1, py)
		w.Teleport(p, m, float64(px*TS+TS/2), float64(py*TS+TS/2))
		p.Dir = DirRight
		p.St, p.HP = p.MaxSt, p.MaxHP
		g.Cam.init = false
		ticks(30)
		w.Messages = nil
		shot("ar0_post")
		jm := &JournalMenu{tab: jtArts}
		g.UI.open(jm)
		ticks(2)
		jm.l.sel = 1
		ticks(1)
		shot("ar1_arts")
	case "hermit":
		// a hermit's home at each stage
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 10*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		var who *Actor
		for _, a := range w.Actors {
			if n := a.NPC; n != nil && n.Role != RoleChild && n.Spouse == 0 && len(n.Children) == 0 && n.Age >= 30 && n.Role != RoleInnkeeper {
				who = a
				break
			}
		}
		if who == nil {
			return fmt.Errorf("nobody to live apart")
		}
		who.NPC.Tr.Social = 0.1
		w.foundDwelling(who, w.settleMotive(who))
		d := w.dwellingOf(who)
		if d == nil {
			return fmt.Errorf("no site")
		}
		x, y := tileCenter(d.TX, d.TY+3)
		w.Teleport(who, w.Over, x+20, y-6)
		who.NPC.Frozen = true
		for st := 0; st < len(dwellStages); st++ {
			d.Stage, d.Timber = st, dwellStages[st].Timber
			w.placeDwelling(d)
			w.Teleport(p, w.Over, x-3*TS, y-TS)
			g.Cam.init = false
			ticks(40)
			w.Messages = nil
			ticks(1)
			shot(fmt.Sprintf("he%d_%s", st, dwellStages[st].Kind))
		}
	case "bestiary":
		// a warren and its rabbits, then the bestiary
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 10*60
		var home *Object
		for _, o := range w.Over.Objects {
			if o.Kind == OAnimalHome && o.Var == int(HomeWarren) && w.treesNear(o.TX, o.TY-1, 1) == 0 {
				home = o
				break
			}
		}
		if home == nil {
			return fmt.Errorf("no warren in the valley")
		}
		w.Teleport(p, w.Over, home.X-TS, home.Y+2*TS)
		g.Cam.init = false
		ticks(90)
		shot("be0_warren_alone")
		// the warren's own rabbits come out (its real ones)
		out := 0
		for _, an := range w.Eco.Animals {
			if out < 3 && an.alive() && an.Home != 0 && w.homeObjs[an.Home] == home && !w.Eco.youngAtHome(an) {
				a := w.SpawnWild(w.Over, home.X+float64(out*2-1)*TS, home.Y+float64(out%2)*TS*0.7, WildRabbit)
				a.Wild.Rec = an.ID
				w.recLook(a, an)
				out++
			}
		}
		ticks(30)
		w.homeLook(home)
		shot("be1_warren")
		w.beastDiscover("deer", "seen")
		w.beastDiscover("wolf", "heard")
		w.beastWitness("deer", "Saw two does with fawns at the edge of the North Woods.")
		w.Messages = nil
		jm := &JournalMenu{tab: jtBestiary}
		g.UI.open(jm)
		ticks(2)
		jm.l.sel = 4 // rabbit, alphabetically
		ticks(2)
		shot("be2_bestiary")
		jm.l.sel = 1
		ticks(2)
		shot("be3_bestiary_heard")
		jm.l.sel = 6
		ticks(2)
		shot("be4_bestiary_deer")
	case "grinder":
		// the knife-grinder's day in the square
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.SeasonDay() != grinderDay || w.Season() != 0 {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 8.5*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Cloud = 0.2
		for i := 0; i < 240*60; i++ {
			w.Step(1.0 / 60)
			if w.grindstone != nil && i%60 == 0 {
				busy := 0
				for c := range w.grindServed {
					if c.NPC.Act != nil && c.NPC.Act.Label == "having a knife ground" && c.NPC.Act.I >= 2 {
						busy++
					}
				}
				if busy >= 2 {
					break
				}
			}
		}
		if o := w.grindstone; o != nil {
			w.Teleport(p, w.Over, o.X+2*TS, o.Y+2*TS)
			p.Dir = DirLeft
			g.Cam.init = false
			ticks(40)
			w.grindSparks(20)
			ticks(3)
			shot("gr1_knife_grinder")
		} else {
			fmt.Println("no grindstone")
		}
	case "evening":
		// a summer evening sitting out, then the watch at midnight
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != 1 || w.IsRestDay() {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 18.4*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Cloud, w.Weather.Wind = 0.1, 0.2
		found := false
		for i := 0; i < 90*60 && !found; i++ {
			w.Step(1.0 / 60)
			if i%60 != 0 {
				continue
			}
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "sitting out on the doorstep" && a.NPC.Act.I >= 2 {
					w.Teleport(p, w.Over, a.X+TS, a.Y+2*TS)
					p.Dir = DirUp
					found = true
					break
				}
			}
		}
		g.Cam.init = false
		ticks(40)
		shot("ev1_sitting_out")
		for w.Hour() < 23.9 {
			w.Step(1.0 / 60)
		}
		if a := w.theWatch(); a != nil {
			w.Teleport(p, w.Over, a.X+2*TS, a.Y+TS)
			p.Dir = DirLeft
			g.Cam.init = false
			for int(w.Hour()) != 0 {
				w.Step(1.0 / 60)
			}
			ticks(20)
			shot("ev2_the_watch")
		} else {
			fmt.Println("no watch out")
		}
	case "gale":
		// an autumn gale, and the windfall the morning after
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != 2 {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 14*60
		w.applySeason(true)
		w.SetWeather(WStorm)
		w.Weather.Forced = true
		w.Weather.Rain, w.Weather.Wind, w.Weather.Cloud = 1, 1, 1
		w.Teleport(p, w.Over, 58*TS, 47*TS)
		g.Cam.init = false
		for i := 0; i < 5*60; i++ {
			w.Step(1.0 / 60)
		}
		ticks(150)
		shot("gl1_gale")
		w.SetWeather(WClear)
		w.Weather.Rain, w.Weather.Wind, w.Weather.Cloud = 0, 0.2, 0.2
		for w.Hour() > 1 {
			w.Step(1.0 / 60)
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 8.5*60
		if left := w.windfallLeft(); len(left) > 0 {
			o := left[0]
			w.Teleport(p, w.Over, o.X+TS, o.Y+TS)
			p.Dir = DirLeft
			g.Cam.init = false
			ticks(30)
			shot("gl2_windfall")
		}
	case "midsummer":
		// Midsummer Eve: the fire in the square, dancing, a leap
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != 1 || w.SeasonDay() != festivalDay {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 19.8*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Cloud = 0
		for i := 0; i < 80*60; i++ {
			w.Step(1.0 / 60)
		}
		if fire := w.festFire(); fire != nil {
			w.Teleport(p, w.Over, fire.X-2*TS, fire.Y+TS)
			p.Dir = DirRight
			g.Cam.init = false
			ticks(60)
			shot("ms1_midsummer_fire")
			w.Teleport(p, w.Over, fire.X-2.5*TS, fire.Y-8)
			w.LeapFire(p, fire)
			ticks(16)
			shot("ms2_leap")
		} else {
			fmt.Println("no fire")
		}
	case "hay":
		// haymaking: the long grass in June, the scythes, the haycocks
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != 1 || w.SeasonDay() != hayFromDay {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 7.5*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Cloud = 0.1
		w.Weather.Outlook = OutFair
		w.applyHay()
		f := w.HayField
		cx, cy := tileCenter(f[0]+f[2]/2, f[1]+f[3])
		w.Teleport(p, w.Over, cx, cy)
		p.Dir = DirUp
		g.Cam.init = false
		ticks(40)
		shot("hy1_long_grass")
		for i := 0; i < 100*60 && !w.hayMownThisYear(); i++ {
			w.Step(1.0 / 60)
		}
		ticks(30)
		shot("hy2_mowing")
		for i := 0; i < 400*60 && !w.hayMownThisYear(); i++ {
			w.Step(1.0 / 60)
		}
		for w.Hour() < 14 {
			w.Step(1.0 / 60)
		}
		ticks(30)
		shot("hy3_raking")
		w.Clock = float64(int(w.Clock/1440))*1440 + 1440 + 15*60
		w.applyHay()
		w.Weather.Outlook = OutFair
		for _, k := range w.Actors {
			if k.NPC != nil && isChild(k) {
				w.Teleport(k, w.Over, cx, cy-TS)
				w.SetActivity(k, w.planHayPlay(k))
			}
		}
		for i := 0; i < 20*60; i++ {
			w.Step(1.0 / 60)
		}
		w.Teleport(p, w.Over, cx, cy)
		g.Cam.init = false
		ticks(30)
		shot("hy4_haycocks")
	case "derby":
		// the Wend Derby: rods along the bank, then the weigh-in
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != derbySeason || w.SeasonDay() != derbyDay {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 6.6*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Cloud = 0.2
		for i := 0; i < 200*60; i++ {
			w.Step(1.0 / 60)
		}
		if d := w.derby; d != nil && d.table != nil {
			w.Teleport(p, w.Over, d.table.X+2*TS, d.table.Y+TS)
			p.Dir = DirLeft
			g.Cam.init = false
			ticks(40)
			shot("db1_derby")
			p.Coins += 20
			w.EnterDerby(w.derbyHost())
			p.Inv.Add(ISalmon, 1)
			p.P.DerbyBest, p.P.DerbyFish = 150, ISalmon
			for w.Hour() < derbyTo+0.05 {
				w.Step(1.0 / 60)
			}
			ticks(20)
			shot("db2_weigh_in")
		} else {
			fmt.Println("no derby table")
		}
	case "heat":
		// a scorcher: the children paddle, the grown-ups find shade
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != 1 || !w.scorcher(w.dayIndex()) || w.IsRestDay() || w.SeasonDay() == festivalDay {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 12.5*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Cloud = 0
		w.Weather.Outlook = OutFair
		for i := 0; i < 110*60; i++ {
			w.Step(1.0 / 60)
		}
		shotAt := func(label, name string) {
			for k := 0; k < 120*60; k++ {
				w.Step(1.0 / 60)
				if k%60 != 0 {
					continue
				}
				for _, a := range w.Actors {
					if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == label && a.NPC.Act.I >= 2 {
						k = 1 << 30
						break
					}
				}
			}
			for _, a := range w.Actors {
				tx, ty := a.TileXY()
				roofed := false
				for dy := 0; dy <= 4; dy++ {
					roofed = roofed || w.Over.BldAt(tx, ty+dy) >= 0
				}
				if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == label && a.Map == w.Over && a.NPC.Act.I >= 2 {
					_ = roofed
					// stand somewhere a roof won't hide you
					for _, d := range [][2]float64{{2, 1}, {-2, 1}, {-2, 0}, {2, -1}} {
						px, py := a.X+d[0]*TS, a.Y+d[1]*TS
						ok := true
						for dy := 0; dy <= 4; dy++ {
							ok = ok && w.Over.BldAt(int(px)/TS, int(py)/TS+dy) < 0
						}
						if ok {
							w.Teleport(p, w.Over, px, py)
							p.Dir = DirLeft
							if d[0] < 0 {
								p.Dir = DirRight
							}
							break
						}
					}
					g.Cam.init = false
					ticks(40)
					shot(name)
					return
				}
			}
			fmt.Println("nobody", label)
		}
		shotAt("paddling in the river", "ht1_paddling")
		shotAt("resting in the shade", "ht2_shade")
		// out in the open in plate: the HUD says so
		p.P.Equip[SlotBody] = IPlateArmour
		w.Teleport(p, w.Over, 56*TS, 46*TS)
		if x, y, ok := w.openGround(p, 15); ok {
			w.Teleport(p, w.Over, x, y)
		}
		g.Cam.init = false
		ticks(4000)
		shot("ht3_in_the_sun")
	case "picnic":
		// a summer Restday afternoon out on the meadow
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != 1 || !w.IsRestDay() {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 12.4*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Cloud = 0
		for i := 0; i < 50*60; i++ {
			w.Step(1.0 / 60)
		}
		for _, o := range w.picnics {
			w.Teleport(p, w.Over, o.X+3*TS, o.Y+TS)
			p.Dir = DirLeft
			break
		}
		g.Cam.init = false
		ticks(40)
		shot("pc1_picnic")
	case "service":
		// Restday morning at the Chapel of the Dawn
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440)+1)*1440 + 8.9*60
		for !w.IsRestDay() {
			w.Clock += 1440
		}
		w.SetWeather(WClear)
		for w.Hour() < serviceStart+0.25 {
			w.Step(1.0 / 60)
		}
		if ch := w.BuildingByKind(BChapel); ch != nil {
			x, y := w.insidePoint(ch)
			w.Teleport(p, ch.Map, x, y)
			p.Dir = DirUp
		}
		g.Cam.init = false
		ticks(60)
		shot("sv1_restday_service")
	case "tale":
		// an autumn evening at the Kettle: a tale by the fire
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != 2 {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 19*60
		w.applySeason(true)
		inn := w.BuildingByKind(BTavern)
		hearth := w.objIn(inn, OHearth)
		n := 0
		for _, a := range w.Actors {
			if a.NPC != nil && !isChild(a) && a.NPC.Role != RoleInnkeeper && a.NPC.Role != RoleCook && n < 4 {
				w.Teleport(a, hearth.Map, hearth.X+float64(n-2)*TS, hearth.Y+2*TS+float64(n%2)*20)
				w.SetActivity(a, newAct(ActTavern, "having a drink", waitS(30)))
				n++
			}
		}
		w.Teleport(p, hearth.Map, hearth.X+TS, hearth.Y+3*TS)
		p.Dir = DirUp
		for i := 0; i < 60*60; i++ {
			w.Step(1.0 / 60)
			told := false
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "telling a tale by the fire" && a.NPC.Act.I >= 5 && a.BubbleT > 2 {
					told = true
				}
			}
			if told {
				break
			}
		}
		g.Cam.init = false
		ticks(10)
		shot("ta1_fireside_tale")
	case "flood":
		// the Wend over its banks after a spring soaking
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		s := w.ObjectsOf(w.Over, OFishSpot)[0]
		sx, sy := s.SpotPos(0)
		x, y := sx+3*TS, sy
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(20)
		shot("fl1_before")
		// first light the next morning: mist lying on the water
		w.Clock = float64(int(w.Clock/1440)+1)*1440 + 12*60
		rise, _ := w.sunTimes()
		w.Clock = float64(int(w.Clock/1440))*1440 + (rise+0.2)*60
		w.SetWeather(WClear)
		w.Weather.Wind, w.Weather.Cloud = 0.1, 0
		for i := 0; i < 20*60; i++ {
			w.Step(1.0 / 60)
		}
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(30)
		shot("fl0_river_mist")
		w.SetWeather(WRain)
		w.Weather.Forced = true
		for i := 0; i < 6*60 && !w.flooding(); i++ {
			w.Weather.Rain = 1
			for k := 0; k < 60; k++ {
				w.Step(1.0 / 60)
			}
		}
		for i := 0; i < 90*60; i++ {
			w.Step(1.0 / 60)
		}
		w.Weather.Rain = 0.3
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(30)
		shot("fl2_flood")
	case "longnight":
		// the longest night: lanterns round the square, sky lanterns rising
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Season() != 3 || w.SeasonDay() != festivalDay {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 19.6*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Cloud, w.Weather.Wind = 0, 0.25
		for i := 0; i < 20*60; i++ {
			w.Step(1.0 / 60)
		}
		if fire := w.longnightFire(); fire != nil {
			w.Teleport(p, w.Over, fire.X, fire.Y+2*TS)
			p.Dir = DirUp
			for i := 0; i < 6; i++ {
				w.skyLantern(w.Over, fire.X+w.amb().FRange(-60, 60), fire.Y-10)
				for k := 0; k < 90; k++ {
					w.Step(1.0 / 60)
				}
			}
		}
		g.Cam.init = false
		ticks(30)
		shot("ln1_longnight")
	case "games":
		// children's games: a kite on a breezy afternoon, stones skimmed on the Wend
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440)+1)*1440 + 14*60
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Wind = 0.7
		var kids []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && isChild(a) && !a.Removed {
				kids = append(kids, a)
			}
		}
		if len(kids) < 2 {
			break
		}
		k := kids[0]
		act := w.planKite(k)
		if act == nil {
			break
		}
		act.Interruptible = false
		w.SetActivity(k, act)
		for i := 0; i < 30*60 && act.I < 3; i++ {
			w.Step(1.0 / 60)
		}
		w.Teleport(p, w.Over, k.X+2*TS, k.Y+TS)
		p.Dir = DirLeft
		g.Cam.init = false
		ticks(40)
		shot("ga1_kite")
		// summer: skimming stones
		for w.Season() != 1 {
			w.Clock += 1440
		}
		w.applySeason(true)
		w.Weather.Wind = 0.2
		s := w.ObjectsOf(w.Over, OFishSpot)[1]
		sx, sy := s.SpotPos(0)
		k2 := kids[1]
		w.Teleport(k2, w.Over, sx, sy)
		sk := w.planSkimStones(k2)
		if sk == nil {
			break
		}
		sk.Interruptible = false
		w.SetActivity(k2, sk)
		for i := 0; i < 20*60; i++ {
			w.Step(1.0 / 60)
			n := 0
			for _, pt := range w.Parts {
				if pt.Kind == PSplash {
					n++
				}
			}
			if n >= 6 {
				break
			}
		}
		w.Teleport(p, w.Over, k2.X+3*TS, k2.Y+TS)
		g.Cam.init = false
		ticks(4)
		shot("ga2_skimming_stones")
	case "sheep":
		// Gil's flock on the meadow, then shearing morning
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		fl := w.flock()
		if len(fl) == 0 {
			break
		}
		hx, hy := fl[0].Pet.HomeX, fl[0].Pet.HomeY
		w.Teleport(p, w.Over, hx+3*TS, hy+2*TS)
		p.Dir = DirLeft
		g.Cam.init = false
		ticks(120)
		shot("sh1_flock")
		for w.Season() != 0 || w.SeasonDay() != shearFrom || w.IsRestDay() {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 8*60
		w.SetWeather(WClear)
		gil := w.ByName["Gil Barrow"]
		for i := 0; i < 3*60*60 && w.flockToShear() > flockSize-3; i++ {
			w.Step(1.0 / 60)
		}
		for i := 0; i < 40*60; i++ {
			w.Step(1.0 / 60)
			if gil.NPC.Act != nil && gil.NPC.Act.I%2 == 1 && gil.Anim == AnFarm {
				break
			}
		}
		w.Teleport(p, w.Over, gil.X+3*TS, gil.Y+TS)
		g.Cam.init = false
		ticks(20)
		shot("sh2_shearing")
	case "crier":
		// half past nine: the news cried by the well
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440)+1)*1440 + 9*60
		for w.WeekDay() != marketWeekDay {
			w.Clock += 1440
		}
		w.SetWeather(WClear)
		var crier *Actor
		for i := 0; i < 90*60 && crier == nil; i++ {
			w.Step(1.0 / 60)
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "crying the news" && a.NPC.Act.I >= 6 && a.BubbleT > 0 {
					crier = a
				}
			}
		}
		if crier != nil {
			w.Teleport(p, w.Over, crier.X+2*TS, crier.Y+TS)
			p.Dir = DirLeft
			g.Cam.init = false
			ticks(20)
			shot("cr1_town_crier")
		}
	case "washday":
		// Moonday: the washing out on the lines, then the rain catching it
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440)+1)*1440 + 6*60
		for w.WeekDay() != washDay || w.Season() == 3 {
			w.Clock += 1440
		}
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Wind = 0.5
		for w.Hour() < 9.6 {
			w.Step(1.0 / 60)
		}
		var line *Object
		for _, o := range w.ObjectsOf(w.Over, OWashLine) {
			if o.Stage == 1 && (line == nil || o.Name == "Fairweather Cottage") {
				line = o
			}
		}
		if line != nil {
			w.Teleport(p, w.Over, line.X+2*TS, line.Y+2*TS)
			p.Dir = DirLeft
			g.Cam.init = false
			ticks(70)
			shot("wd1_washday")
			for _, o := range w.ObjectsOf(w.Over, OWashLine) {
				if o.Name != "Vacant Cottage" && o.Stage == 0 {
					w.hangOut(o)
				}
			}
			w.SetWeather(WRain)
			w.Weather.Rain = 1
			for i := 0; i < 50; i++ {
				w.Step(1.0 / 60)
			}
			// whoever's running for a line
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "bringing in the washing" {
					if o := w.homeLine(a); o != nil && o.Stage == 1 {
						w.Teleport(p, w.Over, o.X+2*TS, o.Y+2*TS)
						for i := 0; i < 600 && dist(a.X, a.Y, o.X, o.Y) > 4*TS; i++ {
							w.Step(1.0 / 60)
						}
						break
					}
				}
			}
			g.Cam.init = false
			ticks(30)
			shot("wd2_rain_on_the_washing")
			// the worms come up in the wet grass
			x, y := tileCenter(62, 60)
			w.Teleport(p, w.Over, x, y)
			for i := 0; i < 90*60; i++ {
				w.Step(1.0 / 60)
			}
			if ws := w.ObjectsOf(w.Over, OWorm); len(ws) > 0 {
				w.Teleport(p, w.Over, ws[0].X+TS, ws[0].Y)
				p.Dir = DirLeft
			}
			g.Cam.init = false
			ticks(30)
			shot("wd3_worms")
		}
	case "blossom":
		// spring: petals drifting from the apple trees
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		var tree *Object
		for _, o := range w.Over.Objects {
			if o.Kind == OTree && o.Var%5 == 3 && !o.Hidden {
				clear := true
				for dy := -4; dy <= 4; dy++ {
					for dx := -4; dx <= 4; dx++ {
						if w.Over.BldAt(o.TX+dx, o.TY+dy) >= 0 {
							clear = false
						}
					}
				}
				if clear {
					tree = o
					break
				}
			}
		}
		if tree != nil {
			w.Teleport(p, w.Over, tree.X+50, tree.Y+30)
			g.Cam.init = false
			ticks(240)
			shot("b1_blossom")
		}
		// ducks on the Wend
		if ds := func() []*Actor {
			var out []*Actor
			for _, a := range w.Actors {
				if a.Wild != nil && a.Wild.Kind == WildDuck && !a.Removed {
					out = append(out, a)
				}
			}
			return out
		}(); len(ds) > 0 {
			d := ds[0]
			w.Teleport(p, w.Over, d.X+5*TS, d.Y+2*TS)
			p.Dir = DirLeft
			g.Cam.init = false
			ticks(120)
			shot("b2_ducks")
		}
		// a skein of geese going over, north-west for the summer
		x, y := tileCenter(60, 47)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		w.flySkein(p)
		ticks(400)
		shot("b3_geese")
		// autumn: apples on the same trees
		for w.Season() != 2 {
			w.Clock += 1440
		}
		w.applySeason(true)
		w.syncApples()
		if tree != nil {
			w.Teleport(p, w.Over, tree.X+40, tree.Y+24)
			p.Dir = DirLeft
			g.Cam.init = false
			ticks(60)
			shot("b4_apples")
			w.Teleport(p, w.Over, tree.X+6, tree.Y+20)
			p.Dir = DirUp
			w.Toast(w.PickApples(p, tree), 0xd0e8a0)
			ticks(20)
			shot("b5_picked")
		}
		// a clear morning late in the autumn: hoarfrost on the grass
		for w.Season() != 2 || w.SeasonDay() != 8 {
			w.Clock += 1440
		}
		rise, _ := w.sunTimes()
		w.Clock = float64(int(w.Clock/1440))*1440 + (rise+0.7)*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Forced = true
		w.Weather.Cloud = 0
		if fl := w.flock(); len(fl) > 0 {
			w.Teleport(p, w.Over, fl[0].Pet.HomeX, fl[0].Pet.HomeY+2*TS)
		}
		w.Messages = nil
		g.Cam.init = false
		ticks(60)
		shot("b6_frost")
	case "market":
		// the plaza on a market morning, and your own stall
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		p.Coins = 60
		for _, id := range []ItemID{IPumpkinPie, IStrawberryTart, IHoney, IApple, IFlowers, IFish} {
			p.Inv.Add(id, 5)
		}
		g.UI.open(&StallMenu{})
		ticks(2)
		shot("m1_stall_menu")
		w.RentStall(p)
		m := &StallMenu{laying: true}
		g.UI.reset()
		g.UI.open(m)
		ticks(2)
		for _, id := range []ItemID{IPumpkinPie, IStrawberryTart, IHoney, IApple, IFlowers, IFish} {
			w.SetOut(p, id, 4)
		}
		ticks(2)
		shot("m2_laying_out")
		g.UI.reset()
		w.StepBehind(p)
		g.Cam.init = false
		o := w.commonStallObj()
		for i := 0; i < 6*60*60; i++ {
			w.Step(1.0 / 60)
			w.StepBehind(p)
			near := false
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == stallLabel && dist(a.X, a.Y, o.X, o.Y) < TS && a.BubbleT > 0 {
					near = true
				}
			}
			if near {
				break
			}
		}
		ticks(10)
		shot("m3_customer")
		g.UI.open(&StallMenu{})
		ticks(2)
		shot("m4_takings")
		g.UI.reset()
		// a Starday: market day in the square
		for w.WeekDay() != marketWeekDay {
			w.Clock += 1440
		}
		w.Clock = float64(w.Day()-1)*1440 + 8*60
		w.SetWeather(WClear)
		for w.Hour() < 11 {
			w.Step(1.0 / 60)
		}
		mx, my := tileCenter(60, 47)
		w.Teleport(p, w.Over, mx, my)
		p.Dir = DirDown
		g.Cam.init = false
		ticks(40)
		shot("m5_market_day")
	case "happenings":
		// a cat stuck up a tree, and a lost ring glinting in the grass
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 9.2 {
			w.Step(1.0 / 60)
		}
		w.clearHappening()
		w.catUpTree()
		if h := w.Happening; h != nil {
			kid := w.actorByID(h.Who)
			kid.NPC.Act = nil
			for i := 0; i < 90*60 && w.happeningFor(kid) != nil; i++ {
				w.Step(1.0 / 60)
				if tx, ty := kid.TileXY(); iabs(tx-h.TX) <= 1 && iabs(ty-h.TY) <= 2 {
					break
				}
			}
			x, y := tileCenter(h.TX, h.TY+3)
			w.Teleport(p, w.Over, x-30, y)
			p.Dir = DirUp
			g.Cam.init = false
			ticks(40)
			shot("h1_cat_up_tree")
		}
		w.clearHappening()
		w.loseRing()
		if h := w.Happening; h != nil {
			x, y := tileCenter(h.TX, h.TY+2)
			w.Teleport(p, w.Over, x, y)
			p.Dir = DirUp
			g.Cam.init = false
			ticks(30)
			shot("h2_lost_ring")
		}
	case "crops":
		// the allotment in late summer: pumpkins, strawberries, beans
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock += float64(DaysPerSeason) * 1440
		w.applySeason(true)
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		a := w.Allotment
		kinds := []int{2, 3, 4, 1}
		i := 0
		for ty := a[1]; ty < a[1]+a[3]; ty++ {
			for tx := a[0]; tx < a[0]+a[2]; tx++ {
				if w.cropAt(w.Over, tx, ty) != nil {
					continue
				}
				k := kinds[i%len(kinds)]
				i++
				c := w.put(w.Over, OCrop, tx, ty, 0, 0, nil)
				c.Var, c.Owner, c.Planted = k, p, true
				c.Stage = 1 + (tx+ty)%3
				c.Growth = float64(c.Stage)
				c.Art = cropArt(k, c.Stage)
			}
		}
		x, y := tileCenter(a[0]+a[2]/2, a[1]+a[3]+1)
		w.Teleport(p, w.Over, x, y)
		p.Dir = DirUp
		g.Cam.init = false
		ticks(30)
		shot("c1_garden_crops")
		// first light: the crows come down; then a scarecrow
		w.Teleport(p, w.Over, x, y+8*TS)
		for k := 0; k < 30; k++ {
			w.crowsDay()
			found := false
			for _, o := range w.Over.Objects {
				if o.Kind == OCrow {
					found = true
				}
			}
			if found {
				break
			}
		}
		w.Teleport(p, w.Over, x-5*TS, y-2*TS)
		p.Dir = DirRight
		g.Cam.init = false
		ticks(30)
		shot("c2_crows_in_the_rows")
		p.Inv.Add(IScarecrow, 1)
		w.Teleport(p, w.Over, x, y)
		p.Dir = DirRight
		w.PutUpScarecrow(p)
		p.Dir = DirUp
		ticks(30)
		shot("c3_scarecrow")
	case "ballad":
		// Lark sings about you at the Kettle
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 20 {
			w.Step(1.0 / 60)
		}
		p.P.Kills, p.P.Rank = 14, 1
		w.AddFame(20)
		lark := w.ByName["Lark"]
		w.Teleport(p, lark.Map, lark.X-30, lark.Y+30)
		g.Cam.init = false
		ticks(20)
		for i := 0; i < 40; i++ {
			lark.BubbleT = 0
			if w.bardSings(lark) {
				break
			}
		}
		ticks(30)
		shot("b1_ballad")
	case "storm":
		// a thunderstorm: lightning takes a tree and fires the grass
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 17 {
			w.Step(1.0 / 60)
		}
		w.SetWeather(WStorm)
		w.Weather.Forced = true
		for i := 0; i < 30*60; i++ {
			w.Step(1.0 / 60)
		}
		x, y := tileCenter(40, 40)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(70)
		if t := w.lightningStrike(); t != nil {
			w.Teleport(p, w.Over, (p.X+t.X)/2, (p.Y+t.Y)/2+60)
			g.Cam.init = false
			ticks(9)
			shot("st1_lightning")
			ticks(120)
			shot("st2_struck_tree_burning")
		}
	case "moon":
		// the square at night under a full moon and a new one; the calendar
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for i, ph := range []int{4, 0} {
			for moonPhaseOf(w.dayIndex()) != ph {
				w.Clock += 1440
			}
			day := float64(int(w.Clock / 1440))
			w.Clock = day*1440 + 22.5*60
			w.applySeason(true)
			w.SetWeather(WClear)
			w.Weather.Cloud, w.Weather.Rain = 0, 0
			x, y := tileCenter(60, 47)
			w.Teleport(p, w.Over, x, y)
			p.Dir = DirDown
			g.Cam.init = false
			ticks(70)
			shot("mo" + itoa(i+1) + "_" + strings.ReplaceAll(moonNames[ph], " ", "_"))
		}
		g.UI.open(&JournalMenu{tab: 2})
		ticks(3)
		shot("mo3_calendar")
		g.UI.reset()
		// folk going home at dusk with their lights
		day := float64(int(w.Clock/1440)) + 1
		for moonPhaseOf(int(day)+w.DayOffset) != 0 {
			day++
		}
		w.Clock = day*1440 + 19.5*60
		for w.Hour() < 21 {
			w.Step(1.0 / 60)
		}
		best, bn := p, -1
		for _, a := range w.Actors {
			if a.NPC == nil || a.Map != w.Over || !a.Moving || a.Held != HTorch {
				continue
			}
			n := 0
			for _, b := range w.Actors {
				if b.NPC != nil && b.Map == w.Over && b.Held == HTorch && dist(a.X, a.Y, b.X, b.Y) < 8*TS {
					n++
				}
			}
			if n > bn {
				best, bn = a, n
			}
		}
		w.Teleport(p, w.Over, best.X, best.Y+40)
		g.Cam.init = false
		ticks(40)
		shot("mo4_lights_home")
		// a summer dusk by the river: bats out after moths, frogs starting up
		for w.Season() != 1 {
			w.Clock += 1440
		}
		w.Clock = float64(int(w.Clock/1440))*1440 + 12*60
		_, set := w.sunTimes()
		w.Clock = float64(int(w.Clock/1440))*1440 + (set+0.3)*60
		w.applySeason(true)
		w.SetWeather(WClear)
		w.Weather.Cloud, w.Weather.Rain, w.Weather.Wind = 0, 0, 0.1
		s := w.ObjectsOf(w.Over, OFishSpot)[0]
		x, y := s.SpotPos(0)
		w.Teleport(p, w.Over, x+2*TS, y)
		p.Dir = DirLeft
		g.Cam.init = false
		for i := 0; i < 8*60; i++ {
			w.Step(1.0 / 60)
		}
		for i := 0; i < 6; i++ {
			w.EmitAmb(w.Over, PBat, p.X+w.amb().FRange(-5, 5)*TS, p.Y+w.amb().FRange(-4, 3)*TS, 0, 1, 0)
		}
		ticks(20)
		shot("mo5_bats_at_dusk")
		// the next evening: the lamplighter on the round
		w.Clock = float64(int(w.Clock/1440)+1)*1440 + 12*60
		_, set = w.sunTimes()
		w.Clock = float64(int(w.Clock/1440))*1440 + (set-0.9)*60
		w.SetWeather(WClear)
		w.Weather.Cloud, w.Weather.Rain, w.Weather.Fog = 0, 0, 0
		var lighter *Actor
		for i := 0; i < 70*60 && lighter == nil; i++ {
			w.Step(1.0 / 60)
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == "lighting the lamps" && a.NPC.Act.I >= 9 {
					lighter = a
				}
			}
		}
		if lighter != nil {
			for i := 0; i < 20*60 && lighter.Moving; i++ {
				w.Step(1.0 / 60)
			}
			w.Teleport(p, w.Over, lighter.X+3*TS, lighter.Y+TS)
			p.Dir = DirLeft
			g.Cam.init = false
			ticks(30)
			shot("mo6_lamplighter")
		}
	case "goats":
		// your yard with a nanny goat or two and the hens
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		for _, b := range w.Buildings {
			if b.Name == "Vacant Cottage" {
				b.Owner = p
			}
		}
		p.Coins = 500
		w.BuyGoat(p)
		w.BuyGoat(p)
		w.BuyHen(p)
		w.BuyHen(p)
		if b := w.petHome(); b != nil {
			ox, oy := b.Outside()
			x, y := tileCenter(ox, oy+3)
			w.Teleport(p, b.Map, x, y)
		}
		for i := 0; i < 20*60; i++ {
			w.Step(1.0 / 60)
		}
		p.Dir = DirUp
		g.Cam.init = false
		ticks(70)
		shot("gt1_goats_in_the_yard")
	case "camp":
		// a night under the stars by the travellers' campfire
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 21.5 {
			w.Step(1.0 / 60)
		}
		for _, a := range w.Actors {
			if a.Mon != nil {
				a.Removed = true
			}
		}
		var fire *Object
		for _, o := range w.Over.Objects {
			if o.Kind == OCampfire {
				fire = o
			}
		}
		if fire != nil {
			w.Teleport(p, w.Over, fire.X+40, fire.Y+6)
			p.Inv.Add(IBedroll, 1)
			w.Toast(w.UnrollBedroll(p), 0xd0e0c0)
			if o := w.bedrollObj(); o != nil {
				g.UI.open(&SleepMenu{Bed: o})
				g.Cam.init = false
				ticks(70)
				shot("c1_bed_down")
				g.UI.reset()
				w.SitOn(p, o, 0)
				ticks(20)
				shot("c2_asleep_by_the_fire")
				w.StandUp(p)
				p.Inv.Add(IFish, 2)
				p.Inv.Add(IRabbitMeat, 1)
				g.UI.open(&CampfireMenu{Fire: fire})
				ticks(3)
				shot("c3_campfire_menu")
				g.UI.reset()
				g.UI.open(&CraftMenu{Obj: fire, St: StCampfire})
				ticks(3)
				shot("c4_cook_on_the_fire")
			}
		}
	case "wolfhunt":
		// a wolf pack at a fresh kill at the edge of the woods
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 15 {
			w.Step(1.0 / 60)
		}
		w.Admin.Cheats[CheatInvisible] = true
		for _, a := range w.Actors {
			if a.Mon != nil || a.Wild != nil || a.Pet != nil {
				a.Removed = true
			}
		}
		mx, my := w.openMeadow(8, 14, 12, 5)
		x, y := tileCenter(mx+1, my+2)
		wf := w.SpawnWolf(w.Over, x, y, false, false, false)
		w.SpawnWolf(w.Over, x-30, y+20, false, false, false)
		w.SpawnWolf(w.Over, x-10, y-24, false, false, false)
		wf.Mon.hungerT = 0
		w.SpawnWild(w.Over, x+220, y, WildRabbit)
		w.Teleport(p, w.Over, x+60, y+400)
		for i := 0; i < 120*60 && wf.Mon.kill == nil; i++ {
			w.Step(1.0 / 60)
		}
		if k := wf.Mon.kill; k != nil {
			for i := 0; i < 12*60; i++ {
				w.Step(1.0 / 60)
			}
			w.Teleport(p, w.Over, k.X, k.Y+120)
		}
		p.Dir = DirUp
		g.Cam.init = false
		ticks(70)
		shot("wh1_wolves_at_a_kill")
	case "prints":
		// trails in the snow across the square, and mud after rain
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock += float64(3*DaysPerSeason) * 1440
		w.applySeason(true)
		w.SetWeather(WClear)
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		walk := func(a *Actor, tx0, ty0, tx1, ty1 int, step float64) {
			x0, y0 := tileCenter(tx0, ty0)
			x1, y1 := tileCenter(tx1, ty1)
			w.Teleport(a, w.Over, x0, y0)
			d := dist(x0, y0, x1, y1)
			for t := 0.0; t < d; t += step {
				a.X, a.Y = x0+(x1-x0)*t/d, y0+(y1-y0)*t/d
				w.Step(1.0 / 60)
			}
		}
		walk(p, 52, 47, 62, 41, 1.5)
		walk(p, 62, 41, 66, 48, 1.5)
		if d := w.SpawnWild(w.Over, 0, 0, WildDeer); d != nil {
			walk(d, 50, 40, 58, 49, 2)
		}
		x, y := tileCenter(58, 45)
		w.Teleport(p, w.Over, x, y)
		p.Dir = DirDown
		g.Cam.init = false
		ticks(70)
		shot("f1_snow_trails")
		walk(p, 38, 40, 46, 46, 1.5)
		if d := w.SpawnWild(w.Over, 0, 0, WildRabbit); d != nil {
			walk(d, 36, 47, 46, 41, 2)
		}
		g.Cam.init = false
		ticks(70)
		for _, a := range w.Actors {
			a.breathT = 0 // everyone breathes out together, for the picture
		}
		p.Dir = DirRight
		ticks(14)
		shot("f1b_snow_grass")
		// spring rain on the field paths
		w.Clock += float64(DaysPerSeason) * 1440
		w.applySeason(true)
		w.Prints = nil
		w.SetWeather(WRain)
		for i := 0; i < 60*60; i++ {
			w.Step(1.0 / 60)
		}
		w.SetWeather(WClear)
		var path [2]int
		for ty := 20; ty < w.Over.H-20 && path[0] == 0; ty++ {
			for tx := 20; tx < w.Over.W-30; tx++ {
				run := 0
				for k := 0; k < 8 && w.Over.At(tx+k, ty) == TDirt && w.Over.BldAt(tx+k, ty-3) < 0 && w.Over.BldAt(tx+k, ty+4) < 0 && w.Over.BldAt(tx+k, ty) < 0; k++ {
					run++
				}
				if run == 8 {
					path = [2]int{tx, ty}
					break
				}
			}
		}
		walk(p, path[0], path[1], path[0]+7, path[1], 1.5)
		w.Teleport(p, w.Over, float64(path[0]*TS+TS*4), float64(path[1]*TS+TS*3))
		p.Dir = DirUp
		g.Cam.init = false
		ticks(70)
		shot("f2_mud")
		// the square while it's still raining: puddles with rings
		w.SetWeather(WRain)
		for i := 0; i < 20*60; i++ {
			w.Step(1.0 / 60)
		}
		x, y = tileCenter(60, 46)
		w.Teleport(p, w.Over, x, y)
		p.Dir = DirDown
		g.Cam.init = false
		ticks(70)
		shot("f3_puddles_rain")
	case "snow":
		// a winter afternoon: snowmen, and a snowball fight
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock += float64(3*DaysPerSeason) * 1440
		w.applySeason(true)
		w.SetWeather(WClear)
		for w.Hour() < 13 {
			w.Step(1.0 / 60)
		}
		kids := []*Actor{}
		for _, a := range w.Actors {
			if a.NPC != nil && isChild(a) && !a.Removed {
				kids = append(kids, a)
			}
		}
		for i, k := range kids {
			x, y := tileCenter(56+i*4, 46)
			w.Teleport(k, w.Over, x, y)
			k.NPC.Act = nil
			w.buildSnowman(k)
			k.Y += 20
		}
		x, y := tileCenter(60, 49)
		w.Teleport(p, w.Over, x, y)
		p.Dir = DirUp
		g.Cam.init = false
		ticks(10)
		if len(kids) > 0 {
			w.ThrowSnowball(p, kids[0])
			if len(kids) > 1 {
				w.ThrowSnowball(kids[1], p)
			}
		}
		ticks(8)
		shot("w1_snow_day")
		// a few days on: the shallows have frozen and the children slide
		for w.SeasonDay() < iceFromDay {
			w.Clock += 1440
		}
		w.applyIce()
		var ice [2]int
		bd := 1e9
		for _, i := range w.shallows {
			tx, ty := int(i)%w.Over.W, int(i)/w.Over.W
			if w.Over.At(tx, ty) == TIce && w.Over.At(tx, ty+1) == TIce && w.Over.At(tx, ty-1) == TIce {
				if d := float64((tx-26)*(tx-26) + (ty-49)*(ty-49)); d < bd {
					ice, bd = [2]int{tx, ty}, d
				}
			}
		}
		for i, k := range kids {
			k.NPC.Act = nil
			w.SetActivity(k, w.planIcePlay(k))
			x, y := tileCenter(ice[0], ice[1]+i)
			w.Teleport(k, w.Over, x, y)
		}
		for i := 0; i < 4*60; i++ {
			w.Step(1.0 / 60)
		}
		x, y = tileCenter(ice[0]+3, ice[1])
		w.Teleport(p, w.Over, x, y)
		p.Dir = DirLeft
		g.Cam.init = false
		ticks(40)
		shot("w2_frozen_river")
		// ice fishing: Wen over his hole at a bank spot, you over yours
		for _, s := range w.ObjectsOf(w.Over, OFishSpot) {
			tx, ty, _, frozen := w.fishSpotIce(s)
			if !frozen {
				continue
			}
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Role == RoleFisher {
					w.placeIceHole(w.Over, tx, ty, a)
					sx, sy := s.SpotPos(0)
					w.Teleport(a, w.Over, sx, sy)
					act := newAct(ActWork, "fishing", w.iceFisherSteps(a, s)...)
					act.Interruptible = false
					w.SetActivity(a, act)
				}
			}
			// you a couple of tiles out on the ice
			for _, dy := range []int{2, -2, 3, -3} {
				if w.Over.At(tx, ty+dy) == TIce && w.Over.At(tx+dirOfSpot(s), ty+dy) == TIce {
					x, y := tileCenter(tx, ty+dy)
					w.Teleport(p, w.Over, x, y)
					p.Dir = DirRight
					if dirOfSpot(s) < 0 {
						p.Dir = DirLeft
					}
					break
				}
			}
			break
		}
		p.Inv.Add(IAxe, 1)
		p.P.Weapon = IAxe
		p.St = p.MaxSt
		w.Toast(w.CutIceHole(p), 0xc8e4f8)
		g.fishT = 30
		g.Cam.init = false
		ticks(100) // past the chopping: rod out over the hole
		shot("w3_ice_fishing")
		g.fishT = 0
	case "traps":
		// a snare with a catch and a full hive beside the cottage
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		m := w.Over
		gx, gy := 44, 70
	find:
		for ty := 30; ty < m.H-5; ty++ {
			for tx := 20; tx < m.W-5; tx++ {
				ok := true
				for dy := -2; dy <= 2 && ok; dy++ {
					for dx := -2; dx <= 5; dx++ {
						if m.At(tx+dx, ty+dy) != TGrass || !m.Walkable(tx+dx, ty+dy) || m.BldAt(tx+dx, ty+dy) >= 0 || w.objAt(m, tx+dx, ty+dy) {
							ok = false
							break
						}
					}
				}
				if ok {
					gx, gy = tx, ty
					break find
				}
			}
		}
		x, y := tileCenter(gx, gy)
		w.Teleport(p, w.Over, x, y)
		p.Inv.Add(ISnare, 1)
		p.Inv.Add(IBeehiveKit, 1)
		set := func(id ItemID) {
			for _, d := range []int{DirRight, DirLeft, DirUp, DirDown} {
				p.Dir = d
				if _, _, ok := w.grassAhead(p); ok {
					w.SetTrap(p, id)
					return
				}
			}
		}
		set(IBeehiveKit)
		w.Teleport(p, w.Over, x+64, y)
		set(ISnare)
		for _, o := range w.Over.Objects {
			if o.Kind == OSnare {
				o.Stage, o.Art = 1, snareImg(true)
			}
			if o.Kind == OHive {
				o.Stage, o.Art = 3, hiveImg(true)
			}
		}
		w.Teleport(p, w.Over, x+32, y+70)
		p.Dir = DirUp
		g.Cam.init = false
		ticks(30)
		shot("t1_snare_and_hive")
	case "daysum":
		// the summary after a night's sleep
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.snapDay()
		p.Coins += 42
		logCatch(p, IFish, 3)
		logCatch(p, IMushroom, 2)
		p.P.GrowSkill("cooking", 1.5)
		w.Grow(p, "vigor", 1, 0)
		w.ByName["Hettie Crumb"].NPC.R(p.ID).Aff += 5
		w.ByName["Gil Barrow"].NPC.R(p.ID).Aff += 4
		lines := w.daySummary()
		lines = append(lines, "Gone off: 2 river trout, 1 milk.", "You dreamt of the Old King of the Wend, turning slow in green water, watching you.")
		g.UI.open(&DaySummaryMenu{Date: WeekDays[w.WeekDay()] + ", " + w.DateString(), Lines: lines})
		ticks(2)
		shot("s1_day_summary")
		g.UI.reset()
	case "works":
		// the works page, the road lamps built, the shrine
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		p.Inv.Add(IIronIngot, 2)
		p.Inv.Add(IFirewood, 3)
		wm := &WorksMenu{}
		wm.msg = w.GiveToWorks(p)
		g.UI.open(wm)
		ticks(2)
		shot("v1_works_menu")
		g.UI.reset()
		wk := w.currentWork()
		for id, n := range workDefFor(wk.Key).Needs {
			wk.Have[id] = n
		}
		w.finishWork(wk)
		for w.Hour() < 21.5 {
			w.Step(1.0 / 60)
		}
		pl := wk.Placed[1]
		x, y := tileCenter(pl[0], pl[1]+2)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(40)
		shot("v2_road_lamps")
		for !w.currentWorkIs("flowers") {
			cw := w.currentWork()
			for id, n := range workDefFor(cw.Key).Needs {
				cw.Have[id] = n
			}
			w.finishWork(cw)
		}
		for _, x := range w.Works {
			if x.Key == "shrine" && len(x.Placed) > 0 {
				sx, sy := tileCenter(x.Placed[0][0], x.Placed[0][1]+2)
				w.Teleport(p, w.Over, sx, sy)
				p.Dir = DirUp
			}
		}
		g.Cam.init = false
		ticks(40)
		shot("v3_shrine")
	case "insects":
		// summer: butterflies by day, moths and glow-worms by night, the log
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock += float64(DaysPerSeason) * 1440
		w.applySeason(true)
		for w.Hour() < 11 {
			w.Step(1.0 / 60)
		}
		w.SetWeather(WClear)
		w.Weather.Rain = 0
		w.bugsAbout()
		near := func(k BugKind) *Actor {
			for _, a := range w.Actors {
				if a.Bug != nil && !a.Removed && a.Bug.Kind == k {
					return a
				}
			}
			return nil
		}
		if b := near(BugCabbageWhite); b != nil {
			w.Teleport(p, w.Over, b.X-30, b.Y+10)
			p.Inv.Add(IBugNet, 1)
			p.FaceToward(b.X, b.Y)
			g.Cam.init = false
			ticks(40)
			shot("i1_butterflies")
		}
		for w.Hour() < 22.5 {
			w.Step(1.0 / 60)
		}
		w.Weather.Rain = 0
		w.bugsAbout()
		if b := near(BugMoth); b != nil {
			w.Teleport(p, w.Over, b.X-30, b.Y+20)
			g.Cam.init = false
			ticks(40)
			shot("i2_moths")
		}
		if b := near(BugGlowWorm); b != nil {
			w.Teleport(p, w.Over, b.X-24, b.Y+16)
			g.Cam.init = false
			ticks(40)
			shot("i3_glowworms")
		}
		logCatch(p, IBugCabbageWhite, 2)
		logCatch(p, IBugMoth, 1)
		g.UI.open(&JournalMenu{tab: jtCodex})
		ticks(2)
		shot("i4_log")
		g.UI.reset()
	case "lock":
		// a locked door at night, and the pick at work
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 23.5 {
			w.Step(1.0 / 60)
		}
		var house *Building
		for _, b := range w.Buildings {
			if b.Kind == BHouse && len(b.Residents) > 0 && b.Map == w.Over && b.Locked {
				house = b
				break
			}
		}
		if house == nil {
			return fmt.Errorf("no locked house at night")
		}
		dx, dy := house.DoorTile(0)
		x, y := tileCenter(dx, dy+1)
		w.Teleport(p, w.Over, x, y)
		p.Dir = DirUp
		p.Inv.Add(ILockpick, 4)
		p.P.Sneaking = true
		g.Cam.init = false
		ticks(30)
		shot("l1_locked_door")
		lm := &LockMenu{Bld: house}
		g.UI.open(lm)
		ticks(2)
		lm.pos = lm.spot
		lm.strike(g)
		ticks(20)
		shot("l2_lockpick")
		g.UI.reset()
	case "dress":
		// a wet morning: cloaks and hoods in the square
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.SetWeather(WRain)
		for w.Hour() < 10.2 {
			w.Step(1.0 / 60)
		}
		w.dressForWeather()
		// wherever the most people have gathered out of the rain
		best, bn := (*Building)(nil), 0
		for _, b := range w.Buildings {
			n := 0
			for _, a := range w.Actors {
				if a.NPC != nil && w.BuildingAt(a.Map, a.X, a.Y) == b {
					n++
				}
			}
			if n > bn {
				best, bn = b, n
			}
		}
		x, y := best.Center()
		w.Teleport(p, best.Map, x, y+16)
		g.Cam.init = false
		ticks(40)
		shot("r1_rain_cloaks")
	case "horsecare":
		// your horse's menu after a brushing
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		p.Coins = horsePrice
		w.BuyHorse(w.ByName["Gil Barrow"])
		h := w.myHorse()
		x, y := tileCenter(60, 46)
		w.Teleport(p, w.Over, x, y)
		h.X, h.Y = x+24, y
		p.Inv.Add(ICarrot, 2)
		hm := &HorseMenu{Horse: h}
		hm.msg = w.BrushHorse(p, h)
		g.Cam.init = false
		ticks(20)
		g.UI.open(hm)
		ticks(2)
		shot("h1_horse_menu")
		g.UI.reset()
	case "gesture":
		// the gesture menu, and a dance at the Kettle
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 20.5 {
			w.Step(1.0 / 60)
		}
		t := w.BuildingByKind(BTavern)
		cx, cy := t.Center()
		w.Teleport(p, t.Map, cx, cy+10)
		g.Cam.init = false
		ticks(30)
		g.UI.open(&GestureMenu{})
		ticks(2)
		shot("e1_gesture_menu")
		g.UI.reset()
		for _, a := range w.Actors {
			if a.NPC != nil && a.Map == t.Map {
				a.NPC.Emo.Happy = 0.6
			}
		}
		w.Gesture(p, GDance)
		ticks(20)
		shot("e2_dance")
		// feelings, touch and the shelves
		g.UI.open(&GestureMenu{tab: 1})
		ticks(2)
		shot("e3_feelings_menu")
		g.UI.reset()
		var near []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && a.Map == t.Map && w.BuildingAt(a.Map, a.X, a.Y) == t && a.NPC.Role != RoleChild && !a.Sleeping {
				near = append(near, a)
			}
		}
		if len(near) >= 3 {
			a := near[0]
			a.Seat = nil
			w.Teleport(a, t.Map, p.X+20, p.Y)
			p.FaceToward(a.X, a.Y)
			a.NPC.R(p.ID).Aff, a.NPC.R(p.ID).Fam = 40, 40
			w.withSomeone(p, a, GHandshake)
			for i, an := range []Anim{AnClap, AnLaugh, AnCheer} {
				if i+1 < len(near) && near[i+1].Seat == nil {
					near[i+1].PlayAnim(an, HNone, 3)
				}
			}
			ticks(10)
			shot("e4_handshake")
			p.PlayAnim(AnCry, HNone, 3)
			a.PlayAnim(AnHug, HNone, 3)
			ticks(10)
			shot("e5_cry_comfort")
			// a villager starts the jig and others join
			for _, a := range near {
				a.Seat, a.AnimLock, a.NPC.Act = nil, 0, nil
				a.NPC.Emo.Happy, a.NPC.Tipsy = 0.8, 0.4
			}
			lead := near[len(near)-1]
			lead.NPC.Tr.Social, lead.NPC.Tr.Cheer = 1, 1
			lead.NPC.Dances = map[string]float64{"jig": 1}
			for i := 0; i < 300 && lead.Anim != AnJig; i++ {
				w.lastDance = -1000
				w.villagersDance(lead)
			}
			p.PlayAnim(AnClap, HNone, 4)
			w.Messages = nil
			ticks(14)
			shot("e6_jig")
		}
	case "emotes":
		// a row of villagers on the green, each showing something
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		w.Clock = float64(int(w.Clock/1440))*1440 + 13*60
		w.Weather.Kind, w.Weather.Forced, w.Weather.Rain = WClear, true, 0
		cx, cy := w.openMeadow(60, 40, 14, 5)
		var who []*Actor
		for _, a := range w.Actors {
			if a.NPC != nil && a.Kind == KNPC && a.NPC.Role != RoleChild && a.Map == w.Over && len(who) < 6 {
				who = append(who, a)
			}
		}
		rows := [][]Anim{{AnCry, AnCheer, AnClap, AnFacepalm, AnCrossArms, AnShrug}, {AnPoint, AnSalute, AnProud, AnFear, AnYawn, AnShy}}
		for k, set := range rows {
			for i, a := range who {
				a.Sleeping, a.Seat, a.NPC.Act = false, nil, nil
				x, y := tileCenter(cx+2+i*2, cy+2)
				w.Teleport(a, w.Over, x, y)
				a.Dir = DirDown
				a.PlayAnim(set[i], HNone, 30)
				a.BubbleT = 0
			}
			x, y := tileCenter(cx+7, cy+3)
			w.Teleport(p, w.Over, x, y+10)
			p.Dir = DirUp
			g.Cam.init = false
			w.Messages = nil
			ticks(12)
			shot(fmt.Sprintf("em%d_row", k+1))
		}
	case "groom":
		// grubby and remarked on, the barber's chair, the wardrobe
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 12 {
			w.Step(1.0 / 60)
		}
		p.P.Needs.Hygiene = 6
		hettie := w.ByName["Hettie Crumb"]
		w.Teleport(p, hettie.Map, hettie.X-26, hettie.Y+6)
		p.FaceToward(hettie.X, hettie.Y)
		g.Cam.init = false
		ticks(30)
		g.UI.Say(hettie, "", w.smellRemark(hettie))
		ticks(30)
		shot("g1_grubby")
		g.UI.reset()
		g.UI.open(&LookMenu{Barber: true, Keeper: w.ByName["Marta Hollis"]})
		ticks(2)
		lm := g.UI.top().(*LookMenu)
		lm.fields[0].set(&lm.look, HairBraid)
		lm.fields[2].set(&lm.look, 2)
		lm.refresh(g)
		ticks(2)
		shot("g2_barber")
		g.UI.reset()
		g.UI.open(&LookMenu{})
		ticks(2)
		lm = g.UI.top().(*LookMenu)
		lm.sel = 1
		lm.fields[0].set(&lm.look, 5)
		lm.fields[1].set(&lm.look, 3)
		lm.refresh(g)
		ticks(2)
		shot("g3_wardrobe")
		g.UI.reset()
	case "drink":
		// an evening at the Kettle, and the morning after
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 20.5 {
			w.Step(1.0 / 60)
		}
		for _, a := range w.Actors {
			if a.NPC != nil && a.Kind == KNPC && w.BuildingAt(a.Map, a.X, a.Y) == w.BuildingByKind(BTavern) {
				w.npcDrinks(a)
				w.npcDrinks(a)
			}
		}
		t := w.BuildingByKind(BTavern)
		cx, cy := t.Center()
		w.Teleport(p, t.Map, cx, cy+10)
		p.Inv.Add(IAle, 6)
		for i := 0; i < 3; i++ {
			g.UseItem(IAle)
		}
		g.Cam.init = false
		ticks(50)
		shot("d1_drunk")
		g.UseItem(IAle)
		g.UseItem(IAle)
		g.UseItem(IAle)
		w.Clock = g.skipTo
		g.skipTo = 0
		g.skipDone()
		g.Cam.init = false
		ticks(20)
		shot("d2_morning_after")
		g.UI.reset()
	case "post":
		// the post box by your door, a recipe letter, the journal's letters
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 9 {
			w.Step(1.0 / 60)
		}
		p.Coins = cottagePrice
		w.BuyCottage(w.ByName["Oswin Pell"])
		hettie := w.ByName["Hettie Crumb"]
		w.thankYouLetter(w.ByName["Gil Barrow"], "those wolves")
		w.Clock += 1440
		w.recipeLetter(hettie)
		w.announcePost()
		box := w.mailbox()
		w.Teleport(p, box.Map, box.X-30, box.Y+26)
		p.FaceToward(box.X, box.Y)
		g.Cam.init = false
		ticks(40)
		shot("p1_post_box")
		lm := &LetterMenu{}
		g.UI.open(lm)
		ticks(2)
		lm.rows(w)
		for j, i := range lm.idx {
			if p.P.Post[i].Recipe != INone {
				lm.l.sel = j
				lm.note = w.openLetter(i)
				lm.open = i
			}
		}
		ticks(2)
		shot("p2_letter")
		g.UI.reset()
		for _, i := range w.postWaiting() {
			w.openLetter(i)
		}
		g.UI.open(&JournalMenu{tab: jtLetters})
		ticks(2)
		shot("p3_journal_letters")
		g.UI.reset()
	case "pets":
		// the strays, taming the dog, a pet at heel and its menu
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Build: 1, Height: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x4a3a2e, Boots: 0x2e2220}
		g.StartNew("Rowan", pd, 4242)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10 {
			w.Step(1.0 / 60)
		}
		view := func(a *Actor, dx, dy float64, name string) {
			w.Teleport(p, a.Map, a.X+dx, a.Y+dy)
			p.FaceToward(a.X, a.Y)
			g.Cam.init = false
			ticks(40)
			shot(name)
		}
		dog, cat, fox := findPetKind(w, PetDog), findPetKind(w, PetCat), findPetKind(w, PetFox)
		p.Inv.Add(IBread, 3)
		if cat != nil {
			view(cat, -40, 20, "p1_tavern_cat")
		}
		if fox != nil {
			view(fox, -50, 24, "p2_wild_fox")
		}
		if dog == nil {
			return fmt.Errorf("no stray dog")
		}
		for _, a := range w.pets() {
			if a.Pet.Kind == PetHen {
				view(a, -30, 16, "p2b_farm_hens")
				break
			}
		}
		for _, k := range []WildKind{WildDeer, WildRabbit, WildBoar} {
			for _, a := range w.Actors {
				if a.Wild != nil && a.Wild.Kind == k {
					// stand well back so it doesn't bolt (or charge)
					sp := &wildSpeciesList[k]
					if k == WildBoar {
						// out into a clearing where the trees don't hide it
						a.X, a.Y = tileCenter(44, 64)
						a.Wild.HomeX, a.Wild.HomeY = a.X, a.Y
					}
					w.Teleport(p, a.Map, a.X-max(sp.Flee, sp.Charge)-30, a.Y)
					p.FaceToward(a.X, a.Y)
					g.Cam.init = false
					ticks(30)
					shot("p9_" + sp.Noun)
					if k == WildBoar {
						// step closer and it comes for you
						w.Teleport(p, a.Map, a.X-sp.Charge+10, a.Y)
						ticks(14)
						shot("p9b_boar_charge")
					}
					break
				}
			}
		}
		view(dog, 26, 8, "p3_stray_dog")
		for _, o := range w.Over.Objects {
			if o.Kind == OForage {
				x, y := tileCenter(o.TX, o.TY+1)
				w.Teleport(p, w.Over, x, y)
				p.Dir = DirUp
				g.Cam.init = false
				ticks(30)
				shot("p0_forage")
				break
			}
		}
		dog.Pet.Trust = 0.8
		g.petInteract(dog)
		ticks(3)
		shot("p4_name_prompt")
		if m, ok := g.UI.top().(*PetMenu); ok {
			m.name = []rune("Biscuit")
			g.In.Text = append(g.In.Text[:0], '\n')
			m.Update(g)
			g.In.Text = g.In.Text[:0]
		}
		g.UI.reset()
		g.In.SetAction(e.ALeft, true)
		ticks(70)
		g.In.SetAction(e.ALeft, false)
		g.In.SetAction(e.ADown, true)
		ticks(40)
		g.In.SetAction(e.ADown, false)
		ticks(50)
		shot("p5_dog_at_heel")
		g.UI.open(&PetMenu{Pet: dog})
		ticks(3)
		shot("p6_pet_menu")
		g.UI.reset()
		// a game of Three Crowns at the inn
		if opp := w.ByName["Lark"]; opp != nil {
			tv := w.BuildingByKind(BTavern)
			cx, cy := tv.Center()
			w.Teleport(p, tv.Map, cx, cy+20)
			w.Teleport(opp, tv.Map, cx+20, cy)
			opp.Coins = 40
			g.Cam.init = false
			ticks(20)
			dm := &DiceMenu{Opp: opp, stake: 10, started: true, round: 1, won: 1, mine: diceThrow{4, 4, 2}, theirs: diceThrow{6, 3, 1}, msg: "Your pair of fours beats six high."}
			g.UI.open(dm)
			ticks(2)
			shot("p7_dice")
			g.UI.reset()
			if st := w.objIn(tv, OStage); st != nil {
				p.Inv.Add(ILute, 1)
				pm := &PerformMenu{Stage: st, t: 0.47, notes: []float64{0.95, 0.6, 0.2}}
				g.UI.open(pm)
				ticks(1)
				shot("p8_lute")
			}
		}
		fmt.Println("pets:", dog.Name, dog.Pet.Owner == p.ID, petModeNames[dog.Pet.Mode])
	case "ui":
		pd := NewPlayerData()

		pd.Race = Sylph
		pd.Aff = AffEmber
		pd.Background = 2
		pd.Look = Look{Race: Sylph, Build: 0, Height: 1, Skin: 0xeef6e0, Hair: HairLong, HairC: 0xe8c46a, Eye: 0x8a4ad0, Top: TopRobe, C1: 0x7a4ab0, C2: 0xd9a23a}
		g.StartNew("Wren", pd, 99)
		g.UI.reset()
		w := g.W
		p := w.Player
		for w.Hour() < 10.5 {
			w.Step(1.0 / 60)
		}
		marta := w.ByName["Marta Hollis"]
		w.Teleport(p, marta.Map, marta.X, marta.Y+30)
		p.FaceToward(marta.X, marta.Y)
		g.Cam.init = false
		ticks(20)
		g.UI.open(&Wheel{NPC: marta})
		ticks(5)
		shot("10_wheel")
		g.UI.Say(marta, "", w.dayReport(marta))
		ticks(200)
		shot("11_dialogue")
		g.UI.reset()
		marta.Talking = nil
		g.UI.open(&ShopMenu{B: w.BuildingByKind(BTavern), Keeper: marta})
		ticks(3)
		shot("12_shop")
		g.UI.reset()
		g.UI.open(&InventoryMenu{})
		ticks(3)
		shot("13_inventory")
		g.UI.reset()
		g.UI.open(&JournalMenu{tab: jtPeople})
		ticks(3)
		shot("14_journal")
		g.UI.reset()
		ptx, pty := p.TileXY()
		p.P.AddMark("over", ptx+18, pty-6, "Fox den")
		p.P.AddMark("over", 12, 14, "Herbs by the stream")
		p.P.FollowMark(0)
		g.UI.open(&MapMenu{})
		ticks(3)
		shot("15_map")
		g.UI.reset()
		ticks(3)
		shot("15b_follow_pin")
		// combat in the woods
		x, y := tileCenter(30, 22)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		for i := 0; i < 3; i++ {
			w.SpawnWolf(w.Over, x+60+float64(i)*20, y-30+float64(i)*25, i == 2, false, false)
		}
		ticks(60 * 2)
		p.FaceToward(x+80, y)
		w.Cast(p, false, 1, 0)
		ticks(14)
		shot("16_combat")
		ticks(60 * 4)
		shot("17_fire")
		g.UI.open(&PauseMenu{})
		ticks(3)
		shot("18_pause")
		g.UI.reset()
		g.UI.open(&SettingsMenu{})
		ticks(3)
		shot("19_settings")
		g.UI.reset()
		// festival evening on Restday
		for _, a := range w.Actors {
			if a.Mon != nil {
				a.Removed = true
			}
		}
		p.HP = p.MaxHP
		w.Teleport(p, w.Maps["kettle_up"], p.X, p.Y)
		x, y = tileCenter(6, 6)
		w.Teleport(p, w.Maps["kettle_up"], x, y)
		for w.WeekDay() != 6 || w.Hour() < 19 {
			w.Step(1.0 / 60)
		}
		x, y = tileCenter(60, 47)
		w.Teleport(p, w.Over, x, y)
		g.Cam.init = false
		ticks(60 * 3)
		shot("20_festival")
	default:
		return fmt.Errorf("unknown script %q", name)
	}
	return nil
}
