package game

import "math"

// Shared moments. Get close to someone and, on a quiet day, they'll open up:
// a memory, a worry, a secret, and sometimes a keepsake. Each villager has
// two such moments (the children one), unlocked by how fond of you they
// are; the journal shows how many you've shared.

type bondScene struct {
	Need  float64 // affection needed
	Text  string
	Gift  ItemID
	GiftN int
}

var bondScenes = map[string][]bondScene{
	"Marta Hollis": {
		{25, "Marta pours two cups and sits, which she never does. \"Forty years I've kept this place. My Jory built that bar with his own hands, the year the river flooded. Pip thinks I don't know he wants to see the world. I know. I'm just not ready to say yes.\"", IStew, 1},
		{55, "\"Here.\" Marta presses an old brass key into your hand, then laughs and takes it back. \"Jory's key to the cellar. I keep it on me. Silly. But you're the first I've wanted to show it to. Go on, take a pie; you're family here now, whether you like it or not.\"", IPie, 2},
	},
	"Pip Hollis": {
		{25, "Pip lowers his voice. \"Don't tell Aunt Marta, but I've been writing down recipes from every traveller who comes through. Coast fish stew. Mountain flatbread. One day I'll cook my way to Kingsbridge.\" He grins. \"Try this. Coast style.\"", IStew, 1},
		{55, "\"I asked her,\" Pip says, flushed. \"About going. She didn't say no. She said 'after the harvest'.\" He wipes his eyes on his apron. \"You'll keep an eye on her, won't you? When I go?\"", IPie, 1},
	},
	"Lark": {
		{25, "Lark tunes a string that's already in tune. \"Sylphs aren't meant to stay anywhere. My kin call me 'the one who sat down'. But this valley sings, you know? Every morning, different. I can't leave a song half-heard.\"", IFlowers, 1},
		{55, "Lark plays you something new: slow, with the river in it and the bells at noon. \"It's yours. I'll never play it for anyone else. That's what my people do, when someone becomes a landmark.\"", IHoney, 1},
	},
	"Bram Ironvale": {
		{25, "Bram sets down the hammer. \"Fought at the Greyford crossing, before Elsie. Lost two good friends to the Hollowing there.\" He turns a nail over in his fingers. \"Now I make plough-shares and horseshoes. Better use for iron.\"", IIronIngot, 1},
		{55, "\"Made you something.\" It's a small iron charm, a hammer no longer than a finger. \"Every smith in my line made one for the people they'd stand beside. Bea's got one. Elsie. Now you.\" He clears his throat and goes back to the anvil.", IIronIngot, 2},
	},
	"Elsie Ironvale": {
		{25, "Elsie shows you a pressed flower in her herbal. \"Moonwort. It only grows where the old shrines stood. My mother taught me to find them by smell. Some of the best medicine in the valley grows on forgotten holy ground.\"", IHerb, 3},
		{55, "\"Bram doesn't sleep well, after his war.\" Elsie mixes a tea as she talks. \"I make this for him. Chamomile, silverleaf, a little honey. I've written it down for you. In case there's someone you need to look after one day.\"", IPotion, 1},
	},
	"Hettie Crumb": {
		{25, "Hettie dusts flour off her hands. \"Everyone thinks I was born in an apron. I was a sailor's cook, you know, out of Saltmere. Twelve years at sea. I came inland because I wanted ovens that stay still.\" She laughs till she wheezes.", IBread, 3},
		{55, "Hettie gives you a crust of something dark and spiced. \"Ship's bread, my captain's recipe. Keeps a year. I've never made it for anyone on land.\" She looks at the door. \"He'd have liked you.\"", IPie, 1},
	},
	"Oswin Pell": {
		{25, "Oswin closes the ledger. \"Between us, I was nearly a ruined man in Kingsbridge. Bad partner, worse luck. Thistledown took me in when I had one cart and three debts. I don't forget that, whatever my prices suggest.\"", IRing, 1},
		{55, "\"For you, the friend's price. Forever.\" He winks, then means it. \"And if anyone ever tells you Oswin Pell is only about coin, you tell them about the winter he gave away his whole stock of blankets. I'd rather you knew from me.\"", ISilverRing, 1},
	},
	"Brother Aldo": {
		{25, "Aldo watches the dust turn in the chapel light. \"Lumen live long. I have buried three generations of some families here. You learn that grief and joy come to the same door, and you open it to both.\"", ILampKit, 1},
		{55, "\"I was not always a man of peace,\" Aldo says quietly. \"In the Dominion's last days I carried a sword for the wrong people. This chapel is how I pay it back, one kindness at a time.\" He blesses you; it feels like warm light.", IPotion, 1},
	},
	"Mira Venn": {
		{25, "Mira pulls a book that isn't on any shelf. \"My own notes. The Archive's records don't agree about the relics; someone changed them, generations back. I intend to find out who, and why.\" She looks pleased to have said it aloud.", IBook, 1},
		{55, "\"You've earned a key to the locked case.\" Mira shows you a map drawn on vellum, marked in violet ink. \"Places the Hollowing touched first. Duskborn see it as a colour, faintly. I've never shown anyone. Be careful with it.\"", ICrystal, 1},
	},
	"Captain Rhea Stonehart": {
		{25, "Rhea doesn't look up from her report. \"Ninety-six years. Stoneborn age slowly and remember everything. I've served under four kings. The Wardens are the only thing that's stayed honest.\" A pause. \"Mostly.\"", IBandage, 2},
		{55, "Rhea hands you an old Warden's cloak, patched at the shoulder. \"My first. I was barely older than Tobin.\" She almost smiles. \"If you ever wear the colours properly, I'd be proud to stand you a drink. Until then, keep it. Nobody gets that, you understand.\"", IWardenCloak, 1},
	},
	"Tobin Reed": {
		{25, "Tobin rubs his neck. \"Truth is I joined the Wardens because my brother did, and he's in Kingsbridge now with a real posting. I'm scared every night watch. Does that make me a coward?\" He doesn't wait for an answer. \"I go out anyway.\"", IBread, 1},
		{55, "\"I faced down a wolf last month. Alone. Captain says I did well.\" Tobin beams, then sobers. \"I thought about what you'd do. That helped. So... thanks.\"", IBandage, 2},
	},
	"Kael Dunmore": {
		{25, "Kael speaks so quietly you lean in. \"People think I'm cold. I grew up in a mining camp in the Ashfells. Speaking out of turn got you hurt. Old habits.\" He nods, once. \"You're easy to talk to.\"", IFirewood, 2},
		{55, "Kael gives you a carved wolf, small and fine. \"I whittle. On night watch. Don't tell Tobin; he'll want one.\" It's the most words you've ever heard from him at once.", IFang, 1},
	},
	"Gil Barrow": {
		{25, "Gil leans on the fence. \"My father farmed this, and his. Every spring I'm sure it'll fail, and every autumn it doesn't. You learn to trust the ground more than yourself.\" He hands you a sack. \"Plant these where you like.\"", ISeeds, 5},
		{55, "\"The wolves took my old dog, two winters back,\" Gil says. \"Best dog in the valley. I still listen for her at night.\" He looks at you sideways. \"You've a way with animals. Look after whatever finds you.\"", IEgg, 6},
	},
	"Wen Lo": {
		{25, "Wen says nothing for a long time, then: \"Wife drowned. Spring flood. Twelve years.\" He casts. \"River gives and takes. I keep fishing it. Don't know why.\" He hands you a fish without looking.", IFish, 2},
		{55, "\"Come at dawn,\" Wen says. At dawn he shows you where the big pike lie, under the far bank in the deep water. \"Never told anyone.\" He almost smiles.", IPike, 1},
	},
	"Nanette Fairweather": {
		{25, "Nan pats the bench beside her. \"I was the prettiest girl in Thistledown and the worst-behaved. Stole the priest's bell rope once. Aldo still hasn't forgiven me, and that was before he was even here.\" She cackles.", IHoney, 1},
		{55, "\"Tam's parents went to Kingsbridge and didn't come back. Fever, they say.\" Nan holds your hand. \"I'm old. When I'm gone, he'll need people. You're good people. Promise me you'll keep an eye.\"", IPie, 1},
	},
	"Dorrin Ashby": {
		{25, "Dorrin offers you a seat on a stump. \"I like trees better than people. Trees don't lie. You can read a whole life in the rings.\" He shows you a slice: a dark ring. \"That's the year of the fire. I was eight.\"", IWood, 4},
		{55, "\"Plant one for each you fell. That's the rule my father taught me.\" Dorrin gives you a sapling's worth of seed. \"Most woodcutters don't bother. The forest remembers who does.\"", IHazelnuts, 4},
	},
	"Corin Vale": {
		{25, "Corin spreads a map on a crate. \"Kingsbridge, Saltmere, the Ashfells. I've crossed them all a hundred times. Know what I miss on the road? Places like this, where folk know your name.\"", IHoney, 1},
		{55, "\"If you ever ride with the caravan, you ride free.\" Corin shakes your hand like a deal. \"Caravan master's word. Worth more than gold on the high road.\"", IRope, 2},
	},
	"Bea Ironvale": {
		{25, "Bea whispers loudly. \"I've got a secret den behind the smithy. It has a flag and everything. You can come, but you have to know the password.\" She tells you. It's \"anvil\".", IFlowers, 1},
	},
	"Tam Fairweather": {
		{25, "Tam shows you a pebble with a hole in it. \"Nan says if you look through one you can see the old folk. I haven't yet. You can borrow it.\" He takes it back after a moment. \"Maybe next time.\"", IApple, 2},
	},
}

