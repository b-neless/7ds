package game

import (
	"fmt"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Journals you can hold. A blank journal (bound at the bench from a hide,
// or bought from Oswin) is a real book: write in it (N on the Notes page
// of your journal), and what you write stays in that book. Give it away,
// put it down, lose it, and the words go with it; when you die it passes
// with your things to your heir, or, if you begin a new life, it goes to
// the Archive, where anyone may read it, years later. Some villagers keep
// diaries of their own, a line on the days that matter; when they die
// their diary is among their things. Arranged meetings show on your
// calendar, with a reminder an hour before.

// Journal: one physical book and what's written in it.
type Journal struct {
	ID       int
	Author   string
	AuthorID int
	Entries  []JournalEntry `json:",omitempty"`
	Holder   int
	Wear     float64 `json:",omitempty"` // how worn the pages are (1: past reading)            // who has it (0 nobody, -1 the Archive)
}

type JournalEntry struct {
	Day  int
	Text string
}

func init() {
	Items[IJournal] = &ItemDef{Name: "Journal", Cat: CatMisc, Price: 12, Desc: "A bound book of blank pages. Write in it from the Notes page of your journal (N). What's written stays in the book, wherever it goes."}
	finishItems(IJournal)
	Recipes = append(Recipes, Recipe{IJournal, 1, StBench, map[ItemID]int{IDeerHide: 1}, 2})
}

func (w *World) journalByID(id int) *Journal {
	for _, j := range w.Journals {
		if j.ID == id {
			return j
		}
	}
	return nil
}

// heldJournals: the books in someone's pack, made real as they're needed.
func (w *World) heldJournals(a *Actor) []*Journal {
	pd := a.P
	if pd == nil {
		return nil
	}
	// a blank book bought or made becomes a journal of its own
	for len(pd.Journals) < a.Inv.Count(IJournal) {
		j := &Journal{ID: w.NewID(), Author: a.Name, AuthorID: a.ID, Holder: a.ID}
		w.Journals = append(w.Journals, j)
		pd.Journals = append(pd.Journals, j.ID)
	}
	// and any given or put down are no longer here
	for len(pd.Journals) > a.Inv.Count(IJournal) {
		pd.Journals = pd.Journals[:len(pd.Journals)-1]
	}
	var out []*Journal
	for _, id := range pd.Journals {
		if j := w.journalByID(id); j != nil {
			j.Holder = a.ID
			out = append(out, j)
		}
	}
	return out
}

// ownJournal: the book you write in: your own, if you have one.
func (w *World) ownJournal(a *Actor) *Journal {
	var blank *Journal
	for _, j := range w.heldJournals(a) {
		if j.AuthorID == a.ID {
			return j
		}
		if len(j.Entries) == 0 && blank == nil {
			blank = j
		}
	}
	if blank != nil {
		blank.Author, blank.AuthorID = a.Name, a.ID
	}
	return blank
}

// WriteEntry: a line in your journal, dated today.
func (w *World) WriteEntry(a *Actor, text string) string {
	if !w.can(a, CapRead) {
		return w.cantRead(a)
	}
	j := w.ownJournal(a)
	if j == nil {
		return "You've nothing to write in. A blank journal: Oswin sells them, or bind one at a workbench."
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	j.Entries = append(j.Entries, JournalEntry{Day: w.dayIndex(), Text: text})
	return "You write it down."
}

// journalPassedOn: the books leave with a journal's holder.
func (w *World) journalHandedTo(from *Actor, to int) {
	pd := from.P
	if pd == nil || len(pd.Journals) == 0 {
		return
	}
	id := pd.Journals[len(pd.Journals)-1]
	pd.Journals = pd.Journals[:len(pd.Journals)-1]
	if j := w.journalByID(id); j != nil {
		j.Holder = to
	}
}

// journalsToArchive: a life ended, its books go to the Archive.
func (w *World) journalsToArchive(a *Actor) {
	if a.P == nil {
		return
	}
	for _, id := range a.P.Journals {
		if j := w.journalByID(id); j != nil {
			j.Holder = -1
			if len(j.Entries) > 0 {
				w.ChronicleKind(HGeneral, 1, j.Author+"'s journal was given to the Archive.", a.ID)
			}
		}
	}
	a.P.Journals = nil
}

// archiveJournals: what anyone may read at the Archive.
func (w *World) archiveJournals() []*Journal {
	var out []*Journal
	for _, j := range w.Journals {
		if j.Holder == -1 && len(j.Entries) > 0 {
			out = append(out, j)
		}
	}
	return out
}

// ---- villagers' diaries

// keepsDiary: the lettered and the curious write things down.
func keepsDiary(a *Actor) bool {
	n := a.NPC
	return n != nil && !isChild(a) && (n.Role == RoleScholar || n.Role == RolePriest || n.Role == RoleElder || n.Tr.Curious > 0.7)
}

// diariesDay: a line about yesterday's memorable things.
func (w *World) diariesDay() {
	yesterday := w.Day() - 1
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || n.Dead || a.Removed || !keepsDiary(a) {
			continue
		}
		var lines []string
		for _, m := range n.Mem {
			if m.Day != yesterday || m.Sev < 0.4 {
				continue
			}
			who := ""
			if b := w.actorByID(m.Who); b != nil && m.Who != 0 {
				who = firstName(b.Name) + " "
			}
			lines = append(lines, strings.TrimSpace(who+m.Note)+".")
		}
		if len(lines) == 0 {
			continue
		}
		if n.Diary == 0 {
			j := &Journal{ID: w.NewID(), Author: a.Name, AuthorID: a.ID, Holder: a.ID}
			w.Journals = append(w.Journals, j)
			n.Diary = j.ID
		}
		if j := w.journalByID(n.Diary); j != nil && j.Holder == a.ID {
			if len(lines) > 3 {
				lines = lines[:3]
			}
			j.Entries = append(j.Entries, JournalEntry{Day: w.dayIndex() - 1, Text: strings.Join(lines, " ")})
		}
	}
}

// diaryToRemains: a diary among the dead's things.
func (w *World) diaryToRemains(t *Actor, o *Object) {
	if t.NPC == nil || t.NPC.Diary == 0 || o == nil {
		return
	}
	if j := w.journalByID(t.NPC.Diary); j != nil && j.Holder == t.ID {
		o.Items[IJournal]++
		j.Holder = 0
	}
}

// tookDiary: picking up a dead person's diary from their things.
func (w *World) tookDiary(a *Actor, o *Object) {
	d := w.deadOf(o)
	if a.P == nil || d == nil || d.NPC == nil || d.NPC.Diary == 0 {
		return
	}
	if j := w.journalByID(d.NPC.Diary); j != nil && j.Holder == 0 {
		w.heldJournals(a) // the books already in hand first
		a.P.Journals = append(a.P.Journals, j.ID)
		j.Holder = a.ID
	}
}

// ---- reading

// JournalReader: reading a book, page by page.
type JournalReader struct {
	read  bool
	books []*Journal
	sel   int
	top   int
}

func (m *JournalReader) Name() string { return "reader" }

func (m *JournalReader) Update(g *Game) bool {
	in := g.In
	if !m.read {
		m.read = true
		for _, b := range m.books {
			if msg := g.W.LearnFromWriting(g.W.Player, b); msg != "" {
				g.W.Toast(msg, 0xffe060)
			}
		}
	}
	if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		return true
	}
	if len(m.books) == 0 {
		return in.Pressed(e.AConfirm)
	}
	if in.Pressed(e.ARight) {
		m.sel, m.top = (m.sel+1)%len(m.books), 0
	}
	if in.Pressed(e.ALeft) {
		m.sel, m.top = (m.sel-1+len(m.books))%len(m.books), 0
	}
	if in.Pressed(e.ADown) {
		m.top++
	}
	if in.Pressed(e.AUp) && m.top > 0 {
		m.top--
	}
	return false
}

func (m *JournalReader) Draw(g *Game, fb *Img) {
	w := g.W
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	panel(fb, 80, 40, 480, 280)
	if len(m.books) == 0 {
		header(fb, 96, 48, "Nothing to read")
		return
	}
	j := m.books[m.sel%len(m.books)]
	header(fb, 96, 48, j.Author+"'s journal")
	fb.Text(380, 52, fmt.Sprintf("book %d of %d  (left/right)", m.sel+1, len(m.books)), uiInk2, 1)
	y := 76
	for i, en := range j.Entries {
		if i < m.top {
			continue
		}
		for k, l := range e.Wrap(w.dayString(en.Day)+": "+en.Text, 440) {
			if y > 300 {
				break
			}
			col := uiInk
			if k == 0 {
				col = uiInk
			}
			fb.Text(100, y, l, col, 1)
			y += 11
		}
		y += 4
	}
	if len(j.Entries) == 0 {
		fb.Text(100, y, "(blank pages)", uiInk2, 1)
	}
}

// dayString: a day index as a date.
func (w *World) dayString(d int) string {
	season := (d / DaysPerSeason) % 4
	return fmt.Sprintf("%d %s %d", d%DaysPerSeason+1, MonthNames[season], StartYear+d/DaysPerYear)
}

// NoteMenu: writing a line.
type NoteMenu struct{ text string }

func (m *NoteMenu) Name() string { return "note" }

func (m *NoteMenu) Update(g *Game) bool {
	in := g.In
	for _, r := range in.Text {
		if r >= 32 && r < 127 && len(m.text) < 120 {
			m.text += string(r)
		}
	}
	for i := 0; i < in.Backspace && len(m.text) > 0; i++ {
		m.text = m.text[:len(m.text)-1]
	}
	if in.Pressed(e.AConfirm) {
		in.Consume(e.AConfirm)
		if msg := g.W.WriteEntry(g.W.Player, m.text); msg != "" {
			g.W.Toast(msg, 0xe0d0b0)
		}
		return true
	}
	if in.Pressed(e.ACancel) {
		in.Consume(e.ACancel)
		return true
	}
	return false
}

func (m *NoteMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x60000000)
	panel(fb, 100, 130, 440, 84)
	header(fb, 116, 136, "Write in your journal")
	t := m.text
	if int(g.Time*2)%2 == 0 {
		t += "_"
	}
	fb.FillRect(116, 160, 408, 26, uiParch2)
	fb.RectLine(116, 160, 408, 26, uiInk2)
	for i, l := range e.Wrap(t, 400) {
		if i < 2 {
			fb.Text(120, 164+i*11, l, uiInk, 1)
		}
	}
	fb.Text(116, 194, "Enter to write it down; Esc to leave it.", uiInk2, 1)
}

