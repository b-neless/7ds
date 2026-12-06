package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Faiths. The realm has five, each grown out of its peoples' history:
//
//   - the Dawn, Hearthmoor's faith: after the Burning set the sky alight,
//     the dawn that followed is held as the promise that every dark ends;
//   - the Seven Threads, the oldest: the Loom-Mother who wove the world
//     from seven threads, kept by the conclaves of the theocracy;
//   - the Ancestor-fires of the clans: a fire kept for the dead;
//   - the Quiet Way of the Faelorn: stillness, and the memory of forests;
//   - the Ember Penance of the Cinderkin and the ash country: atonement
//     for the Burning.
//
// Each villager holds one (or none) as devoutly, doubtfully or carelessly
// as their nature and life make them; beliefs change with marriage,
// friends, grief, schooling and what people see on their travels. The
// Dawn's faithful go to the chapel's service; the others keep their own
// observances. The chapel keeps an alms box: the devout give on Restday,
// and from it Brother Aldo feeds whoever in the village is going hungry
// without coin for bread. Devout villagers make pilgrimages to their holy
// city, and so can you.
//
// Across the realm each faith has temples, monasteries, schools and
// almshouses, founded with the gifts of its members and closed when they
// fall away. Its people tell tales of the past: a great weaver of relics
// becomes a child of the Loom-Mother, the Burning becomes the Long Night,
// the ash-cone a holy mountain. The tales grow in the telling over the
// generations, and the Archive keeps what really happened beside them.

type FaithDef struct {
	Key, Name  string
	People     string // what the faithful are called
	Holy       string // the holy city's role (filled from the realm)
	Origin     string
	Observance string // what the faithful do
	Book       string
	BookPages  []string
}

var faithDefs = []FaithDef{
	{Key: "dawn", Name: "the Dawn", People: "the faithful of the Dawn", Origin: "When the Burning of the Weave set the sky on fire, the night that followed seemed to have no end; the dawn that came at last is held as the promise that every dark ends.",
		Observance: "the Restday service at the chapel, and prayer before the altar", Book: "The Book of First Light",
		BookPages: []string{"Every night ends. That is the whole of the teaching; the rest is how to live until it does.",
			"Keep a light in your window for those still on the road. Feed the hungry at your door before you ask whose they are.",
			"The priests of the Dawn keep the annals: what happened, written down, so that no tale can grow over it unchecked.",
			"On Restday the faithful gather at first bell and remember the Long Night, and give what they can spare to the alms box."}},
	{Key: "threads", Name: "the Seven Threads", People: "the Thread-faithful", Origin: "Before anything was, the Loom-Mother wove the world from seven threads: flame, frost, wind, stone, lightning, radiance and the unthread that holds the gaps.",
		Observance: "knotting a prayer-cord, a knot for each thread, at a shrine or by the hearth", Book: "The Pattern-Book",
		BookPages: []string{"Seven threads, and the gaps between. Nothing is made but by weaving; nothing undone but by unpicking.",
			"Tie a knot for each thread at dawn and dusk, and say its name: flame, frost, wind, stone, lightning, radiance, and the unthread last of all.",
			"The great weavers of old spun relics from the threads themselves. The Pattern-Book names them as the Loom-Mother's children."}},
	{Key: "fires", Name: "the Ancestor-fires", People: "the fire-keepers", Origin: "When the clans came out of the northern steppes they carried their dead's fires with them; a fire kept is a soul remembered.",
		Observance: "lighting a fire at dusk for the family's dead", Book: "The Fire-Roll",
		BookPages: []string{"Every name on this roll had a fire kept for them. Keep theirs, and someone will keep yours.",
			"At dusk, light a flame and say the names back to your grandmother's grandmother. A name not said for a hundred years goes out."}},
	{Key: "quiet", Name: "the Quiet Way", People: "the Quiet", Origin: "The Faelorn woke beneath the first forests and say the trees remember everything; the Quiet Way is learning to listen as they do.",
		Observance: "sitting silent under the trees", Book: "Sayings of the Quiet",
		BookPages: []string{"Say less. Hear more. The forest has been talking since before your grandmother was a seed.",
			"There are places where the weave runs thin and the world is very quiet. Go there once, and come back slower."}},
	{Key: "ember", Name: "the Ember Penance", People: "the Penitent", Origin: "The Cinderkin were born to families who stood too near the Burning, and have been blamed ever since; the Penance takes the blame on and pays it, flame by flame.",
		Observance: "fasting at dawn and tending a small flame", Book: "The Litany of Ash",
		BookPages: []string{"We did not light the fire, but we were born of its ash. We pay for it because someone must.",
			"Tend a small flame; keep it from going out, and from spreading. That is all the Weave asked of the Dominion, and they could not do it."}},
}

