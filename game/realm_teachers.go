package game

import "fmt"

// Teachers of the threads out in the realm (BIRTH §139-142, §242; WORLD
// BIRTH §18). In the valley it's Mira at the Archive who looks for a gift
// and teaches it. Out in the realm a place's own scholars are what it has:
// about a third of them have the old learning of the threads (the same
// ones always), and one of them, grown and housed, will look at a child
// and teach as Mira does, for the same twenty coins a lesson. A place
// without one has nobody to teach it: a hopeful parent there keeps the
// lesson money by.

// threadsLearned: a scholar with the old learning (the same third always).
func threadsLearned(id int) bool { return hash01(fmt.Sprintf("threads:%d", id)) < 0.35 }

// knowsThreads: a grown scholar of a place out in the realm, lived as
// themselves, with the old learning.
func (w *World) knowsThreads(a *Actor) bool {
	n := a.NPC
	if n == nil || n.Dead || n.Region == "" || n.Occupation != "scholar" || !threadsLearned(a.ID) {
		return false
	}
	return w.AgeOf(a) >= 22
}

// placeTeacher: the scholar of a place who'd teach a gift there.
func (w *World) placeTeacher(place string) *Folk {
	var best *Folk
	day := w.dayIndex()
	for _, f := range w.folkIdx().living(place) {
		if f.Work != "scholar" || f.To != "" || w.folkAge(f, day) < adultAge(f.Race)+4 || !threadsLearned(f.ID) {
			continue
		}
		if best == nil || f.ID < best.ID {
			best = f
		}
	}
	return best
}

// teacherWord: who could wake a sleeping gift, for someone where they live.
func (w *World) teacherWord(a *Actor) string {
	home := ""
	if a.P != nil {
		for _, id := range a.P.Parents {
			if par := w.actorByID(id); par != nil && regionOf(par) != "" {
				home = regionOf(par)
				break
			}
		}
	}
	if home == "" {
		return "Mira at the Archive"
	}
	if t := w.placeTeacher(home); t != nil {
		return t.Name + ", the scholar"
	}
	return "someone who knows the threads"
}
