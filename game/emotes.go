package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Showing what you mean. The gesture key (B, and rebindable) opens a
// small menu of everything you can do with your body: social gestures (a
// smile, a nod, a shrug, a salute, a clap, beckoning, pointing, a sigh, a
// gasp, a facepalm, arms crossed, looking confused or disappointed,
// surprise and excitement), feelings shown plainly (tears, quiet sadness,
// anger, frustration, fear, nerves, embarrassment, relief, pride,
// happiness, affection, grief), and things you do with someone close by
// (a handshake, a high five, an embrace, holding hands, a pat on the
// shoulder, sitting beside them, comforting them, a kiss between willing
// adults, celebrating together). Pin up to four to quick slots (P) and
// use them with 1 to 4. None of it is only for show: a nod acknowledges
// someone, a beckon brings a friend over, pointing turns heads, tears
// bring your friends to you, anger makes the timid step back, and touch
// is only welcome where it's welcome. The people around you do the same of
// their own accord: they yawn when tired, stretch on waking, shiver in
// the cold, wipe their brows in the heat, cry in grief, smile in good
// company, cheer their own achievements and start at danger.

const (
	GSmile Gesture = NumGestures + iota
	GNod
	GShakeHead
	GShrug
	GSalute
	GClap
	GBeckon
	GPoint
	GSigh
	GGasp
	GCoverFace
	GFacepalm
	GCrossArms
	GConfused
	GDisappointed
	GSurprise
	GExcited
	GCry
	GSad
	GAngry
	GFrustrated
	GAfraid
	GNervous
	GEmbarrassed
	GRelieved
	GProud
	GHappy
	GAffection
	GGrief
	GHandshake
	GHighFive
	GEmbrace
	GHoldHands
	GPat
	GSitBeside
	GComfort
	GKiss
	GCelebrate
	GDanceWith
	GRelieve
	GFoul
	GSitHere
	GLieHere
	GSky
	GFaithHouse // raise your faith's house here (faith_valley.go)
	NumEmotes
)

type emoteDef struct {
	Name string
	An   Anim
	Dur  float64
	Say  string
}

var emoteDefs = map[Gesture]emoteDef{
	GSmile: {"Smile", AnSmile, 1.4, ""}, GNod: {"Nod", AnNod, 1, ""}, GShakeHead: {"Shake your head", AnShakeHead, 1.2, ""},
	GShrug: {"Shrug", AnShrug, 1.2, ""}, GSalute: {"Salute", AnSalute, 1.4, ""}, GClap: {"Clap", AnClap, 2, ""},
	GBeckon: {"Beckon", AnBeckon, 1.4, ""}, GPoint: {"Point", AnPoint, 1.6, ""}, GSigh: {"Sigh", AnSigh, 1.6, "*sighs*"},
	GGasp: {"Gasp", AnGasp, 1.2, "*gasps*"}, GCoverFace: {"Cover your face", AnCoverFace, 1.6, ""}, GFacepalm: {"Facepalm", AnFacepalm, 1.4, ""},
	GCrossArms: {"Cross your arms", AnCrossArms, 2.5, ""}, GConfused: {"Look confused", AnConfused, 1.6, "Hm?"},
	GDisappointed: {"Look disappointed", AnSad, 1.6, ""}, GSurprise: {"Look surprised", AnSurprise, 1.2, "Oh!"},
	GExcited: {"Show excitement", AnExcited, 1.8, "Ooh!"},
	GCry:     {"Cry", AnCry, 3, ""}, GSad: {"Quiet sadness", AnSad, 2.5, ""}, GAngry: {"Anger", AnAngry, 1.6, ""},
	GFrustrated: {"Frustration", AnConfused, 1.6, "*groans*"}, GAfraid: {"Fear", AnFear, 1.8, ""}, GNervous: {"Nervousness", AnNervous, 2, ""},
	GEmbarrassed: {"Embarrassment", AnShy, 1.8, ""}, GRelieved: {"Relief", AnSigh, 1.4, "*phew*"}, GProud: {"Pride", AnProud, 2, ""},
	GHappy: {"Happiness", AnExcited, 1.6, ""}, GAffection: {"Affection", AnAffection, 1.8, ""}, GGrief: {"Grief", AnGrieve, 3, ""},
	GHandshake: {"Shake hands", AnHandshake, 1.4, ""}, GHighFive: {"High five", AnHighFive, 1, ""}, GEmbrace: {"Embrace", AnHug, 1.8, ""},
	GHoldHands: {"Hold hands", AnHoldHands, 3, ""}, GPat: {"Pat on the shoulder", AnPat, 1.2, ""}, GSitBeside: {"Sit beside them", AnSit, 0.5, ""},
	GComfort: {"Comfort them", AnHug, 2.2, ""}, GKiss: {"Kiss", AnHug, 1.6, ""}, GCelebrate: {"Celebrate together", AnCheer, 1.8, "Hurrah!"},
	GDanceWith:  {"Ask them to dance", AnDance, 1, ""},
	GRelieve:    {"Relieve yourself here", AnIdle, 1, ""},
	GFoul:       {"Foul what's in front of you (vile)", AnIdle, 1, ""},
	GSitHere:    {"Sit down here", AnSit, 1, ""},
	GLieHere:    {"Lie down here", AnIdle, 1, ""},
	GSky:        {"Look at the sky", AnIdle, 1, ""},
	GFaithHouse: {"Raise your faith's house here", AnWork, 1.5, ""},
}

