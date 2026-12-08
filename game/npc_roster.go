package game

// The people of Thistledown. Every one of them is an original character with
// their own home, work, schedule, personality, likes and relationships.

type npcDef struct {
	name, title, pron string
	age               int
	role              Role
	look              Look
	tr                Traits
	home, work        string
	bed               int
	likes, dislikes   []ItemID
	bio               string
	shift             int
	coins             int
}

func rosterDefs() []npcDef {
	ap := func(l Look) Look {
		if l.Pants == 0 {
			l.Pants = 0x5a4a3a
		}
		if l.Boots == 0 {
			l.Boots = 0x3a2a22
		}
		if l.Eye == 0 {
			l.Eye = 0x5a3a22
		}
		if l.Height == 0 && !l.Child {
			l.Height = 1
		}
		return l
	}
	return []npcDef{
		{"Marta Hollis", "Innkeeper", "she", 52, RoleInnkeeper, ap(Look{Build: 3, Skin: 0xf4c99f, Hair: HairBun, HairC: 0x9c4a2a, Eye: 0x3a9a55, Top: TopApron, C1: 0x7a4ab0, C2: 0xe8e0cc}),
			Traits{Social: 0.95, Diligent: 0.8, Brave: 0.5, Temper: 0.4, Curious: 0.7, Pious: 0.3, Generous: 0.7, Cheer: 0.8}, "The Gilded Kettle", "The Gilded Kettle", 0,
			[]ItemID{IFlowers, IHoney, IFish}, []ItemID{IPelt}, "Runs the Gilded Kettle and hears every rumour in Thistledown before breakfast.", 0, 140},
		{"Pip Hollis", "Cook", "he", 19, RoleCook, ap(Look{Build: 0, Skin: 0xffe0bf, Hair: HairMessy, HairC: 0x4a3222, Eye: 0x3a7bd5, Top: TopApron, C1: 0x3c6eb8, C2: 0xe8e0cc, Hat: HatChef, Mark: 3}),
			Traits{Social: 0.35, Diligent: 0.85, Brave: 0.25, Temper: 0.2, Curious: 0.6, Pious: 0.2, Generous: 0.6, Cheer: 0.6}, "The Gilded Kettle", "The Gilded Kettle", 1,
			[]ItemID{ICarrot, ICabbage, IFish, IBook}, []ItemID{IShard}, "Marta's nephew. Cooks a fine stew, blushes whenever Lark sings.", 0, 30},
		{"Lark", "Bard", "they", 27, RoleBard, ap(Look{Race: Sylph, Build: 0, Height: 2, Skin: 0xeef6e0, Hair: HairLong, HairC: 0xe07aa8, Eye: 0x8a4ad0, Top: TopCoat, C1: 0x3aa0a8, C2: 0xe8e0cc, Hat: HatFeather, HatC: 0x7a4ab0}),
			Traits{Social: 1, Diligent: 0.3, Brave: 0.5, Temper: 0.2, Curious: 0.8, Pious: 0.1, Generous: 0.5, Cheer: 0.9}, "The Gilded Kettle", "The Gilded Kettle", 2,
			[]ItemID{ILute, IAle, IFlowers, IRing}, []ItemID{IStone}, "A wandering Sylph bard who stayed a season and never left.", 0, 45},
		{"Bram Ironvale", "Blacksmith", "he", 41, RoleSmith, ap(Look{Build: 2, Height: 2, Skin: 0xc78c5e, Hair: HairShort, HairC: 0x2b2424, Beard: 2, Top: TopApron, C1: 0x6a6a72, C2: 0x8a5a36, Mark: 1}),
			Traits{Social: 0.4, Diligent: 0.95, Brave: 0.8, Temper: 0.7, Curious: 0.3, Pious: 0.3, Generous: 0.5, Cheer: 0.4}, "Ironvale House", "Ironvale Smithy", 0,
			[]ItemID{IIronOre, IIronIngot, IAle, IStew}, []ItemID{IFlowers}, "Forges tools for half the valley. Gruff, honest, adores his daughter.", 0, 120},
		{"Elsie Ironvale", "Herbalist", "she", 38, RoleHerbalist, ap(Look{Build: 1, Skin: 0xffe0bf, Hair: HairBraid, HairC: 0xe8c46a, Eye: 0x3a7bd5, Top: TopDress, C1: 0x3c9a5a, C2: 0xe8e0cc, Hat: HatScarf, HatC: 0xd9a23a}),
			Traits{Social: 0.6, Diligent: 0.7, Brave: 0.4, Temper: 0.2, Curious: 0.6, Pious: 0.7, Generous: 0.9, Cheer: 0.7}, "Ironvale House", "", 1,
			[]ItemID{IHerb, IFlowers, IHoney}, []ItemID{IPelt, IFang}, "Grows silverleaf behind the house and sells remedies at the market.", 0, 60},
		{"Bea Ironvale", "Child", "she", 9, RoleChild, ap(Look{Child: true, Build: 1, Skin: 0xe2ad80, Hair: HairPony, HairC: 0x2b2424, Eye: 0x3a7bd5, Top: TopSmock, C1: 0xd06a9a, C2: 0xe8e0cc}),
			Traits{Social: 0.8, Diligent: 0.2, Brave: 0.7, Temper: 0.3, Curious: 1, Pious: 0.1, Generous: 0.6, Cheer: 0.9}, "Ironvale House", "", 2,
			[]ItemID{IApple, IHoney, IFlowers, IPie}, []ItemID{ICabbage}, "Wants to be a Warden. Practises with a stick when nobody is looking.", 0, 3},
		{"Hettie Crumb", "Baker", "she", 46, RoleBaker, ap(Look{Build: 3, Height: 0, Skin: 0xffe0bf, Hair: HairBob, HairC: 0x7a4e2d, Top: TopApron, C1: 0xd9a23a, C2: 0xf4f0e0, Hat: HatScarf, HatC: 0xf4f0e0}),
			Traits{Social: 0.5, Diligent: 1, Brave: 0.4, Temper: 0.6, Curious: 0.3, Pious: 0.5, Generous: 0.4, Cheer: 0.5}, "Hettie's Ovens", "Hettie's Ovens", 0,
			[]ItemID{IFlour, IHoney, IWheat}, []ItemID{IFish}, "Up before the birds. Her bread is the best thing about Thistledown, and she knows it.", 0, 90},
		{"Oswin Pell", "Merchant", "he", 55, RoleMerchant, ap(Look{Build: 0, Height: 2, Skin: 0xf4c99f, Hair: HairSwept, HairC: 0x9a9a9e, Beard: 4, Eye: 0x7d8a96, Top: TopCoat, C1: 0x1f2a44, C2: 0xe8e0cc}),
			Traits{Social: 0.6, Diligent: 0.7, Brave: 0.2, Temper: 0.5, Curious: 0.5, Pious: 0.2, Generous: 0.15, Cheer: 0.5}, "Oswin's Goods", "Oswin's Goods", 0,
			[]ItemID{IRing, ICrystal, IHoney}, []ItemID{IStone, ICabbage}, "Sells a little of everything, at prices he insists are fair.", 0, 300},
		{"Brother Aldo", "Priest", "he", 67, RolePriest, ap(Look{Race: Lumen, Build: 1, Elder: true, Skin: 0xfff4e4, Hair: HairBald, HairC: 0xeeeeee, Beard: 5, Eye: 0xf0c040, Top: TopRobe, C1: 0xe8e0cc, C2: 0xd9a23a}),
			Traits{Social: 0.6, Diligent: 0.7, Brave: 0.6, Temper: 0.1, Curious: 0.5, Pious: 1, Generous: 0.9, Cheer: 0.6}, "Chapel of the Dawn", "Chapel of the Dawn", 0,
			[]ItemID{IHerb, IBread, IFlowers}, []ItemID{IShard}, "Keeps the Chapel of the Dawn and mends what he can, bodies included.", 0, 40},
		{"Mira Venn", "Scholar", "she", 34, RoleScholar, ap(Look{Race: Duskborn, Build: 0, Skin: 0xb7a2c9, Hair: HairSwept, HairC: 0x2b2424, Eye: 0x8a4ad0, Top: TopRobe, C1: 0x5a2a5a, C2: 0xd9a23a, Mark: 4}),
			Traits{Social: 0.35, Diligent: 0.8, Brave: 0.6, Temper: 0.3, Curious: 1, Pious: 0.1, Generous: 0.5, Cheer: 0.4}, "Venn Archive", "Venn Archive", 0,
			[]ItemID{IBook, ICrystal, IShard}, []ItemID{IAle}, "A Duskborn scholar of old magic. Some villagers still cross the street when she passes.", 0, 80},
		{"Captain Rhea Stonehart", "Warden Captain", "she", 96, RoleWarden, ap(Look{Race: Stoneborn, Build: 1, Skin: 0x9a9a8c, Hair: HairPony, HairC: 0xd0692e, Eye: 0xd0901e, Top: TopArmor, C1: 0x3c6eb8, C2: 0xe0c060, Cape: true, CapeC: 0x2a4a8a}),
			Traits{Social: 0.4, Diligent: 0.9, Brave: 1, Temper: 0.5, Curious: 0.4, Pious: 0.4, Generous: 0.4, Cheer: 0.3}, "Warden Post", "Warden Post", 2,
			[]ItemID{ISword, IIronIngot, IStew}, []ItemID{IFlowers}, "Commands the Thistledown Wardens. Stern, fair, and very hard to impress.", 0, 100},
		{"Tobin Reed", "Warden", "he", 24, RoleWarden, ap(Look{Build: 1, Skin: 0xe2ad80, Hair: HairMessy, HairC: 0xe8c46a, Eye: 0x3a9a55, Top: TopArmor, C1: 0x3c6eb8, C2: 0xe0c060}),
			Traits{Social: 0.7, Diligent: 0.6, Brave: 0.85, Temper: 0.4, Curious: 0.5, Pious: 0.3, Generous: 0.6, Cheer: 0.75}, "Warden Post", "Warden Post", 0,
			[]ItemID{IAle, IPie, ISword}, []ItemID{IBook}, "The youngest Warden. Eager to prove himself, occasionally too eager.", 0, 35},
		{"Kael Dunmore", "Warden", "he", 31, RoleWarden, ap(Look{Build: 0, Height: 2, Skin: 0x7d4e2e, Hair: HairShort, HairC: 0x2b2424, Beard: 1, Eye: 0x7d8a96, Top: TopArmor, C1: 0x3c6eb8, C2: 0xe0c060, Hat: HatHelm, HatC: 0xb83c3c, Cape: true, CapeC: 0x2e3a4c}),
			Traits{Social: 0.3, Diligent: 0.6, Brave: 0.7, Temper: 0.6, Curious: 0.3, Pious: 0.2, Generous: 0.3, Cheer: 0.2}, "Warden Post", "Warden Post", 1,
			[]ItemID{IAle, IStew}, []ItemID{IFlowers, IShard}, "Walks the night watch. Trusts nobody, and says so.", 1, 40},
		{"Gil Barrow", "Farmer", "he", 48, RoleFarmer, ap(Look{Build: 2, Skin: 0xe2ad80, Hair: HairShort, HairC: 0x7a4e2d, Beard: 3, Top: TopVest, C1: 0x5a6a3a, C2: 0xe8e0cc, Hat: HatStraw, HatC: 0xb83c3c}),
			Traits{Social: 0.5, Diligent: 0.9, Brave: 0.4, Temper: 0.3, Curious: 0.3, Pious: 0.6, Generous: 0.6, Cheer: 0.6}, "Barrow Farmhouse", "", 0,
			[]ItemID{ISeeds, IAle, IPie}, []ItemID{IPelt}, "Works the southern fields. Lies awake listening for wolves.", 0, 70},
		{"Wen Lo", "Fisher", "he", 44, RoleFisher, ap(Look{Build: 0, Skin: 0xc78c5e, Hair: HairShort, HairC: 0x9a9a9e, Top: TopJerkin, C1: 0x5a6a72, C2: 0xe8e0cc, Hat: HatBandana, HatC: 0x3aa0a8}),
			Traits{Social: 0.25, Diligent: 0.75, Brave: 0.5, Temper: 0.15, Curious: 0.4, Pious: 0.4, Generous: 0.5, Cheer: 0.5}, "Wen's Cottage", "", 0,
			[]ItemID{IFish, IHoney, IAle}, []ItemID{ICrystal}, "Speaks rarely, fishes always. Sells his catch to the Kettle.", 0, 50},
		{"Nanette Fairweather", "Elder", "she", 78, RoleElder, ap(Look{Build: 3, Height: 0, Elder: true, Skin: 0xf4c99f, Hair: HairBun, HairC: 0xf2ead2, Eye: 0x7d8a96, Top: TopDress, C1: 0x6a9ac0, C2: 0xe8e0cc, Hat: HatScarf, HatC: 0xd06a9a, Cape: true, CapeC: 0xd06a9a}),
			Traits{Social: 1, Diligent: 0.3, Brave: 0.3, Temper: 0.3, Curious: 0.9, Pious: 0.7, Generous: 0.8, Cheer: 0.7}, "Fairweather Cottage", "", 0,
			[]ItemID{IFlowers, IPie, IHoney, IBread}, []ItemID{IAle}, "Everyone calls her Old Nan. Feeds the birds, knows everything, forgets nothing.", 0, 60},
		{"Tam Fairweather", "Child", "he", 10, RoleChild, ap(Look{Child: true, Build: 1, Skin: 0xf4c99f, Hair: HairMessy, HairC: 0xd0692e, Eye: 0x3a9a55, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Mark: 3}),
			Traits{Social: 0.8, Diligent: 0.1, Brave: 0.6, Temper: 0.4, Curious: 0.9, Pious: 0.1, Generous: 0.4, Cheer: 0.85}, "Fairweather Cottage", "", 1,
			[]ItemID{IApple, IPie, IFang}, []ItemID{ICabbage, IBook}, "Nan's grandson. Mischief on two legs.", 0, 2},
		{"Dorrin Ashby", "Woodcutter", "he", 35, RoleWoodcutter, ap(Look{Build: 2, Height: 2, Skin: 0xa66d43, Hair: HairShort, HairC: 0x4a3222, Beard: 2, Top: TopJerkin, C1: 0x8a3a2a, C2: 0x5a4a3a, Mark: 1}),
			Traits{Social: 0.2, Diligent: 0.8, Brave: 0.75, Temper: 0.5, Curious: 0.2, Pious: 0.2, Generous: 0.4, Cheer: 0.35}, "Ashby Cabin", "", 0,
			[]ItemID{IAle, IStew, IAxe}, []ItemID{IFlowers, IBook}, "Lives at the forest's edge and prefers trees to people.", 0, 55},
	}
}

