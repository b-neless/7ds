package game

import "fmt"

// Weather outlooks and the forecast. Each day has an outlook (fair,
// changeable, wet or stormy) that weights the weather's turns through the
// day; tomorrow's is settled a day ahead, so Gil, who has read the sky over
// his fields all his life, can tell you what's coming, and the notice board
// carries his word each evening. The forecast is right because the weather
// follows it.

type Outlook int

const (
	OutChangeable Outlook = iota
	OutFair
	OutWet
	OutStormy
)

var OutlookNames = [...]string{"changeable", "fair", "wet", "stormy"}

// outlookTable: cumulative chances of clear, cloudy, rain, storm (else fog).
var outlookTable = [...][4]float64{
	OutChangeable: {0.42, 0.64, 0.84, 0.92},
	OutFair:       {0.70, 0.92, 0.97, 0.98},
	OutWet:        {0.12, 0.32, 0.86, 0.94},
	OutStormy:     {0.08, 0.24, 0.56, 0.92},
}

// rollOutlook picks tomorrow's outlook, leaning on the season.
func (w *World) rollOutlook() Outlook {
	r := w.amb().Float()
	s := w.Season()
	wet := []float64{0.30, 0.18, 0.34, 0.26}[s]
	storm := []float64{0.06, 0.12, 0.10, 0.04}[s]
	fair := []float64{0.30, 0.45, 0.24, 0.30}[s]
	switch {
	case s == 1 && w.droughtYear(w.Year()): // a dry summer (environment.go)
		wet, storm, fair = 0.04, 0.02, 0.72
	case s == 3 && w.hardWinterYear(w.Year()): // a bitter winter: more snow
		wet, storm, fair = 0.40, 0.06, 0.2
	}
	switch {
	case r < storm:
		return OutStormy
	case r < storm+wet:
		return OutWet
	case r < storm+wet+fair:
		return OutFair
	}
	return OutChangeable
}

// forecastDay: at dawn, yesterday's forecast becomes today, and tomorrow is
// decided.
func (w *World) forecastDay() {
	wt := w.Weather
	wt.Outlook = wt.Tomorrow
	wt.Tomorrow = w.rollOutlook()
	// the day starts in keeping with its outlook
	if !wt.Forced {
		wt.next = 0
	}
}

// forecastLine: what someone who knows the sky says about tomorrow.
func (w *World) forecastLine() string {
	switch w.Weather.Tomorrow {
	case OutFair:
		if w.scorcher(w.dayIndex() + 1) {
			return "Tomorrow'll be a scorcher. Do your work early and keep to the shade after noon."
		}
		return "Red sky last night. Tomorrow'll be fair, you mark my words."
	case OutWet:
		return "Smell that? Rain's coming tomorrow. The cows are lying down."
	case OutStormy:
		return "There's a storm brewing for tomorrow. Get your washing in and stay off the hills."
	}
	return "Tomorrow? Could go either way. Bring a cloak."
}

// forecastNotice goes up in the evening.
func (w *World) forecastNotice() {
	w.PostNotice(fmt.Sprintf("Day %d: Gil Barrow's word on tomorrow's weather: %s.", w.Day(), OutlookNames[w.Weather.Tomorrow]))
}
