package game

import e "github.com/b-neless/7ds/engine"

// Footsteps by the ground underfoot: a soft brush through grass, a crisp
// tap on cobbles and flagstones, a hollow knock on boards and bridges, a
// crunch in winter snow, a slither on ice, and a splash through puddles
// and shallows.

// addStepSounds puts the footfalls in the sound table.
func addStepSounds(add func(string, ...*e.Sound)) {
	{
		add("step_grass", e.NoiseBurst(0.06, 0.004, 0.08, 0.1, 0.03, 31), e.NoiseBurst(0.06, 0.004, 0.07, 0.12, 0.03, 32))
		add("step_stone", mixSounds(e.NoiseBurst(0.035, 0.001, 0.13, 0.6, 0.2, 33), e.Tone(e.Sine, 900, 700, 0.02, 0.001, 0.03)),
			mixSounds(e.NoiseBurst(0.035, 0.001, 0.12, 0.55, 0.2, 34), e.Tone(e.Sine, 820, 650, 0.02, 0.001, 0.03)))
		add("step_wood", mixSounds(e.Tone(e.Sine, 190, 120, 0.07, 0.002, 0.16), e.NoiseBurst(0.04, 0.001, 0.06, 0.3, 0.1, 35)),
			mixSounds(e.Tone(e.Sine, 170, 110, 0.07, 0.002, 0.15), e.NoiseBurst(0.04, 0.001, 0.06, 0.3, 0.1, 36)))
		add("step_snow", e.MixSounds([]*e.Sound{e.NoiseBurst(0.05, 0.004, 0.1, 0.8, 0.5, 37), e.NoiseBurst(0.06, 0.004, 0.09, 0.7, 0.4, 38)}, []float64{0, 0.03}),
			e.MixSounds([]*e.Sound{e.NoiseBurst(0.05, 0.004, 0.1, 0.75, 0.45, 39), e.NoiseBurst(0.06, 0.004, 0.09, 0.7, 0.4, 40)}, []float64{0, 0.035}))
		add("step_ice", e.NoiseBurst(0.08, 0.01, 0.06, 0.9, 0.8, 41))
		add("step_splash", e.NoiseBurst(0.14, 0.006, 0.13, 0.65, 0.2, 42), e.NoiseBurst(0.12, 0.006, 0.12, 0.6, 0.25, 43))
	}
}

func mixSounds(a, b *e.Sound) *e.Sound { return e.MixSounds([]*e.Sound{a, b}, []float64{0, 0}) }

// stepSound: the footfall for where someone stands.
func (w *World) stepSound(a *Actor) string {
	m := a.Map
	if m == nil {
		return "step"
	}
	if a.Swimming {
		return "step_splash"
	}
	if a.Riding != nil {
		return "hoof"
	}
	tx, ty := a.TileXY()
	t := m.At(tx, ty)
	if !m.Indoor && !m.Under && w.puddleAt(m, a.X, a.Y) != nil {
		return "step_splash"
	}
	switch t {
	case TWater:
		return "step_splash"
	case TIce:
		return "step_ice"
	case TFloorWood, TBridge, TStairs:
		return "step_wood"
	case TCobble, TFloorStone, TCave, TPlateau, TDoorway:
		return "step_stone"
	case TGrass, TFarm, TDirt, TSand, TBurnt:
		if !m.Indoor && !m.Under && w.Season() == 3 {
			return "step_snow"
		}
		if t == TGrass {
			return "step_grass"
		}
	}
	return "step"
}