var relSeeds = []struct {
	a, b string
	aff  float64
	tag  string
	mut  bool
}{
	{"Marta Hollis", "Pip Hollis", 65, "family", true},
	{"Marta Hollis", "Nanette Fairweather", 55, "friend", true},
	{"Marta Hollis", "Oswin Pell", -18, "rival", true},
	{"Marta Hollis", "Wen Lo", 30, "friend", true},
	{"Bram Ironvale", "Elsie Ironvale", 85, "spouse", true},
	{"Bram Ironvale", "Bea Ironvale", 90, "family", true},
	{"Elsie Ironvale", "Bea Ironvale", 90, "family", true},
	{"Nanette Fairweather", "Tam Fairweather", 85, "family", true},
	{"Bea Ironvale", "Tam Fairweather", 70, "friend", true},
	{"Tobin Reed", "Kael Dunmore", 28, "friend", true},
	{"Captain Rhea Stonehart", "Tobin Reed", 45, "mentor", true},
	{"Captain Rhea Stonehart", "Kael Dunmore", 5, "colleague", true},
	{"Hettie Crumb", "Oswin Pell", -25, "rival", true},
	{"Lark", "Mira Venn", 50, "friend", true},
	{"Pip Hollis", "Lark", 60, "crush", false},
	{"Lark", "Pip Hollis", 25, "friend", false},
	{"Brother Aldo", "Elsie Ironvale", 50, "friend", true},
	{"Gil Barrow", "Hettie Crumb", 35, "friend", true},
	{"Dorrin Ashby", "Bram Ironvale", 35, "friend", true},
	{"Mira Venn", "Brother Aldo", -10, "rival", true},
	{"Kael Dunmore", "Mira Venn", -30, "distrust", false},
	{"Nanette Fairweather", "Brother Aldo", 40, "friend", true},
	{"Gil Barrow", "Wen Lo", 25, "friend", true},
	{"Lark", "Marta Hollis", 40, "friend", true},
	{"Tam Fairweather", "Kael Dunmore", -15, "wary", false},
}

