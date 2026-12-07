package game

import (
	"fmt"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Controls (FIXES §31-46, §90). Three things were wrong with the keys:
//
//   - The keys that manage the game itself were handled at the very end of
//     the player's turn, after a dozen early returns (knocked out, a baby,
//     holding someone, fishing, a fight, turned to stone), so in any of
//     those the journal, the map, the time and even the pause menu did
//     nothing. They're handled first now, at any age and in any state;
//     what's inside them is what the character knows or can do.
//   - T, which the game itself told you opened the time menu, was a second
//     key for sneaking; the time menu was on O. Time is T now, sneaking is
//     Ctrl, and old settings files are moved over once (bindVersion).
//   - A key that closed a panel went on into the game in the same frame:
//     Esc closing a conversation opened the pause menu behind it; Enter
//     closing a message opened the speech bar. A key that closes a panel
//     is spent on it (closedThisFrame).
//
// Every key pressed is logged with where it went and what came of it, for
// SIN's input view (/keys).

// bindVersion: the layout of the default keys. Bump it when a default
// moves, and say in migrateBindings how an old file is brought up to date.
const bindVersion = 2

// migrateBindings: an old settings file, with the keys the player never
// changed moved to where they are now.
func (s *Settings) migrateBindings() {
	if s.BindVer >= bindVersion {
		return
	}
	if s.BindVer < 2 {
		// T: from sneaking to the time menu (if T was still on sneak and
		// the time menu still on O, as they came)
		if hasKey(s.Bind[e.ASneak], 'T') && sameKeys(s.Bind[e.ATime], []int{'O'}) {
			s.Bind[e.ASneak] = removeKey(s.Bind[e.ASneak], 'T')
			if len(s.Bind[e.ASneak]) == 0 {
				s.Bind[e.ASneak] = []int{VKCtrl}
			}
			s.Bind[e.ATime] = []int{'T'}
		}
	}
	s.BindVer = bindVersion
}

func hasKey(ks []int, k int) bool {
	for _, x := range ks {
		if x == k {
			return true
		}
	}
	return false
}

func removeKey(ks []int, k int) []int {
	var out []int
	for _, x := range ks {
		if x != k {
			out = append(out, x)
		}
	}
	return out
}

func sameKeys(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// menuActions: keys read only inside panels, which may share a key with
// something in play (Esc is both Pause and Cancel; E both Interact and
// Confirm) without getting in each other's way.
func menuAction(a e.Action) bool { return a == e.AConfirm || a == e.ACancel }

// bindConflicts: other actions in play already on this key.
func (s *Settings) bindConflicts(a e.Action, k int) []e.Action {
	var out []e.Action
	for b := e.Action(0); b < e.NumActions; b++ {
		if b == a || menuAction(a) || menuAction(b) {
			continue
		}
		if hasKey(s.Bind[b], k) {
			out = append(out, b)
		}
	}
	return out
}

// rebind: a key to an action, taken off anything else in play it was on.
// It says what moved; an action left with no key says so too.
func (s *Settings) rebind(a e.Action, k int) string {
	var notes []string
	for _, b := range s.bindConflicts(a, k) {
		s.Bind[b] = removeKey(s.Bind[b], k)
		if len(s.Bind[b]) == 0 {
			notes = append(notes, fmt.Sprintf("%s was on %s and now has no key", e.ActionNames[b], KeyName(k)))
		} else {
			notes = append(notes, fmt.Sprintf("%s was also on %s; it keeps %s", e.ActionNames[b], KeyName(k), KeyName(s.Bind[b][0])))
		}
	}
	s.Bind[a] = []int{k}
	if len(notes) == 0 {
		return fmt.Sprintf("%s: %s", e.ActionNames[a], KeyName(k))
	}
	return strings.Join(notes, ". ") + "."
}

// keyFor: the key an action is on now, for hints that name it.
func (g *Game) keyFor(a e.Action) string {
	if g == nil || g.Set == nil || len(g.Set.Bind[a]) == 0 {
		return "unbound"
	}
	return KeyName(g.Set.Bind[a][0])
}

// keyHint: "(T)" for an action, by the keys as they are now.
func (g *Game) keyHint(a e.Action) string { return "(" + g.keyFor(a) + ")" }

// escBusy: Esc means "stop that" here, before it means the pause menu.
func (g *Game) escBusy() bool {
	return g.fishT > 0 || g.fight != nil
}

// universalKeys: what manages the game rather than the character (FIXES
// §41, §42). Pause, the journal, the time, the map, your own sheet and
// things, the camera's zoom and the photo view open at any age and in any
// state. True if a panel opened.
func (g *Game) universalKeys() bool {
	in := g.In
	w := g.W
	if w == nil || w.Player == nil {
		return false
	}
	opened := func(act e.Action, p func() Panel) bool {
		if !in.Pressed(act) {
			return false
		}
		in.Consume(act)
		g.UI.open(p())
		return true
	}
	if in.Pressed(e.AMenu) && !g.escBusy() {
		in.Consume(e.AMenu)
		in.Consume(e.ACancel)
		g.UI.open(&PauseMenu{})
		return true
	}
	if opened(e.AJournal, func() Panel {
		if w.infantPlayer() {
			return &InfantJournal{}
		}
		return &JournalMenu{}
	}) {
		return true
	}
	if opened(e.ATime, func() Panel { return &TimeMenu{} }) ||
		opened(e.AMap, func() Panel { return &MapMenu{} }) ||
		opened(e.ACharacter, func() Panel { return &CharacterMenu{} }) ||
		opened(e.AInventory, func() Panel { return &InventoryMenu{} }) {
		return true
	}
	if in.Pressed(e.APhoto) {
		in.Consume(e.APhoto)
		g.togglePhoto()
	}
	if in.Pressed(e.AZoom) || (in.Wheel != 0 && in.Held(e.ARun)) {
		in.Consume(e.AZoom)
		if g.Cam.TZoom < 1.5 && in.Wheel >= 0 {
			g.Cam.TZoom = 2
		} else {
			g.Cam.TZoom = 1
		}
		if in.Wheel < 0 {
			g.Cam.TZoom = 1
		}
	}
	return false
}

// closeKey: the key that opened a panel closes it again (the time menu on
// T, the map on M...). Panels with text being typed into don't take part.
type closeKeyed interface{ closeKey() e.Action }

func (m *TimeMenu) closeKey() e.Action      { return e.ATime }
func (m *MapMenu) closeKey() e.Action       { return e.AMap }
func (m *CharacterMenu) closeKey() e.Action { return e.ACharacter }
func (m *InfantJournal) closeKey() e.Action { return e.AJournal }

// ---------------------------------------------------------------------------
// The input log (FIXES §90)

// KeyEvent: one key pressed, where it went, and what came of it.
type KeyEvent struct {
	Tick   int
	Key    string
	Action e.Action
	Where  string // play, baby, knocked out, a panel's name...
	Result string
}

// inputContext: where a key goes just now.
func (g *Game) inputContext() string {
	if g.State != StPlay {
		return map[int]string{StTitle: "title", StCreate: "new world"}[g.State]
	}
	if t := g.UI.top(); t != nil {
		return "panel " + t.Name()
	}
	if g.skipTo > 0 {
		return "time passing"
	}
	w := g.W
	if w == nil || w.Player == nil {
		return "play"
	}
	a := w.Player
	switch {
	case a.KO:
		return "knocked out"
	case w.infantPlayer() && a.CarriedBy != nil:
		return "baby, carried by " + a.CarriedBy.Name
	case w.infantPlayer():
		return "baby"
	case g.fishT > 0:
		return "fishing"
	case g.fight != nil:
		return "a fight"
	case a.Riding != nil:
		return "riding"
	}
	return "play"
}

type keyWatch struct {
	pressed []e.Action
	where   string
	top     string
	toasts  int
	x, y    float64
	tick    int
}

// watchKeys: before a frame, what was pressed and where things stood.
func (g *Game) watchKeys() *keyWatch {
	in := g.In
	kw := &keyWatch{where: g.inputContext()}
	for a := e.Action(0); a < e.NumActions; a++ {
		if in.Pressed(a) {
			kw.pressed = append(kw.pressed, a)
		}
	}
	if len(kw.pressed) == 0 {
		return nil
	}
	if t := g.UI.top(); t != nil {
		kw.top = t.Name()
	}
	if g.W != nil {
		kw.toasts = g.W.toastN
		kw.tick = g.W.Tick
		if p := g.W.Player; p != nil {
			kw.x, kw.y = p.X, p.Y
		}
	}
	return kw
}

// logKeys: after a frame, what came of each key.
func (g *Game) logKeys(kw *keyWatch) {
	if kw == nil {
		return
	}
	in := g.In
	top := ""
	if t := g.UI.top(); t != nil {
		top = t.Name()
	}
	res := ""
	switch {
	case top != kw.top && top != "":
		res = "opened " + top
	case top != kw.top:
		res = "closed " + kw.top
	}
	if g.W != nil && g.W.toastN != kw.toasts && len(g.W.Messages) > 0 {
		if res != "" {
			res += "; "
		}
		res += "said: " + g.W.Messages[len(g.W.Messages)-1].Text
	}
	for _, a := range kw.pressed {
		r := res
		if r == "" {
			switch {
			case a <= e.ARun:
				if p := g.W.Player; p != nil && (p.X != kw.x || p.Y != kw.y) {
					r = "moved"
				} else {
					r = "held (no movement this frame)"
				}
			case a == e.AAttack && g.W.Player != nil && (g.W.Player.Cb.Charge > 0 || g.W.Player.Cb.AtkT > 0):
				r = "swinging (a heavy blow if held)"
			case a == e.ABlock && g.W.Player != nil && g.W.Player.Cb.Block:
				r = "blocking while held"
			case !in.Pressed(a):
				r = "handled"
			default:
				r = "nothing took it"
			}
		}
		keys := ""
		if g.Set != nil {
			for _, k := range g.Set.Bind[a] {
				if keys != "" {
					keys += "/"
				}
				keys += KeyName(k)
			}
		}
		g.keyLog = append(g.keyLog, KeyEvent{Tick: kw.tick, Key: keys, Action: a, Where: kw.where, Result: r})
	}
	if len(g.keyLog) > 80 {
		g.keyLog = g.keyLog[len(g.keyLog)-80:]
	}
}

// keyLogLines: SIN's /keys.
func (g *Game) keyLogLines() []string {
	out := []string{fmt.Sprintf("Input now goes to: %s. Last %d keys:", g.inputContext(), len(g.keyLog))}
	for i := len(g.keyLog) - 1; i >= 0 && len(out) < 40; i-- {
		k := g.keyLog[i]
		out = append(out, fmt.Sprintf("t%d  %s [%s] in %s: %s", k.Tick, e.ActionNames[k.Action], k.Key, k.Where, k.Result))
	}
	return out
}

// ---------------------------------------------------------------------------
// The infant's journal (FIXES §38-41)

// InfantJournal: a baby's journal. It opens from the first day, on the
// journal key like anyone's, and holds what the child has: their age and
// birthday (for the player), the faces and voices they know (by what they
// call them, not by names they haven't learned), the words they've heard,
// the things they've first seen, what their body can do now, the moments
// that stayed, and how they are. Nothing they couldn't know: no ancestry,
// no gift, nothing hidden.
type InfantJournal struct {
	tab int
	l   list
}

var infantTabs = []string{"You", "People", "Family", "Words", "Things", "Growing", "Moments", "Keys"}

func (m *InfantJournal) Name() string { return "infantjournal" }

func (m *InfantJournal) Update(g *Game) bool {
	in := g.In
	if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		return true
	}
	if in.Pressed(e.ARight) {
		m.tab = (m.tab + 1) % len(infantTabs)
		m.l.sel = 0
	}
	if in.Pressed(e.ALeft) {
		m.tab = (m.tab + len(infantTabs) - 1) % len(infantTabs)
		m.l.sel = 0
	}
	for i := range infantTabs {
		if mouseIn(g, 120+i*50, 82, 48, 12) && in.MouseClicked(0) {
			in.ConsumeMouse(0)
			m.tab = i
			m.l.sel = 0
		}
	}
	return false
}

// infantJournalRows: one tab's lines.
func (g *Game) infantJournalRows(tab int) []string {
	w := g.W
	p := w.Player
	d := w.devOf(p)
	var out []string
	switch infantTabs[tab] {
	case "You":
		out = append(out, "Age: "+w.ageWords(p))
		if p.P.BornAt != 0 {
			day := int(p.P.BornAt/1440) + w.DayOffset
			out = append(out, "Born: "+dateOfDay(day))
		}
		out = append(out, "Today: "+WeekDays[w.WeekDay()]+", "+w.DateString())
		out = append(out, "", w.infantCondition(p))
		if c := p.CarriedBy; c != nil {
			out = append(out, "You're in the arms of "+w.babyNameFor(p, c)+".")
		} else if w.ensureCare(p).Cradle {
			out = append(out, "You're lying in your cradle.")
		} else {
			out = append(out, "You've been put down.")
		}
	case "People":
		type known struct {
			a *Actor
			f float64
		}
		var ks []known
		for id, f := range d.Familiar {
			if f < 0.1 {
				continue
			}
			if a := w.actorByID(id); a != nil {
				ks = append(ks, known{a, f})
			}
		}
		sort.Slice(ks, func(i, j int) bool {
			if ks[i].f != ks[j].f {
				return ks[i].f > ks[j].f
			}
			return ks[i].a.ID < ks[j].a.ID
		})
		for _, k := range ks {
			who := w.babyNameFor(p, k.a)
			how := "you know their voice"
			if k.f > 0.6 {
				how = "they make you feel safe"
			} else if k.f < 0.25 {
				how = "you've seen them a few times"
			}
			out = append(out, capFirst(who)+": "+how)
		}
		if len(out) == 0 {
			out = append(out, "No face you know yet. They'll come.")
		}
	case "Words":
		if len(d.Words) == 0 {
			out = append(out, "Voices, and sounds, but no words yet.")
		} else {
			out = append(out, fmt.Sprintf("Words you understand (%d):", len(d.Words)))
			out = append(out, wrapWords(d.Words, 52)...)
		}
		if len(d.Said) > 0 {
			out = append(out, "", "Words you've said:")
			out = append(out, wrapWords(d.Said, 52)...)
		}
	case "Things":
		type seen struct {
			k string
			d int
		}
		var ss []seen
		for k, day := range d.Seen {
			ss = append(ss, seen{k, day})
		}
		sort.Slice(ss, func(i, j int) bool {
			if ss[i].d != ss[j].d {
				return ss[i].d < ss[j].d
			}
			return ss[i].k < ss[j].k
		})
		for _, s := range ss {
			out = append(out, fmt.Sprintf("%s (first seen %s)", seenWords(s.k), dateOfDay(max(0, s.d-1))))
		}
		if len(out) == 0 {
			out = append(out, "Everything is new. Nothing yet stands out from the rest.")
		}
	case "Growing":
		for _, c := range []Cap{CapSit, CapCrawl, CapStand, CapWalk, CapRun, CapJump, CapClimb, CapWords, CapSentences} {
			name := capNames[c]
			switch {
			case w.can(p, c):
				out = append(out, "You can "+name+".")
			case d.Practice[capPracticeKey(c)] > 0:
				out = append(out, "You're trying to "+name+".")
			default:
				out = append(out, "Not yet: "+name+".")
			}
		}
	case "Moments":
		for _, mo := range d.Memories {
			t := mo.Text
			if mo.Faint {
				t = "A feeling of it: " + t
			}
			out = append(out, dateOfDay(mo.Day)+": "+t)
		}
		if len(out) == 0 {
			out = append(out, "Nothing that will stay with you, yet.")
		}
	case "Keys":
		out = append(out,
			fmt.Sprintf("%s Cry: someone who hears you will come and see what's the matter.", g.keyFor(e.AHot1)),
			fmt.Sprintf("%s Look: at whoever or whatever is in front of you.", g.keyFor(e.AHot2)),
			fmt.Sprintf("%s Reach: for a face, a toy, whatever's near.", g.keyFor(e.AHot3)),
			fmt.Sprintf("%s Babble: make sounds; people answer, and that's how words come.", g.keyFor(e.AHot4)),
			fmt.Sprintf("%s Rest: close your eyes when you're tired.", g.keyFor(e.AHot5)),
			"Movement keys: look about from where you are; crawl, when you can and you're put down.",
			"",
			fmt.Sprintf("Journal %s, map %s, time %s, pause %s: these are yours at any age.", g.keyFor(e.AJournal), g.keyFor(e.AMap), g.keyFor(e.ATime), g.keyFor(e.AMenu)),
			"Time goes as it does for anyone; the time menu can pass it faster.")
	}
	return out
}

func wrapWords(ws []string, n int) []string {
	var out []string
	line := ""
	for _, x := range ws {
		if line != "" && len(line)+len(x)+2 > n {
			out = append(out, line)
			line = ""
		}
		if line != "" {
			line += ", "
		}
		line += x
	}
	if line != "" {
		out = append(out, line)
	}
	return out
}

// seenWords: a first sight's key, as words ("animal:horse" -> "a horse").
func seenWords(k string) string {
	if i := strings.Index(k, ":"); i >= 0 {
		k = k[i+1:]
	}
	k = strings.ReplaceAll(k, "_", " ")
	return capFirst(k)
}

// capPracticeKey: what a capability's tries are kept under.
func capPracticeKey(c Cap) string {
	switch c {
	case CapSit:
		return "sit"
	case CapCrawl:
		return "crawl"
	case CapStand:
		return "stand"
	case CapWalk:
		return "walk"
	case CapWords, CapSentences:
		return "words"
	}
	return capNames[c]
}

// infantCondition: how a little one is, as they feel it.
func (w *World) infantCondition(p *Actor) string {
	c := w.ensureCare(p)
	var parts []string
	switch {
	case p.Sleeping:
		parts = append(parts, "asleep")
	case c.Energy < 25:
		parts = append(parts, "very tired")
	case c.Energy < 50:
		parts = append(parts, "drowsy")
	}
	switch {
	case c.Hunger < 25:
		parts = append(parts, "very hungry")
	case c.Hunger < 55:
		parts = append(parts, "hungry")
	}
	if c.Clean < 45 {
		parts = append(parts, "uncomfortable and wet")
	}
	if c.Comfort < 40 {
		parts = append(parts, "wanting to be held")
	}
	if c.Crying {
		parts = append(parts, "crying")
	}
	if len(parts) == 0 {
		return "You're fed, warm and content."
	}
	return "You're " + joinAnd(parts) + "."
}

// ageWords: someone's age, as people would say it.
func (w *World) ageWords(a *Actor) string {
	y := w.ageYears(a)
	days := int(y * DaysPerYear)
	switch {
	case days < 1:
		return "born today"
	case days == 1:
		return "one day old"
	case y < 1:
		return fmt.Sprintf("%d days old", days)
	case y < 2:
		return fmt.Sprintf("one year and %d days", days-DaysPerYear)
	}
	return fmt.Sprintf("%d years old", int(y))
}

func (m *InfantJournal) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x80000000)
	panel(fb, 104, 50, 432, 270)
	header(fb, 120, 58, "Journal")
	for i, t := range infantTabs {
		col := uiInk2
		if i == m.tab {
			col = uiSel
			fb.FillRect(120+i*50, 94, 46, 1, uiSel)
		}
		fb.Text(120+i*50, 82, t, col, 1)
	}
	if infantTabs[m.tab] == "Family" {
		g.drawFamilyTree(fb, 114, 102, 414, 196)
		fb.Text(120, 306, fmt.Sprintf("Left/Right: page · %s or Esc: close", g.keyFor(e.AJournal)), uiInk2, 1)
		return
	}
	y := 102
	for _, l := range g.infantJournalRows(m.tab) {
		for _, ll := range e.Wrap(l, 400) {
			if y > 300 {
				break
			}
			fb.Text(120, y, ll, uiInk, 1)
			y += 11
		}
	}
	fb.Text(120, 306, fmt.Sprintf("Left/Right: page · %s or Esc: close", g.keyFor(e.AJournal)), uiInk2, 1)
}

