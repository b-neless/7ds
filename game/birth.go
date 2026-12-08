package game

import (
	"fmt"
	"math"
	"strings"
	"time"

	e "github.com/b-neless/7ds/engine"
)

// Being born (BIRTH §1-24). A new life isn't made: it's born. A new game
// asks only what kind of world to make (its seed, how much history, its
// size and peoples, how much magic, how harsh), never anything about the
// one you'll be. The world is made and its history lived; the valley's
// families settle in, each with their own past; and then the world goes
// on, day by day, until one of the real pregnancies in the valley comes to
// term. Which one is fair: every pregnancy the world holds at that moment
// is as likely as any other, chosen by the world's own seed, so the same
// world is always born into the same way and no family (rich, poor,
// gifted or not) is favoured. The birth is the world's own: the mother
// lying in at her home, the midwife and the family about her, the child
// named by its parents, the chronicle's entry, the naming at the chapel.
// You are that child: the same person the world made, with the same body
// from the same parents, the same hidden gift or none.
//
// Another life, after a life ends, is the same: the world goes on until
// the next child is due, and you are born again, to whoever it is.

// worldOptions: the only things a new game asks.
var worldOptions = []string{"World seed", "History", "Realm size", "Peoples", "Population", "Difficulty", "Magic", "Disasters", "Temper", "Detail"}

var worldOptionDesc = map[string]string{
	"World seed": "The number the whole world is made from: the same seed makes the same world, and the same birth.",
	"History":    "How many years the realm has already lived before your birth: its rulers, wars, plagues and foundings. Longer takes longer to make.",
	"Realm size": "How much land the realm holds: its kingdoms, settlements and wild country.",
	"Peoples":    "How the realm's peoples are spread: one people mostly, or many.",
	"Population": "How crowded Thistledown's valley is (one region among the realm's many; the rest grow by their own history).",
	"Difficulty": "How hard hunger, thirst, sleep, cleanliness and cold press (off, gentle, normal, harsh).",
	"Magic":      "How rare a gift for the weave is in the world.",
	"Disasters":  "How often floods, fires, plagues and storms come.",
	"Temper":     "Whether the kingdoms lean to peace or to war.",
	"Detail":     "How closely the wider realm is simulated.",
}

// NewWorldMenu: making a world (not a hero).
type NewWorldMenu struct {
	cm  *CreateMenu // the world options' values (shared with the old screen's rows)
	sel int
}

func (m *NewWorldMenu) Name() string { return "newworld" }

func NewWorldMenuFor(g *Game) *NewWorldMenu {
	return &NewWorldMenu{cm: NewCreateMenu(g)}
}

func (m *NewWorldMenu) change(d int) {
	f := worldOptions[m.sel]
	if f == "World seed" {
		m.cm.seed = uint64(int64(m.cm.seed) + int64(d))
		return
	}
	if n := m.cm.count(f); n > 0 {
		m.cm.idx[f] = (m.cm.idx[f] + d + n) % n
	}
}

// begin: the world as chosen, made and lived until the birth.
func (m *NewWorldMenu) begin(g *Game) {
	c := m.cm
	pendingConditions = WorldConditions{Size: c.idx["Realm size"], Peoples: c.idx["Peoples"], Magic: c.idx["Magic"],
		Disasters: c.idx["Disasters"], Temper: c.idx["Temper"], Detail: c.idx["Detail"], Set: true}
	g.Set.Population = c.idx["Population"]
	g.Set.Survival, g.Set.SurvivalSet = c.idx["Difficulty"], true
	g.Set.Save()
	g.UI.open(&BirthLoading{seed: c.seed, years: histChoices[c.idx["History"]]})
}

