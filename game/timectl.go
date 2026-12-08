package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Time. The world runs at its own pace, and you can stop it (the pause
// menu), sleep through the night, or sit out an hour on a bench. The Time
// menu (O) adds the rest:
//
//   - Speed: double or four times, while you go about. The whole world runs
//     faster, not just the clock: people work, travel, talk and age.
//   - Waiting, standing where you are: an hour, or until noon, evening or
//     morning.
//   - Keeping at something for days: practising at the yard, studying at
//     the Archive, fishing the Wend, tending your garden, or (for a child)
//     going to lessons. You still eat (your own food, or a bought meal),
//     drink, wash, use the privy and sleep, and pay for it; the world goes
//     on around you.
//
// Anything worth your attention stops it: danger, an appointment within the
// hour, a visitor, falling ill or hurt, news in the family, running out of
// food and money, or the routine finishing. Which of these stop you is up
// to you (the Interruptions page). None of this is SIN: it's ordinary time
// passing, with every consequence.

// Routine: something kept at for days.
type Routine struct {
	Kind  string
	Until float64 // clock
	Lang  string
	Log   map[string]int
	busy  bool // in a block right now
}

var routineNames = map[string]string{
	"train": "Practise at the training yard", "study": "Study at the Archive", "fish": "Fish the Wend",
	"garden": "Tend your garden", "lessons": "Go to lessons",
	"work": "Work for hire at the village trades", "stall": "Keep your market stall",
}

// interruptKinds: what may stop time passing, and what you call it.
var interruptKinds = []struct{ Key, Name string }{
	{"danger", "Danger nearby"}, {"appointments", "Appointments and obligations"}, {"visitors", "Visitors"},
	{"unwell", "Falling ill or hurt"}, {"family", "News in the family"}, {"supplies", "Out of food and money"},
}

func (s *Settings) interrupts(k string) bool { return !s.NoInterrupt[k] }

// skipState: what a voluntary skip is watching for.
type skipState struct {
	chron int  // chronicle length when it began
	sick  bool // already unwell when it began
	hp    float64
}

// beginWatch: note how things stand as time starts passing.
func (g *Game) beginWatch() {
	w := g.W
	p := w.Player
	g.watch = &skipState{chron: len(w.History), sick: p.P.Sick != nil, hp: p.HP}
}

// family: the IDs of the player's close family.
func (w *World) familyIDs() map[int]bool {
	p := w.Player
	f := map[int]bool{}
	if p.P.Spouse != 0 {
		f[p.P.Spouse] = true
	}
	for _, c := range p.P.Children {
		f[c] = true
	}
	for _, c := range p.P.Parents {
		if c != 0 {
			f[c] = true
		}
	}
	return f
}

// interruptWhy: why time should stop passing now, or "".
func (g *Game) interruptWhy() string {
	w := g.W
	p := w.Player
	s := g.Set
	if s.interrupts("danger") {
		if why := w.waitDanger(p); why != "" {
			return "Danger! " + why
		}
	}
	if s.interrupts("unwell") && g.watch != nil {
		if p.P.Sick != nil && !g.watch.sick && (p.P.Sick.Kind < 4 || illDef(p.P.Sick.Kind).Bed) {
			return "You're feeling unwell." // (not for a toothache or a sneeze)
		}
		if p.HP < g.watch.hp-p.MaxHP*0.2 || p.P.Injury.Bleed > 0 {
			return "You're hurt."
		}
	}
	if s.interrupts("appointments") {
		if why := w.appointmentSoon(); why != "" {
			return why
		}
	}
	if s.interrupts("visitors") {
		if v := w.Visit; v != nil && v.Day == w.dayIndex() && w.Hour() >= v.Hour-0.25 && w.Hour() < v.Hour+1.5 {
			if a := w.actorByID(v.Who); a != nil && (w.playerAtHome() || a.Map == p.Map && dist(a.X, a.Y, p.X, p.Y) < 8*TS) {
				return firstName(a.Name) + " has come to see you."
			}
		}
	}
	if s.interrupts("family") && g.watch != nil && len(w.History) > g.watch.chron {
		fam := w.familyIDs()
		for _, h := range w.History[g.watch.chron:] {
			switch h.Kind {
			case HBirth, HDeath, HMarriage:
				for _, id := range h.Who {
					if fam[id] {
						g.watch.chron = len(w.History)
						return "News in the family: " + h.Text
					}
				}
			}
		}
		g.watch.chron = len(w.History)
	}
	return ""
}

// appointmentSoon: something you're expected at within the hour, or an
// obligation due.
func (w *World) appointmentSoon() string {
	p := w.Player
	day := w.dayIndex()
	h := w.Hour()
	for _, m := range w.Meetings {
		if m.State == meetPending && m.Day == day && m.Hour-h <= 1 && m.Hour-h > -0.25 {
			if a := w.actorByID(m.Who); a != nil {
				return fmt.Sprintf("You're to meet %s at %s soon.", firstName(a.Name), m.Place)
			}
		}
	}
	for _, t := range w.Tourneys {
		d := t.def()
		if t.Day == day && t.State <= 1 && (t.entered(p.ID) && !t.isOut(p.ID) || t.OrgID == p.ID) && d.Hour-h <= 1 && (t.State == 1 || d.Hour-h > -1) {
			return fmt.Sprintf("%s is about to begin, and you're in it.", capFirst(d.Name))
		}
	}
	if b := p.P.Booking; b != nil && b.Day == day {
		if s := w.service(b.Passage); s != nil && s.Hour-h <= 1 && s.Hour-h > 0 {
			return fmt.Sprintf("Your %s to %s leaves within the hour.", serviceKinds[s.Kind], s.To)
		}
	}
	if pd := p.P; pd.TaxDue > 0 && w.SeasonDay() == taxDueDay && h >= 8 && h < 9 {
		return "The hearth tax is due today."
	}
	return ""
}

// ---------------------------------------------------------------------------
// The menu

type TimeMenu struct {
	l    list
	page int // 0 main, 1 routine, 2 interruptions
	kind string
	acts []func(g *Game) bool
	msg  string
}

func (m *TimeMenu) Name() string { return "time" }

func (m *TimeMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	m.l.items = m.l.items[:0]
	m.acts = m.acts[:0]
	add := func(label string, f func(g *Game) bool) {
		m.l.items = append(m.l.items, label)
		m.acts = append(m.acts, f)
	}
	switch m.page {
	case 0:
		for _, sp := range []int{1, 2, 4} {
			sp := sp
			label := map[int]string{1: "Normal speed", 2: "Double speed", 4: "Four times speed"}[sp]
			if g.FastMult == sp || g.FastMult == 0 && sp == 1 {
				label += "  (now)"
			}
			add(label, func(g *Game) bool {
				if sp > 1 {
					if why := g.interruptWhy(); why != "" {
						m.msg = why
						return false
					}
					g.beginWatch()
				}
				g.FastMult = sp
				return true
			})
		}
		for _, o := range w.waitOptions() {
			o := o
			add(o.label, func(g *Game) bool {
				if why := w.waitDanger(p); why != "" {
					m.msg = why
					return false
				}
				g.PassTime(o.to, "You let the time go by...", nil)
				return true
			})
		}
		add("Keep at something for days...", func(g *Game) bool { m.page = 1; m.l.sel = 0; return false })
		add("What interrupts passing time...", func(g *Game) bool { m.page = 2; m.l.sel = 0; return false })
		add("Close", func(g *Game) bool { return true })
	case 1:
		for _, k := range []string{"train", "study", "fish", "garden", "lessons", "work", "stall"} {
			k := k
			if why := w.routineWhyNot(k); why != "" {
				continue
			}
			for _, days := range []int{1, 3, 7} {
				days := days
				add(fmt.Sprintf("%s: %d day%s", routineNames[k], days, map[bool]string{true: "s", false: ""}[days > 1]), func(g *Game) bool {
					m.msg = g.StartRoutine(k, days)
					return m.msg == ""
				})
			}
		}
		if len(m.l.items) == 0 {
			m.msg = "There's nothing you can keep at here and now."
		}
		add("Back", func(g *Game) bool { m.page = 0; m.l.sel = 0; return false })
	case 2:
		if g.Set.NoInterrupt == nil {
			g.Set.NoInterrupt = map[string]bool{}
		}
		for _, ik := range interruptKinds {
			ik := ik
			mark := "[x]"
			if !g.Set.interrupts(ik.Key) {
				mark = "[ ]"
			}
			add(mark+" "+ik.Name, func(g *Game) bool {
				g.Set.NoInterrupt[ik.Key] = !g.Set.NoInterrupt[ik.Key]
				g.Set.Save()
				return false
			})
		}
		add("Back", func(g *Game) bool { m.page = 0; m.l.sel = 0; return false })
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = ScreenW/2-130, 82+len(g.timeInfo())*10, 260, 14, 14
	c := m.l.update(g)
	if c == -2 {
		if m.page != 0 {
			m.page, m.l.sel = 0, 0
			return false
		}
		return true
	}
	if c >= 0 && c < len(m.acts) {
		return m.acts[c](g)
	}
	return false
}

func (m *TimeMenu) Draw(g *Game, fb *Img) {
	info := g.timeInfo()
	top := 70
	h := 50 + min(len(m.l.items), 14)*14 + (len(info)-1)*10
	panel(fb, ScreenW/2-140, top-24, 280, h+44)
	title := map[int]string{0: "Time", 1: "Keep at something", 2: "Stop passing time for..."}[m.page]
	header(fb, ScreenW/2-130, top-16, title)
	for i, l := range info {
		fb.Text(ScreenW/2-130, top+8+i*10, l, uiInk2, 1)
	}
	m.l.draw(fb, uiInk)
	for i, l := range e.Wrap(m.msg, 250) {
		fb.Text(ScreenW/2-130, 70+h+i*10, l, uiSel, 1)
	}
}

// PassTime: a voluntary skip that stops for anything worth your attention.
func (g *Game) PassTime(to float64, msg string, done func()) {
	g.beginWatch()
	g.skipInterruptible = true
	g.SkipTime(to, msg, done)
}

// checkSkipInterrupt: run from the skip loop; true if it stopped.
func (g *Game) checkSkipInterrupt() bool {
	if !g.skipInterruptible {
		return false
	}
	why := g.interruptWhy()
	if why == "" && g.routine != nil && g.routine.busy {
		why = g.routineTrouble()
	}
	if why == "" {
		return false
	}
	g.skipTo = 0
	g.skipInterruptible = false
	g.W.Player.Sleeping = false
	if g.routine != nil {
		g.endRoutine("Stopped: " + why)
	} else {
		g.W.Toast(why, 0xffd080)
	}
	g.fade = 1
	return true
}

// fastForward: extra world steps while sped up, dropping back for anything
// that needs you.
func (g *Game) fastForward(dt float64) {
	if g.FastMult <= 1 {
		return
	}
	if g.UI.top() != nil || g.W.Player.Cb.Spar != nil {
		return
	}
	if why := g.interruptWhy(); why != "" {
		g.FastMult = 1
		g.W.Toast("Back to normal speed: "+why, 0xffd080)
		return
	}
	for i := 1; i < g.FastMult; i++ {
		g.W.Step(dt)
	}
}

// babySleepSpeed: how much faster the world goes while you sleep as a baby.
const babySleepSpeed = 6

// babySleepsOn: while you're a baby and asleep, with nothing open and
// nothing that needs you, the world goes on at several times the pace: a
// baby's day is mostly sleep, and it passes as sleep does (BIRTH §36). Any
// waking (hunger, a noise, someone picking you up, a menu) brings it back
// to the ordinary pace at once.
func (g *Game) babySleepsOn(dt float64) {
	w := g.W
	p := w.Player
	if p == nil || !p.Sleeping || !w.infantPlayer() || g.UI.top() != nil || g.FastMult > 1 {
		return
	}
	if why := g.interruptWhy(); why != "" {
		return
	}
	for i := 1; i < babySleepSpeed && p.Sleeping; i++ {
		w.Step(dt)
	}
}

// ---------------------------------------------------------------------------
// Routines

// routineWhyNot: why you can't keep at this one now (or "").
func (w *World) routineWhyNot(k string) string {
	p := w.Player
	child := p.P.Age < 13
	if bornInWorld(p) {
		// what a young life can keep at depends on what it can do (BIRTH §130)
		switch {
		case !w.can(p, CapWalk):
			return "too young"
		case k == "lessons" && w.ageYears(p) < 5*growScale(p):
			return "not old enough for lessons yet"
		case k == "study" && !w.can(p, CapRead):
			return "you can't read yet"
		case (k == "fish" || k == "garden" || k == "stall") && !w.can(p, CapTools):
			return "too young"
		}
	}
	switch k {
	case "train":
		if child {
			return "too young for the yard"
		}
	case "study":
		if w.BuildingByKind(BLibrary) == nil {
			return "no Archive"
		}
	case "fish":
		if tackleOf(p).Item == INone {
			return "no rod"
		}
	case "garden":
		if len(w.myCrops()) == 0 {
			return "nothing planted"
		}
	case "lessons":
		if p.P.Age >= adultAge(p.P.Race) {
			return "lessons are for children"
		}
	case "work":
		if w.isMinor(p) {
			return "too young to be taken on"
		}
	case "stall":
		w.ensureCommonStall()
		if w.commonStallObj() == nil {
			return "no stall on the square"
		}
		if s := p.P.Stall; s == nil || s.count() == 0 {
			return "nothing set out on a stall"
		}
	}
	return ""
}

// myCrops: what you've planted.
func (w *World) myCrops() []*Object {
	var out []*Object
	p := w.Player
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == OCrop && o.Owner == p && !o.Hidden {
				out = append(out, o)
			}
		}
	}
	return out
}

