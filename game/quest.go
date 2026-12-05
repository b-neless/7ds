package game

import (
	"fmt"
)

// Quests: one handcrafted prologue chain, plus personal requests that come
// out of the simulation itself (an empty ore crate, a wolf raid, a bare
// pantry). Requests expire; breaking a promise is remembered.

type QState int

const (
	QOffered QState = iota
	QActive
	QDone
	QFailed
)

type Quest struct {
	ID       string
	Title    string
	Giver    string
	Desc     string
	State    QState
	Need     ItemID
	N        int
	Prog     int
	Reward   int
	RewardIt ItemID
	Expire   float64
	Main     bool
	Stage    int
	Kind     string
	Hint     string
}

func (w *World) quest(id string) *Quest {
	for _, q := range w.Quests {
		if q.ID == id {
			return q
		}
	}
	return nil
}

func (w *World) questStage(id string) int {
	if q := w.quest(id); q != nil && q.State == QActive {
		return q.Stage
	}
	return -1
}

func (w *World) questWantsShard() bool {
	s := w.questStage("main")
	return s == 3 && w.Player.Inv.Count(IShard) == 0
}

// main quest stages
var mainStages = []struct{ title, desc, hint string }{
	{"A Letter for the Wardens", "You arrived in Thistledown carrying a letter of introduction. Deliver it to Captain Rhea at the Warden Post.", "Warden Post, east of the square"},
	{"Proving Grounds", "Captain Rhea wants to see what you're made of. Strike a training dummy 10 times and use your innate magic 3 times.", "Training yard south of the Warden Post"},
	{"Report to the Captain", "Tell Captain Rhea you've finished training.", "Warden Post"},
	{"Hollow-eyed Wolves", "Wolves with violet eyes stalk the northern woods. Hunt them and bring back whatever is making them wrong.", "North-west woods, beyond the cabin"},
	{"The Scholar's Eye", "Bring the violet shard to Mira Venn at the Venn Archive. She studies old magic.", "Venn Archive, north-west of the square"},
	{"The Singing Stones", "Mira believes the shards come from the sealed lower chamber of the Old Thistle Mine. Find the source.", "Old Mine (east cliffs), deepest chamber"},
	{"Heart of the Hollowing", "Bring the Hollow heart to Mira, then report to Captain Rhea.", "Venn Archive, then Warden Post"},
	{"Prologue complete", "You are an Iron Warden of Thistledown. The Hollowing is spreading beyond the valley... (Chapter I is not built yet.)", ""},
}

func (w *World) StartMainQuest() {
	q := &Quest{ID: "main", Main: true, State: QActive, Giver: "Captain Rhea Stonehart"}
	w.Quests = append(w.Quests, q)
	w.setMainStage(0)
}

func (w *World) setMainStage(s int) {
	q := w.quest("main")
	q.Stage = s
	q.Prog = 0
	st := mainStages[s]
	q.Title, q.Desc, q.Hint = st.title, st.desc, st.hint
	if s == len(mainStages)-1 {
		q.State = QDone
	}
	if s > 0 {
		w.Toast("Quest updated: "+st.title, 0xffe080)
	}
	if s == 5 {
		// the alpha waits in the deep chamber
		mine := w.Maps["mine"]
		x, y := tileCenter(40, 32)
		alpha := w.SpawnWolf(mine, x, y, true, true, false)
		alpha.Mon.Boss = true
		for i := 0; i < 2; i++ {
			w.SpawnWolf(mine, x+w.Rng.FRange(-60, 60), y+w.Rng.FRange(-40, 40), true, false, false)
		}
	}
}

