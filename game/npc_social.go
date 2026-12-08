package game

import (
	"math"
	"strings"
)

// Conversations between NPCs happen on their own. Lines are generated from
// authored templates filled with context: relationships, moods, the weather,
// jobs, and events each speaker actually knows about. Gossip moves knowledge
// from one head to another, which is how news (and your reputation) spreads.

type convLine struct {
	Who  *Actor
	Text string
}

type Conv struct {
	A, B   *Actor
	Lines  []convLine
	I      int
	T      float64
	Topic  string
	Ev     *Event
	EvText string // the gossip as it was told
	Effect func(w *World)
}

func (w *World) StartConv(a, b *Actor) {
	if a.NPC == nil || b.NPC == nil || a.NPC.Conv != nil || b.NPC.Conv != nil {
		return
	}
	c := &Conv{A: a, B: b}
	w.buildConv(c)
	if len(c.Lines) == 0 {
		return
	}
	a.NPC.Conv, b.NPC.Conv = c, c
	if a.Seat == nil {
		a.HasGoal = false
		a.FaceToward(b.X, b.Y)
	}
	if b.Seat == nil {
		b.HasGoal = false
		b.FaceToward(a.X, a.Y)
	}
}

func (w *World) updateConv(a *Actor, dt float64) {
	c := a.NPC.Conv
	if c.A != a {
		// B mirrors A's conversation; only A advances the timer
		if c.A.Removed || c.A.NPC.Conv != c {
			a.NPC.Conv = nil
		}
		w.convAnim(a, c)
		return
	}
	c.T += dt
	if c.I < len(c.Lines) && (c.I == 0 || c.T >= 2.8) {
		l := c.Lines[c.I]
		l.Who.Say(l.Text, 2.7)
		c.I++
		c.T = 0
	}
	w.convAnim(a, c)
	far := dist(c.A.X, c.A.Y, c.B.X, c.B.Y) > 4*TS || c.A.Map != c.B.Map
	if (c.I >= len(c.Lines) && c.T > 2.6) || far || c.B.KO || c.A.KO {
		w.endConv(c)
	}
}

func (w *World) convAnim(a *Actor, c *Conv) {
	talking := c.I > 0 && c.Lines[c.I-1].Who == a && c.T < 2.4
	if a.Seat != nil {
		if talking {
			a.SetAnim(AnSitTalk, HNone)
		} else {
			a.SetAnim(AnSit, HNone)
		}
		return
	}
	other := c.B
	if a == c.B {
		other = c.A
	}
	a.FaceToward(other.X, other.Y)
	if talking {
		a.SetAnim(AnTalk, HNone)
	} else {
		a.SetAnim(AnIdle, HNone)
	}
}