func (m *NewWorldMenu) Update(g *Game) bool {
	in := g.In
	n := len(worldOptions) + 1 // and the Begin button
	if in.Pressed(e.ADown) {
		m.sel = (m.sel + 1) % n
	}
	if in.Pressed(e.AUp) {
		m.sel = (m.sel - 1 + n) % n
	}
	for i := range worldOptions {
		if mouseIn(g, 20, 60+i*16-2, 290, 14) {
			if in.MouseMoved {
				m.sel = i
			}
			if in.MouseClicked(0) {
				in.ConsumeMouse(0)
				m.sel = i
				if in.MouseX > 200 {
					m.change(1)
				} else {
					m.change(-1)
				}
			}
		}
	}
	if mouseIn(g, beginX, beginY, beginW, beginH) {
		if in.MouseMoved {
			m.sel = n - 1
		}
		if in.MouseClicked(0) {
			in.ConsumeMouse(0)
			m.begin(g)
			return false
		}
	}
	if m.sel < len(worldOptions) {
		if in.Pressed(e.ARight) {
			m.change(1)
		}
		if in.Pressed(e.ALeft) {
			m.change(-1)
		}
	}
	if in.Pressed(e.AConfirm) {
		in.Consume(e.AConfirm)
		if m.sel == n-1 {
			m.begin(g)
			return false
		}
		m.change(1)
	}
	if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		g.toTitle()
	}
	return false
}

const (
	beginX, beginY, beginW, beginH = 22, 300, 286, 18
)

func (m *NewWorldMenu) Draw(g *Game, fb *Img) {
	for y := 0; y < ScreenH; y++ {
		fb.FillRect(0, y, ScreenW, 1, e.Mix(e.Hex(0x1e2a3a), e.Hex(0x3a4a3a), float64(y)/ScreenH))
	}
	panel(fb, 10, 10, 310, 320)
	header(fb, 22, 20, "Begin a new world")
	fb.Text(22, 40, "The world, not the one you'll be: that's for the world to decide.", uiInk2, 1)
	for i, f := range worldOptions {
		y := 60 + i*16
		c := uiInk
		if i == m.sel {
			fb.BlendRect(16, y-3, 298, 14, e.WithAlpha(0x9a3a2a, 50))
			c = uiSel
		}
		fb.Text(22, y, f, c, 1)
		v := m.cm.valueName(f)
		if f == "History" {
			v = fmt.Sprintf("%d years before your birth", histChoices[m.cm.idx[f]])
		}
		fb.Text(110, y, "<", uiInk2, 1)
		fb.Text(304, y, ">", uiInk2, 1)
		short := v
		for e.TextWidth(short) > 180 && len(short) > 4 {
			short = strings.TrimRight(short[:len(short)-4], " ,") + "..."
		}
		fb.Text(120, y, short, c, 1)
	}
	on := m.sel == len(worldOptions)
	fb.FillRect(beginX, beginY, beginW, beginH, e.Hex(map[bool]uint32{true: 0x9a3a2a, false: 0x5a3a2a}[on]))
	fb.RectLine(beginX, beginY, beginW, beginH, e.Hex(0xe0c080))
	label := "Make the world, and be born into it"
	fb.Text(beginX+beginW/2-e.TextWidth(label)/2, beginY+5, label, e.Hex(0xfff0d0), 1)
	panel(fb, 330, 10, 300, 320)
	header(fb, 342, 20, "About this")
	desc := "You'll begin at your own birth: a real child born to a real family in the valley, whoever the world gives you to. Who your parents are, what you look like, whether you have any gift for the weave: you'll find out by living."
	if m.sel < len(worldOptions) {
		desc = worldOptionDesc[worldOptions[m.sel]] + "\n\n" + desc
	}
	y := 44
	for _, para := range strings.Split(desc, "\n") {
		for _, l := range e.Wrap(para, 270) {
			fb.Text(342, y, l, uiInk, 1)
			y += 11
		}
	}
	fb.Text(14, ScreenH-13, "Arrows/mouse to change · Enter to select · Esc back", e.Hex(0xe0d0b0), 1)
}