// spendKeys: every key pressed this frame is used up (a panel took it).
func (g *Game) spendKeys() {
	in := g.In
	for a := e.Action(0); a < e.NumActions; a++ {
		in.Consume(a)
	}
	in.Text = in.Text[:0]
	in.Backspace = 0
}

// curSet: the settings in use, so a hint written anywhere can name the key
// as it's bound now (set each frame by Game.Update).
var curSet *Settings

// keyTokens: "{Grip}" in a hint becomes the key Grip is on.
var keyTokens = map[string]e.Action{
	"Interact": e.AInteract, "Grip": e.AGrip, "Use": e.AUse, "Inventory": e.AInventory,
	"Journal": e.AJournal, "Map": e.AMap, "Time": e.ATime, "Whistle": e.AWhistle,
	"Move1": e.ACast3, "Move2": e.ACast, "Move3": e.ACast2, "Build": e.ABuild,
	"Reach": e.AHot3, "Babble": e.AHot4, "Cry": e.AHot1, "Rest": e.AHot5, "Gesture": e.AGesture, "Character": e.ACharacter, "Menu": e.AMenu,
	"Attack": e.AAttack, "Dodge": e.ADodge, "Run": e.ARun, "Jump": e.AJump, "Sneak": e.ASneak,
}

// keyOf: the key an action is on, by the settings in use.
func keyOf(a e.Action) string {
	s := curSet
	if s == nil || len(s.Bind[a]) == 0 {
		d := DefaultBindings()
		if s != nil {
			return "unbound"
		}
		return KeyName(d[a][0])
	}
	return KeyName(s.Bind[a][0])
}

// keyText: a hint with its {Action} tokens turned into keys.
func keyText(s string) string {
	if !strings.Contains(s, "{") {
		return s
	}
	for name, a := range keyTokens {
		tok := "{" + name + "}"
		if strings.Contains(s, tok) {
			s = strings.ReplaceAll(s, tok, keyOf(a))
		}
	}
	return s
}

// contextHint: the keys that mean something here and now (FIXES §45): the
// grown-up's set, less what a growing body can't do yet.
func (g *Game) contextHint() string {
	w := g.W
	p := w.Player
	var parts []string
	add := func(a e.Action, what string) { parts = append(parts, keyOf(a)+" "+what) }
	if p.Riding != nil {
		add(e.AInteract, "dismount")
	} else {
		add(e.AInteract, "talk/use")
	}
	add(e.AInventory, "pack")
	if w.can(p, CapTools) && p.Riding == nil {
		add(e.ABuild, "build")
	}
	if w.can(p, CapJump) {
		add(e.AJump, "jump")
	}
	add(e.AGesture, "gesture")
	add(e.AJournal, "journal")
	add(e.AMap, "map")
	add(e.ATime, "time")
	return strings.Join(parts, " · ")
}
