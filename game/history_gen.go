package game

import (
	"fmt"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Deep history. Every world seed produces its own past, thousands of years
// long: the weaving of the world, the first peoples, the realms that rose
// and fell, their rulers and wars, the empire whose fall began the Age of
// Embers, heroes and villains, disasters, the coming of the Hollowing, the
// founding of Thistledown and the lives of its families. Some accounts are
// disputed and are told differently by scholars and priests. Seven relics
// run through the whole of it.
//
// Myth: the world was woven by the Loom-Mother from seven threads. Every
// soul is born with a loose thread of that weave (their innate magic), which
// is why the world is called Everwoven.

type Relic struct {
	Name     string
	Thread   string // which of the seven threads it was spun from
	Desc     string
	Power    string
	Forged   int
	Maker    string
	Holder   string // last known holder
	Clue     string // where it might be now
	Found    bool
	Item     ItemID
	HistLink []string
}

var relicDefs = []struct{ name, thread, desc, power string }{
	{"the Emberspindle", "flame", "a sword whose blade is a single unbroken thread of fire", "its strikes leave the ground burning and never dull"},
	{"the Rimelight Lantern", "frost", "a lantern of blue glass that holds a winter night", "whatever its light touches is stilled, even falling water"},
	{"the Galeharp", "wind", "a harp strung with braided air", "a chord from it can turn a storm or carry a voice across a kingdom"},
	{"the Rootcrown", "stone", "a circlet of living rock grown in a single night", "the earth answers its wearer: walls rise, paths open"},
	{"the Stormglass Eye", "lightning", "a lens of fused sky-glass the size of a plum", "through it the hidden flow of magic can be seen"},
	{"the Dawnveil", "radiance", "a cloak woven from the first light of the world", "corruption burns away where its hem passes"},
	{"the Hollow Loom", "the unthread", "a small black shuttle that unpicks what it touches", "it can unmake a thread of magic, and some say a soul"},
}

type histGen struct {
	w   *World
	r   *e.Rand
	out []*HistEntry
}

var syl1 = []string{"Aur", "Bel", "Cal", "Dor", "Ell", "Fen", "Gal", "Hal", "Ish", "Kor", "Lor", "Mar", "Nor", "Or", "Pell", "Quen", "Ros", "Sel", "Tor", "Ul", "Val", "Wyn", "Yr", "Zar", "Ath", "Brae", "Cyr", "Drav", "Eth", "Gwen"}
var syl2 = []string{"an", "en", "ia", "or", "eth", "ar", "is", "un", "ae", "os", "ir", "ul", "a", "e", "il", "ond", "ith", "ane", "ra", "wyn"}
var syl3 = []string{"", "", "dor", "mere", "hold", "reach", "vale", "march", "gard", "fell", "haven", "moor", "wick", "stead", "crest"}

func (h *histGen) name(parts int) string {
	s := syl1[h.r.Intn(len(syl1))] + syl2[h.r.Intn(len(syl2))]
	if parts > 1 {
		s += syl3[h.r.Intn(len(syl3))]
	}
	return s
}

func (h *histGen) person() string {
	return h.name(1) + " " + []string{"the Bold", "the Wise", "the Unbowed", "Greycloak", "of the Long Road", "the Silent", "Oathbreaker", "the Kind", "Stormborn", "the Last", "the Weaver", "Ironhand", "the Fair", "the Cruel"}[h.r.Intn(14)]
}

func (h *histGen) add(year int, k HistKind, imp int, text string) *HistEntry {
	e := &HistEntry{Year: year, Ancient: true, Kind: k, Text: text, Importance: imp}
	h.out = append(h.out, e)
	return e
}

func (h *histGen) pick(l ...string) string { return l[h.r.Intn(len(l))] }

// GenerateHistory writes the world's past. It uses its own random stream so
// the rest of world generation is unaffected.
func (w *World) GenerateHistory() {
	h := &histGen{w: w, r: e.NewRand(w.Seed*31 + 7)}
	r := h.r
	// the weaving
	h.add(-9000, HGeneral, 5, "The Loom-Mother wove the world from seven threads: flame, frost, wind, stone, lightning, radiance, and the unthread that holds the gaps between. So the world is called Everwoven.")
	h.add(-8200, HGeneral, 4, "The first Stoneborn woke in the roots of the mountains, carved by the stone thread; the first Sylph were blown from the wind thread like seeds.")
	h.add(-7600, HGeneral, 3, "Humans came down from the cold north, each born with a loose thread of the weave in them: the first innate magic.")
	h.add(-7200, HGeneral, 3, "The Faelorn woke beneath the first forests. They are the oldest people still walking, and say they remember the Loom-Mother's hands.")
	h.add(-5800, HGeneral, 3, "The Wildkin clans came out of the northern steppes, where people and beasts had shared one thread so long they began to share a shape.")
	h.add(-4100, HGeneral, 2, "The giants of the northern hills and the Stoneborn swore the Cairn Peace, the oldest treaty still kept.")
	h.add(-900, HGeneral, 2, "The Wyrmblood houses trace their line to the last dragons, who married into the Dominion's oldest families before they vanished.")
	// the old realms
	type realm struct {
		name     string
		from, to int
		founder  string
		capital  string
		fell     string
	}
	var realms []realm
	year := -6500 + r.Intn(500)
	for i := 0; i < 5; i++ {
		rl := realm{name: h.name(2), from: year, founder: h.person(), capital: h.name(2)}
		rl.to = rl.from + 600 + r.Intn(1400)
		rl.fell = h.pick("a war of succession", "plague", "a flood that drowned its capital", "invasion from the east", "a magical cataclysm", "slow famine", "civil war")
		realms = append(realms, rl)
		h.add(rl.from, HFounding, 3, fmt.Sprintf("The realm of %s was founded by %s, with its seat at %s.", rl.name, rl.founder, rl.capital))
		// a few rulers
		ruler := rl.founder
		for y := rl.from + 40 + r.Intn(80); y < rl.to-50; y += 90 + r.Intn(160) {
			next := h.person()
			how := h.pick("succeeded", "overthrew", "married into the throne of", "was elected by the council over", "inherited the crown from")
			h.add(y, HRuler, 1, fmt.Sprintf("%s %s %s in %s.", next, how, ruler, rl.name))
			ruler = next
		}
		if i > 0 {
			wy := rl.from + r.Intn(max(1, (rl.to-rl.from)/2))
			prev := realms[i-1]
			if wy < prev.to {
				winner := h.pick(rl.name, prev.name)
				e := h.add(wy, HWar, 3, fmt.Sprintf("The War of %s: %s and %s fought for %d years. %s prevailed.", h.name(2), rl.name, prev.name, 2+r.Intn(30), winner))
				if r.Chance(0.3) {
					e.Disputed = true
					e.Text += " (The priests' annals give the victory to the other side.)"
				}
			}
		}
		h.add(rl.to, HDisaster, 3, fmt.Sprintf("%s fell to %s. Its capital, %s, now lies in ruins.", rl.name, rl.fell, rl.capital))
		year = rl.to - r.Intn(300) + 100
	}
	// the empire whose fall begins the Age of Embers (year 0 AE)
	empire := "the " + h.name(2) + " Dominion"
	h.add(-1150+r.Intn(200), HFounding, 4, fmt.Sprintf("%s rose and united the valleys under one law and one road.", strings.ToUpper(empire[:5])+empire[5:]))
	h.add(-300+r.Intn(100), HGeneral, 3, fmt.Sprintf("The Dominion's mage-engineers built the great roads and the watchtowers whose ruins still stand along them."))
	h.add(6, HGeneral, 3, "In the years after the Burning, horned children were born to families who had stood too near the fire: the first Cinderkin. They have been blamed for it ever since.")
	h.add(0, HDisaster, 5, fmt.Sprintf("The Burning of the Weave: the Dominion's archmages tried to spin a new thread and set the sky alight. %s fell in a season. The Age of Embers began.", strings.ToUpper(empire[:1])+empire[1:]))
	// relics
	w.Relics = nil
	for i, d := range relicDefs {
		rl := &Relic{Name: d.name, Thread: d.thread, Desc: d.desc, Power: d.power}
		rl.Forged = -8000 + i*400 + r.Intn(3000)
		rl.Maker = h.person()
		e := h.add(rl.Forged, HRelic, 4, fmt.Sprintf("%s spun %s: %s. It is said %s.", rl.Maker, d.name, d.desc, d.power))
		_ = e
		holder := rl.Maker
		for y := rl.Forged + 300 + r.Intn(600); y < StartYear-50; y += 500 + r.Intn(1500) {
			next := h.person()
			h.add(y, HRelic, 2, fmt.Sprintf("%s passed from %s to %s.", strings.ToUpper(d.name[:1])+d.name[1:], holder, next))
			holder = next
		}
		rl.Holder = holder
		lost := []string{"was lost when its keeper drowned crossing the Wend", "vanished into the deep places beneath the mountains", "was buried with its last owner in an unmarked tomb", "was hidden by an order of monks who swore never to speak of it", "was taken north and never seen again", "was broken into pieces that were scattered"}
		rl.Clue = lost[r.Intn(len(lost))]
		ly := StartYear - 40 - r.Intn(900)
		h.add(ly, HRelic, 3, fmt.Sprintf("%s %s.", strings.ToUpper(d.name[:1])+d.name[1:], rl.Clue))
		w.Relics = append(w.Relics, rl)
	}
	// the Hollowing and the kingdom of Hearthmoor
	hollow := 90 + r.Intn(300)
	h.add(hollow+12, HGeneral, 2, "The first Hollowborn child was born in a village the Hollowing had passed through. The priests called it a curse; the child grew up kind.")
	h.add(hollow, HDisaster, 4, "The Hollowing first appeared: a violet blight that twists beasts and stone. Some blame the unthread loosed in the Burning; others the Hollow Loom.").Disputed = true
	hm := 120 + r.Intn(200)
	founder := h.person()
	h.add(hm, HFounding, 4, fmt.Sprintf("%s founded the kingdom of Hearthmoor at the ford that became Kingsbridge.", founder))
	h.add(hm+30+r.Intn(60), HFounding, 3, "The Wardens were sworn at Kingsbridge to keep the valley villages safe from the Hollowing.")
	ruler := founder
	for y := hm + 50 + r.Intn(40); y < StartYear-5; y += 60 + r.Intn(120) {
		next := h.name(1) + " " + h.pick("I", "II", "III", "the Younger", "of Kingsbridge", "the Builder", "the Peacemaker")
		h.add(y, HRuler, 2, fmt.Sprintf("%s succeeded %s on the throne of Hearthmoor.", next, ruler))
		ruler = next
		if r.Chance(0.25) {
			h.add(y+r.Intn(30), HWar, 2, fmt.Sprintf("Hearthmoor fought %s over the border fords; %s.", h.name(2), h.pick("a hard peace was signed", "the border moved east", "neither side gained anything", "the Wardens held the passes")))
		}
	}
	w.Ruler = ruler
	w.Realm = h.generateRealm(ruler)
	// Thistledown
	td := StartYear - 280 - r.Intn(200)
	tf := h.person()
	h.add(td, HFounding, 3, fmt.Sprintf("Thistledown was founded beside the Wend by %s and twelve families, for the silver in the hill.", tf))
	h.add(td+20+r.Intn(40), HFounding, 2, "The Chapel of the Dawn was raised on the hill above Thistledown.")
	h.add(td+60+r.Intn(60), HBusiness, 1, "The Gilded Kettle opened its doors; it has had seven landlords since.")
	h.add(StartYear-40, HDisaster, 3, "The old mine was sealed after 'the singing stones': miners heard the rock hum, and three did not come out.")
	h.add(StartYear-12, HDeath, 2, "Harl Fairweather, fisherman, was lost to the Wend in a spring flood.")
	// watchtower ruins: who built them and why they fell
	h.add(-260+r.Intn(60), HFounding, 2, fmt.Sprintf("The Dominion raised a watchtower on the ridge east of the Wend, commanded by %s.", h.person()))
	h.add(r.Intn(40), HDisaster, 2, "The ridge watchtower burned in the Burning of the Weave; its garrison walked into the fire rather than leave their post.")
	h.add(StartYear-150-r.Intn(300), HDiscovery, 2, fmt.Sprintf("%s, a scholar of Kingsbridge, catalogued the ridge ruins and found Dominion coins still in the ash.", h.person()))
	// legendary figures
	for i := 0; i < 6; i++ {
		y := -2000 + r.Intn(StartYear+1800)
		who := h.person()
		deed := h.pick(
			"held a bridge alone against an army for a night and a day",
			"tamed a storm with a single song",
			"walked into the Hollowing and walked back out, changed",
			"stole the crown of a king and wore it to his own coronation",
			"wrote the first map of the whole valley",
			"healed a plague with a thread of radiance and died of it",
			"was the greatest thief who ever lived, and was never caught",
			"founded an academy of magic that still teaches in the south")
		k := HGeneral
		if strings.Contains(deed, "thief") || strings.Contains(deed, "stole") {
			k = HCrime
		}
		h.add(y, k, 3, fmt.Sprintf("%s %s.", who, deed))
	}
	w.History = append(w.History, h.out...)
	w.sortHistory()
	// scholars, priests and elders know the important old stories
	w.pendingLore = nil
	for _, e := range h.out {
		if e.Importance >= 4 {
			w.pendingLore = append(w.pendingLore, e)
		}
	}
}

// LoreFor returns a piece of history to read in a book, sometimes the
// disputed version, preferring things the reader hasn't learned yet.
func (w *World) LoreFor(a *Actor) *HistEntry {
	var pool []*HistEntry
	for _, h := range w.History {
		if h.Ancient && (a.P == nil || !a.P.Lore[h.Text]) {
			pool = append(pool, h)
		}
	}
	if len(pool) == 0 {
		return nil
	}
	return pool[w.Rng.Intn(len(pool))]
}

// LearnLore records that the player knows a piece of history.
func (p *PlayerData) LearnLore(h *HistEntry) {
	if p.Lore == nil {
		p.Lore = map[string]bool{}
	}
	p.Lore[h.Text] = true
}

// PaintRuinTower paints the burnt Dominion watchtower (16px grid).
func PaintRuinTower() *Img {
	m := e.NewImage(48, 52)
	stone := [4]uint32{e.Hex(0x5a5650), e.Hex(0x8a847a), e.Hex(0xa8a296), e.Hex(0xc8c2b4)}
	// broken round tower: left wall taller than the right
	for x := 10; x < 38; x++ {
		top := 6 + (x-10)/2
		if x > 26 {
			top = 18 + (x-26)%3
		}
		for y := top; y < 46; y++ {
			row := (y + (x/5)%2*2) / 4
			c := stone[2]
			if y%4 == 0 || (x+row*3)%7 == 0 {
				c = stone[1]
			}
			if x < 13 {
				c = stone[3]
			}
			if x > 34 {
				c = stone[1]
			}
			if e.Rnd01(x, y, 41) > 0.93 {
				c = stone[0]
			}
			m.Set(x, y, c)
		}
	}
	// soot above the empty doorway and arrow slits
	m.FillRect(20, 32, 8, 14, e.Hex(0x1a1614))
	m.FillRect(21, 31, 6, 1, e.Hex(0x1a1614))
	m.FillRect(15, 16, 2, 6, e.Hex(0x1a1614))
	m.FillRect(31, 24, 2, 5, e.Hex(0x1a1614))
	for y := 12; y < 32; y++ {
		if e.Rnd01(y, 3, 44) > 0.5 {
			m.Blend(18+int(e.Rnd01(y, 4, 44)*12), y, e.WithAlpha(0x201810, 140))
		}
	}
	// ivy
	for i := 0; i < 26; i++ {
		x := 11 + int(e.Rnd01(i, 1, 45)*8)
		y := 20 + int(e.Rnd01(i, 2, 45)*24)
		m.Set(x, y, e.Hex(0x3a7a3a))
		m.Set(x+1, y, e.Hex(0x5aa04a))
	}
	// fallen blocks
	for _, b := range [][3]int{{2, 42, 6}, {38, 40, 7}, {42, 46, 4}, {6, 47, 4}, {33, 47, 5}} {
		m.FillRect(b[0], b[1], b[2], 4, stone[2])
		m.FillRect(b[0], b[1], b[2], 1, stone[3])
		m.FillRect(b[0], b[1]+3, b[2], 1, stone[0])
	}
	chibiOutline(m)
	return m
}

// placeRuins puts the burnt watchtower on the eastern ridge.
func (w *World) placeRuins(m *Map) {
	for _, c := range [][2]int{{104, 28}, {102, 60}, {8, 14}, {6, 64}, {100, 72}} {
		ok := true
		for y := c[1] - 2; y <= c[1]; y++ {
			for x := c[0] - 1; x <= c[0]+1; x++ {
				if !m.In(x, y) || m.At(x, y) != TGrass || m.BldAt(x, y) >= 0 {
					ok = false
				}
			}
		}
		if !ok {
			continue
		}
		// clear vegetation from the footprint
		for _, o := range append([]*Object(nil), m.Objects...) {
			if o.TX >= c[0]-2 && o.TX <= c[0]+2 && o.TY >= c[1]-3 && o.TY <= c[1]+1 {
				w.RemoveObject(o)
			}
		}
		o := w.put(m, ORuin, c[0]-1, c[1], 3, 1, nativeArt(24, 50, PaintRuinTower()))
		o.Name = "Ruined watchtower"
		return
	}
}

// ruinLore is what examining the ruins tells you.
func (w *World) ruinLore(a *Actor) string {
	var parts []string
	for _, h := range w.History {
		if strings.Contains(h.Text, "watchtower") || strings.Contains(h.Text, "ridge ruins") {
			parts = append(parts, h.DateString()+": "+h.Text)
			if a.P != nil {
				a.P.LearnLore(h)
			}
		}
	}
	if len(parts) == 0 {
		return "Blackened stones. Nobody remembers who built this."
	}
	return "You study the stones and the soot. " + strings.Join(parts, " ")
}

var relicItems = []ItemID{IRelicEmber, IRelicLantern, IRelicHarp, IRelicCrown, IRelicEye, IRelicVeil, IRelicLoom}

// hideRelic places one relic in the world (the Stormglass Eye, deep in the
// old mine); the others remain lost, with clues in the histories.
func (w *World) hideRelic(mine *Map) {
	best, bd := -1, 1e9
	for y := 0; y < mine.H; y++ {
		for x := 0; x < mine.W; x++ {
			if mine.Walkable(x, y) && mine.Walkable(x, y+1) {
				d := float64((x-44)*(x-44) + (y-36)*(y-36))
				if d < bd {
					best, bd = y*mine.W+x, d
				}
			}
		}
	}
	if best < 0 {
		return
	}
	x, y := best%mine.W, best/mine.W
	c := w.container(mine, OChest, x, y, PaintChest(), map[ItemID]int{IRelicEye: 1, ICrystal: 2})
	c.Name = "Ancient strongbox"
}

// checkRelics notices when the player first holds a relic.
func (w *World) checkRelics() {
	p := w.Player
	if p == nil || p.Inv == nil {
		return
	}
	for i, id := range relicItems {
		if i >= len(w.Relics) || w.Relics[i].Found || p.Inv.Count(id) == 0 {
			continue
		}
		rl := w.Relics[i]
		rl.Found = true
		w.ChronicleKind(HDiscovery, 5, p.Name+" found "+rl.Name+", lost since its last keeper "+rl.Holder+" "+rl.Clue+".", p.ID)
		w.Toast("You have found "+rl.Name+"!", 0xffe080)
		w.Sound("levelup", p)
		if p.P.Fame == nil {
			p.P.Fame = map[string]float64{}
		}
		w.AddFame(40)
		ev := w.NewEvent(EvDiscovery, p, nil, w.Over.Name, 0.9, false)
		ev.Text = "they found " + rl.Name + "!"
	}
}