func faithDef(key string) *FaithDef {
	for i := range faithDefs {
		if faithDefs[i].Key == key {
			return &faithDefs[i]
		}
	}
	return nil
}

// faithOfKingdom: what most people in a kingdom hold.
func (w *World) faithOfKingdom(k *Kingdom) string {
	if k == nil {
		return "dawn"
	}
	if h := w.Realm.Home(); h != nil && h.Kingdom == k.Name {
		return "dawn"
	}
	switch k.Gov {
	case "theocracy":
		return "threads"
	case "clanholds":
		return "fires"
	case "merchant league":
		return "quiet"
	}
	if hash01("faith:"+k.Name) < 0.5 {
		return "threads"
	}
	return "dawn"
}

// holyCity: where each faith's pilgrims go.
func (w *World) holyCity(faith string) *Settlement {
	r := w.Realm
	if r == nil {
		return nil
	}
	switch faith {
	case "dawn":
		return r.S("Kingsbridge")
	case "ember":
		// the town nearest the ash-cone
		for _, s := range w.sites() {
			if s.Topic == "Burning" {
				return r.nearestTown(s.X, s.Y)
			}
		}
	case "quiet":
		var best *Settlement
		for _, s := range r.Settlements {
			if !s.Abandoned && !s.Home && (s.Biome == int(RBForest) || s.Biome == int(RBPine)) && (best == nil || s.Pop > best.Pop) {
				best = s
			}
		}
		return best
	}
	for _, k := range r.Kingdoms {
		if !k.Fallen && w.faithOfKingdom(k) == faith {
			return r.S(k.Capital)
		}
	}
	return r.S("Kingsbridge")
}

func (r *Realm) nearestTown(x, y int) *Settlement {
	var best *Settlement
	bd := 1e9
	for _, s := range r.Settlements {
		if s.Abandoned || s.Home || s.Kind == "hamlet" {
			continue
		}
		if d := math.Hypot(float64(s.X-x), float64(s.Y-y)); d < bd {
			best, bd = s, d
		}
	}
	return best
}

// ---------------------------------------------------------------------------
// People's beliefs

// initBelief: what someone was brought up in.
func (w *World) initBelief(a *Actor) {
	n := a.NPC
	if n.Faith != "" || n.FaithSet {
		return
	}
	n.FaithSet = true
	n.Faith = "dawn"
	switch raceOf(a) {
	case Faelorn:
		n.Faith = "quiet"
	case Wildkin:
		n.Faith = "fires"
	case Cinderkin:
		n.Faith = "ember"
	}
	if n.Role == RoleTraveller && w.Realm != nil {
		for _, k := range w.Realm.Kingdoms {
			if strings.Contains(n.Bio, k.Name) {
				n.Faith = w.faithOfKingdom(k)
			}
		}
	}
	// a village keeps its faith by custom as much as by conviction
	n.Devotion = math.Max(0.05, math.Min(1, 0.3+0.6*n.Tr.Pious+0.2*(hash01(fmt.Sprintf("dev:%d", a.ID))-0.5)))
	n.Doubt = math.Max(0, 0.5*n.Tr.Curious*(1-n.Tr.Pious)-0.1)
	if n.Role == RolePriest {
		n.Devotion, n.Doubt = 1, 0
	}
	if n.Devotion < 0.15 && n.Doubt > 0.3 {
		n.Faith = "" // never held with any of it
	}
}

// stance: how someone holds their faith.
func stance(n *NPC) string {
	switch {
	case n.Faith == "" && n.Doubt > 0.3:
		return "sceptical"
	case n.Faith == "":
		return "uninterested"
	case n.Devotion >= 0.7:
		return "devout"
	case n.Doubt > 0.45:
		return "uncertain"
	case n.Devotion >= 0.4:
		return "observant"
	}
	return "uninterested"
}