func (w *World) nextBond(npc *Actor) *bondScene {
	n := npc.NPC
	sc := bondScenes[npc.Name]
	if n == nil || n.Bond >= len(sc) {
		return nil
	}
	s := &sc[n.Bond]
	r := n.R(w.Player.ID)
	if r.Aff < s.Need || r.Fam < 15 || n.BondDay == w.Day() {
		return nil
	}
	return s
}

// ShareMoment plays the next shared moment with someone.
func (w *World) ShareMoment(npc *Actor) string {
	s := w.nextBond(npc)
	if s == nil {
		return ""
	}
	n := npc.NPC
	p := w.Player
	n.Bond++
	n.BondDay = w.Day()
	r := n.R(p.ID)
	r.Aff = math.Min(100, r.Aff+3)
	r.Trust = math.Min(100, r.Trust+8)
	n.Remember(w, MemHelped, p.ID, 0.6, "listened when I needed it")
	text := s.Text
	if s.Gift != INone && s.GiftN > 0 {
		p.Inv.Add(s.Gift, s.GiftN)
		text += " (" + firstName(npc.Name) + " gives you " + itemCount(s.Gift, s.GiftN) + ".)"
	}
	w.Emit(npc.Map, PHeart, npc.X, npc.Y-34, 0, 4, 0)
	return text
}

// bondProgress: shared moments so far, of how many.
func bondProgress(npc *Actor) (int, int) {
	return npc.NPC.Bond, len(bondScenes[npc.Name])
}