// the menu's shelves
var emoteTabs = []struct {
	Name string
	List []Gesture
}{
	{"Gestures", []Gesture{GWave, GSmile, GLaugh, GNod, GShakeHead, GShrug, GBow, GSalute, GClap, GBeckon, GPoint, GCheer, GSigh, GGasp, GCoverFace, GFacepalm, GCrossArms, GConfused, GDisappointed, GSurprise, GExcited, GWink, GRude}},
	{"Feelings", []Gesture{GCry, GSad, GAngry, GFrustrated, GAfraid, GNervous, GEmbarrassed, GRelieved, GProud, GHappy, GAffection, GGrief}},
	{"With someone", []Gesture{GHandshake, GHighFive, GEmbrace, GHoldHands, GPat, GSitBeside, GComfort, GKiss, GCelebrate}},
	{"Dance", []Gesture{GDance}}, // and the dances you know, and asking someone
	{"Body", []Gesture{GSitHere, GLieHere, GSky, GRelieve, GFoul, GFaithHouse}},
}

func emoteName(g Gesture) string {
	if g < NumGestures {
		return gestureNames[g]
	}
	if i := int(g - NumEmotes); i >= 0 && i < len(danceStyles) {
		return "Dance the " + danceStyles[i].Name
	}
	return emoteDefs[g].Name
}

// physical: done with one person, who must be willing.
func physical(g Gesture) bool { return g >= GHandshake && g <= GDanceWith }

// fitsFuneral: what's seemly at a graveside.
func fitsFuneral(g Gesture) bool {
	switch g {
	case GBow, GWave, GNod, GSigh, GCry, GSad, GGrief, GHandshake, GEmbrace, GPat, GComfort, GHoldHands, GSitBeside, GAffection, GCoverFace:
		return true
	}
	return false
}

func init() {
	two := func(fps float64, as ...Anim) {
		for _, a := range as {
			animFrames[a], AnimFPS[a] = 2, fps
		}
	}
	two(2.5, AnNod, AnShakeHead, AnShrug, AnSalute, AnBeckon, AnPoint, AnSigh, AnGasp, AnCoverFace, AnFacepalm, AnCrossArms, AnConfused,
		AnSad, AnAngry, AnNervous, AnShy, AnProud, AnHug, AnHandshake, AnHighFive, AnHoldHands, AnPat, AnYawn, AnStretch, AnWipeBrow,
		AnSmile, AnSurprise, AnAffection, AnGrieve)
	two(6, AnClap, AnCheer, AnLaugh, AnExcited)
	two(3, AnCry, AnFear)
	animFrames[AnShiver], AnimFPS[AnShiver] = 4, 14
	for _, a := range []Anim{AnJig, AnCourtly, AnRound, AnStamp} {
		animFrames[a] = 4
	}
	AnimFPS[AnJig], AnimFPS[AnCourtly], AnimFPS[AnRound], AnimFPS[AnStamp] = 7, 2.5, 4, 6
}