// questEvent is called by gameplay to advance quests.
func (w *World) questEvent(kind, detail string) {
	p := w.Player
	if p == nil {
		return
	}
	q := w.quest("main")
	if q != nil && q.State == QActive {
		switch {
		case q.Stage == 1 && kind == "dummy":
			q.Prog++
		case q.Stage == 1 && kind == "cast" && p.Map == w.Over && w.nearDummy(p):
			q.Prog += 100
		case q.Stage == 3 && kind == "wolf" && p.Inv.Count(IShard) > 0:
			w.setMainStage(4)
		}
		if q.Stage == 1 && q.Prog%100 >= 10 && q.Prog/100 >= 3 {
			w.setMainStage(2)
		}
	}
	for _, sq := range w.Quests {
		if sq.State != QActive || sq.Main {
			continue
		}
		switch {
		case sq.Kind == "wolves" && kind == "wolf":
			sq.Prog++
		case sq.Kind == "grave" && kind == "grave":
			sq.Prog = sq.N
		}
	}
}

func (w *World) nearDummy(p *Actor) bool {
	for _, o := range w.Over.Objects {
		if o.Kind == ODummy && dist(o.X, o.Y, p.X, p.Y) < 8*TS {
			return true
		}
	}
	return false
}

// MainQuestTalk lets key NPCs advance the main quest. Returns dialogue or "".
func (w *World) MainQuestTalk(npc *Actor) string {
	q := w.quest("main")
	p := w.Player
	if q == nil || q.State != QActive {
		return ""
	}
	switch {
	case npc.Name == "Marta Hollis" && q.Stage == 0:
		return "Off to see the Wardens? Their post is just east of the square — big blue roof, can't miss it. Captain Rhea doesn't bite. Much."
	case npc.Name == "Captain Rhea Stonehart" && q.Stage == 0 && p.Inv.Count(ILetter) > 0:
		p.Inv.Take(ILetter, 1)
		w.setMainStage(1)
		npc.NPC.R(p.ID).Fam = 60
		return "A letter from the Kingsbridge recruiters? Hm. They send me farm boys and bookworms. Prove me wrong: ten clean strikes on a dummy in the yard, then show me your innate magic. Three times."
	case npc.Name == "Captain Rhea Stonehart" && q.Stage == 1:
		return fmt.Sprintf("Dummy strikes: %d/10. Spells cast in the yard: %d/3. I'm watching.", q.Prog%100, q.Prog/100)
	case npc.Name == "Captain Rhea Stonehart" && q.Stage == 2:
		w.setMainStage(3)
		npc.NPC.R(p.ID).Respect += 15
		w.Grow(p, "resolve", 2, 0)
		return "Not bad. Not bad at all. Now, real work: the wolves in the north woods have gone strange. Violet eyes, no fear. Cull them, and bring me anything odd you find on the bodies."
	case npc.Name == "Captain Rhea Stonehart" && q.Stage == 3:
		return "Violet-eyed wolves, north-west woods. Watch the lunge: they crouch before they leap. Dodge, then strike."
	case npc.Name == "Captain Rhea Stonehart" && q.Stage == 4:
		return "A crystal shard? That's beyond me. Take it to Mira Venn at the Archive. She knows old magic... whatever the gossips say about her."
	case npc.Name == "Mira Venn" && q.Stage == 4 && p.Inv.Count(IShard) > 0:
		w.setMainStage(5)
		npc.NPC.R(p.ID).Aff += 15
		npc.NPC.Remember(w, MemHelped, p.ID, 0.6, "brought me a Hollow shard")
		return "Hold still— yes. This resonates with the crystals in the old mine. The miners called them 'singing stones' before the lower chamber was sealed. Something down there is feeding the Hollowing. Find it. And take a torch."
	case npc.Name == "Mira Venn" && q.Stage == 5:
		return "The deepest chamber of the mine, far to the south-east. Whatever is there, it will be strong. Don't be proud: run if you must."
	case npc.Name == "Mira Venn" && q.Stage == 6 && p.Inv.Count(IShard) >= 1:
		p.Inv.Take(IShard, p.Inv.Count(IShard))
		w.Grow(p, "arcana", 4, 0)
		npc.NPC.R(p.ID).Aff += 20
		return "A heart-shard... it's still warm. This is no natural blight, it's being cultivated. Tell the Captain. And— thank you. Most people won't even knock on my door."
	case npc.Name == "Captain Rhea Stonehart" && q.Stage == 6:
		p.P.Rank = 1
		p.Coins += 120
		w.setMainStage(7)
		ev := w.NewEvent(EvHeroic, p, nil, "mine", 1, false)
		for _, a := range w.Actors {
			if a.NPC != nil {
				a.NPC.Knows[ev.ID] = a.NPC.Role == RoleWarden || a.Name == "Mira Venn"
			}
		}
		npc.NPC.R(p.ID).Respect = 80
		return "You walked into that pit and came back. By the authority of the Kingsbridge Wardens, I name you Iron Warden of Thistledown. Here's your first pay. Don't drink it all at the Kettle."
	}
	return ""
}