// beliefWords: what they'd say of it.
func (w *World) beliefWords(a *Actor) string {
	n := a.NPC
	w.initBelief(a)
	f := faithDef(n.Faith)
	switch stance(n) {
	case "sceptical":
		return "Faith? I've never seen the Dawn do anything the sun doesn't. I keep my own counsel."
	case "uninterested":
		if f == nil {
			return "I don't trouble the gods and they don't trouble me."
		}
		return fmt.Sprintf("I was brought up in %s. I don't think about it much.", f.Name)
	case "devout":
		return fmt.Sprintf("I hold to %s with all my heart. %s", f.Name, f.Origin)
	case "uncertain":
		return fmt.Sprintf("I was raised in %s. Some days I believe it. Some days I wonder.", f.Name)
	}
	return fmt.Sprintf("I keep to %s: %s.", f.Name, f.Observance)
}

// beliefDay: beliefs drift with life.
func (w *World) beliefDay() {
	today := w.dayIndex()
	var people []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && a.Kind == KNPC && !isChild(a) {
			w.initBelief(a)
			if !a.Removed {
				people = append(people, a)
			}
		}
	}
	for _, a := range people {
		n := a.NPC
		k := fmt.Sprintf("%d:%d", a.ID, today)
		// back towards their nature, slowly
		n.Devotion += (0.3 + 0.6*n.Tr.Pious - n.Devotion) * 0.002
		// a spouse of another faith: one may take up the other's, in time
		if sp := w.actorByID(n.Spouse); sp != nil && sp.NPC != nil && !sp.NPC.Dead && sp.NPC.Faith != n.Faith && sp.NPC.Faith != "" {
			w.initBelief(sp)
			if sp.NPC.Devotion > n.Devotion+0.2 && hash01("conv:"+k) < 0.004 {
				w.convert(a, sp.NPC.Faith, "for love of "+firstName(sp.Name))
			}
		}
		// grief: some turn to faith, some away
		grieving := false
		for _, m := range n.Mem {
			if m.Kind == MemGrief && w.Day()-m.Day < 3 {
				grieving = true
			}
		}
		if grieving && hash01("grief:"+k) < 0.3 {
			if n.Tr.Cheer > 0.5 || n.Tr.Pious > 0.5 {
				n.Devotion = math.Min(1, n.Devotion+0.08)
			} else {
				n.Doubt = math.Min(1, n.Doubt+0.08)
			}
		}
		// the devout friends one keeps
		for id, r := range n.Rel {
			if r.Aff < 60 {
				continue
			}
			if f := w.actorByID(id); f != nil && f.NPC != nil && f.NPC.Faith == n.Faith && f.NPC.Devotion > 0.7 {
				n.Devotion = math.Min(1, n.Devotion+0.0005)
			}
		}
		// lost faith, and found
		switch {
		case n.Faith != "" && n.Doubt > 0.65 && n.Devotion < 0.25 && hash01("lose:"+k) < 0.01:
			old := faithDef(n.Faith).Name
			n.Faith = ""
			w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s gave up %s.", a.Name, old), a.ID)
		case n.Faith == "" && n.Devotion > 0.45 && hash01("find:"+k) < 0.01:
			w.convert(a, "dawn", "in a hard season")
		}
		// a pilgrimage, for the devout with the means
		if n.Faith != "" && n.Devotion > 0.75 && n.Goal == nil && a.Coins >= 30 && n.Role != RolePriest && hash01("pilg:"+k) < 0.002 {
			if h := w.holyCity(n.Faith); h != nil {
				n.Goal = &Goal{Kind: GoalTravel, TripTo: h.Name, Target: 30, Note: "a pilgrimage"}
				w.setOff(a)
				n.Pilgrim = true
			}
		}
		if n.Pilgrim && !a.Removed {
			n.Pilgrim = false
			n.Devotion = math.Min(1, n.Devotion+0.15)
		}
	}
	w.almsDay()
	w.mythsDay()
}

