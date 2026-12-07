package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Playing a fish. With the line in, the float sits on the water where the
// cast went. When something takes the bait it dips under: strike (E)
// within a moment or it's gone. Hooked, the fish fights. Hold E to reel
// it in; when it runs, ease off and let it take line, or the tension
// climbs until the line snaps. Leave the line slack too long and it shakes
// the hook; let it run too far and it breaks free. Big fish and fighting
// kinds (salmon, pike, carp, the sturgeon) run harder and longer; a tired
// fish comes in easier. Practice reels faster and gives you longer to
// strike. A fish that gets away stays in the river. Settings > Gameplay >
// Fishing: Simple plays the strike and the fight for you, by the odds.

const (
	fightBite = iota
	fightPlay
)

type fishFight struct {
	Phase   int
	Cast    FishCast
	TX, TY  int // the water the float's on
	Bait    ItemID
	Fi      int // which kind (-1: the Old King)
	Oz      int
	Age     float64
	T       float64 // the moment left to strike
	Dist    float64 // line out: 1 where the float went in, 0 at the bank
	Tension float64
	Stam    float64 // the fish's strength left
	Run     float64 // >0 while it's running
	Slack   float64 // how long the line's been slack
}

// fightPower: how hard a kind of fish pulls, for its size.
var fishFightPower = map[string]float64{"trout": 1.1, "perch": 0.7, "eel": 1, "salmon": 1.4, "pike": 1.25, "burbot": 0.7, "roach": 0.5,
	"bream": 0.6, "tench": 1, "carp": 1.25, "chub": 0.9, "gudgeon": 0.2, "minnow": 0.1, "grayling": 0.8, "sturgeon": 1.5,
	"crayfish": 0.2, "char": 0.9, "glimmerdace": 0.25, "bogjaw": 1.3}

func (f *fishFight) power() float64 {
	if f.Fi < 0 {
		return 2.1 // the Old King
	}
	k := Fishes[f.Fi]
	p := fishFightPower[k.Key] * math.Sqrt(math.Max(0.2, float64(f.Oz)/k.AvgOz)) * 0.6
	return clampF(p, 0.08, 2.4)
}

// fishBiteWindow: how long the float stays under before the fish lets go.
func fishBiteWindow(a *Actor) float64 {
	sk := 0.0
	if a.P != nil {
		sk = a.P.Skill("fishing")
	}
	return 0.75 + math.Min(0.5, sk/80)
}

// startBite: the float goes under. Something's taken the bait.
func (g *Game) startBite(a *Actor, c FishCast, tx, ty int, bait ItemID, fi int) {
	w := g.W
	f := &fishFight{Phase: fightBite, Cast: c, TX: tx, TY: ty, Bait: bait, Fi: fi, T: fishBiteWindow(a)}
	if fi >= 0 {
		f.Age, f.Oz = w.eco().sizeOf(c, fi, w.Rng)
	} else {
		f.Oz = w.fishWeight(ILegendPike)
	}
	g.fight = f
	x, y := tileCenter(tx, ty)
	w.Emit(a.Map, PSplash, x, y, 0, 3, 0xa0d0ff)
	w.Sound("plop", a)
	w.Float(a.Map, a.X, a.Y-40, "!", 0xffe080)
}