// ---------------------------------------------------------------------------
// Making the world and waiting for the birth, shown as it really happens.

// BirthLoading: the world being made, its history lived, its families
// settled, and the days going by until a child is due; then the birth.
// The screen says which of these is happening, and how far it's got.
type BirthLoading struct {
	seed   uint64
	years  int
	w      *World // an existing world, for another life; or the one being made
	stage  int
	waited int // days the world has lived through, waiting for the birth
	mother *Actor
	preg   *Pregnancy // the pregnancy chosen (birthreg.go)
	// only: a controlled birth (tests: WORLD BIRTH §24): only pregnancies
	// this allows are chosen. Never set by an ordinary new game.
	only func(w *World, p Pregnancy) bool
	// prepare: a controlled circumstance set up in the made world before
	// the days go by (tests only)
	prepare func(w *World)
	errMsg  string
	t       float64
}

func (m *BirthLoading) Name() string { return "birthloading" }

// birthWaitDays: how long the valley may go on without a birth before it's
// given up as a valley nobody is born in.
const birthWaitDays = 1200

func (m *BirthLoading) Update(g *Game) bool {
	m.t += 1.0 / 60
	if m.errMsg != "" {
		if g.In.Pressed(e.AConfirm) || g.In.Pressed(e.ACancel) || g.In.MouseClicked(0) {
			g.In.Consume(e.AConfirm)
			g.In.Consume(e.ACancel)
			g.toTitle()
		}
		return false
	}
	start := time.Now()
	budget := 22 * time.Millisecond
	for time.Since(start) < budget {
		if done := m.step(g); done {
			return true
		}
		if m.errMsg != "" {
			return false
		}
	}
	return false
}

// step: one piece of the work.
func (m *BirthLoading) step(g *Game) bool {
	switch m.stage {
	case 0: // the land
		w := GenerateWorld(m.seed)
		w.DayLen = g.Set.DayLen * 60
		m.w = w
		w.prehistBegin(m.years)
		m.stage = 1
	case 1: // the realm's history, a few months at a time
		if m.w.prehist {
			if !m.w.prehistStep(60) {
				return false
			}
		}
		m.stage = 2
	case 2: // the valley's families
		w := m.w
		w.SpawnRoster()
		for _, mp := range w.MapList {
			BakeGround(mp)
		}
		w.Clock = 6.5 * 60
		w.unbornPlayer()
		m.stage = 3
	case 3: // the days go by until a child is on the way, anywhere in the world
		w := m.w
		if m.prepare != nil {
			m.prepare(w)
			m.prepare = nil
		}
		if pg := w.pickPregnancyWhere(m.only); pg != nil {
			m.preg = pg
			if pg.Valley {
				m.mother = w.actorByID(pg.Mother)
			} else {
				w.heldBirth = pg.Mother
			}
			m.stage = 4
			return false
		}
		if m.waited >= birthWaitDays {
			m.errMsg = "No child has been born anywhere in the world in all this time: there may be nobody left to have children. Try another world."
			return false
		}
		w.preBirthDay()
		m.waited++
	case 4: // until she's due
		w := m.w
		if m.preg != nil && !m.preg.Valley {
			f := w.heldFolk()
			if f == nil {
				m.preg, w.heldBirth, m.stage = nil, 0, 3 // it wasn't to be: the world waits on
				return false
			}
			if f.Due > w.dayIndex() {
				w.preBirthDay()
				m.waited++
				return false
			}
			m.stage = 5
			return false
		}
		mo := m.mother
		if mo == nil || mo.NPC == nil || mo.NPC.Dead || mo.Removed || mo.NPC.Expecting <= 0 {
			m.mother, m.preg, m.stage = nil, nil, 3 // it wasn't to be: the world waits on
			return false
		}
		if mo.NPC.Expecting > 1440 {
			w.preBirthDay()
			m.waited++
			return false
		}
		m.stage = 5
	case 5: // the birth, where she is
		w := m.w
		var baby *Actor
		if m.preg != nil && !m.preg.Valley {
			if f := w.heldFolk(); f != nil {
				baby = w.deliverAbroad(f)
			}
		} else {
			baby = w.deliverPlayer(m.mother)
		}
		if baby == nil {
			m.mother, m.preg, w.heldBirth, m.stage = nil, nil, 0, 3
			return false
		}
		g.beginBornLife(w)
		return true
	}
	return false
}

