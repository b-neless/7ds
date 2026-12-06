package game

import "fmt"

// The world chronicle: everything of note that has happened, from the
// generated deep history of the realm to things that happen during play
// (whether or not the player was involved). Entries persist in saves.

type HistKind int

const (
	HGeneral HistKind = iota
	HFounding
	HWar
	HRuler
	HDisaster
	HDiscovery
	HBirth
	HDeath
	HMarriage
	HCrime
	HRelic
	HPlayer
	HSeason
	HBusiness
)

type HistEntry struct {
	Year       int
	Season     int
	Day        int
	Kind       HistKind
	Text       string
	Place      string
	Who        []int
	Importance int  // 0 trivial .. 5 epoch-defining
	Ancient    bool // before the game began
	Disputed   bool // sources disagree; books may tell it differently
	Remote     bool // happened far away
	Known      bool // a remote event whose news has reached Thistledown
}

// Chronicle records an event at the current date.
func (w *World) Chronicle(text string) *HistEntry {
	return w.ChronicleKind(HGeneral, 1, text)
}

func (w *World) ChronicleKind(k HistKind, imp int, text string, who ...int) *HistEntry {
	h := &HistEntry{Year: w.Year(), Season: w.Season(), Day: w.SeasonDay(), Kind: k, Text: text, Importance: imp, Who: who}
	if y, s, d, ok := w.histDate(); ok {
		h.Year, h.Season, h.Day = y, s, d // the years before play
	}
	w.History = append(w.History, h)
	// keep long-running worlds bounded: archive trivia beyond a cap
	if len(w.History) > 4000 {
		kept := w.History[:0]
		for i, e := range w.History {
			if e.Importance > 0 || e.Ancient || i > len(w.History)-2000 {
				kept = append(kept, e)
			}
		}
		w.History = kept
	}
	return h
}

func (h *HistEntry) DateString() string {
	if h.Ancient {
		if h.Year < 0 {
			return fmt.Sprintf("%d BE", -h.Year)
		}
		return fmt.Sprintf("%d AE", h.Year)
	}
	return fmt.Sprintf("%d %s %d", h.Day, MonthNames[h.Season], h.Year)
}