func (w *World) endConv(c *Conv) {
	w.overhear(c)
	for _, x := range []*Actor{c.A, c.B} {
		if x.NPC != nil {
			x.NPC.Conv = nil
			x.NPC.ConvCool = w.Clock + 45 + w.Rng.Float()*90
			x.NPC.Needs[NSocial] = math.Min(100, x.NPC.Needs[NSocial]+25)
		}
	}
	w.comfortedBy(c.A, c.B)
	w.comfortedBy(c.B, c.A)
	if c.Effect != nil {
		c.Effect(w)
	}
	w.Say("%s and %s talked (%s)", c.A.Name, c.B.Name, c.Topic)
	// resume movement after a chat on the road
	for _, x := range []*Actor{c.A, c.B} {
		if x.NPC != nil && x.NPC.Act != nil {
			if st := x.NPC.Act.Cur(); st != nil && (st.Kind == SGo || st.Kind == SGoObj) && st.begun {
				st.begun = false
				if st.Kind == SGoObj && st.Spot >= 0 && st.Spot < len(st.Obj.Spots) && st.Obj.Spots[st.Spot].Res == x {
					st.Obj.Spots[st.Spot].Res = nil
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------

func (w *World) fill(s string, a, b *Actor) string {
	r := strings.NewReplacer(
		"{a}", firstName(a.Name),
		"{b}", firstName(b.Name),
		"{p}", w.playerName(),
		"{place}", w.placeName(a.X, a.Y),
		"{time}", timeGreeting(w.Hour()),
		"{weather}", strings.ToLower(WeatherNames[w.Weather.Kind]),
	)
	return r.Replace(s)
}

func (w *World) playerName() string {
	if w.Player != nil && w.Player.Name != "" {
		return w.Player.Name
	}
	return "the newcomer"
}

func timeGreeting(h float64) string {
	switch {
	case h < 5:
		return "Up late"
	case h < 12:
		return "Morning"
	case h < 18:
		return "Afternoon"
	}
	return "Evening"
}

func (w *World) pick(list []string, a, b *Actor) string {
	return w.fill(list[w.Rng.Intn(len(list))], a, b)
}

func (w *World) greetLine(a, b *Actor) string {
	n := a.NPC
	r := n.R(b.ID)
	if b == w.Player && w.infantPlayer() {
		return w.babyGreeting(a, b) // nobody asks a baby their business (infant_play.go)
	}
	if b == w.Player {
		if m := n.RecallAbout(b.ID, MemTheft, MemAssault, MemThreat); m != nil && m.Str*m.Sev > 0.3 {
			return w.pick([]string{"Keep your hands where I can see them.", "You. Hmph.", "I've got my eye on you.", "Don't you dare."}, a, b)
		}
		if r.Fam < 1 {
			r.Fam = 1
			n.Remember(w, MemMet, b.ID, 0.1, "first met")
			switch n.Role {
			case RoleInnkeeper:
				return "A new face! Welcome to Thistledown, love."
			case RoleWarden:
				return "Haven't seen you before. Mind the peace, traveller."
			case RoleChild:
				return "Who are YOU?"
			case RoleMerchant:
				return "A customer! I mean— welcome, stranger."
			}
			return w.pick([]string{"Hello there. You're new.", "{time}, stranger.", "Oh! A traveller."}, a, b)
		}
		if pet := w.petNear(b); pet != nil && w.amb().Chance(0.3) {
			return w.petRemark(a, pet)
		}
		if t := w.reigningChampion(b); t != nil && n.Knows[t.Ev] && w.amb().Chance(0.3) {
			return w.pick([]string{"{time}, champion!", "There's the champion of " + t.def().What + "!", "Still got the arm for it, {p}?"}, a, b)
		}
		switch {
		case r.Tag == "childhood friend" && r.Aff > 0 && w.amb().Chance(0.5):
			// friends since you were small (childfriends.go)
			return w.pick([]string{"{p}! Remember when we were small?", "There's my oldest friend.", "{time}, {p}. Like old times."}, a, b)
		case r.Aff < -35:
			return w.pick([]string{"...", "Hmph.", "Oh. It's you."}, a, b)
		case r.Aff > 55:
			return w.pick([]string{"{p}! Good to see you!", "There's my favourite adventurer!", "{time}, {p}! How goes it?"}, a, b)
		case r.Fam > 15:
			return w.pick([]string{"{time}, {p}.", "Hello, {p}.", "Oh, hello {p}."}, a, b)
		}
		return w.pick([]string{"{time}.", "Hello.", "Mm."}, a, b)
	}
	if b.NPC == nil {
		return ""
	}
	if t := w.reigningChampion(b); t != nil && n.Knows[t.Ev] && r.Aff > 0 && w.amb().Chance(0.3) {
		return w.pick([]string{"Well fought in " + t.def().What + ", {b}!", "{time}, champion!"}, a, b)
	}
	if w.isBirthday(b) && r.Aff > 5 {
		return w.pick([]string{"Happy birthday, {b}!", "Many happy returns, {b}!", "Birthday today, {b}? Have a lovely one!"}, a, b)
	}
	switch r.Tag {
	case "spouse":
		return w.pick([]string{"There you are, love.", "{time}, dear.", "Missed you."}, a, b)
	case "family":
		return w.pick([]string{"Hey, {b}!", "{time}, {b}.", "There you are!"}, a, b)
	case "rival":
		return w.pick([]string{"{b}.", "Oh. {b}.", "Hmph."}, a, b)
	case "distrust", "wary":
		return ""
	case "crush":
		return w.pick([]string{"O-oh! Hi, {b}!", "H-hello, {b}..."}, a, b)
	}
	if r.Aff > 30 {
		return w.pick([]string{"{time}, {b}!", "Hey {b}!", "{b}! Lovely to see you."}, a, b)
	}
	if w.Rng.Chance(0.5) {
		return ""
	}
	return w.pick([]string{"{time}.", "{time}, {b}.", "Hello."}, a, b)
}

// topicWork lines about one's own job.
var workTalk = map[Role][]string{
	RoleSmith:      {"Iron's getting scarce. I need ore from the mine.", "Made a fine blade this morning.", "My arms ache. Good ache, though.", "That furnace runs hotter every year."},
	RoleBaker:      {"Up since half four. My feet!", "Sold out of rolls by nine.", "Flour's gone up again, thanks to Oswin.", "Nothing beats bread straight from the oven."},
	RoleInnkeeper:  {"Full house tonight, I reckon.", "Pip burnt the stew again. Well, a little.", "You hear everything behind a bar.", "Lark's songs keep the customers drinking."},
	RoleCook:       {"I'm trying a new herb in the stew.", "If Wen brings trout, I'll make my pie.", "Aunt Marta says I'm getting better.", "The pot never empties. I never sit down."},
	RoleBard:       {"I'm working on a new ballad. Needs a hero.", "The acoustics in the Kettle are terrible. I love it.", "Every village has a song, if you listen.", "My lute string snapped mid-chorus. Nobody noticed!"},
	RoleMerchant:   {"Prices in Kingsbridge are up again.", "The caravan's late. Shelves are bare.", "Business is business, my friend.", "I could sell rain to a fish."},
	RolePriest:     {"The Dawn keeps us, even on grey days.", "Someone left wildflowers on the altar. Lovely.", "Too many cuts and bruises lately.", "Pray, eat, rest. In that order."},
	RoleScholar:    {"I found the Hollowing mentioned in a pre-kingdom text.", "The mine crystals hum. Did you know that?", "Old magic leaves traces, like footprints.", "People fear what they don't read about."},
	RoleWarden:     {"Quiet watch. Too quiet.", "Wolf tracks by the north road again.", "Captain wants the dummies restuffed.", "Somebody keeps trampling Gil's fence."},
	RoleFarmer:     {"The wheat's coming in nicely.", "Could use a bit of rain.", "Wolves were sniffing round the fence last night.", "Carrots this year are the size of my arm."},
	RoleFisher:     {"Trout are biting.", "River's high.", "Quiet morning. Good morning.", "Caught one this big. Well. That big."},
	RoleHerbalist:  {"Silverleaf's thriving this year.", "Brother Aldo needs more poultices.", "Bea helped me weed. Mostly she ate peas.", "Remember: chew the leaf, don't swallow."},
	RoleWoodcutter: {"Oaks are healthy this year.", "Forest's restless lately.", "Axe needs a new edge. Bram's busy.", "Trees don't gossip. That's why I like them."},
	RoleChild:      {"Want to see a frog I caught?", "I'm going to be a Warden!", "Nan says I'm not allowed near the river.", "I found a shiny rock!"},
	RoleElder:      {"In my day, the winters were real winters.", "My knees say rain's coming.", "Harl used to fish that very spot.", "Young people walk too fast."},
}

var replies = []string{"Is that so?", "Hm. Fair enough.", "Ha! Good for you.", "Mm-hm.", "You don't say.", "Can't argue with that.", "Truly?", "Well, well."}

var specialPairs = map[[2]string][][]string{
	{"Pip Hollis", "Lark"}:                   {{"L-Lark! I saved you the best bowl.", "Aw, Pip. You're sweet.", "It's n-nothing! Just stew!"}, {"Your song last night was... um. Good.", "Only good?", "G-great! I mean great!"}},
	{"Bram Ironvale", "Elsie Ironvale"}:      {{"Bea's been asking about the Wardens again.", "She gets that from you, you know.", "Hah. Stubborn as iron."}, {"You smell of smoke, love.", "And you smell of mint. Fair trade."}},
	{"Marta Hollis", "Oswin Pell"}:           {{"Your scales are rigged, Oswin.", "And your ale's watered, Marta.", "Watered! I'll water YOU."}, {"Buying any spice this week?", "At your prices? I'd sooner cook with dirt."}},
	{"Hettie Crumb", "Oswin Pell"}:           {{"Flour at that price? It's robbery!", "Take it or leave it, Hettie.", "I'll leave YOU, is what I'll do."}},
	{"Kael Dunmore", "Mira Venn"}:            {{"Keep your dusk-tricks to yourself, scholar.", "And you keep your fear to yourself, Warden.", "Hmph."}},
	{"Mira Venn", "Brother Aldo"}:            {{"The Dawn didn't carve the old glyphs, Brother.", "Perhaps not. But it reads them better than we do.", "That isn't even an argument."}},
	{"Tobin Reed", "Kael Dunmore"}:           {{"Your turn to clean the cells, Kael.", "Says who?", "Says the roster. Which you wrote."}},
	{"Bea Ironvale", "Tam Fairweather"}:      {{"Let's go see the wolves!", "Nan says no.", "Nan says no to everything!"}, {"I bet I can climb the well.", "I bet you'll fall in."}},
	{"Nanette Fairweather", "Marta Hollis"}:  {{"Did you see what Hettie wore to chapel?", "I did. I'm still recovering.", "Ha! Wicked woman."}},
	{"Captain Rhea Stonehart", "Tobin Reed"}: {{"Your stance was sloppy this morning.", "Sorry, Captain.", "Don't be sorry. Be better."}},
}

func (w *World) buildConv(c *Conv) {
	a, b := c.A, c.B
	n, m := a.NPC, b.NPC
	r := n.R(b.ID)
	add := func(who *Actor, s string) { c.Lines = append(c.Lines, convLine{who, w.fill(s, who, otherOf(c, who))}) }
	type topic struct {
		name string
		wt   float64
	}
	var topics []topic
	ev := w.gossipFor(a, b)
	if ev != nil {
		topics = append(topics, topic{"gossip", 30 + ev.Sal*50})
	}
	if _, ok := specialPairs[[2]string{a.Name, b.Name}]; ok {
		topics = append(topics, topic{"special", 30})
	}
	if w.Weather.Kind != WClear || w.Rng.Chance(0.2) {
		topics = append(topics, topic{"weather", 15})
	}
	topics = append(topics, topic{"work", 20})
	if n.Needs[NHunger] < 35 || n.Needs[NEnergy] < 30 {
		topics = append(topics, topic{"complain", 18})
	}
	if pm := n.RecallAbout(w.Player.ID); pm != nil && pm.Kind != MemMet && pm.Str > 0.2 {
		topics = append(topics, topic{"player", 22})
	}
	if r.Aff < -10 || n.Emo.Anger > 0.4 {
		topics = append(topics, topic{"argue", 20})
	}
	if n.Tr.Cheer > 0.6 {
		topics = append(topics, topic{"joke", 10})
	}
	total := 0.0
	for _, t := range topics {
		total += t.wt
	}
	x := w.Rng.Float() * total
	choice := "work"
	for _, t := range topics {
		x -= t.wt
		if x <= 0 {
			choice = t.name
			break
		}
	}
	c.Topic = choice
	g := w.greetLine(a, b)
	if g != "" && w.Rng.Chance(0.5) {
		add(a, g)
	}
	switch choice {
	case "gossip":
		c.Ev = ev
		c.EvText = w.eventText(ev, a)
		add(a, "Did you hear? "+c.EvText)
		opinion := 0.0
		if ev.Who != 0 {
			opinion = m.R(ev.Who).Aff
		}
		if ev.Crime {
			if opinion > 40 {
				add(b, "No! That doesn't sound like "+w.nameOf(ev.Who)+".")
			} else {
				add(b, pickStr(w, "I knew it. Never trusted that one.", "Shameful!", "The Wardens should hear of this.", "Dawn help us."))
			}
		} else if ev.Kind == EvHeroic || ev.Kind == EvGift || ev.Kind == EvQuest {
			add(b, pickStr(w, "Well I never! We owe them a drink.", "How lovely.", "Good to have decent folk about.", "Really? Good for them."))
		} else {
			add(b, pickStr(w, "Goodness.", "I'll keep my shutters closed tonight.", "Truly?", "That's worrying."))
		}
		c.Effect = func(w *World) { w.shareEvent(a, b, ev) }
	case "special":
		sets := specialPairs[[2]string{a.Name, b.Name}]
		set := sets[w.Rng.Intn(len(sets))]
		for i, s := range set {
			if i%2 == 0 {
				add(a, s)
			} else {
				add(b, s)
			}
		}
		if r.Tag == "rival" || r.Tag == "distrust" {
			c.Effect = func(w *World) {
				n.R(b.ID).Aff -= 2
				m.R(a.ID).Aff -= 2
				n.Emo.Anger = math.Min(1, n.Emo.Anger+0.15)
				m.Emo.Anger = math.Min(1, m.Emo.Anger+0.15)
			}
		} else if r.Tag == "crush" {
			c.Effect = func(w *World) {
				n.Emo.Embarrass = 1
				w.Emit(a.Map, PHeart, a.X, a.Y-30, 0, 2, 0)
				m.R(a.ID).Aff += 2
			}
		}
	case "weather":
		lines := map[WeatherKind][]string{
			WClear:  {"Lovely day, isn't it?", "Sun's out. Finally.", "Perfect weather for hanging washing."},
			WCloudy: {"Looks like rain later.", "Grey old day.", "Clouds are gathering over the hills."},
			WRain:   {"This rain! My boots'll never dry.", "Good for the crops, at least.", "Soaked to the bone, I am."},
			WStorm:  {"Did you hear that thunder?", "Storm's getting worse.", "Stay away from the tall trees!"},
			WFog:    {"Can't see my own hand in this fog.", "Strange fog. Gives me shivers.", "Mind your step in this murk."},
		}[w.Weather.Kind]
		add(a, lines[w.Rng.Intn(len(lines))])
		add(b, pickStr(w, "Mm. Nothing to be done.", "Aye.", "You're telling me.", "Could be worse."))
	case "work":
		if l, ok := workTalk[n.Role]; ok {
			add(a, l[w.Rng.Intn(len(l))])
		} else {
			add(a, "Busy day.")
		}
		add(b, replies[w.Rng.Intn(len(replies))])
		if l, ok := workTalk[m.Role]; ok && w.Rng.Chance(0.6) {
			add(b, l[w.Rng.Intn(len(l))])
		}
	case "complain":
		if n.Needs[NHunger] < 35 {
			add(a, pickStr(w, "I could eat a whole boar.", "My stomach's growling.", "When did I last eat?"))
			add(b, pickStr(w, "The Kettle's got stew on.", "Hettie's bread, that's the cure.", "Go eat, then!"))
		} else {
			add(a, pickStr(w, "I'm dead on my feet.", "Didn't sleep a wink.", "*yaaawn*"))
			add(b, pickStr(w, "Get some rest, {a}.", "You look it.", "Early night for you."))
		}
	case "player":
		pm := n.RecallAbout(w.Player.ID)
		pid := w.Player.ID
		switch pm.Kind {
		case MemHelped, MemQuestDone, MemRescued, MemGift, MemCompliment, MemDuelWon, MemApology:
			add(a, pickStr(w, "That newcomer, {p}? Good sort.", "{p} helped me out, you know.", "I like {p}. Decent folk."))
			add(b, pickStr(w, "I've heard good things too.", "Is that so? Good.", "Hm, I'll keep it in mind."))
			c.Effect = func(w *World) { r := m.R(pid); r.Aff = math.Min(100, r.Aff+3); r.Fam += 2 }
		case MemTheft, MemAssault, MemThreat, MemInsult, MemBrokenPromise:
			add(a, pickStr(w, "Watch yourself around {p}.", "That {p}... I don't trust them.", "{p}? Trouble, that one."))
			add(b, pickStr(w, "Really? I'll be careful.", "I had a feeling.", "Noted."))
			c.Effect = func(w *World) { r := m.R(pid); r.Aff = math.Max(-100, r.Aff-4); r.Fam += 2 }
		case MemSpell, MemDuelLost:
			add(a, pickStr(w, "{p} is strong. Frighteningly strong.", "You should see {p} fight.", "{p}'s magic could level a barn."))
			add(b, pickStr(w, "Good to have them on our side, then.", "As long as they're on our side.", "Hm. Strong isn't the same as good."))
			c.Effect = func(w *World) { r := m.R(pid); r.Respect = math.Min(100, r.Respect+4) }
		default:
			add(a, "Have you met {p}?")
			add(b, pickStr(w, "Only in passing.", "Not properly.", "Seems pleasant enough."))
		}
	case "argue":
		add(a, pickStr(w, "You've got some nerve, {b}.", "Don't start with me today.", "I haven't forgotten, {b}."))
		add(b, pickStr(w, "Oh, here we go.", "What's eating you?", "Same to you!"))
		add(a, pickStr(w, "Hmph!", "Forget it.", "Unbelievable."))
		c.Effect = func(w *World) {
			n.R(b.ID).Aff -= 3
			m.R(a.ID).Aff -= 3
			m.Emo.Anger = math.Min(1, m.Emo.Anger+0.2)
		}
	case "joke":
		jokes := [][2]string{
			{"Why did the warden bring a ladder?", "Why?|To climb the ranks!"},
			{"What do you call a sleeping wolf?", "What?|A naptor. ...No? Tough crowd."},
			{"Hettie's bread could stop an arrow.", "Ha!|Don't let her hear you say that."},
			{"I asked Bram for a joke. He forged one.", "...|It was iron-ic."},
		}
		j := jokes[w.Rng.Intn(len(jokes))]
		add(a, j[0])
		parts := strings.Split(j[1], "|")
		add(b, parts[0])
		if len(parts) > 1 {
			add(a, parts[1])
		}
		c.Effect = func(w *World) { m.Emo.Happy += 0.05; m.R(a.ID).Aff += 1 }
	}
	if c.Effect == nil {
		c.Effect = func(w *World) {}
	}
	inner := c.Effect
	c.Effect = func(w *World) {
		inner(w)
		ra, rb := n.R(b.ID), m.R(a.ID)
		ra.Fam = math.Min(100, ra.Fam+1)
		rb.Fam = math.Min(100, rb.Fam+1)
		if choice != "argue" && r.Tag != "rival" {
			ra.Aff = math.Min(100, ra.Aff+0.5)
			rb.Aff = math.Min(100, rb.Aff+0.5)
		}
	}
	if len(c.Lines) > 5 {
		c.Lines = c.Lines[:5]
	}
}

func otherOf(c *Conv, who *Actor) *Actor {
	if who == c.A {
		return c.B
	}
	return c.A
}

func (w *World) nameOf(id int) string {
	for _, a := range w.Actors {
		if a.ID == id {
			if a == w.Player {
				return w.playerName()
			}
			return firstName(a.Name)
		}
	}
	return "someone"
}

func (w *World) actorByID(id int) *Actor {
	for _, a := range w.Actors {
		if a.ID == id {
			return a
		}
	}
	return nil
}

func (w *World) eventText(ev *Event, teller *Actor) string {
	if ev != nil && ev.Who != 0 && teller != nil && ev.Who != teller.ID {
		w.lawEvent("speak", teller, w.actorByID(ev.Who)) // the Law of Silence (threads_laws.go)
	}
	return w.distort(ev, teller, w.plainEventText(ev, teller))
}

// plainEventText is what actually happened, in a teller's words.
func (w *World) plainEventText(ev *Event, teller *Actor) string {
	who := w.nameOf(ev.Who)
	victim := w.nameOf(ev.Victim)
	if teller != nil && teller.ID == ev.Victim {
		victim = "me"
	}
	switch ev.Kind {
	case EvTheft:
		return who + " stole from " + victim + "!"
	case EvAssault:
		return who + " attacked " + victim + "!"
	case EvWolves:
		return "Wolves came right up to the " + ev.Place + "!"
	case EvFire:
		return "There was a fire by the " + ev.Place + "!"
	case EvHeroic:
		return who + " fought off the wolves by the " + ev.Place + "!"
	case EvGift:
		return who + " gave " + victim + " a gift. Isn't that sweet?"
	case EvCaravan:
		return "The Kingsbridge caravan is in!"
	case EvFestival:
		return "It's Restday! There'll be dancing in the square."
	case EvArrest:
		return "The Wardens hauled " + who + " off to the cells!"
	case EvSpell:
		return who + " cast some fearsome magic by the " + ev.Place + "."
	case EvVandal:
		return "Someone's been smashing things by the " + ev.Place + "."
	case EvDuel:
		return who + " beat " + victim + " in a sparring match!"
	case EvQuest:
		return who + " helped " + victim + " out. " + ev.Text
	case EvDeath:
		if ev.Who != 0 && ev.Who != ev.Victim {
			return victim + " is dead. They say " + who + " did it."
		}
		return "Have you heard? " + victim + " has passed away."
	case EvBirth:
		return victim + " has a new baby!"
	case EvMarriage:
		return who + " and " + victim + " got married!"
	case EvKidnap:
		return who + " carried " + victim + " off, out cold!"
	case EvMurder:
		return who + " killed " + victim + "! In cold blood!"
	case EvDiscovery:
		return who + " found something remarkable: " + ev.Text
	case EvRealm:
		return ev.Text
	case EvPromotion:
		return who + " was made " + ev.Text + " by the Wardens!"
	case EvChild:
		if teller != nil && teller.ID == ev.Victim {
			return "Our " + firstName(w.nameOf(ev.Who)) + " " + ev.Text + "! You should have seen it."
		}
		return firstName(w.nameOf(ev.Who)) + " " + ev.Text + ". " + firstName(victim) + " can't stop talking about it."
	case EvCourt:
		if ev.Text == "engaged" {
			return who + " and " + victim + " are engaged! A Restday wedding!"
		}
		return who + " and " + victim + " are walking out together!"
	case EvSick:
		if teller != nil && teller.ID == ev.Who {
			return "I've come down with " + ev.Text + "."
		}
		return who + " is down with " + ev.Text + "."
	case EvLegend:
		if ev.Who == 0 {
			return "There's an old story: " + ev.Text
		}
		return "Have you heard about " + who + "? " + ev.Text
	}
	return ev.Text
}

// NewEvent records something that happened in the world.
func (w *World) NewEvent(k EvKind, who, victim *Actor, place string, sal float64, crime bool) *Event {
	ev := &Event{ID: w.NewID(), Kind: k, Day: w.Day(), Clock: w.Clock, Sal: sal, Place: place, Crime: crime}
	if who != nil {
		ev.Who = who.ID
	}
	if victim != nil {
		ev.Victim = victim.ID
	}
	w.Events = append(w.Events, ev)
	if len(w.Events) > 300 {
		w.Events = w.Events[100:]
	}
	return ev
}

// gossipFor picks the juiciest event a knows that b doesn't.
func (w *World) gossipFor(a, b *Actor) *Event {
	n := a.NPC
	var best *Event
	bs := 0.15
	for _, ev := range w.Events {
		if !n.Knows[ev.ID] || b.NPC.Knows[ev.ID] {
			continue
		}
		age := float64(w.Day() - ev.Day)
		s := ev.Sal * math.Pow(0.75, age) * (0.5 + n.Tr.Social)
		if ev.Victim == b.ID {
			continue
		}
		if ev.Crime && ev.Who == a.ID && w.Rng.Chance(0.7) {
			continue // you don't spread your own crimes (and when you do, you lie)
		}
		if s > bs {
			bs, best = s, ev
		}
	}
	return best
}

// shareEvent transfers knowledge and the opinions that come with it.
func (w *World) shareEvent(from, to *Actor, ev *Event) {
	n := to.NPC
	if n.Knows[ev.ID] {
		return
	}
	n.Knows[ev.ID] = true
	if from.NPC != nil {
		if n.Src == nil {
			n.Src = map[int]*Hearsay{}
		}
		n.Src[ev.ID] = w.retell(from, to, ev)
	}
	culprit := w.believedCulprit(n, ev)
	if ev.Who != 0 {
		w.shareOpinion(to, ev, culprit)
	}
	if ev.Crime && to.NPC.Role == RoleWarden && culprit == ev.Who {
		w.Crime.Report(w, ev, to)
	}
}

// smallTalk is used when the player chats with someone.
func (w *World) smallTalk(a *Actor, b *Actor) string {
	n := a.NPC
	mood, _ := n.Mood()
	r := n.R(b.ID)
	var opts []string
	if l, ok := workTalk[n.Role]; ok {
		opts = append(opts, l...)
	}
	switch mood {
	case "frightened":
		opts = []string{"Did you see them? The wolves?", "I can't stop shaking.", "Is it safe yet?"}
	case "angry":
		opts = []string{"Not now.", "I'm in no mood, {p}.", "Some people in this village, honestly."}
	case "hungry":
		opts = append(opts, "I'm famished. Is the Kettle open?", "I'd kill for one of Hettie's loaves.")
	case "exhausted":
		opts = append(opts, "I can barely keep my eyes open.", "Long day.")
	case "cheerful":
		opts = append(opts, "What a day! Isn't it grand?", "Everything's going right for once.")
	}
	if w.Weather.Raining() {
		opts = append(opts, "Mind the puddles out there.")
	}
	if s := w.moonRemark(); s != "" {
		opts = append(opts, s)
	}
	if s := w.floodRemark(); s != "" {
		opts = append(opts, s, s) // it's all anyone talks about
	}
	if r.Aff > 50 {
		opts = append(opts, "Always nice to talk to you, {p}.", "You've become a proper part of Thistledown, you know.")
	}
	if m := n.RecallAbout(b.ID, MemGift, MemHelped, MemQuestDone, MemRescued); m != nil && m.Str > 0.3 {
		opts = append(opts, "I still remember when you "+m.Note+". Thank you.")
	}
	if m := n.RecallAbout(b.ID, MemDuelLost); m != nil && m.Str > 0.2 {
		opts = append(opts, "You beat me fair and square. Next time, though...")
	}
	if len(opts) == 0 {
		opts = []string{"Nice day.", "Mm.", "Can I help you?"}
	}
	return w.fill(opts[w.Rng.Intn(len(opts))], a, b)
}

// Not everyone talks all the time. Reserved people often just nod;
// people who live together don't greet each other at home; and where a
// good few are already talking, a passer-by keeps quiet. Two quiet people
// together seldom start a conversation, and a household often eats
// without much of one.

// bubblesNear: how many people are talking near someone.
func (w *World) bubblesNear(a *Actor) int {
	n := 0
	for _, b := range w.Actors {
		if b.BubbleT > 0 && b.Map == a.Map && !b.Removed && dist(a.X, a.Y, b.X, b.Y) < 10*TS {
			n++
		}
	}
	return n
}

// quietGreeting: a nod instead of a word.
func (w *World) quietGreeting(a, b *Actor) bool {
	n := a.NPC
	if b.NPC != nil && n.Home != nil && n.Home == b.NPC.Home && w.BuildingAt(a.Map, a.X, a.Y) == n.Home {
		return true // housemates, at home
	}
	if w.bubblesNear(a) >= 4 {
		return true // enough talk about already
	}
	return n.Tr.Social < 0.35 && w.amb().Chance(0.6)
}

// chatDamp: how much less likely a chat is between these two, now.
func (w *World) chatDamp(a, b *Actor) float64 {
	k := 1.0
	if a.NPC.Tr.Social < 0.4 && b.NPC.Tr.Social < 0.4 {
		k *= 0.4 // two quiet people
	}
	if a.NPC.Home != nil && a.NPC.Home == b.NPC.Home && a.Seat != nil && a.NPC.Act != nil && a.NPC.Act.Kind == ActEat {
		k *= 0.6 // a quiet meal
	}
	if w.bubblesNear(a) >= 4 {
		k *= 0.2 // enough talk about already
	}
	return k
}