func (m *BirthLoading) Draw(g *Game, fb *Img) {
	fb.FillRect(0, 0, ScreenW, ScreenH, e.Hex(0x0a0810))
	title := "Making the world"
	if m.stage >= 3 {
		title = "The world goes on"
	}
	fb.TextCentered(ScreenW/2, 110, title, e.Hex(0xffd870), 2)
	lines := m.drawLines(m.w)
	if m.errMsg != "" {
		lines = []string{m.errMsg, "", "Press Enter to go back."}
	}
	y := 150
	for _, l := range lines {
		for _, ll := range e.Wrap(l, 480) {
			fb.TextCentered(ScreenW/2, y, ll, e.Hex(0xe0d8c8), 1)
			y += 12
		}
	}
	if m.errMsg == "" {
		dots := strings.Repeat(".", int(m.t*3)%4)
		fb.TextCentered(ScreenW/2, 250, dots, e.Hex(0x8a8070), 1)
	}
}

// drawLines: what the waiting screen says at this stage.
func (m *BirthLoading) drawLines(w *World) []string {
	lines := []string{}
	switch m.stage {
	case 0:
		lines = append(lines, "Shaping the land: the kingdoms, their settlements, the coasts and the roads between.")
	case 1:
		done := 0
		if w != nil && m.years > 0 {
			done = int(float64(w.prehistDay-w.prehistStart) / DaysPerYear)
		}
		lines = append(lines, fmt.Sprintf("The realm's history: %d of %d years lived (rulers, wars, plagues, foundings).", done, m.years))
	case 2:
		lines = append(lines, "Settling the world's families in their homes, each with their own past.")
	case 3, 4:
		lines = append(lines, "Days go by across the world. People work, marry, fall ill and get well.")
		if w != nil {
			lines = append(lines, "It is now "+w.DateString()+".")
		}
		if m.stage == 4 {
			lines = append(lines, "Somewhere in the world, a child is due.")
		} else {
			lines = append(lines, "No child is due yet.")
		}
		if m.waited > 0 {
			lines = append(lines, fmt.Sprintf("%d days lived through so far.", m.waited))
		}
	case 5:
		lines = append(lines, "Preparing the next life.")
	}
	return lines
}

// unbornPlayer: the world needs its player record from the start; until
// the birth it's no one, nowhere (the systems that look for you find
// you away).
func (w *World) unbornPlayer() *Actor {
	pd := NewPlayerData()
	pd.Away = "not yet born"
	pd.Age = 0
	p := &Actor{ID: w.NewID(), Name: "", Kind: KPlayer, Map: w.Over, Speed: 72, Inv: NewInv(), Size: 4, P: pd, Removed: true}
	p.MaxHP, p.MaxSt, p.HP, p.St = 30, 30, 30, 30
	w.Player = p
	w.Actors = append(w.Actors, p)
	return p
}

// preBirthDay: one day of the valley's life, before you're born (the same
// day-by-day life the world lives while you're away).
func (w *World) preBirthDay() {
	for _, a := range w.Actors {
		if a.NPC != nil {
			a.NPC.Act, a.Path = nil, nil
		}
	}
	w.DayOffset++
	today := w.dayIndex()
	w.villageLifeDay()
	w.lifeDay()
	w.ceremoniesHeld()
	w.remainsDay()
	if w.Realm != nil {
		w.realmDayAt(today)
	}
	w.inventionsDay()
	w.techniquesDay()
	w.justiceDay()
	if today%DaysPerYear == 0 {
		w.yearGoesBy()
	}
	if w.Eco != nil && today%10 == 0 {
		w.ecoDay()
	}
}

