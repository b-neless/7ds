package game

import (
	"fmt"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// History that happened. Before play begins, the realm itself can be run
// for decades (how many is chosen at creation, as the machine allows):
// rulers age and die and are succeeded, wars are fought and end, towns
// grow, sicken, are sacked and abandoned or founded, guilds and companies
// rise and fall, colosseums are begun, markets swing and merchants go
// bankrupt. All of it lands in the chronicle as what it was, dated, and is
// already old news by the time you arrive.
//
// The realm's mapmakers record the realm every ten years as they know it;
// the Archive keeps their maps, so you can set one beside another and see
// what's changed. The chapel keeps the parish register of births,
// marriages and deaths, the Archive a census of the valley each year, the
// wars' musters and the companies' deeds. Books in the Archive slowly
// wear; some are lost. And you can look into the history of things that
// are yours: your family name, your home, the village, your style, your
// magic, the chapel's faith, something you inherited. Not every question
// has an answer.

// MapRecord: a mapmaker's realm, as they knew it in a given year.
type MapRecord struct {
	Year     int
	Author   string
	Kingdoms []string          // standing
	Towns    map[string]string // town -> kingdom
	Gone     []string          `json:",omitempty"` // places they knew had been abandoned
	Roads    []string          `json:",omitempty"` // roads with an inn on them
	Pos      map[string][2]int `json:",omitempty"`
}

// Census: the valley counted, once a year.
type Census struct {
	Year                         int
	People, Children, Households int
	Births, Deaths, Marriages    int
	Trades                       []string
}

// prehistoryDay: the absolute day being simulated before play (or 0).
func (w *World) histDate() (int, int, int, bool) {
	if !w.prehist {
		return 0, 0, 0, false
	}
	d := w.prehistDay
	y := floorDiv(d, DaysPerYear)
	inYear := d - y*DaysPerYear
	return StartYear + y, inYear / DaysPerSeason, inYear%DaysPerSeason + 1, true
}

func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

// Prehistory: run the realm for years before the game begins.
func (w *World) Prehistory(years int) {
	if !w.prehistBegin(years) {
		return
	}
	for !w.prehistStep(1 << 30) {
	}
}

// prehistBegin, prehistStep and prehistEnd: the same history, a slice at a
// time, so the screen can say how far it's got (birth.go).
func (w *World) prehistBegin(years int) bool {
	if w.Realm == nil || years <= 0 {
		return false
	}
	w.prehist = true
	w.prehistStart = -years * DaysPerYear
	w.prehistDay = w.prehistStart
	return true
}

// prehistStep: up to n more days of it; true when it's all done.
func (w *World) prehistStep(n int) bool {
	for ; n > 0 && w.prehistDay < 0; n-- {
		d := w.prehistDay
		w.realmDayAt(d)
		if (d-w.prehistStart)%(10*DaysPerYear) == 0 {
			w.recordMap(d)
		}
		w.prehistDay++
	}
	if w.prehistDay < 0 {
		return false
	}
	w.prehistEnd()
	return true
}

func (w *World) prehistEnd() {
	r := w.Realm
	w.prehist = false
	w.prehistDay = 0
	r.LastDay = 0
	// it's all old news now: the valley heard it long ago
	for _, n := range r.News {
		n.Delivered = true
		n.Day -= 0
	}
	for _, k := range r.Kingdoms {
		k.KnownRuler = k.Ruler
	}
	for _, wr := range r.Wars {
		wr.Known = true
	}
	for _, h := range w.History {
		if h.Remote && h.Year < StartYear {
			h.Known = true
			h.Ancient = false
		}
	}
	w.Ruler = ""
	if home := r.Home(); home != nil {
		if k := r.K(home.Kingdom); k != nil {
			w.Ruler = k.Ruler
		}
	}
}

// recordMap: a mapmaker draws the realm as it is known.
func (w *World) recordMap(day int) {
	r := w.Realm
	year := StartYear + floorDiv(day, DaysPerYear)
	authors := []string{"the Kingsbridge mapmakers", "a scholar of the Archive", "a royal surveyor", "a guild cartographer"}
	mr := &MapRecord{Year: year, Author: authors[int(hash01(fmt.Sprintf("auth:%d", year))*float64(len(authors)))%len(authors)], Towns: map[string]string{}, Pos: map[string][2]int{}}
	for _, k := range r.Kingdoms {
		if !k.Fallen {
			mr.Kingdoms = append(mr.Kingdoms, k.Name)
		}
	}
	for _, s := range r.Settlements {
		// a mapmaker in the valley only knows what's reached it
		known := s.Known || s.Kind == "city" || s.Kind == "town" || w.prehist
		if !known {
			continue
		}
		if s.Abandoned {
			mr.Gone = append(mr.Gone, s.Name)
			continue
		}
		mr.Towns[s.Name] = s.Kingdom
		mr.Pos[s.Name] = [2]int{s.X, s.Y}
	}
	for _, rt := range r.Routes {
		if hasStr(rt.Built, "a roadside inn") {
			mr.Roads = append(mr.Roads, rt.A+" to "+rt.B)
		}
	}
	w.Maps2 = append(w.Maps2, mr)
}

// mapsDay: every ten years in play, a new map of the realm.
func (w *World) mapsDay() {
	if w.Realm == nil || w.dayIndex()%(10*DaysPerYear) != 0 || w.dayIndex() == 0 {
		return
	}
	w.recordMap(w.dayIndex())
}

// compareMaps: what changed between two maps.
func compareMaps(a, b *MapRecord) []string {
	var out []string
	for _, k := range a.Kingdoms {
		if !hasStr(b.Kingdoms, k) {
			out = append(out, fmt.Sprintf("%s is gone from the later map.", k))
		}
	}
	for _, k := range b.Kingdoms {
		if !hasStr(a.Kingdoms, k) {
			out = append(out, fmt.Sprintf("%s appears on the later map.", k))
		}
	}
	var names []string
	for t := range b.Towns {
		names = append(names, t)
	}
	for t := range a.Towns {
		if _, ok := b.Towns[t]; !ok {
			names = append(names, t)
		}
	}
	sort.Strings(names)
	seen := map[string]bool{}
	for _, t := range names {
		if seen[t] {
			continue
		}
		seen[t] = true
		ka, ina := a.Towns[t]
		kb, inb := b.Towns[t]
		switch {
		case !ina && inb:
			out = append(out, fmt.Sprintf("%s is new: a place of %s.", t, kb))
		case ina && !inb && hasStr(b.Gone, t):
			out = append(out, fmt.Sprintf("%s is marked abandoned.", t))
		case ina && !inb:
			out = append(out, fmt.Sprintf("%s isn't on the later map at all.", t))
		case ka != kb:
			out = append(out, fmt.Sprintf("%s has passed from %s to %s.", t, ka, kb))
		}
	}
	for _, rd := range b.Roads {
		if !hasStr(a.Roads, rd) {
			out = append(out, fmt.Sprintf("The road from %s has an inn on it now.", rd))
		}
	}
	if len(out) == 0 {
		out = append(out, "The two maps agree in everything that matters.")
	}
	return out
}

// ---------------------------------------------------------------------------
// Records: the census, the parish register, musters and companies

// censusDay: once a year, the valley is counted.
func (w *World) censusDay() {
	if w.SeasonDay() != 1 || w.Season() != 0 {
		return
	}
	c := &Census{Year: w.Year()}
	homes := map[*Building]bool{}
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || n.Dead || n.Away != "" || n.Region != "" || a.Kind != KNPC {
			continue
		}
		c.People++
		if isChild(a) {
			c.Children++
		}
		if n.Home != nil {
			homes[n.Home] = true
		}
	}
	c.Households = len(homes)
	for _, h := range w.History {
		if h.Year != c.Year-1 || h.Remote {
			continue
		}
		switch h.Kind {
		case HBirth:
			c.Births++
		case HDeath:
			c.Deaths++
		case HMarriage:
			c.Marriages++
		}
	}
	for _, b := range w.Buildings {
		if b.isTrade() && b.Owner != nil {
			c.Trades = append(c.Trades, b.Name)
		}
	}
	w.Censuses = append(w.Censuses, c)
}

