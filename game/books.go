package game

import (
	"fmt"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Books. The Archive's shelves hold books compiled from the world's actual
// history: the weaving, the old realms, the Dominion, each relic, Hearthmoor,
// Thistledown's own register of births, marriages and deaths, a gazette of
// news that has reached the valley, legends, and a few practical primers.
// Disputed events are told one way by the court histories and another by
// the chapel's annals. Mira Venn writes a new chronicle every season, so
// the library grows as the world lives. Reading teaches you the history.

type Book struct {
	Title  string
	Author string
	Pages  []string
	Lore   []string // history texts this book teaches
	Skill  string   // a skill it improves on first reading
	Shelf  int
	Season int    `json:",omitempty"` // for written chronicles: when
	Lang   string `json:",omitempty"` // a grammar of this tongue (languages_more.go)
}

const bookPageW = 250

// paginate turns paragraphs into pages that fit the reading panel.
func paginate(paras []string) []string {
	var pages []string
	var cur []string
	lines := 0
	for _, p := range paras {
		wl := e.Wrap(p, bookPageW)
		if lines+len(wl) > 24 && lines > 0 {
			pages = append(pages, strings.Join(cur, "\n"))
			cur, lines = nil, 0
		}
		cur = append(cur, wl...)
		cur = append(cur, "")
		lines += len(wl) + 1
	}
	if len(cur) > 0 {
		pages = append(pages, strings.Join(cur, "\n"))
	}
	return pages
}

func histPara(h *HistEntry, priests bool) string {
	t := h.Text
	if h.Disputed {
		if priests {
			t = strings.TrimSuffix(t, " (The priests' annals give the victory to the other side.)")
			t += " So say the court histories; the annals of the Dawn record the opposite, and the Dawn does not lie."
		} else {
			t = strings.TrimSuffix(t, " (The priests' annals give the victory to the other side.)")
			t += " (Some dispute this.)"
		}
	}
	return h.DateString() + ". " + t
}

// compile gathers history entries into a book.
func (w *World) compile(title, author string, shelf int, intro string, match func(h *HistEntry) bool, priests bool) *Book {
	var hs []*HistEntry
	for _, h := range w.History {
		if match(h) {
			hs = append(hs, h)
		}
	}
	if len(hs) == 0 {
		return nil
	}
	b := &Book{Title: title, Author: author, Shelf: shelf}
	paras := []string{intro}
	for _, h := range hs {
		paras = append(paras, histPara(h, priests))
		b.Lore = append(b.Lore, h.Text)
	}
	b.Pages = paginate(paras)
	return b
}

func contains1(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}

// Books returns the library, built from history (and saved chronicles).
func (w *World) Books() []*Book {
	var out []*Book
	add := func(b *Book) {
		if b != nil {
			out = append(out, b)
		}
	}
	scribe := func(i int) string {
		names := []string{"Aurel of Kingsbridge", "Brother Cael of the Dawn", "Ysolde the Archivist", "an unknown hand", "Master Tobias Venn", "the Wardens' clerk"}
		return names[(int(w.Seed)+i)%len(names)]
	}
	add(w.compile("The Weaving of the World", "Brother Cael of the Dawn", 0,
		"Before there was anything, there was the Loom-Mother, and the seven threads.",
		func(h *HistEntry) bool { return h.Ancient && h.Year < -7000 }, true))
	// the old realms
	for _, h := range w.History {
		if h.Ancient && h.Kind == HFounding && strings.HasPrefix(h.Text, "The realm of ") {
			name := strings.TrimPrefix(h.Text, "The realm of ")
			name = name[:strings.Index(name, " ")]
			add(w.compile("The Rise and Fall of "+name, scribe(len(out)), 0,
				"An account of the realm of "+name+", from its founding to its ruin.",
				func(x *HistEntry) bool { return x.Ancient && strings.Contains(x.Text, name) }, false))
		}
	}
	add(w.compile("Annals of the Dominion", scribe(len(out)), 0,
		"The Dominion gave the valleys one law and one road, and then it burned.",
		func(h *HistEntry) bool { return h.Ancient && contains1(h.Text, "Dominion", "Burning") }, false))
	for i, r := range w.Relics {
		name := r.Name
		add(w.compile("On "+strings.Title(strings.TrimPrefix(name, "the ")), scribe(i+3), 1,
			fmt.Sprintf("Of the seven relics spun from the threads, this book concerns %s, spun from the thread of %s.", name, r.Thread),
			func(h *HistEntry) bool {
				return h.Kind == HRelic && strings.Contains(strings.ToLower(h.Text), strings.ToLower(strings.TrimPrefix(name, "the ")))
			}, false))
	}
	add(w.compile("A History of Hearthmoor", "Aurel of Kingsbridge", 2,
		"The kingdom of Hearthmoor, from the ford at Kingsbridge to the present day.",
		func(h *HistEntry) bool {
			return h.Ancient && contains1(h.Text, "Hearthmoor", "Kingsbridge", "Wardens")
		}, false))
	add(w.compile("The Thistledown Book", "the village elders", 2,
		"How Thistledown came to be, and what has befallen it.",
		func(h *HistEntry) bool {
			return h.Ancient && contains1(h.Text, "Thistledown", "Kettle", "Chapel of the Dawn", "mine", "Wend")
		}, false))
	add(w.compile("Register of the Chapel of the Dawn", "the priests of the Dawn", 2,
		"Births, marriages and deaths in the parish of Thistledown, as recorded by the chapel.",
		func(h *HistEntry) bool {
			return !h.Ancient && !h.Remote && (h.Kind == HBirth || h.Kind == HMarriage || h.Kind == HDeath)
		}, true))
	// news that has reached the valley, newest last
	var gaz []*HistEntry
	for _, h := range w.History {
		if h.Remote && h.Known {
			gaz = append(gaz, h)
		}
	}
	if len(gaz) > 40 {
		gaz = gaz[len(gaz)-40:]
	}
	if len(gaz) > 0 {
		set := map[*HistEntry]bool{}
		for _, h := range gaz {
			set[h] = true
		}
		add(w.compile("The Kingsbridge Gazette (bound copies)", "the Gazette's printers", 2,
			"Collected news of the realm, as it reached the valley.",
			func(h *HistEntry) bool { return set[h] }, false))
	}
	add(w.compile("Legends of the Valley", "Nan Fairweather's grandmother, as told", 3,
		"Stories everyone's grandmother knows, and some only mine did.",
		func(h *HistEntry) bool {
			return h.Ancient && h.Importance == 3 && (h.Kind == HGeneral || h.Kind == HCrime) && h.Year > -2100
		}, false))
	add(w.pupilRoll()) // the Archive's own records (archive_records.go)
	add(w.weaveRegister())
	add(w.compile("On the Hollowing", "Mira Venn", 3,
		"What we know of the violet blight, which is not enough.",
		func(h *HistEntry) bool { return contains1(h.Text, "Hollow") }, false))
	add(w.compile("The Priests' Annals", "the priests of the Dawn", 0,
		"Where the court histories and the annals of the Dawn disagree, the annals are set down here.",
		func(h *HistEntry) bool { return h.Disputed }, true))
	// the scriptures of the realm's faiths
	for _, f := range faithDefs {
		out = append(out, &Book{Title: f.Book, Author: "the scribes of " + f.Name, Shelf: 0, Pages: paginate(append([]string{f.Origin, "The faithful keep " + f.Observance + "."}, f.BookPages...))})
	}
	// practical books
	out = append(out,
		&Book{Title: "Herbs of the Wend", Author: "Elsie Ironvale", Shelf: 3, Skill: "cooking", Pages: paginate([]string{
			"Silverleaf grows by the river and in Elsie's beds. Chewed, it eases small hurts. Steeped, it cools a fever.",
			"A potion of silverleaf and clean water, brewed on a stove, will shorten a fever by days and stop a cold outright. Bring one to anyone who is ill: they will not forget it.",
			"Colds come with autumn. The wasting fever comes up the road from sick towns; when you hear Kingsbridge has the sickness, keep your distance from the caravan.",
			"Bind a bleeding wound with clean linen before anything else. A cut that is left to bleed is how strong people die on short walks.",
		})},
		&Book{Title: "A Smith's Primer", Author: "Bram Ironvale's grandfather", Shelf: 3, Skill: "smithing", Pages: paginate([]string{
			"Two parts ore to one of wood in the furnace makes an ingot, if you keep the bellows going.",
			"Strike when the iron is the colour of a sunset, not before and not after. A smith who strikes at the right moment makes two blades from the iron of one.",
			"A blade wants two ingots and a hilt of wood. Plate wants six and a good pelt to line it, and a smith who has done it before.",
			"An iron arm can be made for one who has lost theirs. Five ingots and a pelt for the straps. It is the hardest thing I ever forged, and the best.",
		})},
		&Book{Title: "The Wardens' Field Manual", Author: "the Wardens' clerk", Shelf: 3, Skill: "", Pages: paginate([]string{
			"A Warden's first duty is to the people of the valley; the second is to the law; the third is to come home alive.",
			"Wolves hunt in packs and test the weakest. Stand together, keep your back to a wall, block, and strike after the lunge.",
			"A hollowed beast feels no pain and does not flee. Burn it, or cut until it stops.",
			"Arrest, do not kill, unless there is no other way. A dead thief cannot be made to pay back what was stolen.",
		})},
	)
	out = append(out, w.grammarBooks()...) // (languages_more.go)
	out = append(out, w.WrittenBooks...)
	return out
}

// writeChronicle: at each season's turn, the village scholar writes up the
// season just past, if they're alive and well enough to hold a pen.
func (w *World) writeChronicle(season, year int) {
	var scholar *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleScholar && !a.NPC.Dead && !a.Removed && !a.NPC.Sick.bedridden() {
			scholar = a
			break
		}
	}
	if scholar == nil {
		return
	}
	var paras []string
	var lore []string
	for _, h := range w.History {
		if h.Ancient || h.Year != year || h.Season != season || h.Importance < 1 || h.Kind == HSeason {
			continue
		}
		if h.Remote && !h.Known {
			continue // she only writes what she knows
		}
		paras = append(paras, histPara(h, false))
		lore = append(lore, h.Text)
	}
	if len(paras) < 2 {
		return
	}
	title := fmt.Sprintf("A Chronicle of %s, %d", SeasonNames[season], year)
	b := &Book{Title: title, Author: scholar.Name, Shelf: 3, Season: season, Lore: lore,
		Pages: paginate(append([]string{fmt.Sprintf("Set down by %s at the Archive of Thistledown, for whoever comes after.", scholar.Name)}, paras...))}
	w.WrittenBooks = append(w.WrittenBooks, b)
	w.ChronicleKind(HGeneral, 1, scholar.Name+" finished writing "+title+".", scholar.ID)
}