// deliverPlayer: the birth itself, at the mother's home, at its hour.
func (w *World) deliverPlayer(mother *Actor) *Actor {
	n := mother.NPC
	home := n.Home
	if home == nil {
		return nil
	}
	var father *Actor
	if sp := w.actorByID(n.Spouse); sp != nil && sp.NPC != nil && !sp.NPC.Dead && !sp.Removed {
		father = sp
	}
	// the hour the child comes: any hour, as children do
	hour := hash01(fmt.Sprintf("birthhour:%d:%d", w.Seed, mother.ID)) * 24
	w.Clock = math.Floor(w.Clock/1440)*1440 + hour*60
	for _, a := range w.Actors {
		if a.NPC != nil {
			a.NPC.Act, a.Path = nil, nil
		}
	}
	w.yearsPassed() // everyone where they'd be: at home
	// the mother lying in, on her bed
	bed := n.Bed
	if bed != nil && bed.Map == home.Map {
		w.SitOn(mother, bed, max(0, n.BedSpot))
	} else {
		x, y := home.Center()
		w.Teleport(mother, home.Map, x, y)
	}
	mother.Sleeping = false
	n.Expecting = 0
	if n.Sick != nil && n.Sick.Kind == IllPregnancy {
		n.Sick = nil
	}
	// the midwife, and the family, by her
	attend := []*Actor{father}
	if mw := w.midwife(mother); mw != nil {
		attend = append(attend, mw)
	}
	for i, a := range attend {
		if a == nil {
			continue
		}
		a.Sleeping = false
		w.StandUp(a)
		w.Teleport(a, mother.Map, mother.X+float64(i*2-1)*22, mother.Y+18)
		a.FaceToward(mother.X, mother.Y)
	}
	baby := w.Birth(mother, father)
	if baby == nil {
		return nil
	}
	w.LyingIn = setDayFor(w.LyingIn, mother.ID, w.dayIndex()+lyingInDays)
	return w.bindNewborn(baby, mother)
}

// lyingInDays: how long a mother rests after the birth.
const lyingInDays = 3

func setDayFor(m map[int]int, id, day int) map[int]int {
	if m == nil {
		m = map[int]int{}
	}
	m[id] = day
	return m
}

// midwife: who comes for a birth: the herbalist, if she's well and about
// (and isn't the mother).
func (w *World) midwife(mother *Actor) *Actor {
	for _, a := range w.Actors {
		if a.NPC != nil && a != mother && a.NPC.Role == RoleHerbalist && w.livingFree(a) {
			return a
		}
	}
	return nil
}