// registerLines: the chapel's register of births, marriages and deaths.
func (w *World) registerLines() []string {
	var out []string
	for i := len(w.History) - 1; i >= 0 && len(out) < 60; i-- {
		h := w.History[i]
		if h.Remote {
			continue
		}
		switch h.Kind {
		case HBirth, HDeath, HMarriage:
			out = append(out, h.DateString()+": "+h.Text)
		}
	}
	return out
}

// musterLines: the wars, as the Archive keeps them.
func (w *World) musterLines() []string {
	var out []string
	if w.Realm == nil {
		return out
	}
	for _, wr := range w.Realm.Wars {
		if !wr.Known {
			continue
		}
		s := fmt.Sprintf("%s: %s against %s, begun day %d", wr.Name, wr.A, wr.B, wr.Start)
		if wr.End != 0 {
			s += fmt.Sprintf(", ended day %d", wr.End)
		}
		s += fmt.Sprintf("; %d battles, %d dead.", wr.Battles, wr.Dead)
		out = append(out, s)
	}
	return out
}

// companyLines: the lives of the realm's adventuring companies.
func (w *World) companyLines() []string {
	var out []string
	if w.Realm == nil {
		return out
	}
	for _, p := range w.Realm.Parties {
		s := fmt.Sprintf("%s of %s (%s): fame %.0f.", p.Name, p.Home, strings.Join(p.Members, ", "), p.Fame)
		if p.Gone {
			s += " " + capFirst(p.Fate) + "."
		}
		out = append(out, s)
	}
	return out
}