// emotePose: the body for each new movement, kept small and plain.
func emotePose(a Anim, f, dir int) (Pose, bool) {
	p := Pose{HandL: [2]int{0, 1}, HandR: [2]int{0, 1}}
	side := dir == DirLeft || dir == DirRight
	fwd := 1 // the way the figure faces, for one-handed reaches
	if dir == DirLeft {
		fwd = -1
	}
	switch a {
	case AnNod:
		p.Bow = 1 - f
		p.Mouth = 1
	case AnShakeHead:
		p.Brow, p.Mouth = 2, 3
		if f == 1 {
			p.Eyes = 1
		}
	case AnShrug:
		p.HandL, p.HandR = [2]int{-5, -6}, [2]int{5, -6}
		p.Brow = 2
		p.BodyDY = -f
	case AnSalute:
		p.HandR = [2]int{2 * fwd, -12}
	case AnClap:
		p.Eyes, p.Mouth = 2, 1
		if f == 0 {
			p.HandL, p.HandR = [2]int{-3, -6}, [2]int{3, -6}
		} else {
			p.HandL, p.HandR = [2]int{-1, -6}, [2]int{1, -6}
		}
	case AnBeckon:
		p.Mouth = 1
		p.HandR = [2]int{4 * fwd, -7 - f}
	case AnPoint:
		p.HandR = [2]int{7 * fwd, -8}
		if side {
			p.HandR = [2]int{8 * fwd, -8}
		}
		p.Eyes = 3
	case AnCheer, AnExcited:
		p.Eyes, p.Mouth = 2, 2
		y := -16
		if a == AnExcited {
			y = -11
		}
		p.HandL, p.HandR = [2]int{-4, y}, [2]int{4, y}
		p.BodyDY = -f
		if a == AnExcited {
			p.BodyDY = -2 * f
		}
	case AnSigh:
		p.Eyes, p.Mouth = 1, 3
		p.BodyDY = 1 - f
	case AnGasp, AnSurprise:
		p.Eyes, p.Mouth, p.Brow = 3, 2, 2
		if a == AnGasp {
			p.HandL, p.HandR = [2]int{-1, -9}, [2]int{1, -9}
		} else {
			p.HandL, p.HandR = [2]int{-4, -6}, [2]int{4, -6}
		}
	case AnCoverFace:
		p.Eyes = 1
		p.HandL, p.HandR = [2]int{-2, -11}, [2]int{2, -11}
	case AnFacepalm:
		p.Eyes, p.Mouth, p.Bow = 1, 3, 1
		p.HandR = [2]int{1, -11}
	case AnCrossArms:
		p.Brow, p.Mouth = 1, 3
		p.HandL, p.HandR = [2]int{2, -5}, [2]int{-2, -5}
	case AnConfused:
		p.Brow, p.Mouth = 2, 3
		p.HandR = [2]int{3 * fwd, -14 - f}
	case AnCry:
		p.Eyes, p.Mouth, p.Brow, p.Bow, p.Tears = 1, 3, 2, 1, true
		p.HandL, p.HandR = [2]int{-2, -10}, [2]int{2, -10}
		p.BodyDY = f
	case AnSad:
		p.Eyes, p.Mouth, p.Brow, p.Bow = 1, 3, 2, 1
		if f == 1 {
			p.Eyes = 0
		}
	case AnGrieve:
		p.Eyes, p.Mouth, p.Brow, p.Bow, p.Tears = 1, 3, 2, 2, true
		p.HandL, p.HandR = [2]int{-1, -4}, [2]int{1, -4}
		p.BodyDY = 1
	case AnAngry:
		p.Brow, p.Mouth = 1, 3
		p.HandL, p.HandR = [2]int{-4, -2}, [2]int{4, -2}
		p.BodyDY = -f
	case AnFear:
		p.Eyes, p.Mouth, p.Brow = 3, 2, 2
		p.HandL, p.HandR = [2]int{-3, -10}, [2]int{3, -10}
		p.BodyDY = f
	case AnNervous:
		p.Brow = 2
		p.HandL, p.HandR = [2]int{1 - f, -5}, [2]int{-1 + f, -5}
	case AnShy:
		p.Eyes, p.Mouth, p.Blush = 2, 1, true
		p.HandR = [2]int{-1 * fwd, -14 - f}
	case AnProud:
		p.Eyes, p.Mouth = 2, 1
		p.HandL, p.HandR = [2]int{-5, -3}, [2]int{5, -3}
		p.BodyDY = -1
	case AnHug:
		p.Eyes, p.Mouth = 2, 1
		p.HandL, p.HandR = [2]int{-4, -7}, [2]int{4, -7}
		if side {
			p.HandL, p.HandR = [2]int{5 * fwd, -7}, [2]int{6 * fwd, -6}
		}
	case AnHandshake:
		p.Mouth = 1
		p.HandR = [2]int{4 * fwd, -5 + f}
	case AnHighFive:
		p.Eyes, p.Mouth = 2, 2
		p.HandR = [2]int{3 * fwd, -15 + f}
	case AnHoldHands:
		p.Mouth, p.Blush = 1, true
		p.HandR = [2]int{4 * fwd, -2}
	case AnPat:
		p.Mouth = 1
		p.HandR = [2]int{4 * fwd, -11 + f}
	case AnYawn:
		p.Eyes, p.Mouth = 1, 2
		p.HandR = [2]int{1, -9}
	case AnStretch:
		p.Eyes, p.Mouth = 1, 2
		p.HandL, p.HandR = [2]int{-3, -17}, [2]int{3, -17}
		p.BodyDY = -1 + f
	case AnShiver:
		p.Brow = 2
		j := []int{0, 1, 0, -1}[f]
		p.HandL, p.HandR = [2]int{2 + j, -6}, [2]int{-2 + j, -6}
	case AnWipeBrow:
		p.Eyes = 1
		p.HandR = [2]int{3*f - 1, -13}
	case AnSmile:
		p.Eyes, p.Mouth = 2, 1
	case AnLaugh:
		p.Eyes, p.Mouth = 2, 2
		p.HandL, p.HandR = [2]int{-2, -3}, [2]int{2, -3}
		p.BodyDY = f
	case AnAffection:
		p.Eyes, p.Mouth, p.Blush = 2, 1, true
		p.HandL, p.HandR = [2]int{-1, -6}, [2]int{1, -6}
	case AnJig:
		p.Eyes, p.Mouth = 2, 1
		p.HandL, p.HandR = [2]int{-5, -3}, [2]int{5, -3}
		switch f {
		case 0:
			p.LegA = 3
		case 1:
			p.BodyDY = -2
		case 2:
			p.LegB = 3
		case 3:
			p.BodyDY = -2
		}
	case AnCourtly:
		p.Mouth = 1
		if f < 2 {
			p.HandR = [2]int{4, -10}
			p.LegA = f
		} else {
			p.HandL = [2]int{-4, -10}
			p.LegB = f - 2
		}
		p.Bow = btoi(f == 1 || f == 3)
	case AnRound:
		p.Eyes, p.Mouth = 2, 1
		p.HandL, p.HandR = [2]int{-7, -6}, [2]int{7, -6}
		p.LegA, p.LegB = 2*(f%2), 2*((f+1)%2)
		p.BodyDY = -(f % 2)
	case AnStamp:
		p.Eyes, p.Mouth = 2, 2
		switch f {
		case 0:
			p.LegA = 2
			p.HandL, p.HandR = [2]int{-1, -7}, [2]int{1, -7}
		case 1, 3:
			p.BodyDY = 1
			p.HandL, p.HandR = [2]int{-4, -7}, [2]int{4, -7}
		case 2:
			p.LegB = 2
			p.HandL, p.HandR = [2]int{-1, -7}, [2]int{1, -7}
		}
	default:
		return p, false
	}
	return p, true
}

