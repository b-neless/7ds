package game

import "fmt"

// Isolated childhoods (BIRTH §150, §243; WORLD BIRTH §19). A child of an
// isolated place (a hamlet or village of the forest, the hills, the
// mountains or the jungle with no town near, or a camp out in the wild)
// grows up knowing its own country well, further than a town child would,
// and very little beyond: the far towns and the great cities are names
// they haven't heard, and other kingdoms too, until they go there. The
// first time such a child (or the grown-up they become) comes to a town
// or a city, it's a sight they don't forget. Nothing in it says an
// isolated place is the lesser: it has its own ways and its own knowledge.

// isolatedPlace: a place far from any town: a hamlet or village with no
// town or city within fifteen leagues, or a camp out in the wild.
func (w *World) isolatedPlace(name string) bool {
	if wildCamp(name) {
		return true
	}
	s := w.Realm.S(name)
	if s == nil || s.Kind != "hamlet" && s.Kind != "village" {
		return false
	}
	for _, o := range w.Realm.Settlements {
		if o.Abandoned || o.Home || o.Name == s.Name || o.Kind != "town" && o.Kind != "city" {
			continue
		}
		if abs(o.X-s.X)+abs(o.Y-s.Y) <= 15 {
			return false
		}
	}
	return true
}

// grewUpIsolated: whether your childhood home was an isolated place (where
// you were born, or where your family lives).
func (w *World) grewUpIsolated(p *Actor) bool {
	if p == nil || p.P == nil || !bornInWorld(p) {
		return false
	}
	if lp := w.familyPlace(p); lp != nil && w.isolatedPlace(lp.Name) {
		return true
	}
	for _, b := range w.Realm.Births {
		if b.Child == p.ID {
			return w.isolatedPlace(b.Place)
		}
	}
	return false
}

// firstSightOf: coming to a place for the first time, for someone who grew
// up somewhere isolated: what a town or a city is to them (and it's
// remembered). "" if it's no first sight.
func (w *World) firstSightOf(p *Actor, place string) string {
	s := w.Realm.S(place)
	if s == nil || p.P.Visited[place] > 0 || !w.grewUpIsolated(p) || s.Kind != "town" && s.Kind != "city" {
		return ""
	}
	if p.P.Codex == nil {
		p.P.Codex = map[string]bool{}
	}
	key := "firstsight:" + s.Kind
	if p.P.Codex[key] {
		return ""
	}
	p.P.Codex[key] = true
	var msg string
	if s.Kind == "city" {
		msg = fmt.Sprintf("%s. Walls higher than any tree at home, more roofs than you could count in a day, more people in one street than live in all your country. You stand and stare, and nobody minds: they all walk past as if it were nothing.", s.Name)
	} else {
		msg = fmt.Sprintf("%s: a town. Streets paved in stone, a market with more stalls than you knew there were things to sell, and strangers everywhere, all busy.", s.Name)
	}
	what := "saw a town for the first time: " + s.Name
	if s.Kind == "city" {
		what = "saw a great city for the first time: " + s.Name
	}
	w.rememberChildhood(p, 0, what)
	w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s %s.", p.Name, what), p.ID)
	return msg
}

// cameTo: you arrive in a place (with your family, on the road or home): a
// place you've been, and maybe a first sight.
func (w *World) cameTo(p *Actor, place string) {
	if p == nil || p.P == nil {
		return
	}
	first := w.firstSightOf(p, place)
	if p.P.Visited == nil {
		p.P.Visited = map[string]int{}
	}
	p.P.Visited[place]++
	if s := w.Realm.S(place); s != nil {
		s.Known = true
	}
	if first != "" {
		w.Message("A first sight", first)
	}
}
