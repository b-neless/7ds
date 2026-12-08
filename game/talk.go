package game

import (
	"fmt"
	"math"
	"sort"
)

// talkOptions builds the contextual interaction wheel for an NPC: what you
// can do depends on who they are, what they're doing, the time, your
// relationship and the story so far.

func (g *Game) talkOptions(npc *Actor) []wheelOpt {
	w := g.W
	p := w.Player
	n := npc.NPC
	r := n.R(p.ID)
	var o []wheelOpt
	add := func(l string, f func() string) { o = append(o, wheelOpt{l, f}) }
	if offer := w.offerOptions(npc); offer != nil {
		o = append(o, offer...) // a parent's offer, answered first (family_time.go)
	}
	o = append(o, w.childQuestions(npc)...) // a child's questions (family_time.go)
	o = append(o, w.askOptions(npc)...)     // and asking to go places
	if bornInWorld(p) && !w.can(p, CapConverse) {
		return append(o, g.littleTalk(npc)...) // words, not conversations, yet (infant_play.go)
	}
	if p.hasFx("mute") {
		// the Law of Silence took your voice: you can sign, and nod
		add("Make yourself understood by signs", func() string {
			return pickStr(w, "*watches your hands, frowning, then nods* ...I think I follow.", "*tilts their head* You can't speak? ...Write it down, then.")
		})
		add("Goodbye", nil)
		return o
	}
	if formOf(p) == "wolf" {
		// Beast Form is wordless
		add("Growl", func() string {
			n.Emo.Fear = math.Min(1, n.Emo.Fear+0.2)
			return pickStr(w, "*backs away slowly* Easy... easy now.", "*stares* That's no ordinary wolf.", "Get away! Shoo!")
		})
		add("Goodbye", nil)
		return o
	}
	if npc.Sleeping {
		add("Wake them up", func() string {
			w.StandUp(npc)
			npc.Sleeping = false
			r.Aff -= 4
			n.Emo.Anger = math.Min(1, n.Emo.Anger+0.3)
			n.Act = nil
			npc.Talking = p
			return pickStr(w, "Wha— what?! Do you know what time it is?", "Mmph... this had better be important.", "Who's there?! Oh. You.")
		})
		add("Goodbye", nil)
		return o
	}
	if h := w.happeningFor(npc); h != nil && h.Kind == "ring" && p.Inv.Count(ILostRing) > 0 {
		add("I found your ring", func() string { return w.ReturnRing(npc) })
	}
	if w.Brawl.in(npc.ID) {
		add("Break it up!", func() string { return w.BreakUpBrawl(npc) })
	}
	for _, t := range w.Tourneys {
		if t.State <= 1 && t.Day >= w.dayIndex() && t.Sponsor == npc.Name {
			add("About "+t.def().What, func() string {
				g.UI.open(&TourneyMenu{sel: tourneyIndex(w, t)})
				return ""
			})
			break
		}
	}
	if s := w.hopesTalk(npc); s != "" && r.Fam > 10 {
		add("Ask about their children's future", func() string { return w.hopesTalk(npc) })
	}
	if n.Role != RoleChild && npc.Kind == KNPC {
		w.initBelief(npc)
	}
	if r.Fam > 15 && n.Role != RoleChild {
		add("Ask about their faith", func() string { return w.beliefWords(npc) })
		if n.Faith != "" {
			add("Ask for a tale of their faith", func() string { return w.TellMyth(npc) })
		}
	}
	if n.Role == RolePriest {
		if p.Coins >= 5 {
			add("Put 5 coins in the alms box", func() string { return w.GiveAlms(5) })
		}
		if p.P.Faith != "dawn" {
			add("Take up the faith of the Dawn", func() string { return w.TakeUpFaith("dawn") })
		}
	}
	if n.Title == "Pilgrim" && n.Faith != "" && n.Faith != p.P.Faith && r.Fam > 10 {
		add("Take up their faith ("+faithDef(n.Faith).Name+")", func() string { return w.TakeUpFaith(n.Faith) })
	}
	for _, h := range w.Hearings {
		if !h.Done && h.Accused == npc.ID && h.Advocate != p.ID {
			h := h
			add("Offer to speak for them at their hearing", func() string { return w.SpeakFor(h) })
			break
		}
	}
	for _, d := range w.Debts {
		if !d.Paid && d.From == p.ID && d.To == npc.ID {
			add("Make amends", func() string { return w.MakeAmends(npc) })
			break
		}
	}
	if len(w.Records[npc.ID]) > 0 && r.Fam > 20 {
		add("Ask about the trouble they were in", func() string {
			if len(w.recordOf(npc.ID)) == 0 {
				return "\"That's all behind me. I paid what I owed and folk have been good about it.\""
			}
			return "\"I'm not proud of it. I'm paying it back, a bit each week. Give me time.\""
		})
	}
	g.inventionTalk(npc, add)
	if len(w.Legacies) > 0 && n.Role != RoleChild {
		add("Ask about someone from the past", func() string {
			pm := &PickMenu{Title: "Ask " + firstName(npc.Name) + " about..."}
			for i := len(w.Legacies) - 1; i >= 0 && len(pm.Items) < 10; i-- {
				lg := w.Legacies[i]
				pm.Items = append(pm.Items, lg.Name)
				pm.Acts = append(pm.Acts, func(g *Game) string { return w.legacyWords(npc, lg) })
			}
			g.UI.open(pm)
			return ""
		})
	}
	if n.Role == RoleScholar && w.Realm != nil && !w.isMinor(p) {
		add("Plan an expedition", func() string {
			g.UI.open(&ExpeditionMenu{})
			return ""
		})
	}
	if isHealer(npc) && !n.Sick.bedridden() && n.Role != RoleChild {
		add("Ask them to look at you", func() string {
			p.P.Patient = npc.ID
			return w.Examine(npc)
		})
		if p.P.Sick != nil || p.P.Injury.Bleed > 0 {
			add("Ask them to treat you", func() string {
				p.P.Patient = npc.ID
				return w.HealerTreat(npc)
			})
		}
	}
	if n.Role == RoleSmith && p.P.Sick != nil && p.P.Sick.Kind == IllTooth {
		add("Ask them to pull your bad tooth (3 coins)", func() string { return w.PullTooth(npc) })
	}
	if n.Sick != nil && p.P.Skill("healing") >= 5 && !isHealer(npc) {
		add("Look them over", func() string { return w.LookOver(npc) })
	}
	if n.Role == RoleChild && w.AgeOf(npc) >= 6 {
		add("What do you want to be?", func() string { return w.leaningTalk(npc) })
	}
	if n.Role == RoleChild && w.isMinor(p) {
		add("Play with them", func() string { return g.PlayWith(npc) })
	}
	if w.canAskApprenticeship(npc) {
		add("Ask to be taken on as their apprentice", func() string { return w.AskApprenticeship(npc) })
	}
	if w.isMinor(p) && bornInWorld(p) && w.isParentOf(npc, p) && w.stageOf(p) >= StageYoungChild {
		add("Tell them about your day", func() string { return w.tellYourDay(npc) }) // (housetalk.go)
	}
	if t := w.tutorFor(p); t == npc && w.isMinor(p) && !w.IsRestDay() && w.Hour() >= 8 && w.Hour() < 11 {
		add("Sit your lessons with "+firstName(npc.Name), func() string {
			msg := g.SitLessons()
			if msg == "#close" {
				g.UI.close(g.UI.top())
			}
			return msg
		})
	}
	if t, _ := w.teacher(); t == npc && w.isMinor(p) && !w.IsRestDay() && w.Hour() >= 8 && w.Hour() < 11 {
		add("Sit lessons with the others", func() string {
			msg := g.SitLessons()
			if msg == "#close" {
				g.UI.close(g.UI.top())
			}
			return msg
		})
	}
	if hasInt(p.P.Parents[:], npc.ID) {
		add("What do you hope I'll be?", func() string { return w.hopesForYou(npc) })
	}
	if s := w.tourneyTalk(npc); s != "" && n.Role != RoleChild {
		add("Talk about "+w.tourneyAheadName(npc), func() string { return w.tourneyTalk(npc) })
	}
	if t := w.judgedTurn(p, "craft"); t != nil && npc == w.tOrg(t) {
		add("Show the judge something you made", func() string {
			g.UI.open(&ShowCraftMenu{})
			return ""
		})
	}
	for _, t := range w.techniquesKnown(p) {
		t := t
		if !hasInt(t.Known, npc.ID) && w.styleLevel(npc, t.Style) >= 30 {
			add("Teach them "+t.Name, func() string {
				msg := w.TeachInvented(p, npc, t)
				if len(msg) > 8 && msg[:8] == "You show" {
					g.PassTime(w.Clock+60, "Again. Slower. There.", nil)
				}
				return msg
			})
		}
	}
	if npc == w.Caravan && w.Realm != nil && w.Realm.Home() != nil {
		for _, sv := range w.servicesFrom(w.Realm.Home().Name) {
			sv := sv
			if p.P.Booking == nil {
				add("Passage: "+w.serviceLines(sv), func() string { return w.BookPassage(sv) })
			}
		}
	}
	if npc == w.Caravan && w.Realm != nil {
		if len(p.P.Stakes) > 0 {
			add("Collect your share of the trade", func() string { return w.collectStakes() })
		}
		if s := w.stakeLine(); s != "" {
			add("How's my money doing?", func() string { return w.stakeLine() })
		} else {
			add("Put money into a trade run", func() string {
				g.UI.open(&InvestMenu{})
				return ""
			})
		}
	}
	if w.sellingPies(npc) {
		add("Buy a pie (3 pennies)", func() string { return w.BuyPie(npc) })
	}
	if w.recruitOffer(npc) {
		add("Take up the offer of a place", func() string {
			w.Promote(npc)
			for _, t := range w.Tourneys {
				t.Recruit = false
			}
			return "Welcome to the Wardens. The ring showed me enough; we'll teach you the rest."
		})
	}
	if txt := w.MainQuestTalk(npc); txt != "" {
		add("About the Wardens...", func() string {
			t := w.MainQuestTalk(npc)
			if t == "" {
				return txt
			}
			return t
		})
	}
	o = append(o, g.caseOptions(npc)...)
	if (n.Role == RoleFarmer || n.Role == RoleFisher) && !npc.Sleeping {
		add("What'll the weather do tomorrow?", func() string { return w.forecastLine() })
	}
	if n.Role == RoleInnkeeper && p.Inv.Count(ILegendPike) > 0 {
		add("Hang the Old King over the bar", func() string { return w.HangTheKing(npc) })
	}
	if n.Role == RoleInnkeeper && n.Work != nil && n.Work.IsOpen(w.Hour()) {
		add(fmt.Sprintf("A hot bath (%d gold)", bathPrice), func() string { return g.TakeBath(npc) })
		add(fmt.Sprintf("A trim and a shave (%d gold)", barberPrice), func() string {
			g.UI.close(g.UI.top())
			g.UI.open(&LookMenu{Barber: true, Keeper: npc})
			return "#close"
		})
	}
	if n.Role == RoleInnkeeper && w.playerHouse() == nil {
		add("Send a letter", func() string {
			g.UI.close(g.UI.top())
			g.UI.open(&WriteMenu{})
			return "#close"
		})
	}
	if n.Role == RoleInnkeeper && w.playerHouse() == nil && len(w.postWaiting()) > 0 {
		add(fmt.Sprintf("Any post for me? (%d)", len(w.postWaiting())), func() string {
			g.UI.close(g.UI.top())
			g.UI.open(&LetterMenu{})
			return "#close"
		})
	}
	if j, _ := w.jobFor(npc); j != nil {
		add(j.Label+fmt.Sprintf(" (%dg, 3 hours)", j.Pay), func() string { return g.WorkShift(npc) })
	}
	if npc.Name == "Gil Barrow" && !npc.Sleeping {
		add("Buy a laying hen (25 coins)", func() string { return w.BuyHen(p) })
		add(fmt.Sprintf("Buy a nanny goat (%d coins)", goatPrice), func() string { return w.BuyGoat(p) })
		add("Buy a cockerel (15 coins)", func() string { return w.BuyMale(p, PetHen) })
		add(fmt.Sprintf("Buy a billy goat (%d coins)", goatPrice), func() string { return w.BuyMale(p, PetGoat) })
		for _, a := range w.spareStock() {
			a := a
			add(fmt.Sprintf("Sell Gil %s the %s (%d coins)", a.Pet.PetName, stockNoun(a.Pet, w), stockPrice(a.Pet)), func() string { return w.SellStock(p, a) })
		}
	}
	if !npc.Sleeping && n.Role != RoleChild {
		add("Who could teach me to fight?", func() string { return w.AskAboutTeachers(npc) })
	}
	for _, s := range w.lessonOffers(npc) {
		s := s
		lbl := "Ask for a lesson in the " + s.Name
		if s.Philosophy == "coin" {
			lbl += " (8 coins)"
		}
		add(lbl, func() string { return g.TakeLesson(npc, s) })
	}
	if npc == w.Caravan && w.caravanHasTreatise() {
		add(fmt.Sprintf("Buy a scorched old book (%d)", treatisePrice), func() string { return w.BuyTreatise(npc) })
	}
	if w.mayTeachFishing(npc) {
		add("Fish beside "+firstName(npc.Name)+" and learn", func() string { return w.LearnFishing(npc) })
	}
	if w.nextBond(npc) != nil && !npc.Sleeping {
		add("Spend a while with "+firstName(npc.Name), func() string { return w.ShareMoment(npc) })
	}
	if w.willDice(npc) {
		add("Fancy a game of dice?", func() string {
			g.UI.close(g.UI.top())
			g.UI.open(&DiceMenu{Opp: npc})
			return "#close"
		})
	}
	if v := w.Visit; v != nil && v.Who == npc.ID && n.Act != nil && n.Act.Kind == ActVisit {
		if v.Invited && !v.Fed {
			add("Serve supper", func() string { return w.ServeSupper(npc) })
		}
		if !v.Thanked {
			add("Thanks for coming by", func() string { return w.ThankVisitor(npc) })
		}
	}
	if w.playerHouse() != nil && !isChild(npc) && w.homeOfSpouse(p) != n.Home && r.Fam >= 15 && (w.Visit == nil || w.Visit.Day < w.dayIndex()) {
		add("Come round for supper tomorrow?", func() string { return w.InviteToSupper(npc) })
	}
	if n.Role == RoleScholar && len(w.donatable()) > 0 {
		add("Give specimens to the Archive's collection", func() string { return w.Donate(npc) })
	}
	if n.Role == RoleScholar && p.hasInsects() {
		add("Sell insects to the Archive", func() string { return w.SellInsects(npc) })
	}
	if n.Role == RoleWarden && p.P.taxOwed() > 0 {
		add(fmt.Sprintf("Pay the hearth tax (%d gold)", p.P.taxOwed()), func() string { return w.PayTax(npc) })
	}
	o = append(o, w.serviceOptions(npc)...)
	if npc == w.Grinder && w.grinderHere() {
		if price, ids := w.grindPrice(p); len(ids) > 0 {
			add(fmt.Sprintf("Sharpen my blades (%d coins)", price), func() string { return w.Grind(p, npc) })
		} else {
			add("Sharpen my blades", func() string { return w.Grind(p, npc) })
		}
	}
	if n.Role == RoleSmith && !npc.Sleeping {
		if price, ids := w.mendPrice(p); len(ids) > 0 {
			add(fmt.Sprintf("Mend my gear (%d coins)", price), func() string { return w.Mend(p, npc) })
		}
	}
	if n.Quest != nil && (n.Quest.State == QOffered || n.Quest.State == QActive) {
		lbl := "Need any help?"
		if n.Quest.State == QActive {
			lbl = "About your request"
		}
		add(lbl, func() string {
			s, _ := w.QuestTalk(npc)
			return s
		})
	}
	if r.Fam < 5 {
		add("Introduce yourself", func() string {
			r.Fam = math.Max(r.Fam, 10)
			r.Aff += 2
			n.Remember(w, MemMet, p.ID, 0.2, "introduced themselves")
			intro := map[Role]string{
				RoleInnkeeper:  "Marta Hollis. I run the Kettle, which means I know everyone's business. Pleased to meet you!",
				RoleCook:       "I'm P-Pip. I cook here. The stew's mine. If it's bad, it's Aunt Marta's.",
				RoleBard:       "Lark, at your service. Bard, Sylph, and occasional heartbreaker.",
				RoleSmith:      "Bram Ironvale. Smith. Need something forged, come by the smithy.",
				RoleHerbalist:  "I'm Elsie. Bram's wife, Bea's mum, and the village's poultice-maker.",
				RoleChild:      "I'm " + firstName(npc.Name) + "! Are you an adventurer? Do you have a sword? Can I hold it?",
				RoleBaker:      "Hettie Crumb. Ovens on the west side of the square. Don't come before seven.",
				RoleMerchant:   "Oswin Pell, purveyor of fine and necessary goods. Very reasonable prices.",
				RolePriest:     "I am Brother Aldo, keeper of the Chapel of the Dawn. You are welcome there, always.",
				RoleScholar:    "Mira Venn. I keep the Archive. You may stare; everyone does.",
				RoleWarden:     firstName(npc.Name) + ". Warden of Thistledown. Keep the peace and we'll get along.",
				RoleFarmer:     "Gil Barrow. The fields south of the square are mine. Mind the fences.",
				RoleFisher:     "...Wen. I fish.",
				RoleElder:      "Nanette Fairweather, but everyone calls me Nan. Come here, let me look at you.",
				RoleWoodcutter: "Dorrin. Woodcutter. I live up by the trees.",
				RoleTraveller:  "Corin Vale, caravan master! Kingsbridge to the coast and every pothole between.",
			}[n.Role]
			if intro == "" {
				intro = "Pleased to meet you."
			}
			return intro
		})
	}
	add("Say something...", func() string {
		g.UI.close(g.UI.top())
		g.UI.open(&TalkPanel{NPC: npc})
		return "#close"
	})
	add("Chat", func() string {
		if n.Emo.Anger > 0.6 && r.Aff < 0 {
			return "Leave me alone."
		}
		r.Fam = math.Min(100, r.Fam+2)
		if s := w.bloodRemark(npc); s != "" {
			return s
		}
		if s := w.newLookRemark(npc); s != "" {
			return s
		}
		if s := w.attireRemark(npc); s != "" {
			return s
		}
		if h := w.happeningFor(npc); h != nil && h.Kind == "ring" {
			return "Have you seen a silver ring? I've lost mine somewhere near " + h.Place + ". There's a reward."
		}
		if s := w.drunkChat(npc); s != "" && w.amb().Chance(0.6) {
			return s
		}
		smell := w.smellRemark(npc)
		if w.Clock-n.Greeted[-p.ID] > 60 {
			n.Greeted[-p.ID] = w.Clock
			r.Aff = math.Min(100, r.Aff+1.5*p.P.hygieneCharm()*w.attire(p).charm)
			if drunkLevel(p.P.Drink) == 1 {
				r.Aff = math.Min(100, r.Aff+1) // merry company
			}
			if smell != "" {
				return smell
			}
			n.Needs[NSocial] = math.Min(100, n.Needs[NSocial]+10)
		}
		return w.smallTalk(npc, p)
	})
	add("Your day?", func() string { return w.dayReport(npc) })
	if npc == w.Caravan && w.caravanHasMap() {
		add(fmt.Sprintf("Buy an old map (%d)", treasureMapPrice), func() string { return w.BuyTreasureMap(npc) })
	}
	if npc == w.Caravan {
		if i := w.relicForSale(); i >= 0 {
			add(fmt.Sprintf("Buy %s (%d)", w.Relics[i].Name, caravanRelicPrice), func() string { return w.BuyRelic() })
		}
	}
	if w.derbyToday() && w.Hour() < derbyTo && npc == w.derbyHost() {
		if p.P.DerbyDay != w.today1() {
			add(fmt.Sprintf("Enter the derby (%d)", derbyFee), func() string { return w.EnterDerby(npc) })
		} else {
			add("How's the derby going?", func() string { return w.DerbyStanding() })
		}
	}
	if loreTeacher(npc) && !npc.Sleeping {
		add("Any weather lore?", func() string { return w.TeachLore(npc) })
	}
	add("Any rumours?", func() string { return w.rumour(npc) })
	if b := w.ShopOf(npc); b != nil || n.Role == RoleInnkeeper {
		if b == nil {
			b = n.Work
		}
		add("Trade", func() string {
			if why := w.RefusesService(npc); why != "" {
				return why
			}
			if b.Kind == BTavern && n.Role == RoleCook {
				b = w.BuildingByKind(BTavern)
			}
			g.UI.open(&ShopMenu{B: b, Keeper: npc})
			return ""
		})
	}
	if n.Role == RoleFarmer && npc.Name == "Gil Barrow" {
		add(fmt.Sprintf("Buy a horse (%d)", horsePrice), func() string { return w.BuyHorse(npc) })
		for k := mPony; k <= mMule; k++ {
			k := k
			add(fmt.Sprintf("Buy a %s (%d)", mountKinds[k].Name, mountKinds[k].Price), func() string { return w.BuyMount(npc, k) })
		}
		for _, id := range []ItemID{ISaddle, IBridle, ISaddlebags, IPackSaddle} {
			id := id
			add(fmt.Sprintf("Buy %s (%d)", aOrAn(lower(Items[id].Name)), Items[id].Price), func() string { return w.BuyTack(npc, id) })
		}
		if h, _ := w.lentHorse(p); h == nil {
			terms := "free, as a friend"
			if fee := w.hireTerms(p, npc); fee > 0 {
				terms = fmt.Sprintf("%d coins", fee)
			}
			add("Borrow a horse for three days ("+terms+")", func() string { return w.BorrowHorse(p, npc) })
		}
	}
	if n.Role == RoleMerchant && npc != w.Caravan {
		add("Banking", func() string {
			if why := w.RefusesService(npc); why != "" {
				return why
			}
			g.UI.open(&BankMenu{Banker: npc})
			return ""
		})
		if b := w.buildingNamed("Vacant Cottage"); b != nil && b.Owner == nil {
			add(fmt.Sprintf("Buy the Vacant Cottage (%d)", cottagePrice), func() string { return w.BuyCottage(npc) })
		}
	}
	if n.Role == RoleInnkeeper {
		add("Rent a room (10)", func() string {
			if why := w.ageCan(p, "room"); why != "" {
				return why
			}
			if p.Coins < 10 {
				return "Ten coins a night, love. Come back when you've got it."
			}
			p.Coins -= 10
			w.payOwner(n.Work, 10)
			p.P.RentDays += 1
			return "Same room as before, top of the stairs on the right. Breakfast's not included. Ha!"
		})
	}
	if ok, _ := w.canRomance(npc); ok {
		switch r.Romance {
		case RomMarried:
			add("Spend time together", func() string { return w.SpendTime(npc) })
			add("End the marriage", func() string { return w.EndRomance(npc) })
		case RomEngaged:
			add("About the wedding", func() string {
				return "Restday, at the chapel. Don't you dare be late."
			})
			add("Call off the wedding", func() string { return w.EndRomance(npc) })
		case RomCourting:
			if p.P.Courting == npc.ID {
				add("Propose", func() string { return w.Propose(npc) })
				add("End things", func() string { return w.EndRomance(npc) })
			}
		default:
			if r.Fam >= 20 && p.P.Spouse == 0 {
				add("Ask to walk out together", func() string { return w.AskCourt(npc) })
			}
		}
	}
	if n.Companion {
		add("Go home", func() string { return w.Dismiss(npc, "") })
	} else if w.canCompanion(npc) && r.Aff >= 30 {
		add("Come with me", func() string { return w.AskCompanion(npc) })
	}
	add("Give a gift", func() string {
		g.UI.open(&GiveMenu{NPC: npc})
		return ""
	})
	add("Compliment", func() string { return w.compliment(npc) })
	if w.canGuide(npc) && r.Aff > -20 && len(w.guideSpots()) > 0 {
		add("Ask them to show you the way somewhere", func() string {
			g.UI.open(&GuideMenu{NPC: npc})
			return ""
		})
	}
	if ballInPack(p) {
		add("Play catch", func() string { return w.PlayCatch(npc) })
	}
	if r.Aff >= 10 && n.Role != RoleChild {
		add("Lend them something", func() string {
			g.UI.open(&LendMenu{NPC: npc})
			return ""
		})
		add("Ask to borrow something", func() string { return w.BorrowFrom(p, npc, 5) })
	}
	if n.Home != nil && n.Role != RoleChild && (r.Aff >= 40 || r.Family) && (w.Hour() >= 17 || w.Hour() <= 4) {
		add("Ask to stay the night", func() string { return w.StayTheNight(npc) })
	}
	if b := w.BuildingByKind(BLibrary); b != nil && b.Shut && npc.ID == w.pol().Elder && !w.isMinor(p) {
		add("Offer to keep the Archive", func() string { return w.KeepTheArchive() })
	}
	if d := w.boundaryWith(npc); d != nil {
		add("Settle the boundary between you (5 coins)", func() string { return w.SettleBoundary(npc) })
	}
	if w.auctionOn() && npc == w.auctioneer() {
		add("Bid at the auction", func() string {
			g.UI.open(&AuctionMenu{})
			return ""
		})
	}
	if w.canPlanJourney(npc) {
		add("Plan to travel on together", func() string { return w.PlanJourney(npc) })
	}
	if r.Aff >= 10 && n.Role != RoleChild && !hasCloak(p) && !n.CloakLent {
		add("Ask to borrow their cloak", func() string { return w.BorrowCloak(p, npc) })
	}
	for _, l := range w.Loans {
		if !l.Done && l.Borrower == p.ID && l.Lender == npc.ID {
			add("Give back what you borrowed", func() string { return w.ReturnLoan(p, npc) })
			break
		}
	}
	for _, c := range sortedIDs(p.Inv.Items) {
		if it := Items[c]; it != nil && it.Cat == CatFood && it.Food >= 15 {
			add("Share a meal with them", func() string { return w.ShareMeal(p, npc) })
			break
		}
	}
	if p.Inv.Count(IBook) > 0 && n.Role != RoleChild {
		add("Read together", func() string { return w.ReadTogether(p, npc) })
	}
	if npc == w.archiveKeeper() || n.Role == RolePriest {
		add(map[bool]string{true: "Look through the parish register", false: "Search the Archive's records"}[n.Role == RolePriest], func() string {
			g.UI.open(&RecordsMenu{})
			return ""
		})
	}
	if npc.Name == "Mira Venn" && n.Role == RoleScholar {
		for i := len(p.P.Journals) - 1; i >= 0; i-- {
			if j := w.journalByID(p.P.Journals[i]); j != nil && j.AuthorID != p.ID {
				add(fmt.Sprintf("Sell %s's journal to the Archive (%d gold)", j.Author, min(w.journalWorth(j), npc.Coins)), func() string { return w.SellJournal(p, npc) })
				break
			}
		}
	}
	if npc == w.archiveKeeper() && len(w.archiveJournals()) > 0 {
		add("Read the journals in the Archive", func() string {
			g.UI.open(&JournalReader{books: w.archiveJournals()})
			return ""
		})
	}
	if n.Low >= 0.3 && r.Aff >= 25 && n.Role != RoleChild {
		add("Sit with them a while", func() string { return w.SitWith(npc) })
	}
	if n.Role != RoleChild && w.AgeOf(npc) >= 18 && r.Fam >= 20 {
		add("Offer a hug", func() string { return w.OfferHug(npc) })
	}
	if m := n.RecallAbout(p.ID, MemTheft); m != nil && m.Str > 0.1 && p.Coins >= 10 {
		add("Offer to make good what you took (10 coins)", func() string { return w.MakeGood(npc, m) })
	}
	if m := n.RecallAbout(p.ID, MemTheft, MemAssault, MemThreat, MemInsult, MemBrokenPromise); m != nil && m.Str > 0.2 {
		add("Apologise", func() string {
			if r.Aff < -65 {
				return "Sorry? Sorry doesn't cover it."
			}
			m.Str *= 0.4
			r.Aff = math.Min(100, r.Aff+10)
			n.Remember(w, MemApology, p.ID, 0.3, "apologised")
			n.Emo.Anger *= 0.5
			return pickStr(w, "...Fine. I accept your apology. Don't make me regret it.", "Hm. Thank you for saying so.", "Alright. Water under the bridge. Mostly.")
		})
	}
	if npc.Name == "Captain Rhea Stonehart" && w.quest("main") == nil && p.P.Rank == 0 {
		add("I want to join the Wardens", func() string {
			w.StartMainQuest()
			w.setMainStage(1)
			return "Do you now? Plenty say so. Show me: the dummies in the yard, ten good strikes, and show me your magic three times. Then we'll talk."
		})
	}
	if npc.Name == "Captain Rhea Stonehart" && p.P.Rank >= 1 && p.P.Rank < len(RankNames)-1 {
		add("Ask for promotion", func() string {
			if why := w.ageCan(p, "wardens"); why != "" {
				return why
			}
			next := p.P.Rank + 1
			if w.ValorOf(p) < RankValor[next] {
				return fmt.Sprintf("A %s needs Valor of %.0f. You're at %.0f. Fight the Hollowing, train, and come back.", RankNames[next], RankValor[next], w.ValorOf(p))
			}
			if p.HP < p.MaxHP*0.6 {
				return "Not like that. Get yourself patched up first."
			}
			p.P.RankExam = true
			g.UI.close(g.UI.top())
			w.StartSpar(p, npc)
			npc.Say("The exam is simple: beat me. Ready?", 3)
			return "#close"
		})
	}
	if n.Role == RoleWarden || npc.Name == "Dorrin Ashby" || npc.Name == "Bram Ironvale" {
		add("Spar with me", func() string {
			if n.Act != nil && n.Act.Kind == ActWork && n.Role != RoleWarden {
				return "I'm working. Come back when the forge is cold."
			}
			if p.HP < p.MaxHP*0.5 {
				return "You're in no state to fight. Rest first."
			}
			g.UI.close(g.UI.top())
			w.StartSpar(p, npc)
			return "#close"
		})
	}
	if f := w.FestivalToday(); f >= 0 && f != 3 && w.Festival && npc == w.festJudge() && !w.contestEntered() && w.FestJudged != w.dayIndex() {
		label := map[int]string{0: "Enter the flower-crown contest", 1: "Run the footrace", 2: "Enter a dish for the supper"}[f]
		add(label, func() string {
			r := w.EnterContest(npc)
			if w.Race != nil {
				return r + "#close"
			}
			return r
		})
	}
	if npc == w.Caravan {
		for k := range hawkKinds {
			k := k
			add(fmt.Sprintf("A young %s from the Kingsbridge mews (%d)", hawkKinds[k].Noun, hawkKinds[k].Price), func() string { return w.BuyHawk(k) })
		}
	}
	if npc.Name == "Mira Venn" {
		has := false
		for _, t := range artifactTable {
			if isArtifact(t.id) && p.Inv.Count(t.id) > 0 {
				has = true
			}
		}
		if has {
			add("Donate finds to the Archive", func() string { return w.DonateFinds(npc) })
		}
		if bornInWorld(p) && !p.P.MagicKnown {
			add("Ask whether you've any magic in you", func() string { return w.assessMagic(npc, p) })
		} else {
			add("Magic lesson (20)", func() string { return w.magicLesson(npc, p, r) })
		}
	} else if w.knowsThreads(npc) {
		// out in the realm, a scholar of the place with the old learning
		// looks and teaches as Mira does (realm_teachers.go)
		if bornInWorld(p) && !p.P.MagicKnown {
			add("Ask whether you've any magic in you", func() string { return w.assessMagic(npc, p) })
		} else {
			add("Magic lesson (20)", func() string { return w.magicLesson(npc, p, r) })
		}
	}
	if npc.Name == "Brother Aldo" {
		if i := w.relicWhere("monks"); i >= 0 && w.knowsRelic(i) {
			add("Ask about "+w.Relics[i].Name, func() string { return w.AskMonkRelic(npc) })
		}
		add("Meditate together", func() string {
			if p.P.Codex[fmt.Sprintf("medit:%d", w.Day())] {
				return "Once a day is plenty. Peace isn't a race."
			}
			p.P.Codex[fmt.Sprintf("medit:%d", w.Day())] = true
			w.Grow(p, "resolve", 1.5, 0)
			r.Aff += 3
			return "Breathe in the dawn... breathe out the dark. Again. (+Resolve)"
		})
	}
	add("Ask directions", func() string {
		g.UI.open(&DirectionsMenu{NPC: npc})
		return ""
	})
	add("Threaten", func() string {
		r.Aff -= 15
		n.Remember(w, MemThreat, p.ID, 0.6, "threatened me")
		ev := w.NewEvent(EvAssault, p, npc, w.placeName(npc.X, npc.Y), 0.3, false)
		n.Knows[ev.ID] = true
		if n.Tr.Brave > 0.7 || n.Role == RoleWarden {
			n.Emo.Anger = math.Min(1, n.Emo.Anger+0.4)
			if n.Role == RoleWarden {
				w.Crime.Level = math.Min(5, w.Crime.Level+0.5)
			}
			return pickStr(w, "Try it. I dare you.", "You're making a mistake.", "Threaten me again and you'll eat that tongue.")
		}
		n.Emo.Fear = math.Min(1, n.Emo.Fear+0.5)
		if npc.Coins > 5 && w.Rng.Chance(0.5) {
			give := npc.Coins / 4
			npc.Coins -= give
			p.Coins += give
			w.CrimeEvent(p, CrimeTheft, nil, npc)
			return fmt.Sprintf("P-please! Here, take it! (They hand you %d coins.)", give)
		}
		return pickStr(w, "Please, I don't want trouble!", "Leave me alone!", "I'll scream!")
	})
	o = append(o, g.magicTalk(npc)...)     // their magic, if you know of it (threads_talk.go)
	o = append(o, w.rideOptions(npc)...)   // a ride on your horse (ride_double.go)
	o = append(o, w.originOptions(npc)...) // where you came from (origins.go)
	add("Goodbye", nil)
	return o
}