// ---- the journal's new pages

// memoryRows: your own life, as you remember it.
func (w *World) memoryRows() []string {
	var out []string
	if bornInWorld(w.Player) {
		out = append(out, w.childhoodMemories(w.Player)...) // growing up (family_time.go)
	}
	for i := len(w.History) - 1; i >= 0 && len(out) < 60; i-- {
		h := w.History[i]
		for _, id := range h.Who {
			if id == w.Player.ID {
				t := h.Text
				if len(t) > 34 {
					t = t[:32] + ".."
				}
				out = append(out, h.DateString()+": "+t)
				break
			}
		}
	}
	if len(out) == 0 {
		out = append(out, "(your life's still ahead of you)")
	}
	return out
}

// placeRows: where you've been.
func (w *World) placeRows() []string {
	var out []string
	for k := range w.Player.P.Codex {
		if strings.HasPrefix(k, "place:") {
			out = append(out, strings.TrimPrefix(k, "place:"))
		}
	}
	sort.Strings(out)
	if len(out) == 0 {
		out = append(out, "(nowhere yet)")
	}
	return out
}

// skillRows: what you've learnt to do.
func (w *World) skillRows() []string {
	pd := w.Player.P
	var out []string
	for _, h := range pd.Honours {
		out = append(out, "Honour: "+h)
	}
	var ks []string
	for k := range pd.Skills {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		if pd.Skills[k] >= 1 {
			out = append(out, fmt.Sprintf("%s  %.0f", strings.Title(k), pd.Skills[k]))
		}
	}
	for k, v := range pd.Langs {
		if v > 0.05 {
			out = append(out, fmt.Sprintf("Speaks %s  %.0f%%", k, v*100))
		}
	}
	for k, v := range pd.Dances {
		if s := danceByKey(k); s != nil && v >= 0.25 {
			out = append(out, fmt.Sprintf("Dances the %s", s.Name))
		}
	}
	if pd.Rank > 0 {
		out = append(out, "Warden: "+RankNames[pd.Rank])
	}
	for _, l := range pd.MagicLog {
		out = append(out, "Magic, "+l) // your own story with magic (threads.go)
	}
	out = append(out, w.searchText()...)
	if len(out) == 0 {
		out = append(out, "(nothing much yet)")
	}
	return out
}