// LibraryMenu: browse a shelf and read.
type LibraryMenu struct {
	Obj   *Object
	books []*Book
	l     list
	book  *Book
	page  int
	sub   int // with large text, a page is read over several spreads
}

const bookX0, bookY0 = 40, 26

func bookPW() int { return (ScreenW - 80) / 2 }
func bookPH() int { return ScreenH - 52 }

// bigLines re-flows one page for large text: its paragraphs wrapped to half
// the width, and how many lines fit on one side of the open book.
func bigLines(page string) ([]string, int) {
	var out []string
	for _, para := range strings.Split(page, "\n\n") {
		t := strings.TrimSpace(strings.ReplaceAll(para, "\n", " "))
		if t == "" {
			continue
		}
		out = append(out, e.Wrap(t, (bookPW()-28)/2)...)
		out = append(out, "")
	}
	return out, (bookPH() - 52) / 20
}

// spreads is how many open-book views one page takes.
func (m *LibraryMenu) spreads() int {
	if !bigText || m.book == nil {
		return 1
	}
	ls, per := bigLines(m.book.Pages[m.page])
	return max(1, (len(ls)+2*per-1)/(2*per))
}

func (m *LibraryMenu) Name() string { return "library" }

func (m *LibraryMenu) Update(g *Game) bool {
	in := g.In
	w := g.W
	p := w.Player.P
	if m.books == nil {
		shelf := 0
		if m.Obj != nil {
			for i, o := range w.ObjectsIn(w.Buildings[max(0, m.Obj.Bld)], OBookshelf) {
				if o == m.Obj {
					shelf = i % 4
				}
			}
		}
		for _, b := range w.Books() {
			if b.Shelf == shelf {
				m.books = append(m.books, b)
			}
		}
		sort.SliceStable(m.books, func(i, j int) bool { return m.books[i].Title < m.books[j].Title })
	}
	if m.book != nil {
		if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
			in.Consume(e.ACancel)
			in.Consume(e.AMenu)
			m.book = nil
			return false
		}
		next := in.Pressed(e.ARight) || in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) || (in.MouseClicked(0) && in.MouseX > ScreenW/2)
		prev := in.Pressed(e.ALeft) || (in.MouseClicked(0) && in.MouseX <= ScreenW/2)
		if in.MouseClicked(0) {
			in.ConsumeMouse(0)
		}
		in.Consume(e.AConfirm)
		in.Consume(e.AInteract)
		m.sub = min(m.sub, m.spreads()-1)
		if next && m.sub < m.spreads()-1 {
			m.sub++
			w.Sound("ui", nil)
		} else if next && m.page < len(m.book.Pages)-1 {
			m.page++
			m.sub = 0
			w.Sound("ui", nil)
		} else if prev && m.sub > 0 {
			m.sub--
			w.Sound("ui", nil)
		} else if prev && m.page > 0 {
			m.page--
			m.sub = m.spreads() - 1
			w.Sound("ui", nil)
		}
		if m.page == len(m.book.Pages)-1 && m.sub == m.spreads()-1 {
			w.finishBook(m.book)
		}
		return false
	}
	var items []string
	for _, b := range m.books {
		t := b.Title
		if p.ReadTitles[b.Title] {
			t += "  (read)"
		}
		items = append(items, t)
	}
	items = append(items, "Leave")
	m.l.items, m.l.off = items, nil
	m.l.x, m.l.y, m.l.w, m.l.rowH = 60, 70, 520, 14
	c := m.l.update(g)
	if c == -2 || c == len(m.books) {
		return true
	}
	if c >= 0 {
		m.book, m.page, m.sub = m.books[c], 0, 0
		if m.book.Lang != "" {
			w.Toast(w.studyGrammar(m.book), 0xd0e0f0) // a grammar: a day's study
		}
		if len(m.book.Pages) == 1 {
			w.finishBook(m.book)
		}
	}
	return false
}