// convert: someone takes up a faith.
func (w *World) convert(a *Actor, faith, why string) {
	n := a.NPC
	old := "no faith"
	if f := faithDef(n.Faith); f != nil {
		old = f.Name
	}
	n.Faith = faith
	n.Doubt = math.Max(0, n.Doubt-0.2)
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s took up %s, leaving %s, %s.", a.Name, faithDef(faith).Name, old, why), a.ID)
}

// travelShapesBelief: what someone saw on the road changes them.
func (w *World) travelShapesBelief(a *Actor, saw string) {
	n := a.NPC
	if n == nil {
		return
	}
	w.initBelief(a)
	h := hash01(fmt.Sprintf("saw:%d:%s", a.ID, saw))
	switch {
	case strings.Contains(saw, "Hollow") || strings.Contains(saw, "weave"):
		if h < 0.5 {
			n.Devotion = math.Min(1, n.Devotion+0.2) // awe
		} else {
			n.Doubt = math.Min(1, n.Doubt+0.2)
		}
	case strings.Contains(saw, "Dominion") || strings.Contains(saw, "inscriptions"):
		n.Doubt = math.Min(1, n.Doubt+0.1) // the old stones tell it differently
	}
}

// ---------------------------------------------------------------------------
// Observances, and the chapel's alms

// attendsChapel: the Dawn's faithful go to the service.
func (w *World) attendsChapel(a *Actor) bool {
	n := a.NPC
	w.initBelief(a)
	return n.Faith == "dawn" && n.Devotion >= 0.2
}

// planObservance: the other faiths' practice.
func (w *World) planObservance(a *Actor) *Activity {
	n := a.NPC
	w.initBelief(a)
	if act := w.planGathering(a); act != nil {
		return act // Restday's rite at the faith's house (faith_valley.go)
	}
	if s := w.faithSite(n.Faith); s != nil && a.Map == w.Over && hash01(fmt.Sprintf("fh:%d:%d", a.ID, w.dayIndex())) < 0.5 {
		x, y := tileCenter(s.TX, s.TY+1)
		return newAct(ActPray, "at "+valleyHouses[n.Faith].Name, goTo(w.Over, x, y+TS), use(AnIdle, HNone, 20, nil))
	}
	switch n.Faith {
	case "threads":
		if sh := w.objOfKind(w.Over, OShrine); sh != nil {
			return newAct(ActPray, "knotting a prayer-cord at the shrine", goTo(w.Over, sh.X, sh.Y+TS), use(AnIdle, HNone, 20, nil))
		}
		return w.planPray(a)
	case "fires":
		if w.Hour() < 17 || w.Hour() > 21 {
			return nil
		}
		home := n.Home
		if home == nil {
			return nil
		}
		x, y := home.Center()
		return newAct(ActPray, "keeping the fire for the dead", goTo(home.Map, x, y), use(AnIdle, HNone, 25, nil))
	case "quiet":
		for _, o := range w.Over.Objects {
			if o.Kind == OTree && !o.Hidden && dist(o.X, o.Y, a.X, a.Y) < 20*TS && hash01(fmt.Sprintf("qt:%d:%d", o.ID, w.dayIndex())) < 0.2 {
				return newAct(ActPray, "sitting quiet under the trees", goTo(w.Over, o.X, o.Y+TS), use(AnSit, HNone, 40, nil))
			}
		}
	case "ember":
		home := n.Home
		if home == nil {
			return nil
		}
		x, y := home.Center()
		return newAct(ActPray, "tending a small flame", goTo(home.Map, x, y), use(AnIdle, HNone, 20, nil))
	}
	return nil
}

func (w *World) objOfKind(m *Map, k ObjKind) *Object {
	for _, o := range m.Objects {
		if o.Kind == k && !o.Hidden {
			return o
		}
	}
	return nil
}

// almsDay: Restday gifts in, bread out to whoever's going hungry.
func (w *World) almsDay() {
	ch := w.BuildingByKind(BChapel)
	if ch == nil {
		return
	}
	if w.IsRestDay() {
		for _, a := range w.Actors {
			n := a.NPC
			if n == nil || n.Dead || a.Removed || isChild(a) || n.Faith != "dawn" || n.Devotion < 0.6 || a.Coins < 6 {
				continue
			}
			a.Coins--
			w.Alms++
		}
	}
	// the dole: bread for the hungry poor, bought from the baker
	bak := w.BuildingByKind(BBakery)
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || a.Kind != KNPC || a.Coins > 2 || n.Needs[NHunger] > 35 || w.Alms < 2 {
			continue
		}
		w.Alms -= 2
		if bak != nil {
			bak.Till += 2
		}
		a.Inv.Add(IBread, 1)
		n.Remember(w, MemHelped, 0, 0.3, "fed from the chapel's alms")
		w.DoleGiven++
	}
}