// bindNewborn: you are this child: the same person the world just made,
// with the same body, parents, name and hidden gift (or none). The
// child's record becomes yours; there's never a second one.
func (w *World) bindNewborn(c, mother *Actor) *Actor {
	p := w.Player
	cn := c.NPC
	pd := NewPlayerData()
	pd.Race = raceOf(c)
	pd.Look = c.Sheet.Look
	pd.Look.Race = pd.Race
	pd.Look.Child = true
	pd.Age = 0
	pd.BornAt = w.absMinute()
	pd.Parents = cn.Parents
	pd.Start = StartBorn
	pd.Codex = map[string]bool{}
	pd.Fame = map[string]float64{}
	pd.Langs = map[string]float64{common: 0}
	pd.Vigor, pd.Resolve, pd.Arcana = 1, 1, 0
	pd.Needs = fullNeeds()
	pd.EarlyDone = true // no montage: you live it
	pd.ArrivedDay = w.dayIndex()
	// the gift the world gave this child, kept hidden: most have none
	if cn.Magic.Affinity >= 0 && cn.Magic.Potential >= 0.12 {
		pd.Aff = Affinity(cn.Magic.Affinity)
		pd.Gift = giftOf(cn.Magic)
	} else {
		pd.Gift = giftNone
	}
	pd.Potential = cn.Magic.Potential
	// some faint gifts lie too deep for lessons: only the Awakening reaches
	// them (threads_search.go)
	pd.DeepGift = pd.Gift == giftFaint && hash01(fmt.Sprintf("deep:%d:%d", w.Seed, c.ID)) < 0.3
	pd.Hotbar = [10]ItemID{}
	// the child's place in the world becomes yours
	for i, a := range w.Actors {
		if a == c {
			w.Actors = append(w.Actors[:i], w.Actors[i+1:]...)
			break
		}
	}
	delete(w.ByName, c.Name)
	if cn.Home != nil {
		for i, r := range cn.Home.Residents {
			if r == c {
				// the family's home is yours through them (homeOfChild)
				cn.Home.Residents = append(cn.Home.Residents[:i], cn.Home.Residents[i+1:]...)
				break
			}
		}
	}
	p.ID, p.Name = c.ID, c.Name
	p.P = pd
	p.Removed = false
	p.Coins = 0
	p.Inv = NewInv()
	p.Map, p.X, p.Y = mother.Map, mother.X, mother.Y
	p.Speed = 72
	p.Size = 3
	p.MaxHP, p.HP = 30, 30
	p.MaxSt, p.St = 20, 20
	p.MaxMP, p.MP = 0, 0
	p.Riding, p.Seat, p.Sleeping, p.KO = nil, nil, false, false
	p.Big = false
	w.refreshBabyLook(p)
	w.ByName[p.Name] = p
	// in her arms
	mother.CarryingActor = p
	p.CarriedBy = mother
	p.Cuddled = true
	w.ensureCare(p).Carrier = mother.ID
	w.careOf(p).Minder = mother.ID
	// a newborn already knows their mother's voice and heartbeat, and a
	// little of whoever talked to the bump
	d := w.devOf(p)
	d.Familiar[mother.ID] = 0.5
	if f := w.actorByID(cn.Parents[1]); f != nil {
		d.Familiar[f.ID] = 0.25
	}
	w.revealAround(p)
	w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s's life began: born to %s%s in %s.", p.Name, mother.Name, andName(w.actorByID(cn.Parents[1])), w.livingPlace(mother)), p.ID, mother.ID)
	return p
}

// beginBornLife: the game starts here, at the first moments.
func (g *Game) beginBornLife(w *World) {
	g.attach(w)
	g.State = StPlay
	g.UI.reset()
	g.fade = 1
	g.tutorial = 0
	w.birthMoment()
}

// birthMoment: the family about the new child, each as they are.
func (w *World) birthMoment() {
	p := w.Player
	mother := p.CarriedBy
	if mother == nil || mother.NPC == nil {
		return
	}
	mn := mother.NPC
	tr := mn.Tr
	line := "Oh... look at you. Look at you."
	switch {
	case tr.Temper > 0.7:
		line = "There. There you are. That's done, thank the stars."
	case tr.Cheer > 0.6:
		line = "Hello, little one! Oh, hello!"
	case tr.Brave < 0.35:
		line = "Is everything all right? Is she— is the baby all right?"
	}
	mother.Say(line, 5)
	if f := w.actorByID(p.P.Parents[1]); f != nil && f.NPC != nil && f.Map == mother.Map {
		ft := f.NPC.Tr
		fl := "Our own little one..."
		switch {
		case ft.Social > 0.65:
			fl = "Wait till everyone hears!"
		case ft.Cheer < 0.35:
			fl = "...Well. Welcome, then."
		}
		f.Say(fl, 5)
		f.NPC.Bright, f.NPC.BrightWhy = 0.9, "our baby was born"
	}
	if mw := w.birthMidwife; mw != nil && mw.Map == mother.Map {
		mw.Say("A good strong cry. Keep them warm, and rest now.", 5) // the woman of the place who came (birthreg.go)
	} else if mw := w.midwife(mother); mw != nil && mw.Map == mother.Map {
		mw.Say("A good strong cry. Keep them warm, and rest now.", 5)
	}
	mn.Bright, mn.BrightWhy = 0.9, "my baby was born"
	w.familyMeetsBaby(p, mother) // brothers, sisters, grandparents (BIRTH §22)
	w.Toast("You're born. It's bright, and loud, and warm.", 0xffe8d0)
	w.Toast("Someone is holding you.", 0xffe8d0)
}