// onBossDefeated advances the main quest when the Alpha falls.
func (w *World) checkBoss() {
	q := w.quest("main")
	if q == nil || q.State != QActive || q.Stage != 5 {
		return
	}
	for _, a := range w.Actors {
		if a.Mon != nil && a.Mon.Boss && !a.Removed {
			return
		}
	}
	if w.Player.Map.Under {
		w.Player.Inv.Add(IShard, 1)
		w.setMainStage(6)
		w.Toast("The Hollow Alpha falls. Its heart is a pulsing violet crystal.", 0xd0a0ff)
	}
}

// ---------------------------------------------------------------------------
// Emergent personal requests

type questDef struct {
	title, desc string
	need        ItemID
	n, reward   int
	kind        string
}

var personal = map[string]questDef{
	"Bram Ironvale|ore":         {"Ore for the Forge", "Bram's out of iron. Bring him 3 iron ore from the Old Mine.", IIronOre, 3, 45, "fetch"},
	"Hettie Crumb|flour":        {"Flour Run", "Hettie's nearly out of flour. Bring her 2 sacks (Oswin sells them).", IFlour, 2, 22, "fetch"},
	"Gil Barrow|wolves":         {"Wolves at the Fence", "Wolves raided Gil's farm. Kill 2 wolves to make them think twice.", INone, 2, 40, "wolves"},
	"Nanette Fairweather|grave": {"Flowers for Harl", "Old Nan can't climb chapel hill as often as she'd like. Leave wildflowers on Harl's grave.", INone, 1, 15, "grave"},
	"Dorrin Ashby|timber":       {"Timber!", "Dorrin needs 4 timber for a fence. Fell some trees with an axe.", IWood, 4, 30, "fetch"},
	"Marta Hollis|fish":         {"Trout for the Pot", "The Kettle's pantry is empty. Bring Marta 3 river trout.", IFish, 3, 26, "fetch"},
	"Lark|crystal":              {"A Song in Stone", "Lark wants a glimmer crystal to inlay their lute. They grow in the mine.", ICrystal, 1, 55, "fetch"},
}

func (w *World) offerQuest(giver, key string) *Quest {
	id := giver + "|" + key
	d, ok := personal[id]
	if !ok {
		return nil
	}
	if q := w.quest(id); q != nil && (q.State == QActive || q.State == QOffered) {
		return nil
	}
	if q := w.quest(id); q != nil && q.State == QDone && w.Clock-q.Expire < 1440*2 {
		return nil
	}
	q := &Quest{ID: id, Title: d.title, Desc: d.desc, Giver: giver, Need: d.need, N: d.n, Reward: d.reward, Kind: d.kind, State: QOffered, Expire: w.Clock + 1440*3}
	w.Quests = append(w.Quests, q)
	if a := w.ByName[giver]; a != nil {
		a.NPC.Quest = q
	}
	return q
}