// StartRoutine: keep at something for days.
func (g *Game) StartRoutine(k string, days int) string {
	w := g.W
	if why := w.routineWhyNot(k); why != "" {
		return why
	}
	if why := g.interruptWhy(); why != "" {
		return why
	}
	r := &Routine{Kind: k, Until: w.Clock + float64(days)*1440, Log: map[string]int{}}
	if k == "study" {
		r.Lang = w.studyTongue()
	}
	g.routine = r
	g.FastMult = 1
	g.beginWatch()
	return ""
}

// studyTongue: what the Archive can teach you best right now.
func (w *World) studyTongue() string { return w.studyTongueWith(nil) }

// studyTongueWith: what a teacher can teach you best: a tongue they know
// well that isn't the one you grew up in (for a child of the realm, Common
// among them: languages_realm.go), the one you know least. With no one
// teacher (the Archive's books, a school), any.
func (w *World) studyTongueWith(t *Actor) string {
	p := w.Player
	home := w.homeTongue(p)
	best, bv := "", 2.0
	for _, l := range append([]string{common}, w.foreignTongues()...) {
		if l == home || t != nil && w.profOf(t, l) < 0.5 {
			continue
		}
		if v := w.profOf(p, l); v < bv {
			best, bv = l, v
		}
	}
	return best
}