// GiveAlms: the player gives to the chapel's box.
func (w *World) GiveAlms(amt int) string {
	p := w.Player
	if p.Coins < amt {
		return "You haven't that much."
	}
	p.Coins -= amt
	w.Alms += amt
	if al := w.ByName["Brother Aldo"]; al != nil && al.NPC != nil {
		al.NPC.R(p.ID).Aff = math.Min(100, al.NPC.R(p.ID).Aff+float64(amt)/2)
	}
	return fmt.Sprintf("%d coins in the alms box. (It holds %d now; it has fed the hungry %d times.)", amt, w.Alms, w.DoleGiven)
}

// TakeUpFaith: the player commits to one.
func (w *World) TakeUpFaith(faith string) string {
	p := w.Player
	f := faithDef(faith)
	if f == nil {
		return ""
	}
	if p.P.Faith == faith {
		return "You already hold to " + f.Name + "."
	}
	old := p.P.Faith
	p.P.Faith = faith
	p.P.Devotion = math.Max(p.P.Devotion, 0.3)
	if old == "" {
		w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s took up %s.", p.Name, f.Name), p.ID)
	} else {
		w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s left %s for %s.", p.Name, faithDef(old).Name, f.Name), p.ID)
	}
	return "You take up " + f.Name + ". " + f.Origin
}