func (w *World) dayReport(npc *Actor) string {
	n := npc.NPC
	mood, _ := n.Mood()
	cur := "nothing much"
	if n.Act != nil {
		cur = n.Act.Label
	}
	h := w.Hour()
	next := ""
	for _, b := range n.Sched {
		if b.From > h {
			next = fmt.Sprintf(" Around %d o'clock I'll be %s.", int(b.From), ActNames[b.Kind])
			if b.Kind == ActWork && n.Work != nil {
				next = fmt.Sprintf(" From %d I'm back at %s.", int(b.From), n.Work.Name)
			}
			break
		}
	}
	feel := map[string]string{
		"frightened": "Honestly? I'm scared.", "angry": "I'm in a foul mood, if you must know.", "downcast": "I'm a bit low today.",
		"exhausted": "I'm dead on my feet.", "hungry": "I'm starving.", "cheerful": "I'm having a lovely day!", "stressed": "It's been a lot.",
		"content": "Can't complain.",
	}[mood]
	s := fmt.Sprintf("Right now I'm %s. %s%s", cur, feel, next)
	if n.Needs[NHunger] < 35 {
		s += " I could do with a meal."
	}
	if n.Needs[NEnergy] < 30 {
		s += " Need my bed soon."
	}
	if w.IsRestDay() {
		s += " It's Restday, so there's the festival tonight."
	}
	return s
}