// anotherLife: the world of a life that has ended, and the next child
// born in it (BIRTH §191).
func (g *Game) anotherLife(slot int) {
	if err := g.Load(slot); err != nil {
		g.UI.Say(nil, "", "Could not load: "+err.Error())
		return
	}
	g.beginNextBirth()
}

// beginNextBirth: the life that was is settled; the world goes on until
// the next child in the valley is born, and that child is you.
func (g *Game) beginNextBirth() {
	w := g.W
	if !w.estateSettled {
		w.settleEstate(w.Player, nil)
		w.rememberAncestor()
	}
	w.estateSettled = false
	p := w.Player
	if p.CarriedBy != nil {
		p.CarriedBy.CarryingActor = nil
		p.CarriedBy = nil
	}
	if p.CarryingActor != nil {
		p.CarryingActor.CarriedBy = nil
		p.CarryingActor = nil
	}
	delete(w.ByName, p.Name)
	for _, m := range w.Maps {
		for i := range m.Explored {
			m.Explored[i] = false // the next life has seen none of it (BIRTH §94, §193)
		}
	}
	p.P = NewPlayerData()
	p.P.Away = "not yet born"
	p.Removed = true
	p.ID = w.NewID() // the life that ended keeps its own name and number
	g.UI.reset()
	g.State = StCreate
	g.UI.open(&BirthLoading{w: w, stage: 3})
}

// canBear: whether someone could carry a child (the world's women, and
// some of those who'd rather not be called either).
func (w *World) canBear(a *Actor) bool {
	if a == nil || a.NPC == nil {
		return false
	}
	switch a.NPC.Pron {
	case "she":
		return true
	case "he":
		return false
	}
	return hash01(fmt.Sprintf("bear%d", a.ID)) < 0.5
}