// finishBook: the first time you finish a book, you learn what it holds.
func (w *World) finishBook(b *Book) {
	p := w.Player.P
	if p.ReadTitles == nil {
		p.ReadTitles = map[string]bool{}
	}
	if p.ReadTitles[b.Title] {
		return
	}
	p.ReadTitles[b.Title] = true
	learned := 0
	for _, t := range b.Lore {
		if !p.Lore[t] {
			p.LearnLore(&HistEntry{Text: t})
			learned++
		}
	}
	w.Grow(w.Player, "arcana", 0.4, 0)
	msg := "You finish " + b.Title + "."
	if learned > 0 {
		msg += fmt.Sprintf(" (%d entries added to your chronicle)", learned)
	}
	if b.Skill != "" {
		p.GrowSkill(b.Skill, 3)
		msg += " (+" + b.Skill + ")"
	}
	p.Codex["Old magic"] = true
	w.Toast(msg, 0xc0d0ff)
}

func (m *LibraryMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x70000000)
	if m.book == nil {
		panel(fb, 40, 30, ScreenW-80, ScreenH-60)
		header(fb, 56, 36, "Bookshelf")
		m.l.draw(fb, uiInk)
		if len(m.books) == 0 {
			fb.Text(60, 70, "Empty.", uiInk2, 1)
		}
		return
	}
	b := m.book
	// an open book: two pages side by side
	x0, y0, pw, ph := bookX0, bookY0, bookPW(), bookPH()
	fb.FillRect(x0-4, y0-4, pw*2+8, ph+8, e.Hex(0x5a3a22))
	fb.FillRect(x0, y0, pw*2, ph, e.Hex(0xf2e6c8))
	fb.FillRect(x0+pw-1, y0, 2, ph, e.Hex(0xc8b890))
	if bigText {
		// large text: the page flows over both sides, as many spreads as it takes
		ls, per := bigLines(b.Pages[m.page])
		from := m.sub * 2 * per
		for side := 0; side < 2; side++ {
			y := y0 + 22
			for i := 0; i < per; i++ {
				j := from + side*per + i
				if j >= len(ls) {
					break
				}
				fb.Text(x0+14+side*pw, y, ls[j], uiInkP, 2)
				y += 20
			}
		}
		fb.TextCentered(x0+pw/2, y0+8, b.Title, uiInk2P, 1)
		fb.TextCentered(x0+pw+pw/2, y0+ph-14, fmt.Sprintf("page %d of %d (%d/%d)", m.page+1, len(b.Pages), m.sub+1, m.spreads()), uiInk2P, 1)
		fb.Text(x0+14, y0+ph-14, "Right: on   Left: back   Esc: close", uiInk2P, 1)
		return
	}
	// left page: title, author, page count
	if m.page == 0 {
		lines := e.Wrap(b.Title, pw-30)
		y := y0 + 50
		for _, l := range lines {
			fb.TextCentered(x0+pw/2, y, l, uiSelP, 1)
			y += 12
		}
		fb.TextCentered(x0+pw/2, y+10, "by "+b.Author, uiInk2P, 1)
	} else {
		fb.TextCentered(x0+pw/2, y0+12, b.Title, uiInk2P, 1)
	}
	fb.TextCentered(x0+pw/2, y0+ph-16, fmt.Sprintf("page %d of %d", m.page+1, len(b.Pages)), uiInk2P, 1)
	y := y0 + 14
	for _, l := range strings.Split(b.Pages[m.page], "\n") {
		fb.Text(x0+pw+14, y, l, uiInkP, 1)
		y += 10
	}
	fb.Text(x0+14, y0+ph-30, "Right/click: next page", uiInk2P, 1)
	fb.Text(x0+14, y0+ph-40, "Left: back   Esc: close", uiInk2P, 1)
}