// ---- performing an emote

// emoteFx: a touch of something seen with a feeling.
func (w *World) emoteFx(a *Actor, g Gesture) {
	switch g {
	case GCry, GGrief:
		w.EmitAmb(a.Map, PSplash, a.X, a.Y-20, 2, 3, 0x90c0ff) // tears
	case GAffection, GKiss:
		w.Emit(a.Map, PHeart, a.X, a.Y-30, 0, 1, 0)
	case GExcited, GCelebrate:
		w.EmitAmb(a.Map, PStar, a.X, a.Y-28, 6, 3, 0xffe060)
	case GSigh, GRelieved:
		w.EmitAmb(a.Map, PBreath, a.X, a.Y-18, 2, 2, 0xe0e0e0)
	}
}

// doEmote: the player's body does it.
func (w *World) doEmote(p *Actor, g Gesture) {
	d := emoteDefs[g]
	p.PlayAnim(d.An, HNone, d.Dur)
	if d.Say != "" {
		p.Say(d.Say, 2)
	}
	w.emoteFx(p, g)
}

// gestureTarget: the person you mean, close in front of you.
func (w *World) gestureTarget(p *Actor) *Actor {
	fx, fy := dirVec(p.Dir)
	var best *Actor
	bd := 2.2 * TS
	for _, a := range w.Actors {
		if a.NPC == nil || a == p || a.Removed || a.KO || a.Map != p.Map || a.Kind != KNPC {
			continue
		}
		d := dist(a.X, a.Y, p.X, p.Y)
		if d > bd {
			continue
		}
		if (a.X-p.X)*fx+(a.Y-p.Y)*fy < -4 {
			continue // behind you
		}
		best, bd = a, d
	}
	return best
}