func (w *World) rumour(npc *Actor) string {
	n := npc.NPC
	p := w.Player
	var best *Event
	bs := 0.0
	for _, ev := range w.Events {
		if !n.Knows[ev.ID] || p.P.Heard[ev.ID] {
			continue
		}
		s := ev.Sal * math.Pow(0.7, float64(w.Day()-ev.Day))
		if ev.Kind == EvLegend {
			s *= 0.15 // old stories aren't news
		}
		if ev.Who == p.ID && ev.Crime && n.R(p.ID).Aff < 0 {
			continue
		}
		if s > bs {
			bs, best = s, ev
		}
	}
	if best != nil {
		p.P.Heard[best.ID] = true
		n.lastTold = best.ID
		t := w.eventText(best, npc)
		w.noteRumour(best, t, firstName(npc.Name)+" told you")
		t += w.truthSense(best, npc) // Lie Sense (threads_fx.go)
		if best.Who == p.ID {
			if best.Crime {
				return "Folk say " + t + " ...That's you, isn't it?"
			}
			return "Everyone's talking about it: " + t + " That was you! Well done."
		}
		if best.Kind == EvLegend || best.Kind == EvDeath {
			return t
		}
		return pickStr(w, "Have you heard? ", "Word is... ", "Between you and me: ") + t
	}
	// what folk say of someone who's been before the court (justice.go)
	for _, id := range sortedKeys(w.Records) {
		if a := w.actorByID(id); a != nil && a != npc && a != p && !a.Removed && hash01(fmt.Sprintf("rec:%d:%d:%d", npc.ID, id, w.dayIndex())) < 0.3 {
			if s := w.recordWords(a); s != "" {
				return s
			}
		}
	}
	tips := []string{
		"Wolves have been bold in the north woods. Violet eyes, some say.",
		"The old mine in the east cliffs has ore, if you've a pickaxe. And something else, maybe.",
		"Hettie sells out of bread by noon. Go early.",
		"Captain Rhea's looking for capable folk. Not that she'll say so.",
		"Mira at the Archive knows more about old magic than anyone in the valley.",
		"The caravan from Kingsbridge comes every third day. Oswin's prices drop when it does.",
		"If you're ever hurt, Brother Aldo will patch you up at the chapel.",
		"Wen's the best fisher on the Wend. Doesn't say much, though.",
		"There's a festival in the square every Restday evening.",
	}
	if n.Role == RoleChild {
		tips = []string{"Tam says there's a ghost in the mine!", "I saw a wolf with PURPLE eyes!", "Kael is scary. Don't tell him I said that."}
	}
	return tips[w.Rng.Intn(len(tips))]
}