// routineTick: run from Update when a routine is on and nothing's skipping.
func (g *Game) routineTick() {
	r := g.routine
	if r == nil || g.skipTo > 0 {
		return
	}
	w := g.W
	p := w.Player
	if w.Clock >= r.Until {
		g.endRoutine("")
		return
	}
	r.busy = false
	n := &p.P.Needs
	h := w.Hour()
	// first the body
	switch {
	case h >= 22 || h < 6:
		g.routineSleep()
		return
	case n.Hunger < 45:
		if !g.routineEat() {
			g.endRoutine("Stopped: you've nothing to eat and no money for a meal.")
		}
		return
	case n.Thirst < 45:
		n.Thirst = 100
		r.Log["drank at the well"]++
		g.routineBlock(20, "")
		return
	case p.P.Relief > 60:
		p.P.Relief = 0
		r.Log["used the privy"]++
		g.routineBlock(10, "")
		return
	case n.Hygiene < 30:
		n.Hygiene = 100
		p.P.cleanClothes()
		r.Log["washed"]++
		g.routineBlock(20, "")
		return
	}
	// a trade: a shift wherever someone will take you on; between shifts,
	// the time goes by
	if r.Kind == "work" {
		if emp, j := w.employerNow(); emp != nil {
			pd := p.P
			if pd.Shifts == nil {
				pd.Shifts = map[int]int{}
			}
			pd.Shifts[emp.ID] = w.today1()
			r.busy = true
			g.skipInterruptible = true
			g.SkipTime(w.Clock+3*60, "You work through the shift...", func() {
				r.busy = false
				got := w.payShift(emp, j)
				r.Log["shifts worked"]++
				r.Log["gold earned"] += got
			})
			return
		}
		g.routineBlock(60, "")
		return
	}
	// a stall: market hours behind the counter, rented afresh each morning
	if r.Kind == "stall" {
		if h < 8 || h >= 17 {
			g.routineBlock(60, "")
			return
		}
		if !w.stallLet() {
			if msg := w.RentStall(p); !w.stallLet() {
				g.endRoutine("Stopped: " + msg)
				return
			}
			r.Log["days' stall rent paid"]++
		}
		coins := p.Coins
		w.StepBehind(p)
		until := math.Min(r.Until, math.Min(math.Floor(w.Clock/60)*60+180, math.Floor(w.Clock/1440)*1440+17*60))
		r.busy = true
		g.skipInterruptible = true
		start := w.Clock
		g.SkipTime(until, "Calling your wares, weighing, giving change...", func() {
			r.busy = false
			for i := 0; i < int((w.Clock-start)/60); i++ {
				if w.youMind() && w.CallWares(p) != "" {
					r.Log["times you cried your wares"]++
				}
			}
			if got := p.Coins - coins; got > 0 {
				r.Log["gold taken at the stall"] += got
			}
			if s := p.P.Stall; s == nil || s.count() == 0 {
				g.endRoutine("Sold out.")
			}
		})
		return
	}
	// then the work, a few hours at a time
	until := math.Min(r.Until, math.Floor(w.Clock/60)*60+180)
	if h < 12 && until > math.Floor(w.Clock/1440)*1440+12.5*60 {
		until = math.Floor(w.Clock/1440)*1440 + 12.5*60
	}
	g.routineBlock(until-w.Clock, r.Kind)
}