func (w *World) SpawnRoster() {
	for _, d := range rosterDefs() {
		a := w.spawnNPC(d)
		w.ByName[d.name] = a
	}
	for _, a := range w.Actors {
		if a.NPC == nil {
			continue
		}
		for _, b := range w.Actors {
			if b.NPC == nil || a == b {
				continue
			}
			r := a.NPC.R(b.ID)
			r.Fam, r.Aff, r.Trust, r.Respect = 50, 10, 30, 20
		}
	}
	for _, s := range relSeeds {
		a, b := w.ByName[s.a], w.ByName[s.b]
		if a == nil || b == nil {
			continue
		}
		r := a.NPC.R(b.ID)
		r.Aff, r.Tag, r.Fam, r.Trust = s.aff, s.tag, 90, 50+s.aff/2
		if s.mut {
			r2 := b.NPC.R(a.ID)
			r2.Aff, r2.Tag, r2.Fam, r2.Trust = s.aff, s.tag, 90, 50+s.aff/2
		}
	}
	w.initLife()
	// warden patrol routes (tile waypoints)
	route := []pt{{60, 44}, {71, 39}, {95, 45}, {85, 23}, {61, 23}, {50, 37}, {36, 45}, {23, 45}, {30, 52}, {50, 60}, {61, 70}, {62, 53}}
	for _, n := range []string{"Tobin Reed", "Kael Dunmore", "Captain Rhea Stonehart"} {
		if a := w.ByName[n]; a != nil {
			a.NPC.Patrol = route
			a.NPC.PatrolI = w.Rng.Intn(len(route))
		}
	}
	w.seedMasters() // who already practises a fighting art, and how they came by it
}

