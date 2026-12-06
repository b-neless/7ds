package game

import (
	"strings"
	"testing"
)

// Every yearly competition falls inside its own season (the Summer
// Archery in summer, the Midwinter Vigil in winter), none on a festival
// day, and no two on the same day.
func TestContestsKeepTheirSeasons(t *testing.T) {
	seen := map[int]string{}
	for _, d := range tourneyDefs {
		if d.Day < 1 || d.Day > DaysPerSeason {
			t.Fatalf("%s is on day %d of a %d-day season", d.Name, d.Day, DaysPerSeason)
		}
		ed := d.eventDay(0)
		if s := (ed / DaysPerSeason) % 4; s != d.Season || ed >= DaysPerYear {
			t.Fatalf("%s falls in %s, not %s", d.Name, SeasonNames[s], SeasonNames[d.Season])
		}
		if d.Day == festivalDay {
			t.Fatalf("%s clashes with the festival", d.Name)
		}
		if o, ok := seen[ed]; ok {
			t.Fatalf("%s and %s are on the same day", d.Name, o)
		}
		seen[ed] = d.Name
		for i, word := range []string{"spring", "summer", "autumn", "winter"} {
			if strings.Contains(strings.ToLower(d.Name), word) && i != d.Season {
				t.Fatalf("%s is held in %s", d.Name, SeasonNames[d.Season])
			}
		}
		if strings.Contains(strings.ToLower(d.Name), "midwinter") && d.Season != 3 {
			t.Fatalf("%s isn't in winter", d.Name)
		}
	}
}