// familyMeetsBaby: the rest of the family at a birth, each their own way:
// a little brother or sister wide-eyed (or put out), an older one wanting
// to hold the baby, a grandparent there moved (and a first grandchild more
// so). Each remembers it.
func (w *World) familyMeetsBaby(p, mother *Actor) {
	day := w.dayIndex()
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || a == mother {
			continue
		}
		near := a.Map == mother.Map && dist(a.X, a.Y, mother.X, mother.Y) <= 10*TS
		var line string
		switch {
		case n.Parents[0] == mother.ID || n.Parents[1] == mother.ID:
			// a brother or sister
			age := w.AgeOf(a) / (adultAge(raceOf(a)) / 16)
			r := hash01(fmt.Sprintf("sib:%d:%d", a.ID, p.ID))
			switch {
			case !near:
				continue // (they'll meet the baby when they're home)
			case age < 2:
				continue // too small to take it in
			case age < 5 && r < 0.4:
				line = "Baby! ...Why is it so small?"
			case age < 5:
				line = "Is it staying? Does it have to?"
			case age < 12:
				line = "Can I hold them? I'll be careful. I'll be so careful."
			default:
				line = "Welcome to the family, little one. You'll find we're loud."
			}
			n.Remember(w, MemChild, p.ID, 0.6, fmt.Sprintf("met their new brother or sister %s, on %s", firstName(p.Name), w.DateString()))
			r2 := n.R(p.ID)
			r2.Family, r2.Kin, r2.Aff = true, "sibling", math.Max(r2.Aff, 50)
		case hasInt(n.Children, mother.ID) || mother.NPC != nil && hasInt(mother.NPC.Parents[:], a.ID):
			// a grandparent
			first := true
			for _, c := range w.Actors {
				if c != p && c.NPC != nil && (c.NPC.Parents[0] == mother.ID || c.NPC.Parents[1] == mother.ID) && c.NPC.Born < day {
					first = false
				}
			}
			line = "Another little one. Hello, my dear."
			if first {
				line = "My first grandchild. Oh, let me look at you."
			}
			what := "held their grandchild %s for the first time, on %s"
			if !near {
				what = "heard their grandchild %s was born, on %s" // (told, not there)
			}
			n.Remember(w, MemChild, p.ID, 0.8, fmt.Sprintf(what, firstName(p.Name), w.DateString()))
			r2 := n.R(p.ID)
			r2.Family, r2.Kin, r2.Aff = true, "grandchild", math.Max(r2.Aff, 70)
			n.Bright, n.BrightWhy = 0.8, "a grandchild was born"
		case w.auntOrUncle(a, p, mother) != "":
			// an aunt or uncle: moved if there, told if not
			kin := w.auntOrUncle(a, p, mother)
			line = pickAmb(w, "A new little one in the family! Look at that face.", "Hello, small one. I'm your "+kin+".", "Oh, they've got the family's nose.")
			what := "held their new niece or nephew %s for the first time, on %s"
			if !near {
				what = "heard their brother's or sister's child %s was born, on %s"
			}
			n.Remember(w, MemChild, p.ID, 0.5, fmt.Sprintf(what, firstName(p.Name), w.DateString()))
			r2 := n.R(p.ID)
			r2.Family, r2.Kin, r2.Aff = true, "nephew or niece", math.Max(r2.Aff, 40)
		case w.cousinOf(a, p, mother):
			// a cousin: only the ones there, and big enough to take it in
			age := w.AgeOf(a) / (adultAge(raceOf(a)) / 16)
			if !near || age < 4 {
				continue
			}
			line = pickAmb(w, "A cousin! Can they play yet?", "They're so small. Were we that small?", "When they're bigger they can play with us.")
			n.Remember(w, MemChild, p.ID, 0.4, fmt.Sprintf("met their new cousin %s, on %s", firstName(p.Name), w.DateString()))
			r2 := n.R(p.ID)
			r2.Family, r2.Kin = true, "cousin"
		default:
			continue
		}
		if near {
			a.FaceToward(mother.X, mother.Y)
			a.Say(line, 5)
		}
	}
}

// babyParents: a newborn's mother and father.
func babyParents(p *Actor) [2]int {
	if p.P != nil {
		return p.P.Parents
	}
	if p.NPC != nil {
		return p.NPC.Parents
	}
	return [2]int{}
}

// auntOrUncle: "aunt" or "uncle" if someone is a brother or sister of a
// baby's mother or father ("" if not).
func (w *World) auntOrUncle(a, baby, mother *Actor) string {
	ps := babyParents(baby)
	if ps[0] == 0 {
		ps[0] = mother.ID
	}
	for _, pid := range ps {
		par := w.actorByID(pid)
		if pid == 0 || par == nil || par.NPC == nil || a.ID == pid {
			continue
		}
		for _, gp := range par.NPC.Parents {
			if gp != 0 && (a.NPC.Parents[0] == gp || a.NPC.Parents[1] == gp) {
				if a.NPC.Pron == "she" {
					return "aunt"
				}
				return "uncle"
			}
		}
	}
	return ""
}

// cousinOf: whether someone is a child of a baby's aunt or uncle.
func (w *World) cousinOf(a, baby, mother *Actor) bool {
	for _, pid := range a.NPC.Parents {
		if au := w.actorByID(pid); pid != 0 && au != nil && au.NPC != nil && w.auntOrUncle(au, baby, mother) != "" {
			return true
		}
	}
	return false
}