// censusLines: the census rolls.
func (w *World) censusLines() []string {
	var out []string
	for i := len(w.Censuses) - 1; i >= 0; i-- {
		c := w.Censuses[i]
		out = append(out, fmt.Sprintf("%d AE: %d people (%d children) in %d households; %d born, %d died, %d married in the year before. Trades: %s.", c.Year, c.People, c.Children, c.Households, c.Births, c.Deaths, c.Marriages, strings.Join(c.Trades, ", ")))
	}
	return out
}

// ---------------------------------------------------------------------------
// Wear and loss

// archiveDay: the Archive's books wear; with no keeper they wear faster,
// and some are lost.
func (w *World) archiveDay() {
	kept := w.archiveKept() // (archive_keep.go)
	rate := 0.0005
	if !kept {
		rate = 0.004
	}
	var keep []*Journal
	for _, j := range w.Journals {
		if j.Holder != -1 {
			keep = append(keep, j)
			continue
		}
		j.Wear += rate
		if j.Wear >= 1 {
			w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s's journal in the Archive has crumbled past reading.", j.Author))
			continue
		}
		keep = append(keep, j)
	}
	w.Journals = keep
}

// ---------------------------------------------------------------------------
// Looking into things

var investigateTopics = []string{"your family name", "your home", "Thistledown", "your fighting style", "your magic", "the Chapel's faith", "the tales of the faithful", "something you inherited"}

// Investigate: what the records say, if they say anything.
func (w *World) Investigate(topic string) string {
	p := w.Player
	find := func(pred func(h *HistEntry) bool, max int) []string {
		var out []string
		for _, h := range w.History {
			if pred(h) {
				out = append(out, h.DateString()+": "+h.Text)
				if len(out) >= max {
					break
				}
			}
		}
		return out
	}
	var lines []string
	switch topic {
	case "your family name":
		parts := strings.Fields(p.Name)
		if len(parts) < 2 {
			return "You've no family name for the records to find."
		}
		sur := parts[len(parts)-1]
		lines = find(func(h *HistEntry) bool { return strings.Contains(h.Text, sur) }, 6)
	case "your home":
		var home *Building
		for _, b := range w.Buildings {
			if b.Owner == p {
				home = b
			}
		}
		if home == nil {
			home = w.homeOfParents(p)
		}
		if home == nil {
			return "You've no home of your own for the records to know."
		}
		lines = find(func(h *HistEntry) bool { return strings.Contains(h.Text, home.Name) || h.Place == home.Name }, 6)
		if len(lines) == 0 {
			lines = []string{fmt.Sprintf("The Archive's plan of the village shows %s on the plot it stands on now, with no word of who built it.", home.Name)}
		}
	case "Thistledown":
		lines = find(func(h *HistEntry) bool {
			return strings.Contains(h.Text, "Thistledown") && (h.Kind == HFounding || h.Importance >= 2)
		}, 6)
	case "your fighting style":
		s := w.activeStyle(p)
		if s == nil {
			return "You practise no style for there to be a history of."
		}
		lines = append(lines, fmt.Sprintf("%s: founded by %s, %d years before your time, at %s. %s", s.Name, s.Founder, s.Founded, s.Origin, s.Lore))
		for _, t := range w.Techniques {
			if t.Style == s.Key {
				lines = append(lines, fmt.Sprintf("%s, a %s of the style, made by %s.", t.Name, techKindName(t.Kind), t.ByName))
			}
		}
	case "your magic":
		lines = find(func(h *HistEntry) bool {
			return strings.Contains(strings.ToLower(h.Text), strings.ToLower(AffNames[p.P.Aff])) || strings.Contains(h.Text, threadOf(p.P.Aff))
		}, 5)
	case "the Chapel's faith":
		lines = find(func(h *HistEntry) bool {
			return strings.Contains(h.Text, "Loom-Mother") || strings.Contains(h.Text, "Chapel") || strings.Contains(h.Text, "Dawn")
		}, 6)
	case "the tales of the faithful":
		lines = w.mythLines()
	case "something you inherited":
		for _, j := range w.heldJournals(p) {
			if j.AuthorID != p.ID {
				lines = append(lines, fmt.Sprintf("A journal in %s's hand, begun on %s.", j.Author, dayString(j.Entries)))
			}
		}
		if p.Inv.Count(IKeepsake) > 0 {
			lines = append(lines, "The keepsake has no maker's mark; the Archive can't tell you whose it was before.")
		}
		if len(lines) == 0 {
			return "You carry nothing that came down to you."
		}
	}
	if len(lines) == 0 {
		return "You and Mira search the shelves for an afternoon. The Archive has nothing on it: whatever happened, nobody wrote it down, or the writing hasn't survived."
	}
	return strings.Join(lines, "\n")
}