// Pilgrimage: at a faith's holy city.
func (w *World) Pilgrimage(s *Settlement) string {
	p := w.Player
	for _, f := range faithDefs {
		if h := w.holyCity(f.Key); h != nil && h.Name == s.Name {
			if p.P.PilgrimTo[f.Key] {
				return "You've made this pilgrimage. You go again to the holy place, and it is quieter the second time."
			}
			if p.P.PilgrimTo == nil {
				p.P.PilgrimTo = map[string]bool{}
			}
			p.P.PilgrimTo[f.Key] = true
			if p.P.Faith == f.Key {
				p.P.Devotion = math.Min(1, p.P.Devotion+0.3)
			}
			p.P.Resolve++
			w.AddFame(1)
			w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s made the pilgrimage of %s to %s.", p.Name, f.Name, s.Name), p.ID)
			return fmt.Sprintf("You join %s at the holy place of %s in %s and walk the old way with them. You come away steadier.", f.People, f.Name, s.Name)
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// Myths: what the faithful tell of real events, growing in the telling.

type Myth struct {
	Faith  string
	Name   string
	Source string // what really happened (the record)
	Tales  []string
	Level  int // how far the telling has grown
	Since  int // the year the event happened
}

func (m *Myth) Tale() string { return m.Tales[min(m.Level, len(m.Tales)-1)] }

// myths: made once from the world's history, then left to grow.
func (w *World) myths() []*Myth {
	if len(w.Myths) > 0 {
		return w.Myths
	}
	add := func(faith, name, src string, year int, tales ...string) {
		w.Myths = append(w.Myths, &Myth{Faith: faith, Name: name, Source: src, Tales: tales, Since: year})
	}
	for _, h := range w.History {
		if !h.Ancient {
			continue
		}
		switch {
		case h.Kind == HRelic && strings.Contains(h.Text, " spun "):
			maker := h.Text[:strings.Index(h.Text, " spun ")]
			relic := strings.TrimPrefix(h.Text[strings.Index(h.Text, " spun ")+6:], "")
			if i := strings.Index(relic, ":"); i > 0 {
				relic = relic[:i]
			}
			add("threads", "the weaver "+maker, h.Text, h.Year,
				fmt.Sprintf("%s was the greatest weaver of their age, and spun %s.", maker, relic),
				fmt.Sprintf("%s was touched by the Loom-Mother, and spun %s from the threads themselves.", maker, relic),
				fmt.Sprintf("%s was a daughter of the Loom-Mother, sent down to spin %s from her own hair, and went back up the thread when it was done.", maker, relic))
		case strings.Contains(h.Text, "The Burning of the Weave"):
			add("dawn", "the Long Night", h.Text, h.Year,
				"When the Dominion burned the sky, there was a dark that lasted a long time, and then the dawn.",
				"After the Burning the night lasted a whole year, and the first dawn after it was the first light of the faith.",
				"After the Burning the night lasted a year and a day, and the Dawn came walking up the Wend road with a lamp in each hand.")
			add("ember", "the Wound", h.Text, h.Year,
				"The Burning wounded the Weave, and it has not healed.",
				"The Burning tore the Weave at the ash-cone, and the ash still falls from the tear.",
				"The Weave bleeds ash at the ash-cone to this day, and every Penitent's flame stitches it a little.")
		case strings.Contains(h.Text, "The Hollowing first appeared"):
			add("dawn", "the Dark the Dawn has not reached", h.Text, h.Year,
				"The Hollowing is a dark the Dawn has not yet reached.",
				"The Hollowing is the last of the Long Night, hiding where the Dawn cannot see.")
			add("quiet", "the Thin Place", h.Text, h.Year,
				"Where the Hollowing began, the weave runs thin, and the forest went quiet.",
				"At the Thin Place the forest stopped remembering, and the Quiet go there to hear what silence sounds like.")
		case strings.Contains(h.Text, "Wildkin clans came out of the northern steppes"):
			add("fires", "the Carrying of the Fires", h.Text, h.Year,
				"The clans came south carrying their dead's fires in clay pots.",
				"The clans came south with a thousand fires, and not one went out in all the long walk.")
		case strings.Contains(h.Text, "The Faelorn woke beneath the first forests"):
			add("quiet", "the Waking", h.Text, h.Year,
				"The Faelorn woke beneath the first forests.",
				"The Faelorn woke beneath the first forests, and the first thing they heard was the trees, remembering.")
		}
	}
	for _, s := range w.sites() {
		if s.Name == "the great lake" {
			add("threads", "the Mirror", "The great lake: "+s.Text, 0,
				"The great lake is where the Loom-Mother washed her threads.",
				"The great lake is the Loom-Mother's mirror; on still days you can see the pattern of the world in it.")
		}
	}
	return w.Myths
}

// mythsDay: once in a generation, a tale grows a little in the telling.
func (w *World) mythsDay() {
	if w.dayIndex()%DaysPerYear != 0 {
		return
	}
	for _, m := range w.myths() {
		if m.Level < len(m.Tales)-1 && hash01(fmt.Sprintf("myth:%s:%d", m.Name, w.Year())) < 0.04 {
			m.Level++
		}
	}
}

// initMyths: the tellings have had centuries to grow by the time play
// begins (older events have grown further).
func (w *World) mythAge(m *Myth) int {
	age := StartYear - m.Since
	switch {
	case age > 3000:
		return 2
	case age > 500:
		return 1
	}
	return 0
}

// TellMyth: what a believer tells you.
func (w *World) TellMyth(a *Actor) string {
	w.initBelief(a)
	f := a.NPC.Faith
	var mine []*Myth
	for _, m := range w.myths() {
		if m.Faith == f {
			mine = append(mine, m)
		}
	}
	if len(mine) == 0 {
		return "I don't hold with tales."
	}
	m := mine[int(hash01(fmt.Sprintf("tell:%d:%d", a.ID, w.dayIndex()))*float64(len(mine)))%len(mine)]
	lv := max(m.Level, w.mythAge(m))
	return fmt.Sprintf("\"We hold that %s\"", lowerFirst(m.Tales[min(lv, len(m.Tales)-1)]))
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// mythLines: the Archive sets the tales beside the record.
func (w *World) mythLines() []string {
	var l []string
	ms := append([]*Myth(nil), w.myths()...)
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].Faith < ms[j].Faith })
	for _, m := range ms {
		lv := max(m.Level, w.mythAge(m))
		l = append(l, fmt.Sprintf("%s tell of %s: \"%s\" The record says: %s", capFirst(faithDef(m.Faith).People), m.Name, m.Tales[min(lv, len(m.Tales)-1)], m.Source))
	}
	return l
}

// ---------------------------------------------------------------------------
// The faiths across the realm: temples, monasteries, schools, almshouses.

type FaithHouse struct {
	Faith   string
	Kind    string // temple, monastery, school, almshouse
	Where   string
	Members int
	Funds   float64
	Founded int
	Closed  int `json:",omitempty"`
}

var houseCost = map[string]float64{"temple": 60, "monastery": 40, "school": 30, "almshouse": 20}

// faithHousesDay: the gifts of the faithful found houses; houses without
// people or money close.
func (w *World) faithHousesDay(day int) {
	r := w.Realm
	if hash01(fmt.Sprintf("fh:%d", day)) > 0.05 {
		return // (a few times a season)
	}
	purse := map[string]float64{}
	for _, s := range r.Settlements {
		if s.Abandoned {
			continue
		}
		purse[w.faithOfKingdom(r.K(s.Kingdom))] += float64(s.Pop) / 1000 * s.Prosper / 50
	}
	for _, h := range r.FaithHouses {
		if h.Closed != 0 {
			continue
		}
		h.Funds += purse[h.Faith] * 0.3
		h.Funds -= 1 + float64(h.Members)*0.05
		if s := r.S(h.Where); s == nil || s.Abandoned || h.Funds < -20 {
			h.Closed = day
			w.realmNews(day, r.S(h.Where), 0.2, HGeneral, fmt.Sprintf("The %s of %s at %s has closed its doors.", h.Kind, faithDef(h.Faith).Name, h.Where))
		}
	}
	for _, f := range faithDefs {
		if purse[f.Key] < 1 {
			continue
		}
		have := map[string]int{}
		for _, h := range r.FaithHouses {
			if h.Faith == f.Key && h.Closed == 0 {
				have[h.Kind]++
			}
		}
		for _, kind := range []string{"temple", "almshouse", "school", "monastery"} {
			want := int(purse[f.Key] / houseCost[kind] * 4)
			if have[kind] >= want || have[kind] >= 6 {
				continue
			}
			where := w.houseSite(f.Key, kind, day)
			if where == nil {
				continue
			}
			r.FaithHouses = append(r.FaithHouses, &FaithHouse{Faith: f.Key, Kind: kind, Where: where.Name, Members: 5 + int(hash01(where.Name+kind)*30), Funds: 10, Founded: day})
			w.realmNews(day, where, 0.15, HFounding, fmt.Sprintf("A %s of %s was founded at %s.", kind, f.Name, where.Name))
			break
		}
	}
}

// houseSite: a town of the faith fit for the house.
func (w *World) houseSite(faith, kind string, day int) *Settlement {
	r := w.Realm
	var cands []*Settlement
	for _, s := range r.Settlements {
		if s.Abandoned || s.Home || w.faithOfKingdom(r.K(s.Kingdom)) != faith {
			continue
		}
		taken := false
		for _, h := range r.FaithHouses {
			if h.Where == s.Name && h.Kind == kind && h.Closed == 0 {
				taken = true
			}
		}
		if taken {
			continue
		}
		switch kind {
		case "temple", "school":
			if s.Kind != "town" && s.Kind != "city" {
				continue
			}
		case "monastery":
			if s.Kind == "city" || !(s.Biome == int(RBHills) || s.Biome == int(RBMountain) || s.Biome == int(RBPine) || s.Biome == int(RBForest)) {
				continue
			}
		case "almshouse":
			if s.Kind == "hamlet" || s.Prosper > 55 {
				continue
			}
		}
		cands = append(cands, s)
	}
	if len(cands) == 0 {
		return nil
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].Name < cands[j].Name })
	return cands[int(hash01(fmt.Sprintf("site:%s:%s:%d", faith, kind, day))*float64(len(cands)))%len(cands)]
}

// faithLine: for the realm map.
func (w *World) faithLine(s *Settlement) string {
	r := w.Realm
	l := []string{"faith: " + faithDef(w.faithOfKingdom(r.K(s.Kingdom))).Name}
	for _, h := range r.FaithHouses {
		if h.Where == s.Name && h.Closed == 0 {
			l = append(l, h.Kind)
		}
	}
	return strings.Join(l, ", ")
}