// reactToEmote: an onlooker's response to the newer gestures and feelings.
func (w *World) reactToEmote(a, p *Actor, g Gesture, mood gestureMood, fresh bool) bool {
	n := a.NPC
	r := n.R(p.ID)
	child := isChild(a)
	friend := r.Aff >= 20 && r.Fam >= 10
	say := func(lines ...string) {
		if a.BubbleT <= 0 {
			a.Say(pickAmb(w, lines...), 2.5)
		}
	}
	feel := func(aff float64) {
		if aff > 0 && !fresh {
			return
		}
		r.Aff = math.Max(-100, math.Min(100, r.Aff+aff))
	}
	reply := func(an Anim, d float64) {
		if a.Seat == nil && !a.Moving && a.AnimLock <= 0 {
			a.PlayAnim(an, HNone, d)
		}
	}
	switch g {
	case GSmile:
		if r.Fam >= 10 || child {
			reply(AnSmile, 1.2)
			feel(0.5)
		} else {
			r.Fam = math.Min(100, r.Fam+0.5)
		}
	case GNod:
		reply(AnNod, 0.8) // acknowledged
		r.Fam = math.Min(100, r.Fam+1)
		if r.Fam < 10 {
			say("*nods back*", "Morning.")
		}
	case GShakeHead, GShrug:
		if friend && w.amb().Chance(0.3) {
			say("What's that for?", "Hm?")
		}
		return friend
	case GSalute:
		if n.Role == RoleWarden {
			reply(AnSalute, 1.2)
			r.Respect = math.Min(100, r.Respect+2)
			say("As you were.", "*returns the salute*")
		} else {
			say("Ha! At ease.", "Who are you saluting?")
		}
	case GClap:
		switch {
		case mood.festive:
			reply(AnClap, 1.6)
			n.Needs[NFun] = math.Min(100, n.Needs[NFun]+4)
		case a.Anim == AnDance || a.Anim == AnJig || a.Anim == AnCourtly || a.Anim == AnRound || n.Role == RoleBard && n.Act != nil && n.Act.Kind == ActWork:
			feel(3) // applause for a performer
			say("Thank you, thank you!", "*bows*")
		default:
			say("What are we clapping?", "...Bravo?")
		}
	case GBeckon:
		if (friend || child && r.Fam >= 5) && (n.Act == nil || n.Act.Kind != ActWork) && a.Seat == nil {
			w.SetActivity(a, w.planComeOver(a, p))
			say("Coming!", "You want me?", "What is it?")
		} else {
			say("Me?", "...What?")
			return true
		}
	case GPoint:
		fx, fy := dirVec(p.Dir)
		tx, ty := p.X+fx*6*TS, p.Y+fy*6*TS
		a.FaceToward(tx, ty)
		for _, b := range w.Actors {
			if b.Mon != nil && !b.Removed && b.Map == p.Map && dist(b.X, b.Y, tx, ty) < 5*TS {
				n.Emo.Fear = math.Min(1, n.Emo.Fear+0.3)
				say("What? Oh no, look!", "There! I see it!")
				return true
			}
		}
		say("What? I don't see anything.", "Where?", "Hm? What is it?")
	case GSigh, GDisappointed, GSad:
		if friend {
			say("What's wrong?", "Long day?", "Cheer up. It'll pass.")
		} else {
			return false
		}
	case GGasp, GSurprise:
		n.Emo.Fear = math.Min(1, n.Emo.Fear+0.05)
		a.FaceToward(p.X, p.Y)
		say("What? What is it?", "What's happened?")
	case GCoverFace, GFacepalm, GEmbarrassed:
		if friend || child {
			reply(AnLaugh, 1)
			say("Ha! What've you done now?", "You've gone all red!", "Oh dear.")
		} else {
			return false
		}
	case GCrossArms, GAngry, GFrustrated:
		if n.Tr.Brave < 0.4 && !friend {
			n.Emo.Fear = math.Min(1, n.Emo.Fear+0.15)
			say("...I'll leave you be.", "Steady now.")
		} else if friend {
			say("Something bothering you?", "Easy. What's the matter?")
		} else {
			say("Calm down.", "No need for that.")
			feel(-0.5)
		}
	case GConfused:
		if n.Tr.Generous > 0.5 || n.Tr.Social > 0.6 {
			say("Lost? Ask me if you need directions.", "Something you need?")
		} else {
			return false
		}
	case GExcited, GHappy:
		if mood.festive || friend || child {
			reply(AnSmile, 1.2)
			n.Needs[NFun] = math.Min(100, n.Needs[NFun]+3)
			say("Ha! Someone's in a good mood.", "What's got you so cheerful?")
		} else {
			return false
		}
	case GCry, GGrief:
		switch {
		case friend:
			n.Emo.Sad = math.Min(1, n.Emo.Sad+0.1)
			feel(1)
			if a.Seat == nil && (n.Act == nil || n.Act.Kind != ActWork) {
				w.SetActivity(a, w.planComeOver(a, p))
			}
			say("Oh, love. What's the matter?", "Hey. Hey, come here. What's wrong?")
		case child:
			say("Why are you crying?", "Are you sad?")
		case n.Tr.Generous > 0.6:
			say("Are you all right?", "Can I help?")
		default:
			return false // they look away
		}
	case GAfraid, GNervous:
		if n.Tr.Brave > 0.6 {
			say("What is it? Are you all right?", "Steady. What's wrong?")
		} else {
			n.Emo.Fear = math.Min(1, n.Emo.Fear+0.1)
			say("What? What is it?", "Don't, you're making me nervous.")
		}
	case GRelieved:
		if friend {
			say("Glad that's over?", "Phew indeed.")
		} else {
			return false
		}
	case GProud:
		switch {
		case n.Tr.Temper > 0.6:
			say("Don't get a big head.", "Hmph.")
		case friend:
			say("Pleased with yourself, I see!", "As you should be.")
			r.Respect = math.Min(100, r.Respect+0.5)
		default:
			return false
		}
	case GAffection:
		if r.Romance >= RomCourting && r.Romance <= RomMarried {
			reply(AnAffection, 1.4)
			feel(2)
			w.Emit(a.Map, PHeart, a.X, a.Y-30, 0, 1, 0)
		} else if friend {
			say("Aww.", "*smiles*")
		} else {
			return false
		}
	default:
		return false
	}
	return true
}

// planComeOver: someone walking over to you.
func (w *World) planComeOver(a, p *Actor) *Activity {
	act := newAct(ActSocial, "coming over to "+firstName(p.Name), &Step{Kind: SFollow, Who: p, Dur: 10}, use(AnIdle, HNone, 6, nil))
	act.Target = p
	return act
}