func (w *World) buildingNamed(name string) *Building {
	for _, b := range w.Buildings {
		if b.Name == name && b.Map == w.Over {
			return b
		}
	}
	for _, b := range w.Buildings {
		if b.Name == name && b.Map != nil && b.Map.Town != "" {
			return b // a home in a place out in the realm (liveplace.go)
		}
	}
	return nil
}

func (w *World) spawnNPC(d npcDef) *Actor {
	a := &Actor{ID: w.NewID(), Name: d.name, Kind: KNPC, Map: w.Over, Speed: 54, Inv: NewInv(), Coins: d.coins, Size: 5}
	a.Sheet = NewSheet(d.look)
	if d.look.Race == Stoneborn {
		a.Size = 7
		a.Big = true
	}
	a.MaxHP, a.HP = 60, 60
	if d.role == RoleWarden {
		a.MaxHP, a.HP = 140, 140
		if d.look.Race == Stoneborn {
			a.MaxHP, a.HP = 220, 220
		}
	}
	if d.role == RoleChild {
		a.Speed = 60
		a.MaxHP, a.HP = 30, 30
	}
	if d.role == RoleElder {
		a.Speed = 38
	}
	n := &NPC{Role: d.role, Title: d.title, Age: d.age, Pron: d.pron, Tr: d.tr, Likes: d.likes, Dislikes: d.dislikes,
		Rel: map[int]*Rel{}, Knows: map[int]bool{}, Told: map[int]map[int]bool{}, Greeted: map[int]float64{}, Bio: d.bio, Shift: d.shift}
	a.NPC = n
	n.Home = w.buildingNamed(d.home)
	if d.work != "" {
		n.Work = w.buildingNamed(d.work)
	}
	if n.Home != nil {
		n.Home.Residents = append(n.Home.Residents, a)
		if n.Work == n.Home && n.Home.Owner == nil && d.role != RoleCook && d.role != RoleBard && d.role != RoleWarden {
			n.Home.Owner = a
		}
		if d.role == RoleWarden && d.title == "Warden Captain" {
			n.Home.Owner = a
		}
	}
	if d.role == RoleSmith && n.Work != nil {
		n.Work.Owner = a
	}
	if d.role == RoleHerbalist {
		n.Work = nil
	}
	n.Sched = schedFor(d.role, d.shift, false)
	for i := range n.Needs {
		n.Needs[i] = 60 + w.Rng.Float()*30
	}
	n.Emo.Happy = d.tr.Cheer*0.6 + 0.1
	n.Emo.Confidence = d.tr.Brave * 0.7
	// beds
	var beds []*Object
	if n.Home != nil {
		bm := n.Home.Map
		bld := n.Home.ID
		if n.Home.Upstairs != nil {
			bm = n.Home.Upstairs
			bld = -2
		}
		for _, o := range bm.Objects {
			if o.Kind == OBed && o.Name == "" && (o.Bld == bld || (bld == -2 && bm.Indoor)) {
				beds = append(beds, o)
			}
		}
	}
	// flatten spots
	type bs struct {
		o *Object
		s int
	}
	var spots []bs
	for _, o := range beds {
		for i := range o.Spots {
			spots = append(spots, bs{o, i})
		}
	}
	if d.bed < len(spots) {
		n.Bed, n.BedSpot = spots[d.bed].o, spots[d.bed].s
	}
	// starting position: in bed if asleep at dawn, else at home
	if n.Bed != nil {
		bx, by := n.Bed.SpotPos(n.BedSpot)
		a.Map = n.Bed.Map
		a.X, a.Y = bx, by
		if n.BlockAt(6.5) == ActSleep {
			w.SitOn(a, n.Bed, n.BedSpot)
		} else {
			a.Y += 40
			w.Unstick(a)
		}
	} else if n.Home != nil {
		a.X, a.Y = n.Home.Center()
	}
	// stock their pockets with a little food
	a.Inv.Add(IBread, w.Rng.Intn(2))
	w.Actors = append(w.Actors, a)
	return a
}
