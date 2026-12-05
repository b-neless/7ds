package game

import "fmt"

// The Everwoven calendar. A year has four seasons of ten days, each season
// one named month. Years are counted in the Age of Embers (AE), which began
// when the old empire fell (see the world history).

const (
	DaysPerSeason = 10
	DaysPerYear   = DaysPerSeason * 4
	StartYear     = 1247
)

var SeasonNames = [4]string{"Spring", "Summer", "Autumn", "Winter"}
var MonthNames = [4]string{"Bloomtide", "Highsun", "Emberfall", "Frostmere"}

// dayIndex is the number of whole days since the calendar's start.
func (w *World) dayIndex() int { return int(w.Clock/1440) + w.DayOffset }

func (w *World) Season() int    { return (w.dayIndex() / DaysPerSeason) % 4 }
func (w *World) SeasonDay() int { return w.dayIndex()%DaysPerSeason + 1 }
func (w *World) Year() int      { return StartYear + w.dayIndex()/DaysPerYear }

// DateString formats the date, e.g. "4 Bloomtide 1247 AE".
func (w *World) DateString() string {
	return fmt.Sprintf("%d %s %d AE", w.SeasonDay(), MonthNames[w.Season()], w.Year())
}

// YearsBetween converts game minutes to calendar years.
func YearsFromMinutes(min float64) float64 { return min / 1440 / DaysPerYear }

// applySeason switches the world's look and weather to the current season.
// It is cheap to call; it only rebakes when the season actually changes.
func (w *World) applySeason(force bool) {
	s := w.Season()
	if s == w.lastSeason && !force {
		return
	}
	if !force && w.lastSeason >= 0 {
		// the season just ended gets written up
		py := w.Year()
		if s == 0 {
			py--
		}
		w.writeChronicle(w.lastSeason, py)
	}
	w.lastSeason = s
	CurrentSeason = s
	switch s {
	case 0:
		CurrentGroundPal = &palSpring
	case 1:
		CurrentGroundPal = &palSummer
	case 2:
		CurrentGroundPal = &palAutumn
	default:
		CurrentGroundPal = &palWinter
	}
	for _, m := range w.MapList {
		if m.Ground != nil && !m.Indoor && !m.Under {
			m.MarkDirty(0, 0, m.W, m.H)
		}
	}
	if !force {
		w.Say("=== %s begins (%s) ===", SeasonNames[s], MonthNames[s])
		w.Toast(SeasonNames[s]+" has come to the valley.", 0xffe0a0)
		w.ChronicleKind(HSeason, 1, fmt.Sprintf("%s of %d AE began.", SeasonNames[s], w.Year()))
	}
}

// clockText: an hour of the day as "6:45".
func clockText(h float64) string {
	m := int(h*60+0.5) % 1440
	return fmt.Sprintf("%d:%02d", m/60, m%60)
}