// withSomeone: a gesture done with one person; they have to want it.
func (w *World) withSomeone(p, t *Actor, g Gesture) string {
	n := t.NPC
	r := n.R(p.ID)
	child := isChild(t)
	adultsBoth := !child && w.AgeOf(t) >= 18 && p.P != nil && p.P.Age >= 18
	close := r.Family || r.Romance >= RomCourting && r.Romance <= RomMarried
	t.FaceToward(p.X, p.Y)
	p.FaceToward(t.X, t.Y)
	both := func(an Anim, d float64) {
		p.PlayAnim(an, HNone, d)
		if t.Seat == nil {
			t.PlayAnim(an, HNone, d)
		}
	}
	fn := firstName(t.Name)
	today := w.Day() + 1
	switch g {
	case GDanceWith:
		return w.DanceWith(p, t)
	case GHandshake:
		if r.Aff < -20 {
			return fn + " looks at your hand and keeps theirs to themselves."
		}
		both(AnHandshake, 1.2)
		if n.ShookDay != today {
			n.ShookDay = today
			r.Fam = math.Min(100, math.Max(r.Fam+2, 5))
			r.Respect = math.Min(100, r.Respect+1)
		}
		return "You shake hands with " + fn + "."
	case GHighFive:
		if child || r.Aff >= 15 || w.moodAt(p).festive {
			both(AnHighFive, 0.8)
			n.Needs[NFun] = math.Min(100, n.Needs[NFun]+10)
			if n.HighDay != today {
				n.HighDay = today
				r.Aff = math.Min(100, r.Aff+w.warmth(t, 1))
			}
			return pickAmb(w, "Smack! "+fn+" grins.", fn+" slaps your hand. Ha!")
		}
		p.PlayAnim(AnShy, HNone, 1.2)
		return fn + " leaves you hanging."
	case GEmbrace:
		msg := w.OfferHug(t)
		if !(len(msg) > 0 && (msg[0] == '*')) {
			return fn + ": " + msg
		}
		both(AnHug, 1.6)
		return fn + ": " + msg
	case GHoldHands:
		if child && !(r.Family || w.isMyChild(p, t)) {
			return fn + " shrinks back. That's not for you to do."
		}
		if !close && !(child && w.isMyChild(p, t)) {
			r.Aff = math.Max(-100, r.Aff-2)
			return fn + " pulls their hand away. \"Er... no.\""
		}
		both(AnHoldHands, 2.5)
		if !child && n.HandDay != today {
			n.HandDay = today
			r.Attract = math.Min(100, r.Attract+2)
			r.Aff = math.Min(100, r.Aff+1)
		}
		return "You walk hand in hand with " + fn + " a moment."
	case GPat:
		if r.Aff >= 20 || close || n.Low > 0.3 {
			p.PlayAnim(AnPat, HNone, 1)
			if n.Low > 0 {
				n.Low = math.Max(0, n.Low-0.02)
			}
			return fn + " smiles at the pat on the shoulder."
		}
		r.Aff = math.Max(-100, r.Aff-1)
		return fn + " flinches. \"Do I know you?\""
	case GSitBeside:
		if t.Seat == nil {
			return fn + " isn't sitting down."
		}
		if i := t.Seat.FreeSpot(SpSit, p); i >= 0 {
			w.SitOn(p, t.Seat, i)
			if r.Aff >= 10 {
				r.Aff = math.Min(100, r.Aff+w.warmth(t, 0.5))
				return "You sit down beside " + fn + ". They shift up for you."
			}
			return "You sit down beside " + fn + "."
		}
		return "There's no room beside " + fn + "."
	case GComfort:
		if n.Low < 0.3 && n.Emo.Sad < 0.4 {
			return fn + ": \"Me? I'm fine. But thank you.\""
		}
		if r.Aff < -10 {
			return fn + " turns away from you."
		}
		both(AnHug, 2)
		n.Low = math.Max(0, n.Low-0.05)
		n.Emo.Sad = math.Max(0, n.Emo.Sad-0.2)
		r.Aff = math.Min(100, r.Aff+2)
		return fn + " leans on you a moment. \"...Thank you.\""
	case GKiss:
		if !adultsBoth {
			return "That's not something you'd do."
		}
		if !(r.Romance >= RomCourting && r.Romance <= RomMarried) || n.Spouse != 0 && n.Spouse != p.ID {
			r.Aff = math.Max(-100, r.Aff-6)
			n.Remember(w, MemInsult, p.ID, 0.4, "tried to kiss me")
			return fn + " steps back sharply. \"Whoa! No.\""
		}
		both(AnHug, 1.4)
		w.Emit(t.Map, PHeart, t.X, t.Y-30, 0, 3, 0)
		if n.KissDay != today {
			n.KissDay = today
			r.Attract = math.Min(100, r.Attract+3)
			r.Aff = math.Min(100, r.Aff+2)
		}
		return fn + " kisses you back."
	case GCelebrate:
		if w.moodAt(p).festive || n.Bright > 0.3 || r.Aff >= 30 {
			both(AnCheer, 1.6)
			n.Needs[NFun] = math.Min(100, n.Needs[NFun]+8)
			return fn + " cheers with you. \"Hurrah!\""
		}
		return fn + ": \"Celebrate what, exactly?\""
	}
	return ""
}

// GestureMenu: everything you can do with your body, on shelves, with
// four quick slots.
type GestureMenu struct {
	l   list
	tab int
	ids []Gesture
	msg string
}

func (m *GestureMenu) Name() string { return "gesture" }