// scanForRequests looks at the world state for things villagers need.
func (w *World) scanForRequests() {
	if f := w.BuildingByKind(BForge); f != nil {
		if c := w.objIn(f, OCrate); c != nil && c.Items[IIronOre]+c.Items[IIronIngot] < 2 {
			w.offerQuest("Bram Ironvale", "ore")
		}
	}
	if b := w.BuildingByKind(BBakery); b != nil {
		if p := w.pantryOf(b); p != nil && p.Items[IFlour] < 2 {
			w.offerQuest("Hettie Crumb", "flour")
		}
	}
	if t := w.BuildingByKind(BTavern); t != nil {
		if p := w.pantryOf(t); p != nil && p.Items[IFish]+p.Items[ICarrot]+p.Items[ICabbage] < 2 {
			w.offerQuest("Marta Hollis", "fish")
		}
	}
	if w.Day() >= 2 {
		w.offerQuest("Nanette Fairweather", "grave")
	}
	if w.Day() >= 3 {
		w.offerQuest("Lark", "crystal")
		w.offerQuest("Dorrin Ashby", "timber")
	}
}

// QuestTalk handles accepting/turning in a personal request.
func (w *World) QuestTalk(npc *Actor) (string, bool) {
	p := w.Player
	for _, q := range w.Quests {
		if q.Giver != npc.Name || q.Main {
			continue
		}
		switch q.State {
		case QOffered:
			q.State = QActive
			q.Expire = w.Clock + 1440*3
			return w.fill(map[string]string{
				"fetch":  "Could you help me? " + q.Desc + " I'll pay " + itoa(q.Reward) + " coins.",
				"wolves": "Those wolves came right up to my fence! " + q.Desc + " " + itoa(q.Reward) + " coins, and my thanks.",
				"grave":  "Would you do something for an old woman? " + q.Desc + " Bless you.",
			}[q.Kind], npc, p), true
		case QActive:
			done := false
			switch q.Kind {
			case "fetch":
				if p.Inv.Count(q.Need) >= q.N {
					p.Inv.Take(q.Need, q.N)
					done = true
					w.applyQuestDelivery(q, npc)
				}
			case "wolves", "grave":
				done = q.Prog >= q.N
			}
			if done {
				q.State = QDone
				q.Expire = w.Clock
				w.AddFame(3)
				p.Coins += q.Reward
				npc.NPC.R(p.ID).Aff += 12
				npc.NPC.R(p.ID).Trust += 10
				npc.NPC.Remember(w, MemQuestDone, p.ID, 0.6, "helped me ("+q.Title+")")
				ev := w.NewEvent(EvQuest, p, npc, "", 0.45, false)
				ev.Text = ""
				npc.NPC.Knows[ev.ID] = true
				npc.NPC.Quest = nil
				w.Toast("Request complete: "+q.Title+" (+"+itoa(q.Reward)+" coins)", 0xa0ff90)
				w.Sound("levelup", p)
				if q.ID == "Nanette Fairweather|grave" {
					p.Inv.Add(IPie, 1)
				}
				w.thankYouLetter(npc, questHelp(q))
				return pickStr(w, "You did it! Thank you, truly.", "Wonderful. Here's what I promised.", "I won't forget this."), true
			}
			return "Still waiting on that: " + q.Desc, true
		}
	}
	return "", false
}

func (w *World) applyQuestDelivery(q *Quest, npc *Actor) {
	switch q.Need {
	case IIronOre:
		if c := w.objIn(w.BuildingByKind(BForge), OCrate); c != nil {
			c.Items[IIronOre] += q.N
		}
	case IFlour:
		if p := w.pantryOf(w.BuildingByKind(BBakery)); p != nil {
			p.Items[IFlour] += q.N
		}
	case IFish:
		if p := w.pantryOf(w.BuildingByKind(BTavern)); p != nil {
			p.Items[IFish] += q.N
		}
	}
}

func (w *World) expireQuests() {
	for _, q := range w.Quests {
		if q.Main || q.State != QActive || w.Clock < q.Expire {
			continue
		}
		q.State = QFailed
		if a := w.ByName[q.Giver]; a != nil {
			a.NPC.Remember(w, MemBrokenPromise, w.Player.ID, 0.5, "promised help and never came")
			a.NPC.R(w.Player.ID).Aff -= 10
			a.NPC.Quest = nil
		}
		w.Toast("Request failed: "+q.Title, 0xff9090)
	}
}