// routineBlock: a stretch of time, at the place the routine's done.
func (g *Game) routineBlock(mins float64, kind string) {
	w := g.W
	p := w.Player
	r := g.routine
	if mins < 1 {
		mins = 1
	}
	if kind != "" {
		w.goToRoutine(kind)
		r.busy = true
	}
	start := w.Clock
	g.skipInterruptible = true
	g.SkipTime(w.Clock+mins, routineMsg(kind), func() {
		r.busy = false
		w.routineGains(r, (w.Clock-start)/60)
		_ = p
	})
}

func routineMsg(k string) string {
	switch k {
	case "train":
		return "Sword up, step, strike, again..."
	case "study":
		return "Ink, candle and the Archive's quiet..."
	case "fish":
		return "The line in the water, the river going by..."
	case "garden":
		return "Weeding, watering, staking..."
	case "lessons":
		return "Sums, letters, and Mira's patience..."
	}
	return "Time goes by..."
}

// goToRoutine: to the place for it (the walk itself is taken as read).
func (w *World) goToRoutine(k string) {
	p := w.Player
	switch k {
	case "train":
		x, y := tileCenter(86, 50)
		w.Teleport(p, w.Over, x, y)
	case "study", "lessons":
		if b := w.BuildingByKind(BLibrary); b != nil {
			x, y := b.Center()
			w.Teleport(p, b.Map, x, y)
		}
	case "fish":
		if banks := w.paddleBanks(); len(banks) > 0 {
			x, y := tileCenter(banks[0].bx, banks[0].by)
			w.Teleport(p, w.Over, x, y)
		}
	case "garden":
		if cs := w.myCrops(); len(cs) > 0 {
			w.Teleport(p, cs[0].Map, cs[0].X, cs[0].Y+TS)
		}
	}
}