func (w *World) compliment(npc *Actor) string {
	n := npc.NPC
	p := w.Player
	r := n.R(p.ID)
	key := fmt.Sprintf("comp:%d:%d", npc.ID, w.Day())
	if p.P.Codex[key] {
		return pickStr(w, "You already said that. Are you after something?", "Twice in one day? Hmm.")
	}
	p.P.Codex[key] = true
	if r.Aff < -25 {
		return "Flattery won't fix what you did."
	}
	gain := 3 + n.Tr.Cheer*3
	if n.Tr.Temper > 0.6 {
		gain *= 0.5
	}
	r.Aff = math.Min(100, r.Aff+w.warmth(npc, gain))
	n.Emo.Happy += 0.1
	n.Emo.Embarrass = 0.6
	n.Remember(w, MemCompliment, p.ID, 0.2, "said something kind")
	switch {
	case n.Role == RoleChild:
		return "Hehe! You're funny."
	case n.Tr.Temper > 0.6:
		return "Hmph. ...Thanks."
	case n.Tr.Cheer > 0.7:
		return "Oh, stop it! ...No, go on."
	}
	return pickStr(w, "That's kind of you to say.", "Well! Thank you.", "You're too kind.")
}

// GiveMenu picks an item to give to an NPC.
type GiveMenu struct {
	NPC *Actor
	l   list
}