func threadOf(a Affinity) string {
	return map[Affinity]string{AffEmber: "flame", AffFrost: "frost", AffGale: "wind", AffStone: "stone", AffSpark: "lightning", AffRadiance: "radiance"}[a]
}

func dayString(es []JournalEntry) string {
	if len(es) == 0 {
		return "a day unknown"
	}
	d := es[0].Day
	return fmt.Sprintf("%d %s %d AE", d%DaysPerSeason+1, MonthNames[(d/DaysPerSeason)%4], StartYear+d/DaysPerYear)
}

// RecordsMenu: what the Archive and the chapel keep.
type RecordsMenu struct {
	l     list
	page  int
	lines []string
	top   int
	a, b  int // the two maps compared
	topic int
}

func (m *RecordsMenu) Name() string { return "records" }

func (m *RecordsMenu) Update(g *Game) bool {
	w := g.W
	in := g.In
	if m.page > 0 {
		if in.Pressed(e.ACancel) {
			in.Consume(e.ACancel)
			m.page, m.top = 0, 0
			return false
		}
		if in.Pressed(e.ADown) && m.top < len(m.lines)-1 {
			m.top++
		}
		if in.Pressed(e.AUp) && m.top > 0 {
			m.top--
		}
		if m.page == 5 && len(w.Maps2) > 1 {
			if in.Pressed(e.ALeft) {
				m.a = (m.a + len(w.Maps2) - 1) % len(w.Maps2)
			}
			if in.Pressed(e.ARight) {
				m.b = (m.b + 1) % len(w.Maps2)
			}
			m.lines = append([]string{fmt.Sprintf("%d AE (%s) against %d AE (%s). Left/Right change them.", w.Maps2[m.a].Year, w.Maps2[m.a].Author, w.Maps2[m.b].Year, w.Maps2[m.b].Author)}, compareMaps(w.Maps2[m.a], w.Maps2[m.b])...)
		}
		return false
	}
	m.l.items = []string{"The parish register", "The census rolls", "The wars' musters", "The companies' deeds", "Old maps of the realm", "Look into the history of something", "Expedition reports", "Close"}
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 160, 100, 300, 14, 8
	c := m.l.update(g)
	switch c {
	case 0:
		m.page, m.lines = 1, w.registerLines()
	case 1:
		m.page, m.lines = 2, w.censusLines()
	case 2:
		m.page, m.lines = 3, w.musterLines()
	case 3:
		m.page, m.lines = 4, w.companyLines()
	case 4:
		m.page = 5
		if len(w.Maps2) < 2 {
			m.lines = []string{"The Archive has only one map of the realm so far, or none."}
		} else {
			m.a, m.b = 0, len(w.Maps2)-1
			m.lines = append([]string{fmt.Sprintf("%d AE against %d AE.", w.Maps2[m.a].Year, w.Maps2[m.b].Year)}, compareMaps(w.Maps2[m.a], w.Maps2[m.b])...)
		}
	case 5:
		m.page = 6
		m.lines = nil
		for _, t := range investigateTopics {
			m.lines = append(m.lines, "== "+capFirst(t)+" ==")
			m.lines = append(m.lines, strings.Split(w.Investigate(t), "\n")...)
		}
		g.PassTime(w.Clock+120, "Among the shelves...", nil)
	case 6:
		m.page, m.lines = 7, w.expeditionLines()
	case 7, -2:
		return true
	}
	if m.page > 0 && len(m.lines) == 0 {
		m.lines = []string{"Nothing has been written here yet."}
	}
	return false
}

func (m *RecordsMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 110, 40, 420, 280)
	header(fb, 126, 48, "The Archive's records")
	if m.page == 0 {
		m.l.draw(fb, uiInk)
		return
	}
	y := 72
	for i := m.top; i < len(m.lines) && y < 300; i++ {
		for _, ll := range e.Wrap(m.lines[i], 390) {
			if y >= 300 {
				break
			}
			fb.Text(126, y, ll, uiInk, 1)
			y += 10
		}
		y += 2
	}
	fb.Text(126, 306, "Up/Down to read on, Esc to go back.", uiInk2, 1)
}

// realmYear: the year of a realm day (in play, or before it).
func (w *World) realmYear(day int) int {
	if w.prehist {
		return StartYear + floorDiv(day, DaysPerYear)
	}
	return w.Year()
}