// routineGains: what hours at it bring, for real.
func (w *World) routineGains(r *Routine, hours float64) {
	p := w.Player
	if hours <= 0 {
		return
	}
	switch r.Kind {
	case "train":
		w.hobby("fighting", hours)
		if s := w.activeStyle(p); s != nil {
			w.practise(p, s.Key, 0.25*hours)
		}
		w.Grow(p, "vigor", 0.15*hours, 0)
		w.Grow(p, "resolve", 0.05*hours, 0)
		p.P.Needs.Energy = math.Max(10, p.P.Needs.Energy-4*hours)
		r.Log["hours at the yard"] += int(hours + 0.5)
	case "study", "lessons":
		w.hobby("books", hours)
		if r.Kind == "lessons" {
			p.P.SchoolDay = w.dayIndex() + 1
		}
		if r.Lang != "" {
			w.learnTongue(p, r.Lang, 0.012*hours)
		}
		w.Grow(p, "arcana", 0.08*hours, 0)
		r.Log["hours of study"] += int(hours + 0.5)
		if r.Kind == "lessons" {
			w.lessonFriends(p)
		}
	case "fish":
		for i := 0; i < int(hours); i++ {
			if tx, ty, ok := w.waterBeside(p); ok {
				if id, oz := w.npcCast(p, p.Map, tx, ty, 0.5); id != INone {
					p.Inv.Add(id, 1)
					r.Log[Items[id].Name]++
					_ = oz
				}
			}
		}
		p.P.Skills["fishing"] = p.P.Skill("fishing") + 0.2*hours
	case "garden":
		for _, c := range w.myCrops() {
			p.P.CanUsed = 0 // filled again at the well as often as it takes
			if w.WaterCrop(p, c) != "" && c.Stage >= 3 {
				r.Log["crops ready to harvest"]++
			}
		}
		p.P.Skills["farming"] = p.P.Skill("farming") + 0.15*hours
		r.Log["hours in the garden"] += int(hours + 0.5)
	}
}