// moneyRows: your finances.
func (w *World) moneyRows() []string {
	p := w.Player
	pd := p.P
	out := []string{fmt.Sprintf("In your purse: %d gold", p.Coins)}
	if pd.Bank > 0 {
		out = append(out, fmt.Sprintf("With Oswin: %d gold", pd.Bank))
	}
	if pd.Loan > 0 {
		out = append(out, fmt.Sprintf("Owed to Oswin: %d gold", pd.Loan))
	}
	if pd.TaxDue > 0 {
		out = append(out, fmt.Sprintf("Hearth tax due: %d gold", pd.taxOwed()))
	}
	for _, b := range w.Buildings {
		if b.Owner == p {
			out = append(out, "Own: "+b.Display())
		}
	}
	if pd.RentDays > 0 {
		out = append(out, fmt.Sprintf("Room at the Kettle: %d nights paid", pd.RentDays))
	}
	for _, l := range w.Loans {
		if l.Done {
			continue
		}
		what := itemOr(l.Item, "ten coins")
		switch {
		case l.Lender == p.ID:
			if b := w.actorByID(l.Borrower); b != nil {
				out = append(out, fmt.Sprintf("Lent %s %s, due %s", firstName(b.Name), lower(what), w.dayString(l.Due)))
			}
		case l.Borrower == p.ID:
			if b := w.actorByID(l.Lender); b != nil {
				out = append(out, fmt.Sprintf("Borrowed %s from %s, due %s", lower(what), firstName(b.Name), w.dayString(l.Due)))
			}
		}
	}
	return out
}

// noteRows: what's written in the books you carry.
func (w *World) noteRows() []string {
	var out []string
	books := w.heldJournals(w.Player)
	if len(books) == 0 {
		return []string{"(no journal to write in: Oswin sells them, or bind one at a workbench)"}
	}
	for _, j := range books {
		out = append(out, fmt.Sprintf("%s's journal: %d entries", j.Author, len(j.Entries)))
	}
	out = append(out, "N: write · Enter: read")
	return out
}