func (m *GestureMenu) Update(g *Game) bool {
	in := g.In
	w := g.W
	p := w.Player
	if in.Pressed(e.AGesture) {
		in.Consume(e.AGesture)
		return true
	}
	if in.Pressed(e.ARight) {
		m.tab = (m.tab + 1) % len(emoteTabs)
		m.l.sel, m.l.top = 0, 0
	}
	if in.Pressed(e.ALeft) {
		m.tab = (m.tab - 1 + len(emoteTabs)) % len(emoteTabs)
		m.l.sel, m.l.top = 0, 0
	}
	m.ids = append(m.ids[:0], emoteTabs[m.tab].List...)
	if emoteTabs[m.tab].Name == "Dance" {
		d := w.dancesOf(p)
		for i := range danceStyles {
			if knows(d, danceStyles[i].Key) {
				m.ids = append(m.ids, NumEmotes+Gesture(i))
			}
		}
		m.ids = append(m.ids, GDanceWith)
	}
	m.l.items = m.l.items[:0]
	for _, id := range m.ids {
		label := emoteName(id)
		if i := int(id - NumEmotes); i >= 0 && i < len(danceStyles) {
			label = fmt.Sprintf("%s (%.0f%%)", label, w.dancesOf(p)[danceStyles[i].Key]*100)
		}
		if p.P != nil && quickSlot(p.P, id) >= 0 {
			label = fmt.Sprintf("%s  [%d]", label, quickSlot(p.P, id)+1)
		}
		m.l.items = append(m.l.items, label)
	}
	snow := m.tab == 0 && w.snowy(p)
	if snow {
		m.l.items = append(m.l.items, "Throw a snowball")
	}
	yield := p.Cb.Spar != nil
	if yield {
		m.l.items = append(m.l.items, "Yield the bout")
	}
	// the quick slots, and pinning to them
	for _, r := range in.Text {
		switch {
		case r >= '1' && r <= '4' && p.P != nil:
			if i := int(r - '1'); i < len(p.P.EmoteQuick) {
				m.perform(g, Gesture(p.P.EmoteQuick[i]))
				return true
			}
		case r == 'p' || r == 'P':
			if m.l.sel < len(m.ids) && p.P != nil {
				togglePin(p.P, m.ids[m.l.sel])
			}
		}
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = ScreenW/2+52, 166, 150, 13, 10
	c := m.l.update(g)
	if c == -2 {
		return true
	}
	if snow && c == len(m.ids) {
		w.ThrowSnowball(p, nil)
		return true
	}
	if yield && c == len(m.l.items)-1 {
		w.Toast(w.YieldBout(p), 0xe0d0c0)
		return true
	}
	if c >= 0 && c < len(m.ids) {
		m.perform(g, m.ids[c])
		return true
	}
	return false
}

func (m *GestureMenu) perform(g *Game, gs Gesture) {
	w := g.W
	p := w.Player
	if i := int(gs - NumEmotes); i >= 0 && i < len(danceStyles) {
		w.Toast(w.Dance(p, danceStyles[i].Key), 0xe0d0c0)
		return
	}
	if gs == GRelieve {
		w.Toast(w.RelieveHere(p), 0xe0d0b0)
		return
	}
	if gs == GFoul {
		w.Toast(w.FoulTarget(p), 0xffb0a0)
		return
	}
	switch gs {
	case GSitHere:
		w.Toast(w.SitHere(p), 0xe0e0d0)
		return
	case GLieHere:
		o, msg := w.LieHere(p)
		w.Toast(msg, 0xe0e0d0)
		if o != nil {
			g.UI.open(&SleepMenu{Bed: o})
		}
		return
	case GSky:
		w.Toast(w.SkyView(p), 0xd0e0ff)
		return
	case GFaithHouse:
		w.Toast(w.RaiseFaithHouse(), 0xd0c8f0)
		return
	}
	if physical(gs) {
		t := w.gestureTarget(p)
		if t == nil {
			w.Toast("Nobody close enough. Stand by someone, facing them.", 0xe0e0e0)
			return
		}
		if msg := w.withSomeone(p, t, gs); msg != "" {
			w.Toast(msg, 0xe0d0c0)
		}
		return
	}
	w.Gesture(p, gs)
}

func quickSlot(p *PlayerData, g Gesture) int {
	for i, q := range p.EmoteQuick {
		if Gesture(q) == g {
			return i
		}
	}
	return -1
}

func togglePin(p *PlayerData, g Gesture) {
	if i := quickSlot(p, g); i >= 0 {
		p.EmoteQuick = append(p.EmoteQuick[:i], p.EmoteQuick[i+1:]...)
		return
	}
	if len(p.EmoteQuick) >= 4 {
		p.EmoteQuick = p.EmoteQuick[1:]
	}
	p.EmoteQuick = append(p.EmoteQuick, int(g))
}

func (m *GestureMenu) Draw(g *Game, fb *Img) {
	x := ScreenW/2 + 40
	h := 52 + min(len(m.l.items), m.l.max)*13 + 18
	panel(fb, x, 122, 174, h)
	fb.Text(x+12, 128, "Actions and emotes", uiSel, 1)
	fb.Text(x+12, 140, "< "+emoteTabs[m.tab].Name+" >", uiInk, 1)
	q := "Quick:"
	if p := g.W.Player.P; p != nil {
		for i, id := range p.EmoteQuick {
			q += fmt.Sprintf(" %d %s", i+1, emoteName(Gesture(id)))
		}
		if len(p.EmoteQuick) == 0 {
			q += " (P pins one)"
		}
	}
	fb.Text(x+12, 152, clipText(q, 160), uiInk2, 1)
	m.l.draw(fb, uiInk)
	foot := "P pin · 1-4 quick · left/right shelf"
	if m.tab == 2 {
		foot = "Face the person you mean"
	}
	fb.Text(x+12, 122+h-14, foot, uiInk2, 1)
}

// clipText: shorten to fit a width in pixels (5 per letter).
func clipText(s string, wpx int) string {
	n := wpx / 5
	if len(s) <= n {
		return s
	}
	return s[:max(0, n-1)] + "~"
}

// ---- what people do on their own

// ambientGesture: now and then, a body says how someone is.
func (w *World) ambientGesture(a *Actor) {
	n := a.NPC
	if n == nil || a.Sleeping || a.KO || a.Seat != nil && a.Seat.Kind != OBench || a.AnimLock > 0 || a.Moving || w.Clock-n.gestT < 25 {
		return
	}
	r := w.amb()
	play := func(an Anim, d float64) {
		a.PlayAnim(an, HNone, d)
		n.gestT = w.Clock + r.Float()*20
	}
	outdoor := a.Map == w.Over && w.BuildingAt(a.Map, a.X, a.Y) == nil
	h := w.Hour()
	switch {
	case w.wolvesNear(a):
		play(AnFear, 1.6)
		if a.BubbleT <= 0 {
			a.Say(pickAmb(w, "W-wolves!", "Did you hear that?"), 2)
		}
	case n.StretchDay != w.Day()+1 && h >= 5 && h < 11:
		n.StretchDay = w.Day() + 1
		play(AnStretch, 1.6) // up and about
	case n.Needs[NEnergy] < 22 && r.Chance(0.3):
		play(AnYawn, 1.4)
	case n.Low > 0.7 && w.BuildingAt(a.Map, a.X, a.Y) == n.Home && n.Home != nil && r.Chance(0.15):
		play(AnCry, 3)
		w.EmitAmb(a.Map, PSplash, a.X, a.Y-20, 2, 3, 0x90c0ff)
	case outdoor && w.Season() == 3 && (w.IsNight() || w.Weather.Raining()) && r.Chance(0.25):
		play(AnShiver, 1.4)
	case outdoor && w.hot() && n.Act != nil && n.Act.Kind == ActWork && r.Chance(0.2):
		play(AnWipeBrow, 1.2)
	case n.Conv != nil && n.Emo.Happy > 0.5 && r.Chance(0.2):
		play(AnSmile, 1.2)
	// what they feel shows, of its own accord
	case w.Clock-n.misT < 3 && n.misT > 0:
		if r.Chance(0.5) {
			play(AnConfused, 1.4)
		} else {
			play(AnShrug, 1.2)
		}
	case n.Emo.Anger > 0.55 && r.Chance(0.3):
		if r.Chance(0.5) {
			play(AnAngry, 1.4)
		} else {
			play(AnCrossArms, 2)
		}
		if a.BubbleT <= 0 && r.Chance(0.3) {
			a.Say(pickAmb(w, "Hmph.", "Of all the...", "*mutters*"), 1.8)
		}
	case n.Emo.Stress > 0.8 && n.Act != nil && n.Act.Kind == ActWork && r.Chance(0.2):
		play(AnFacepalm, 1.4)
		if a.BubbleT <= 0 && r.Chance(0.4) {
			a.Say("*groans*", 1.5)
		}
	case n.Emo.Embarrass > 0.4 && r.Chance(0.3):
		play(AnShy, 1.6)
	case (n.Emo.Fear > 0.5 || n.Emo.Stress > 0.6) && r.Chance(0.2):
		play(AnNervous, 1.6)
	case n.Emo.Sad > 0.55 && r.Chance(0.15):
		if r.Chance(0.5) {
			play(AnSad, 2)
		} else {
			play(AnSigh, 1.4)
		}
	case n.Emo.Suspicion > 0.6 && r.Chance(0.15):
		play(AnCrossArms, 2)
	case n.Emo.Confidence > 0.75 && n.Emo.Happy > 0.6 && r.Chance(0.1):
		play(AnProud, 1.6)
	}
}

// wolvesNear: something dangerous close enough to start at.
func (w *World) wolvesNear(a *Actor) bool {
	for _, b := range w.Actors {
		if b.Mon != nil && !b.Removed && b.Map == a.Map && dist(b.X, b.Y, a.X, a.Y) < 8*TS {
			return true
		}
	}
	return false
}