// waterBeside: a water tile beside you.
func (w *World) waterBeside(a *Actor) (int, int, bool) {
	tx, ty := a.TileXY()
	for r := 1; r <= 3; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if t := a.Map.At(tx+dx, ty+dy); t == TWater || t == TDeep {
					return tx + dx, ty + dy, true
				}
			}
		}
	}
	return 0, 0, false
}

// lessonFriends: the other children at lessons get to know you.
func (w *World) lessonFriends(p *Actor) {
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Role != RoleChild || a.Removed || a.NPC.Dead {
			continue
		}
		r := a.NPC.R(p.ID)
		r.Fam = math.Min(100, r.Fam+2)
		r.Aff = math.Min(100, r.Aff+0.5)
	}
}

// routineEat: your own food first, then a bought meal at the Kettle.
func (g *Game) routineEat() bool {
	w := g.W
	p := w.Player
	r := g.routine
	best, bv := INone, 0.0
	for id, c := range p.Inv.Items {
		if it := Items[id]; c > 0 && it != nil && it.Cat == CatFood && (it.Food > bv || it.Food == bv && bv > 0 && id < best) && !strings.HasPrefix(it.Name, "Raw") {
			best, bv = id, it.Food
		}
	}
	if best != INone {
		g.UseItem(best)
		r.Log["meals from your pack"]++
		g.routineBlock(30, "")
		return true
	}
	k := w.BuildingByKind(BTavern)
	price := 6
	if it := Items[IStew]; it != nil {
		price = it.Price
	}
	if k == nil || p.Coins < price {
		return false
	}
	p.Coins -= price
	k.Till += price
	p.P.Needs.Hunger = math.Min(100, p.P.Needs.Hunger+60)
	r.Log["meals bought at the Kettle"]++
	g.routineBlock(40, "")
	return true
}