// updateFight: a frame of the strike or the fight.
func (g *Game) updateFight(dt float64) {
	w := g.W
	a := w.Player
	in := g.In
	f := g.fight
	a.SetAnim(AnFish, HRod)
	mx, my := in.MoveVector()
	if mx != 0 || my != 0 || in.Pressed(e.ACancel) {
		in.Consume(e.ACancel)
		if f.Phase == fightPlay {
			g.loseFish("You drop the rod tip and the fish is gone.")
		} else {
			g.fight = nil
		}
		return
	}
	switch f.Phase {
	case fightBite:
		f.T -= dt
		if in.Pressed(e.AInteract) || in.Pressed(e.AConfirm) {
			in.Consume(e.AInteract)
			in.Consume(e.AConfirm)
			f.Phase, f.Dist, f.Tension, f.Stam = fightPlay, 1, 0.35, 1
			w.Float(a.Map, a.X, a.Y-40, "Hooked!", 0xa0d0ff)
			w.Sound("splash", a)
			return
		}
		if f.T <= 0 {
			g.fight = nil
			w.Float(a.Map, a.X, a.Y-36, pickAmb(w, "Missed it.", "Too slow: the float bobs back up.", "It's had the bait."), 0xc0c0c0)
			if a.P != nil {
				a.P.GrowSkill("fishing", 0.05)
			}
		}
	case fightPlay:
		reel := in.Held(e.AInteract) || in.Held(e.AConfirm)
		in.Consume(e.AInteract)
		in.Consume(e.AConfirm)
		if reel && a.St <= 0.5 {
			reel = false // your arms are done in
		}
		sk := 0.0
		if a.P != nil {
			sk = a.P.Skill("fishing")
		}
		pow := f.power() * (0.35 + 0.65*f.Stam)
		if f.Run <= 0 && w.amb().Chance(dt*(0.35+0.4*pow)) {
			f.Run = 0.5 + w.amb().Float()*(0.6+pow) // it runs
		}
		if f.Run > 0 {
			f.Run -= dt
			if reel {
				f.Tension += (pow*1.1 + 0.15) * dt
				a.St = math.Max(0, a.St-dt*(2+pow*4))
			} else {
				f.Tension = math.Max(0.12, f.Tension-0.45*dt)
				f.Dist += pow * 0.22 * dt // it takes line
			}
			f.Stam = math.Max(0, f.Stam-dt*pow*(0.05+0.1*b2f(reel)))
		} else if reel {
			f.Dist -= (0.2 + math.Min(0.15, sk/300)) * tackleOf(a).Reel * dt
			f.Tension += (0.38 - f.Tension) * dt * 2
			f.Stam = math.Max(0, f.Stam-dt*0.02)
			a.St = math.Max(0, a.St-dt*(0.5+pow))
		} else {
			f.Tension = math.Max(0, f.Tension-0.5*dt)
		}
		if f.Tension < 0.06 {
			f.Slack += dt
		} else {
			f.Slack = 0
		}
		switch {
		case f.Tension >= snapAt(a, tackleOf(a)):
			g.loseFish(pickAmb(w, "Snap! The line's gone, and the fish with it.", "Too hard: the line parts."))
			w.wearRod(a, true)
			w.Sound("thwack", a)
		case f.Slack > 1.8:
			g.loseFish("The line goes slack. It's shaken the hook.")
			w.wearRod(a, false)
		case f.Dist >= 1.5:
			g.loseFish("It runs out all your line and breaks free.")
			w.wearRod(a, false)
		case f.Dist <= 0 && f.Oz >= 64 && a.Inv.Count(ILandingNet) == 0 && w.amb().Chance(0.3):
			g.loseFish("You haul it up the bank by the line and it flaps off the hook at your feet. A landing net...")
			w.wearRod(a, false)
		case f.Dist <= 0:
			g.fight = nil
			w.wearRod(a, false)
			if f.Fi < 0 {
				w.landLegend(a)
				logCatch(a, ILegendPike, 1)
				w.derbyCatch(a, ILegendPike, f.Oz)
			} else {
				w.landFish(a, f.Cast, f.Fi, f.Oz, f.Age, f.Bait)
			}
			w.Sound("splash", a)
		}
	}
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// loseFish: it got away, and it's still in the river.
func (g *Game) loseFish(msg string) {
	w := g.W
	a := w.Player
	f := g.fight
	g.fight = nil
	if f == nil {
		return
	}
	w.Float(a.Map, a.X, a.Y-36, msg, 0xc0c0c0)
	if f.Fi >= 0 {
		w.noteFish(a, f.Fi, 0, f.Cast, "", false)
		w.spendFly(a, f.Bait, false)
	} else {
		w.Toast("The Old King of the Wend shakes the hook and sinks back into the deep. Another day.", 0xffe070)
	}
	if a.P != nil {
		a.P.GrowSkill("fishing", 0.15)
	}
}

// lineEnd: where the float is now, in the world.
func (g *Game) lineEnd() (float64, float64, bool) {
	w := g.W
	a := w.Player
	if g.fight != nil {
		fx, fy := tileCenter(g.fight.TX, g.fight.TY)
		d := 1.0
		if g.fight.Phase == fightPlay {
			d = clampF(g.fight.Dist, 0, 1.5)
		}
		return a.X + (fx-a.X)*d, a.Y + (fy-a.Y)*d, true
	}
	if g.fishT > 0 {
		if tx, ty, ok := w.fishTileAhead(a); ok {
			x, y := tileCenter(tx, ty)
			return x, y, true
		}
	}
	return 0, 0, false
}

// drawFishing: the line, the float and, in a fight, the tension.
func (g *Game) drawFishing(fb *Img) {
	w := g.W
	if w == nil || w.Player == nil {
		return
	}
	a := w.Player
	ex, ey, ok := g.lineEnd()
	if !ok {
		return
	}
	dx, _ := dirVec(a.Dir)
	tx, ty := g.worldToScreenUp(a.X+dx*18, a.Y, 34) // the rod tip
	fx, fy := g.worldToScreen(ex, ey)
	bob := 0
	under := g.fight != nil && g.fight.Phase == fightBite
	if !under && g.fight == nil {
		bob = int(math.Round(math.Sin(w.Clock*2.2+float64(ex)) * 1))
	}
	// the line sags between the rod tip and the float
	steps := 12
	px, py := tx, ty
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		sag := math.Sin(t*math.Pi) * 6
		if g.fight != nil && g.fight.Phase == fightPlay {
			sag *= 1 - math.Min(1, g.fight.Tension)
		}
		x := int(float64(tx) + float64(fx-tx)*t)
		y := int(float64(ty)+float64(fy+bob-ty)*t) + int(sag)
		fb.Line(px, py, x, y, e.Hex(0xd8d8d0))
		px, py = x, y
	}
	if !under {
		fb.FillRect(fx-1, fy-3+bob, 3, 2, e.Hex(0xd83a2a)) // the float's red tip
		fb.FillRect(fx-1, fy-1+bob, 3, 2, e.Hex(0xf0f0e8))
	} else {
		fb.RectLine(fx-3, fy-1, 7, 3, e.Hex(0xb8d8f0)) // rings where it went under
	}
	f := g.fight
	if f == nil {
		return
	}
	bx, by := ScreenW/2-80, ScreenH-104
	switch f.Phase {
	case fightBite:
		fb.TextCentered(ScreenW/2, by, keyText("It's under! Strike ({Interact})!"), e.Hex(0xffe080), 1)
	case fightPlay:
		fb.FillRect(bx-2, by-2, 164, 24, e.WithAlpha(0x101018, 200))
		col := e.Hex(0x6ac06a)
		switch r := f.Tension / snapAt(a, tackleOf(a)); {
		case r > 0.8:
			col = e.Hex(0xe04a3a)
		case r > 0.6:
			col = e.Hex(0xe0b04a)
		}
		fb.FillRect(bx, by, int(160*math.Min(1, f.Tension/snapAt(a, tackleOf(a)))), 6, col)
		fb.RectLine(bx, by, 160, 6, e.Hex(0xd8d0b8))
		fb.FillRect(bx, by+9, int(160*math.Min(1, f.Dist/1.5)), 3, e.Hex(0x7ab0d8))
		hint := keyText("Hold {Interact} to reel in")
		if f.Run > 0 {
			hint = "It's running! Ease off"
		}
		fb.TextCentered(ScreenW/2, by+13, fmt.Sprintf("%s · line tension", hint), e.Hex(0xe8e0c8), 1)
	}
}
