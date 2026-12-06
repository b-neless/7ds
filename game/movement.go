package game

// Movement shown as it happens: someone in the water is swimming, someone
// leaping is in the air, someone up a tree is holding on, and anyone whose
// feet are carrying them across the ground is walking, whatever else they
// were about, so no one glides over the floor. Walking and running frames
// follow the distance covered (actor.go), so the feet keep pace.

// stationAnim: how someone works at a station: the hammer at the anvil and
// the bench, the spoon at the stove and the oven, hands at the loom.
func stationAnim(st Station) (Anim, Held) {
	switch st {
	case StAnvil, StBench, StFurnace:
		return AnWork, HHammer
	case StStove, StOven, StCampfire:
		return AnCook, HNone
	}
	return AnWork, HNone
}

// stillAnims: poses that belong to standing still.
func stillAnim(an Anim) bool {
	switch an {
	case AnIdle, AnTalk, AnWave, AnSit, AnRead, AnPray, AnEat, AnDrink, AnWork, AnSweep, AnFarm, AnFish, AnPlay,
		AnSitTalk, AnSitEat, AnSitDrink, AnSitRead, AnCook, AnHeavy:
		return true
	}
	return an >= AnNod && an <= AnGrieve // gestures and feelings
}

// movementAnim: the frame movement calls for, if it overrides the pose.
func movementAnim(a *Actor, an Anim) (Anim, int, bool) {
	if a.Sleeping || a.KO {
		return an, 0, false
	}
	switch {
	case a.Swimming:
		return AnSwim, int(a.AnimT * AnimFPS[AnSwim]), true
	case a.hopDur > 0:
		f := 1
		if t := a.hopT / a.hopDur; t < 0.12 || t > 0.9 {
			f = 0
		}
		return AnJump, f, true
	case a.InTree != 0:
		return AnClimb, int(a.AnimT * AnimFPS[AnClimb]), true
	case a.Moving && a.Seat == nil && stillAnim(an):
		// whatever they were at, their feet are moving: they walk
		f := int(a.stride / (TS * 0.5))
		if a.Running {
			return AnRun, f, true
		}
		return AnWalk, f, true
	}
	return an, 0, false
}