// routineSleep: home to bed (or the room you rent), until morning.
func (g *Game) routineSleep() {
	w := g.W
	p := w.Player
	r := g.routine
	if b := w.myBed(); b != nil {
		w.Teleport(p, b.Map, b.X, b.Y)
	}
	p.Sleeping = true
	day := math.Floor(w.Clock / 1440)
	wake := day*1440 + 6.5*60
	if wake <= w.Clock {
		wake += 1440
	}
	wake = math.Min(wake, r.Until)
	r.Log["nights' sleep"]++
	g.skipInterruptible = true
	g.SkipTime(wake, "You sleep...", func() {
		p.Sleeping = false
		p.P.Needs.Energy = 100
	})
}

// myBed: your bed: at home, in the room you rent, or your bedroll.
func (w *World) myBed() *Object {
	p := w.Player
	var rented *Object
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind != OBed && o.Kind != OBedroll {
				continue
			}
			if o.Owner == p || w.mayUseBed(p, o) {
				return o
			}
			if o.Name == "" && m == w.Maps["kettle_up"] && p.P.RentDays > 0 && rented == nil {
				rented = o
			}
		}
	}
	return rented
}

// routineTrouble: something wrong mid-routine that stops it.
func (g *Game) routineTrouble() string {
	r := g.routine
	w := g.W
	switch r.Kind {
	case "study", "lessons":
		if b := w.BuildingByKind(BLibrary); b != nil && !b.IsOpen(w.Hour()) && w.Hour() > 8 && w.Hour() < 18 && w.IsRestDay() {
			return "The Archive's shut today."
		}
	}
	return ""
}

// endRoutine: done (or stopped), and what came of it.
func (g *Game) endRoutine(why string) {
	r := g.routine
	if r == nil {
		return
	}
	g.routine = nil
	g.skipInterruptible = false
	w := g.W
	var parts []string
	for k, v := range r.Log {
		parts = append(parts, fmt.Sprintf("%d %s", v, k))
	}
	sort.Strings(parts)
	msg := "You've kept at it: " + strings.Join(parts, ", ") + "."
	if len(parts) == 0 {
		msg = "You've barely begun."
	}
	if why != "" {
		msg = why + " " + msg
	}
	g.routineReport = msg
	w.Message(routineNames[r.Kind], msg)
}

// timeInfo: what the time panel tells the player (FIXES §32, §33): the
// hour, the day of the week, the date, the season and the weather, your
// age, and how fast the world is going. It's the player's to see at any
// age; a newborn doesn't know the calendar, but the one playing does.
func (g *Game) timeInfo() []string {
	w := g.W
	speed := "normal"
	if g.FastMult > 1 {
		speed = fmt.Sprintf("%d times normal", g.FastMult)
	}
	out := []string{
		fmt.Sprintf("%s, %s", w.TimeString(), WeekDays[w.WeekDay()]),
		fmt.Sprintf("%d %s, year %d AE", w.SeasonDay(), MonthNames[w.Season()], w.Year()),
		fmt.Sprintf("%s · %s", SeasonNames[w.Season()], WeatherNames[w.Weather.Kind]),
	}
	if p := w.Player; p != nil && p.P != nil {
		if bornInWorld(p) {
			out = append(out, "You: "+w.ageWords(p))
		} else {
			out = append(out, fmt.Sprintf("You: %d years old", int(p.P.Age)))
		}
	}
	return append(out, "The world's pace: "+speed)
}