func (m *GiveMenu) Name() string { return "give" }
func (m *GiveMenu) Update(g *Game) bool {
	p := g.W.Player
	ids := p.Inv.Sorted(-1)
	m.l.items = nil
	for _, id := range ids {
		m.l.items = append(m.l.items, fmt.Sprintf("%s x%d", Items[id].Name, p.Inv.Count(id)))
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 200, 90, 240, 13, 15
	c := m.l.update(g)
	if c == -2 {
		return true
	}
	if c >= 0 && c < len(ids) {
		reply := g.W.GiveGift(m.NPC, ids[c])
		g.UI.close(m)
		g.UI.Say(m.NPC, "", reply)
		return false
	}
	return false
}
func (m *GiveMenu) Draw(g *Game, fb *Img) {
	panel(fb, 180, 60, 280, 230)
	fb.Text(196, 70, "Give "+firstName(m.NPC.Name)+" something", uiSel, 1)
	m.l.draw(fb, uiInk)
}

// GiveGift applies a gift's effect on the relationship and memory.
func (w *World) GiveGift(npc *Actor, id ItemID) string {
	p := w.Player
	n := npc.NPC
	r := n.R(p.ID)
	if !p.Inv.Take(id, 1) {
		return ""
	}
	if r.Owed > 0 {
		r.Owed-- // a favour made up for (threads_talk.go)
	}
	if msg, ok := w.returnedFromDead(npc, id); ok {
		return msg
	}
	if msg, ok := w.returnedKit(npc, id); ok {
		return msg
	}
	if msg := w.choreGift(npc, id); msg != "" {
		return msg
	}
	if id == IJournal {
		p.Inv.Add(id, 1)
		w.heldJournals(p)
		p.Inv.Take(id, 1)
		if npc.Name == "Mira Venn" {
			w.journalHandedTo(p, -1)
			return "A journal for the Archive? I'll keep it safe, and anyone who comes after can read it."
		}
		w.journalHandedTo(p, npc.ID)
		npc.Inv.Add(id, 1)
		return "A journal? I'll take good care of it."
	}
	if Items[id].Cat == CatQuest {
		p.Inv.Add(id, 1)
		return "I think you should keep that."
	}
	npc.Inv.Add(id, 1)
	liked, disliked := false, false
	for _, l := range n.Likes {
		if l == id {
			liked = true
		}
	}
	for _, d := range n.Dislikes {
		if d == id {
			disliked = true
		}
	}
	name := Items[id].Name
	if (id == IHazelCake || id == ISalmonPie) && !disliked {
		liked = true // nobody turns down a good bake
	}
	child := n.Role == RoleChild || w.AgeOf(npc) < 14
	if child && (id == IWoodToy || id == IClothBall || id == IWovenBall || id == IFlowerCrown || id == ICarving) {
		liked = true // what child wouldn't
		n.Needs[NFun] = 100
	}
	if id == IFlowerCrown && n.Tr.Cheer > 0.4 && !disliked {
		liked = true
	}
	if id == IBracelet && !disliked {
		if r.Aff >= 30 {
			r.Aff = math.Min(100, r.Aff+w.warmth(npc, 12))
			n.Remember(w, MemGift, p.ID, 0.8, "made me a friendship bracelet")
			w.Emit(npc.Map, PHeart, npc.X, npc.Y-34, 0, 3, 0)
			return pickAmb(w, "You made this? For me? I'll wear it always.", "*ties it on straight away* There. Friends, then.")
		}
		r.Aff = math.Min(100, r.Aff+w.warmth(npc, 2))
		return "Oh. That's... a kind thought. Thank you."
	}
	if w.isBirthday(npc) && n.BdayGift != w.Day() && !disliked {
		// the first present on a birthday counts double; a favourite, far more
		n.BdayGift = w.Day()
		w.learnBirthday(npc)
		gain := 10.0
		if liked {
			gain = 30
		}
		r.Aff = math.Min(100, r.Aff+gain)
		n.Emo.Happy = math.Min(1, n.Emo.Happy+0.3)
		n.Remember(w, MemGift, p.ID, 0.9, "remembered my birthday")
		w.Emit(npc.Map, PHeart, npc.X, npc.Y-34, 0, 5, 0)
		if liked {
			return pickStr(w, "On my birthday, and my favourite! You've made my whole year.", "You remembered! And "+lower(name)+"! Oh, come here.")
		}
		return pickStr(w, "A birthday present? For me? Nobody ever... thank you.", "You remembered my birthday! That's the nicest thing.")
	}
	if n.Sick != nil && (id == IPotion || id == IHerb) {
		strength := 0.45
		if id == IHerb {
			strength = 0.2
		}
		strength *= 1 + p.P.Skill("healing")/100 // you get better at it
		p.P.GrowSkill("healing", 1)
		ill := n.Sick.Name()
		w.Treat(npc, strength)
		r.Aff = math.Min(100, r.Aff+12)
		r.Trust = math.Min(100, r.Trust+8)
		n.Remember(w, MemHelped, p.ID, 0.8, "brought me medicine when I was ill")
		w.Emit(npc.Map, PHeart, npc.X, npc.Y-34, 0, 3, 0)
		if n.Sick == nil {
			return "Oh, that's done it. I feel human again. Thank you."
		}
		return "For " + ill + "? You're kind. I feel a little better already."
	}
	switch {
	case liked:
		r.Aff = math.Min(100, r.Aff+w.warmth(npc, 15))
		n.Emo.Happy += 0.25
		n.Remember(w, MemGift, p.ID, 0.7, "gave me "+lower(name))
		w.Emit(npc.Map, PHeart, npc.X, npc.Y-34, 0, 3, 0)
		ev := w.NewEvent(EvGift, p, npc, w.placeName(npc.X, npc.Y), 0.35, false)
		n.Knows[ev.ID] = true
		return pickStr(w, "For me? I love "+lower(name)+"! Thank you!", "Oh! How did you know? This is my favourite!", "You remembered! You're a treasure.")
	case disliked:
		r.Aff -= 6
		n.Remember(w, MemInsult, p.ID, 0.2, "gave me "+lower(name)+", of all things")
		return pickStr(w, "...A "+lower(name)+". How... thoughtful.", "Ugh. I can't stand these.", "Is this a joke?")
	case Items[id].Food > 0 && n.Needs[NHunger] < 50:
		r.Aff = math.Min(100, r.Aff+8)
		n.Needs[NHunger] = math.Min(100, n.Needs[NHunger]+Items[id].Food)
		npc.Inv.Take(id, 1)
		n.Remember(w, MemGift, p.ID, 0.4, "fed me when I was hungry")
		return "Oh, I'm famished. Bless you."
	}
	r.Aff = math.Min(100, r.Aff+w.warmth(npc, 4))
	n.Remember(w, MemGift, p.ID, 0.3, "gave me "+lower(name))
	return pickStr(w, "That's kind. Thank you.", "Oh! Thank you.", "Well, I'll find a use for it.")
}

func lower(s string) string {
	if s == "" {
		return s
	}
	b := []byte(s)
	if b[0] >= 'A' && b[0] <= 'Z' {
		b[0] += 32
	}
	return string(b)
}

// DirectionsMenu lets you ask where a place is.
type DirectionsMenu struct {
	NPC *Actor
	l   list
	bs  []*Building
}

func (m *DirectionsMenu) Name() string { return "directions" }
func (m *DirectionsMenu) Update(g *Game) bool {
	w := g.W
	if m.bs == nil {
		for _, b := range w.Buildings {
			if b.Map == w.Over && b.Kind != BHouse {
				m.bs = append(m.bs, b)
			}
		}
		sort.Slice(m.bs, func(i, j int) bool { return m.bs[i].Name < m.bs[j].Name })
	}
	m.l.items = nil
	for _, b := range m.bs {
		m.l.items = append(m.l.items, b.Name)
	}
	m.l.items = append(m.l.items, "The Old Mine")
	m.l.x, m.l.y, m.l.w, m.l.rowH = 220, 90, 200, 13
	c := m.l.update(g)
	if c == -2 {
		return true
	}
	if c >= 0 {
		var tx, ty float64
		name := "the Old Mine"
		if c < len(m.bs) {
			tx, ty = m.bs[c].Center()
			name = m.bs[c].Name
		} else {
			tx, ty = tileCenter(90, 21)
		}
		g.UI.close(m)
		g.UI.Say(m.NPC, "", w.directions(m.NPC, tx, ty, name))
	}
	return false
}
func (m *DirectionsMenu) Draw(g *Game, fb *Img) {
	panel(fb, 200, 60, 240, 230)
	fb.Text(216, 70, "Where to?", uiSel, 1)
	m.l.draw(fb, uiInk)
}

func (w *World) directions(npc *Actor, tx, ty float64, name string) string {
	x, y := npc.X, npc.Y
	if npc.Map != w.Over {
		x, y = tileCenter(53, 37)
	}
	dx, dy := tx-x, ty-y
	d := math.Hypot(dx, dy) / TS
	if d < 4 {
		return "You're practically standing in it!"
	}
	dir := ""
	if dy < -d*TS*0.35 {
		dir = "north"
	} else if dy > d*TS*0.35 {
		dir = "south"
	}
	if dx > d*TS*0.35 {
		dir += "east"
	} else if dx < -d*TS*0.35 {
		dir += "west"
	}
	far := "a short walk"
	if d > 25 {
		far = "a fair walk"
	}
	if d > 50 {
		far = "a long way"
	}
	return fmt.Sprintf("%s? Head %s from here, %s. %s", name, dir, far, pickStr(w, "Can't miss it.", "Follow the road.", "Ask again if you get lost."))
}
