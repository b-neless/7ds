package game

import (
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Prices respond to stock levels and relationships, within limits.
func (w *World) Price(b *Building, id ItemID, buying bool) int {
	it := Items[id]
	if it == nil {
		return 0
	}
	base := float64(it.Price)
	f := 1.0
	if b != nil {
		if t := b.StockTarget[id]; t > 0 {
			s := b.Stock[id]
			f = 1 + 0.5*float64(t-s)/float64(t)
		}
		if w.Caravan != nil && b.Kind == BStore {
			f *= 0.9
		}
	}
	f = e_clamp(f, 0.75, 1.6)
	f *= w.realmPriceFactor(id)
	f *= seasonPrice(id, w.Season())
	if !buying {
		f *= 0.45
	}
	return max(1, int(math.Round(base*f)))
}

func e_clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// seasonPrice: what's plentiful is cheap and what's scarce is dear. Apples
// are cheap at harvest and dear by summer; firewood dear in winter;
// strawberries only cheap in their season; milk and eggs plentiful in
// spring; fleece cheap after the shearing; fish dearer once the river's
// iced.
func seasonPrice(id ItemID, season int) float64 {
	table := map[ItemID][4]float64{
		IApple:      {1.25, 1.35, 0.7, 1.0},
		IFirewood:   {1.0, 0.8, 1.1, 1.4},
		IStrawberry: {1.4, 0.8, 1.5, 1.6},
		IMilk:       {0.85, 1.0, 1.05, 1.2},
		IEgg:        {0.85, 1.0, 1.05, 1.25},
		IFleece:     {0.8, 0.95, 1.1, 1.25},
		IFish:       {1.0, 0.95, 1.0, 1.3},
		IMushroom:   {1.3, 1.2, 0.8, 1.3},
		IHazelnuts:  {1.2, 1.25, 0.8, 1.0},
		IPumpkin:    {1.3, 1.25, 0.8, 1.0},
	}
	if t, ok := table[id]; ok {
		return t[season]
	}
	return 1
}

// PlayerPrice applies the keeper's opinion of the player.
func (w *World) PlayerPrice(b *Building, keeper *Actor, id ItemID, buying bool) int {
	p := w.Price(b, id, buying)
	if keeper == nil || keeper.NPC == nil {
		return p
	}
	aff := keeper.NPC.R(w.Player.ID).Aff
	f := 1.0
	switch {
	case aff > 60:
		f = 0.85
	case aff > 30:
		f = 0.93
	case aff < -30:
		f = 1.3
	}
	if k := w.guildPerk("merchants"); k > 0 {
		f -= 0.06 * k
	}
	if pd := w.Player.P; pd != nil {
		f *= pd.HygienePrice()
		if t := pd.Hobbies["trading"]; t > 0 {
			f -= math.Min(0.06, 0.01*t) // grew up at a stall: knows what things are worth (family_time.go)
		}
		if buying {
			f *= w.attire(w.Player).price
		}
	}
	if k := w.guildPerk("healers"); k > 0 && buying && (id == IPotion || id == IBandage) {
		f *= 1 - 0.25*k
	}
	if !buying {
		f = 2 - f
	}
	return max(1, int(math.Round(float64(p)*f)))
}

// RefusesService: shopkeepers won't trade with notorious criminals or people they despise.
func (w *World) RefusesService(keeper *Actor) string {
	if keeper == nil || keeper.NPC == nil {
		return ""
	}
	if w.Crime.Stars() >= 3 {
		return "I don't serve criminals. Get out before I call the Wardens."
	}
	if keeper.NPC.R(w.Player.ID).Aff < -55 {
		return "I won't trade with you. Not after what you did."
	}
	return ""
}

func (w *World) Purchase(buyer *Actor, b *Building, id ItemID) bool {
	if b.Stock[id] <= 0 {
		return false
	}
	price := w.Price(b, id, true)
	if buyer == w.Player && w.Admin.On(CheatInfGold) {
		price = 0
	}
	if buyer.Coins < price {
		return false
	}
	buyer.Coins -= price
	w.payOwner(b, price)
	b.Stock[id]--
	buyer.Inv.Add(id, 1)
	w.Sound("coin", buyer)
	return true
}

func (w *World) payOwner(b *Building, amt int) {
	b.recordSale(amt)
	if b.Owner != nil {
		b.Owner.Coins += amt
	} else {
		b.Till += amt
	}
}

// restock trickles goods onto a shop's shelves from its back room, and
// only what's there: the back room is filled by trade (the caravan) and
// what's made, never from nowhere. (In item order: the world's dice must
// fall the same way every time a seed is played.)
func (w *World) restock(b *Building) {
	own := w.brewsOwnAle(b)
	for _, id := range sortedItems(b.StockTarget) {
		if b.Stock[id] < b.StockTarget[id] && w.Rng.Chance(0.25) {
			if id == IAle && own {
				continue // it comes from the casks, brewed (brewing.go)
			}
			if b.Back[id] <= 0 {
				continue // none left in the back
			}
			b.Back[id]--
			b.Stock[id]++
		}
	}
}

// copyStock: a stock map's copy.
func copyStock(m map[ItemID]int) map[ItemID]int {
	out := map[ItemID]int{}
	for id, n := range m {
		out[id] = n
	}
	return out
}

// sortedItems: a map's item keys in order.
func sortedItems[V any](m map[ItemID]V) []ItemID {
	out := make([]ItemID, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// ShopKeeper returns whoever is minding a shop right now (for player trade).
func (w *World) ShopKeeper(b *Building) *Actor {
	if b == nil {
		return nil
	}
	for _, a := range w.Actors {
		if a.NPC == nil || a.KO || a.Sleeping {
			continue
		}
		if (a.NPC.Work == b || w.standInShop(a) == b) && a.NPC.Act != nil && a.NPC.Act.Kind == ActWork {
			ox, oy := b.Outside()
			dx, dy := tileCenter(ox, oy)
			if w.BuildingAt(a.Map, a.X, a.Y) == b || (a.Map == b.Map && dist(a.X, a.Y, dx, dy) < 3*TS) {
				return a
			}
		}
	}
	return nil
}

// ShopOf returns the shop an NPC sells from (if they're working).
func (w *World) ShopOf(a *Actor) *Building {
	if a.NPC == nil {
		return nil
	}
	n := a.NPC
	if n.Role == RoleHerbalist {
		return w.herbShop()
	}
	if b := w.standInShop(a); b != nil {
		return b // minding it for someone who's ill
	}
	if n.Work != nil && len(n.Work.StockTarget) > 0 && n.Act != nil && n.Act.Kind == ActWork {
		return n.Work
	}
	return nil
}

var herbStall *Building

func (w *World) herbShop() *Building {
	if herbStall == nil || herbStall.Map != w.Over {
		herbStall = &Building{ID: -1, Name: "Elsie's remedies", Map: w.Over, Stock: map[ItemID]int{IHerb: 6, IPotion: 2, IFlowers: 2}, StockTarget: map[ItemID]int{IHerb: 6, IPotion: 2, IFlowers: 2}}
	}
	if e := w.ByName["Elsie Ironvale"]; e != nil {
		herbStall.Owner = e
		herbStall.Stock[IHerb] = max(herbStall.Stock[IHerb], min(6, e.Inv.Count(IHerb)))
	}
	return herbStall
}

// ---------------------------------------------------------------------------
// Daily world rhythm: growth, respawns, caravans, wolves, festivals, locks.

func (w *World) newDay() {
	day := w.Day()
	w.Say("=== Day %d (%s, %s) ===", day, WeekDays[w.WeekDay()], w.DateString())
	w.applySeason(false)
	w.syncApples()
	w.applyHay()
	w.applyIce()
	w.iceHolesDay()
	w.spoilDay()
	w.clearShopFloors() // a crate someone left in the way
	w.sellWool()
	w.lifeDay()
	w.realmDay()
	w.diseaseDay()
	w.medicineDay()
	w.politicsDay()
	w.expeditionsDay()
	w.beliefDay()
	w.justiceDay()
	w.romanceDay()
	w.bankDay()
	w.checkDeeds()
	w.rareDay()
	w.populateBarrows()
	w.guildsDay()
	w.everydayShopping()
	w.repairsDay()
	w.upkeepDay() // buildings weather and are mended (upkeep.go)
	w.petsDay()
	w.husbandryDay()
	w.horsesDay()
	w.worksDay()
	w.visitsDay()
	w.invitationsDay()   // friends ask you to things (prefs.go)
	w.abroadInvitesDay() // a champion's name brings letters (arena_abroad.go)
	w.fighterLivesDay()  // travelling fighters retire, in their own ways
	w.travelPlansDay()   // a plan to travel together, kept or not
	w.auctionDay()       // the chapel sells what's gone unclaimed
	w.poorBoxDay()
	w.trapsDay()
	w.snowDay()
	w.vesselsDay()
	w.lettersDay()
	w.pigeonsDay()
	w.hawkDay()
	w.moodDay()
	w.rainCoversDay()
	w.muckDay()
	w.remainsDay()
	w.loansDay()
	w.villagersLendDay() // villagers lending to one another (lending_npc.go)
	w.householdsDay()
	w.diariesDay()
	w.tourneyDay()
	w.parentsInvestDay()
	w.techniquesDay()
	w.inventionsDay()
	w.mapsDay()
	w.censusDay()
	w.archiveKeepDay() // shut with no keeper, open with one (archive_keep.go)
	w.archiveDay()
	w.dryRacksDay()
	w.casesDay()
	w.apprenticeshipsDay()
	w.birthdaysDay()
	w.spawnForage()
	w.wildFindsDay()
	w.ecoDay()
	w.smallDay()
	if w.galeDay > 0 && w.galeDay == w.today1()-1 {
		w.windfall() // branches down all through the woods
	}
	w.forecastDay()
	w.ducksDay()
	w.fishTallyDay()
	w.pondsDay()
	w.tubsDay()
	w.liveTrapsDay()
	w.capturesDay()
	w.fencesDay()
	w.birdBathsDay()
	w.treesDay()
	w.keepersDay()
	w.martialDay()
	w.buildersDay()
	w.fishClosingDay()
	w.goalsDay()
	w.settlersDay()
	if w.WeekDay() == 0 {
		w.ledgersWeek()
	}
	for _, a := range w.Actors {
		if a.NPC != nil {
			a.NPC.decayMemories()
		}
	}
	w.envDay()
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OCrop && !o.Hidden {
				if w.Season() == 3 {
					continue // nothing grows under the snow
				}
				if w.fallowRow(o) {
					o.Lit = false
					continue // resting this year
				}
				grow := 0.35
				if w.inDrought() {
					grow = 0.08 // nothing grows unwatered in a drought
				}
				if o.Lit || w.Weather.Raining() {
					grow = 1
					if w.inDrought() && !o.Planted && !w.cisternBuilt() {
						grow = 0.5 // the farm well can't spare enough for the whole field
					}
				}
				grow *= w.soilGrowth(o)
				grow *= w.cropLife(o) // pests, and the bees on the flowers (smallfauna.go)
				if o.Planted {
					grow *= cropSpeed(o.Var)
					w.weedsDay(o)
					grow *= weedChoke(o.Weeds) // the weeds take their share (weeds.go)
				}
				if o.Fed {
					grow *= 1.3 // compost dug in
				}
				o.Growth = math.Min(3, o.Growth+grow)
				if int(o.Growth) != o.Stage {
					o.Stage = int(o.Growth)
					o.Art = cropArt(o.Var, o.Stage)
				}
				o.Lit = false
			}
		}
	}
	for _, b := range w.Buildings {
		if b.Kind == BStore {
			w.restock(b)
		}
	}
	// a caravan from Kingsbridge every third day
	if day%3 == 0 && w.Caravan == nil {
		if why := w.caravanBlocked(day); why != "" {
			w.PostNotice("No caravan from Kingsbridge today: " + why + " has closed the road.")
		} else {
			w.PostNotice("A merchant caravan from Kingsbridge is expected today.")
		}
	}
	if w.Festival {
		w.dressSquare(false)
	}
	w.Festival = false
	w.festivalMorning()
	if w.IsRestDay() {
		ev := w.NewEvent(EvFestival, nil, nil, "square", 0.4, false)
		for _, a := range w.Actors {
			if a.NPC != nil {
				a.NPC.Knows[ev.ID] = true
			}
		}
	}
	w.expireQuests()
}

func (w *World) updateWorldRhythm(dm float64) {
	h := w.Hour()
	// respawns
	if w.Tick%60 == 0 {
		for _, m := range w.MapList {
			for _, o := range m.Objects {
				if o.Hidden && o.Respawn > 0 {
					o.Respawn -= dm * 60
					if o.Kind == OTree && o.Respawn > 0 {
						o.Respawn += dm * 60 * (1 - w.seedRain(o)) // seed comes as fast as something carries it
					}
					if o.Respawn <= 0 {
						if o.Kind == OTree {
							w.treeRegrows(o) // a sapling where the stump was
						} else {
							o.HP = o.MaxHP
							w.ShowObject(o)
						}
					}
				}
			}
		}
	}
	// festival on Restday evenings
	fest := w.festivalHours()
	if fest != w.Festival {
		w.Festival = fest
		w.dressSquare(fest)
		if fest {
			w.Broadcast(&Stimulus{Kind: StFestival, Global: true})
			w.Toast(e_cap(w.FestivalName())+" has begun in the square!", 0xffd060)
		} else {
			w.festivalEnds()
		}
	}
	if w.Tick%30 == 0 {
		w.longnightGifts()
	}
	// lock homes at night when everyone is home and asleep
	if w.Tick%30 == 0 {
		for _, b := range w.Buildings {
			if len(b.Residents) == 0 || b.Kind == BTavern || b.Kind == BWarden || b.Kind == BChapel {
				continue
			}
			if b.Name == "Vacant Cottage" {
				b.Locked = true
				continue
			}
			asleep := true
			for _, r := range b.Residents {
				if !r.Sleeping || r.Removed {
					asleep = false
				}
			}
			night := h > 21 || h < 5
			b.Locked = asleep && night && !(b.Public && b.IsOpen(h))
		}
		// door animation: open when someone stands in the doorway
		for _, b := range w.Buildings {
			for i := range b.Doors {
				dx, dy := b.DoorTile(i)
				open := false
				for _, a := range w.Actors {
					if a.Map == b.Map && !a.Removed {
						tx, ty := a.TileXY()
						if tx == dx && (ty == dy || ty == dy+1 || ty == dy-1) {
							open = true
						}
					}
				}
				if open {
					b.DoorOpen[i] = 1
				} else {
					b.DoorOpen[i] = math.Max(0, b.DoorOpen[i]-0.5)
				}
			}
		}
	}
	// caravan arrives at 10:00 every third day
	if w.Day()%3 == 0 && h >= 10 && h < 10.2 && w.Caravan == nil && w.caravanBlocked(w.Day()) == "" {
		w.spawnCaravan()
	}
	if w.Caravan != nil && w.Caravan.Removed {
		w.Caravan = nil
	}
	// wolves: roaming packs in the woods and the occasional night raid
	w.wolfT -= dm
	if w.wolfT <= 0 {
		w.wolfT = 60 + w.Rng.Float()*60
		w.maintainWildlife()
	}
	// ambient life
	if w.Player.Map == w.Over && w.Tick%10 == 0 {
		w.ambientParticles()
	}
}

func (w *World) ambientParticles() {
	p := w.Player
	h := w.Hour()
	r := w.amb() // pure scenery: never the world's own dice
	for _, b := range w.Buildings {
		if b.Map != w.Over || b.Ext == nil || b.Ext.ChimneyX < 0 {
			continue
		}
		cx := float64(b.X*TS + b.Ext.OX + b.Ext.ChimneyX)
		cy := float64(b.Y*TS + b.Ext.OY + b.Ext.ChimneyY)
		if dist(cx, cy, p.X, p.Y) > 22*TS {
			continue
		}
		active := (h > 5 && h < 9) || (h > 17 && h < 22) || b.Kind == BBakery && h > 4 && h < 15 || b.Kind == BForge && h > 7 && h < 18 || b.Kind == BTavern
		if w.firesYouKeep(b) {
			active = w.homeFireLit() // your chimney smokes when your fire's in
		}
		if active && r.Chance(0.5) {
			w.EmitAmb(w.Over, PSmoke, cx, cy+40, 40, 1, 0x8a8a92)
		}
	}
	if w.IsNight() && !w.Weather.Raining() && r.Chance(0.6) {
		x, y := p.X+r.FRange(-300, 300), p.Y+r.FRange(-180, 180)
		tx, ty := int(x)/TS, int(y)/TS
		if w.Over.At(tx, ty) == TGrass {
			w.EmitAmb(w.Over, PFirefly, x, y, 10, 1, 0xd0ff80)
		}
	}
	// mist lying on the river at dawn (and dew on the summer grass)
	w.riverMist(p, r)
	// a hoarfrost morning: the grass glitters as the low sun catches it
	f := w.frost()
	if d := w.dew(); d > f {
		f = d
	}
	if f > 0.2 && w.Daylight() > 0.15 && p.Map == w.Over {
		for k := 0; k < 10; k++ {
			if !r.Chance(0.8 * f) {
				continue
			}
			x, y := p.X+r.FRange(-300, 300), p.Y+r.FRange(-170, 170)
			if t := w.Over.At(int(x)/TS, int(y)/TS); t == TGrass || t == TFarm {
				w.Parts = append(w.Parts, &Particle{Kind: PStar, Map: w.Over, X: x, Y: y, Z: 1, Life: 0.4, Max: 0.4, Col: 0xffffff})
			}
		}
	}
	// spring: blossom drifting down from the apple trees
	if w.Season() == 0 && !w.IsNight() && r.Chance(0.6) {
		if t := w.nearAppleTree(p, r); t != nil {
			col := []uint32{0xf8c8d8, 0xffffff, 0xf0a8c0}[r.Intn(3)]
			w.EmitAmb(w.Over, PLeaf, t.X+r.FRange(-20, 20), t.Y-30+r.FRange(-10, 6), 50, 1, col)
		}
	}
	if !w.IsNight() && w.Weather.Wind > 0.45 && r.Chance(0.3) {
		w.EmitAmb(w.Over, PLeaf, p.X+r.FRange(-340, 200), p.Y+r.FRange(-200, 160), 60, 1, []uint32{0x52a04c, 0x76c060, 0xd88a3a}[r.Intn(3)])
	}
}

// nearAppleTree: one of the apple trees within sight, if any.
func (w *World) nearAppleTree(p *Actor, r *e.Rand) *Object {
	if w.appleTrees == nil {
		w.appleTrees = []*Object{}
		for _, o := range w.Over.Objects {
			if o.Kind == OTree && o.Var%5 == 3 {
				w.appleTrees = append(w.appleTrees, o)
			}
		}
	}
	var near []*Object
	for _, o := range w.appleTrees {
		if !o.Hidden && dist(o.X, o.Y, p.X, p.Y) < 12*TS {
			near = append(near, o)
		}
	}
	if len(near) == 0 {
		return nil
	}
	return near[r.Intn(len(near))]
}

func (w *World) spawnCaravan() {
	l := Look{Race: Human, Build: 3, Skin: 0xc78c5e, Hair: HairShort, HairC: 0x4a3222, Beard: 2, Eye: 0x5a3a22, Top: TopCoat, C1: 0x8a5a36, C2: 0xd9a23a, Hat: HatFeather, HatC: 0x3c6eb8, Pants: 0x4a3a2a, Boots: 0x2a2020, Height: 1}
	a := &Actor{ID: w.NewID(), Name: "Corin Vale", Kind: KNPC, Map: w.Over, Speed: 50, Inv: NewInv(), Coins: 200, Size: 5}
	a.Sheet = NewSheet(l)
	a.MaxHP, a.HP = 60, 60
	n := &NPC{Role: RoleTraveller, Title: "Caravan master", Pron: "he", Tr: Traits{Social: 0.9, Cheer: 0.8, Brave: 0.5, Curious: 0.6}, Rel: map[int]*Rel{}, Knows: map[int]bool{}, Told: map[int]map[int]bool{}, Greeted: map[int]float64{},
		Bio: "Drives the Kingsbridge caravan. Knows every road and every rumour along them."}
	n.Sched = []Block{{0, 24, ActLeisure}}
	for i := range n.Needs {
		n.Needs[i] = 70
	}
	a.NPC = n
	a.X, a.Y = tileCenter(OverW-2, 45)
	w.Actors = append(w.Actors, a)
	w.Caravan = a
	w.CaravanDay = w.dayIndex()
	w.caravanSwapsBirds() // up with the Kingsbridge birds, down with ours
	// the pack mule, led behind him with the goods
	mule := w.SpawnHorse(w.Over, a.X+24, a.Y+6, 7, "Patience", a.ID)
	mule.Horse.Kind, mule.Horse.Pack, mule.Horse.Led, mule.Horse.Trained = mMule, true, true, 3
	mule.Horse.FedDay = w.today1()
	mule.Horse.Load = map[ItemID]int{IIronOre: 6, IIronIngot: 2, IFlour: 5, ICabbage: 3, IWheat: 4, IWine: 4, IBeer: 6}
	w.ByName[a.Name] = a
	ev := w.NewEvent(EvCaravan, a, nil, "east road", 0.5, false)
	n.Knows[ev.ID] = true
	w.deliverNews(w.Day(), true) // the caravan brings word from the wider realm
	for _, name := range []string{"Oswin Pell", "Marta Hollis", "Bram Ironvale"} {
		if x := w.ByName[name]; x != nil {
			x.NPC.Knows[ev.ID] = true
		}
	}
	store := w.BuildingByKind(BStore)
	forge := w.BuildingByKind(BForge)
	bakery := w.BuildingByKind(BBakery)
	ox, oy := store.Outside()
	sx, sy := tileCenter(ox, oy+1)
	act := newAct(ActTravel, "delivering goods", goTo(w.Over, sx, sy), useTick(AnTalk, HNone, 15, nil, func(w *World, a *Actor) bool {
		// the goods go into the back room; Oswin puts them out
		if store.Back == nil {
			store.Back = map[ItemID]int{}
		}
		for id, t := range store.StockTarget {
			store.Back[id] = max(store.Back[id], t)
		}
		if c := w.objIn(forge, OCrate); c != nil {
			c.Items[IIronOre] += 6
			c.Items[IIronIngot] += 2
		}
		if p := w.pantryOf(bakery); p != nil {
			p.Items[IFlour] += 5
		}
		if t := w.BuildingByKind(BTavern); t != nil {
			if p := w.pantryOf(t); p != nil {
				p.Items[ICabbage] += 3
				p.Items[IWheat] += 4 // a sack of malt for the brewing
			}
			t.Stock[IWine] = min(t.Stock[IWine]+4, 8) // what doesn't grow here
			t.Stock[IBeer] = min(t.Stock[IBeer]+6, 12)
		}
		// the packs unloaded, the mule goes into Gil's stable for the day
		for _, h := range w.Actors {
			if h.Horse != nil && h.Horse.Owner == a.ID && !h.Removed {
				h.Horse.Load = nil
				w.StableMount(a, h)
			}
		}
		a.Say("Fresh from Kingsbridge! Iron, flour, and gossip!", 3.5)
		w.Say("The caravan delivered goods")
		return true
	}))
	act.Interruptible = false
	act.Loop = func(w *World, a *Actor) []*Step {
		h := w.Hour()
		if h >= 22 || h < 9 {
			x, y := tileCenter(OverW-1, 46)
			for _, m := range w.Actors {
				if m.Horse != nil && m.Horse.Owner == a.ID && m.Horse.Stabled {
					m.Horse.Stabled, m.Horse.Led = false, true // out of the stable and away
				}
			}
			return []*Step{goTo(w.Over, x, y), fxS(func(w *World, a *Actor) bool {
				a.Removed = true
				return true
			})}
		}
		if t := w.planTavern(a, false); t != nil {
			return t.Steps
		}
		return w.planStroll(a).Steps
	}
	act.Until = 0
	n.Act = act
	w.SetActivity(a, act)
}

// PostNotice pins a notice on the board. Yesterday's caravan notice comes
// down, and the oldest notices are taken down to make room.
func (w *World) PostNotice(s string) {
	caravan := strings.Contains(s, "caravan from Kingsbridge")
	keep := w.Notices[:0]
	for _, n := range w.Notices {
		if n == s || (caravan && strings.Contains(n, "caravan from Kingsbridge")) {
			continue
		}
		keep = append(keep, n)
	}
	w.Notices = append(keep, s)
	if len(w.Notices) > 6 {
		w.Notices = w.Notices[len(w.Notices)-6:]
	}
}

func e_cap(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
