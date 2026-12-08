package game

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

const (
	StTitle = iota
	StCreate
	StPlay
)

// Game is the whole application: menus, the running world and the UI.
type Game struct {
	// RenderAlpha: how far between the last two ticks the frame being
	// drawn falls (0..1), set by the platform from its clock; Interp says
	// it's doing so. Without it frames show the latest tick (interp.go).
	RenderAlpha          float64
	Interp               bool
	camPrev              Camera // the camera as the tick began (interp.go)
	frames               frameLog
	camPrevOK            bool
	FastMult             int // world speed while you play (1, 2 or 4)
	histYears            int // how long the realm runs before a new game
	routine              *Routine
	routineReport        string // how the last one went
	skipInterruptible    bool
	watch                *skipState
	quietFrame           bool    // no window was open as this frame began (Enter may open the speech bar)
	presence             bool    // the Presence gift is open this frame
	accusing             *Actor  // a villager the player is about to accuse
	photo                bool    // photo mode: no HUD
	photoT               float64 // how long the photo-mode hint still shows
	W                    *World
	In                   *e.Input
	keyLog               []KeyEvent // the last keys pressed and what came of them (controls.go)
	idleT                float64    // seconds the player has stood still (for the key hints)
	Mix                  *e.Mixer
	Set                  *Settings
	Cam                  Camera
	R                    *Renderer
	Time                 float64
	State                int
	UI                   *UI
	Quit                 bool
	SaveDir              string
	Headless             bool
	menuW                *World
	menuCam              Camera
	menuViews            []*Map // the title's scenes: places of a world (WORLD BIRTH §12)
	skipTo               float64
	sfxRng               *e.Rand // which variant of a sound, at what pitch: not the world's dice
	skipMsg              string
	skipDone             func()
	fade                 float64
	Applied              bool
	stepT                float64
	ms                   musicState // what the ear knows (acoustics.go)
	tipT                 int        // frames, for first-time tips (accessibility.go)
	overlay              int        // SIN's overlay (sin_more.go)
	FPS                  float64
	Slot                 int
	interact             *Interactable
	lookX, lookY         float64 // a baby looking about from where they're held (infant_play.go)
	fishT                float64
	fight                *fishFight // a bite to strike, or a fish on the line (fight.go)
	koT                  float64
	portalCD             float64
	Shot                 bool
	tutorial             float64
	grip                 *gripState
	gripHint             string
	undo, redo, timeline []*snapshot
	undoUsed             bool
	timelineInTests      bool
	observe              *Actor
	reality              string
	freecam              bool
	Sin                  *SinUI
}

func NewGame(set *Settings, saveDir string, mix *e.Mixer) *Game {
	initAudio()
	g := &Game{In: &e.Input{}, Mix: mix, Set: set, R: &Renderer{}, SaveDir: saveDir}
	g.UI = newUI(g)
	g.applyAudioSettings()
	g.toTitle()
	return g
}

func (g *Game) applyAudioSettings() {
	if g.Mix == nil {
		return
	}
	applyContrast(g.Set.HighContrast)
	g.Mix.Master = float32(g.Set.Master)
	g.Mix.Music = float32(g.Set.Music)
	g.Mix.Sfx = float32(g.Set.Sfx)
	g.Mix.Amb = float32(g.Set.Amb)
}

func (g *Game) toTitle() {
	g.State = StTitle
	if g.menuW == nil {
		w := GenerateWorld(1234)
		w.SpawnRoster()
		BakeGround(w.Over)
		// a hidden observer stands in for the player on the title screen
		p := &Actor{ID: w.NewID(), Name: "", Kind: KPlayer, Map: w.Over, P: NewPlayerData(), Inv: NewInv(), Ghost: true}
		p.X, p.Y = tileCenter(60, 44)
		p.Sheet = nil
		p.P.Suppress = true
		p.Removed = true
		w.Player = p
		w.Clock = 17.5 * 60
		w.DayLen = 24 * 60
		g.menuW = w
		g.menuCam = Camera{Zoom: 1, TZoom: 1}
		g.menuViews = titleViews(w)
	}
	g.W = g.menuW
	g.W.applySeason(true)
	g.Cam = g.menuCam
	g.UI.reset()
	g.UI.open(&TitleMenu{})
	if g.Mix != nil {
		g.Mix.PlayMusic(Tracks["title"])
	}
}

// StartNew begins a new game from character creation.
func (g *Game) StartNew(name string, pd *PlayerData, seed uint64) {
	w := GenerateWorld(seed)
	w.Prehistory(g.histYears) // the realm's decades before you arrive
	w.SpawnRoster()
	for _, m := range w.MapList {
		BakeGround(m)
	}
	w.Clock = 6.5 * 60
	w.DayLen = g.Set.DayLen * 60
	p := w.NewPlayer(name, pd)
	if pd.Age == 0 {
		pd.Age = 18
	}
	w.StarterKit(p)
	w.applyRaceAttitudes()
	startMsg := g.applyStart(w, p)
	g.attach(w)
	g.State = StPlay
	g.UI.reset()
	g.fade = 1
	g.tutorial = 1
	controls := keyText("\n\n{Move} move · {Interact} interact · {Attack} attack · {Dodge} dodge · {Move2} magic · {Inventory} inventory · {Journal} journal · {Time} time · {Map} map · {Menu} menu")
	controls = strings.Replace(controls, "{Move}", keyOf(e.AUp)+keyOf(e.ALeft)+keyOf(e.ADown)+keyOf(e.ARight), 1)
	if startMsg != "" {
		w.Toast("Day 1. "+StartNames[pd.Start]+".", 0xffe0a0)
		g.UI.Say(nil, "", startMsg+controls)
		return
	}
	w.Toast("Day 1. You wake in a rented room above the Gilded Kettle.", 0xffe0a0)
	g.UI.Say(nil, "", "You arrived in Thistledown late last night, with a letter for the Wardens in your pack. Downstairs, the tavern is already stirring."+controls)
}

func (g *Game) attach(w *World) {
	g.W = w
	w.ensureCommonStall()
	// goods the store took up after a save was made
	if b := w.BuildingByKind(BStore); b != nil && b.StockTarget != nil {
		for id, n := range map[ItemID]int{IJournal: 2, IArrow: 30} {
			if b.StockTarget[id] == 0 {
				b.StockTarget[id] = n
			}
		}
	}
	w.applyIce()
	w.applyFlood()
	w.ducksDay()
	w.applySeason(true)
	w.syncHomeFire()
	w.syncApples()
	w.applyHay()
	w.refreshYoung()
	w.ecoDay()
	w.clearShopFloors()
	w.syncLamps()
	w.Sfx = g.playSfx
	g.Cam = Camera{Zoom: 1, TZoom: 1}
	g.R = &Renderer{}
}

func (g *Game) WantsQuit() bool { return g.Quit }

// Update runs one fixed 1/60 s tick.
func (g *Game) Update() {
	dt := 1.0 / 60
	g.snapshotMotion() // where everything was, for frames drawn before the next tick
	g.Time += dt
	in := g.In
	curSet = g.Set
	if g.W != nil {
		g.W.NoSpread = !g.Set.FireSpread
	}
	defer in.EndTick()
	defer g.logKeys(g.watchKeys()) // runs before EndTick: what each key did
	if g.fade > 0 {
		g.fade = math.Max(0, g.fade-dt*1.5)
	}
	if g.photoT > 0 {
		g.photoT -= dt
	}
	switch g.State {
	case StTitle:
		g.W.Step(dt)
		g.menuCam.Zoom = 1
		g.menuCam.X = 60*TS + math.Sin(g.Time*0.05)*14*TS
		g.menuCam.Y = 40*TS + math.Cos(g.Time*0.04)*6*TS
		if len(g.menuViews) > 0 && g.W.Player != nil {
			// the world's places in turn: a city's streets, a village's
			// lanes, a valley (none of them anyone's birthplace)
			m := g.menuViews[int(g.Time/titleSceneSecs)%len(g.menuViews)]
			if g.W.Player.Map != m {
				g.W.Player.Map = m
				g.fade = 1
			}
			if m != g.W.Over {
				g.menuCam.X = float64(m.W/2*TS) + math.Sin(g.Time*0.05)*float64(m.W/4*TS)
				g.menuCam.Y = m.townSpawn[1] - 3*TS + math.Cos(g.Time*0.04)*2*TS
			}
			g.W.Player.X, g.W.Player.Y = g.menuCam.X, g.menuCam.Y
		}
		if g.fade > 0 {
			g.fade = math.Max(0, g.fade-dt*1.5)
		}
		g.Cam = g.menuCam
		g.UI.Update()
		return
	case StCreate:
		g.UI.Update()
		return
	}
	w := g.W
	// time skipping (sleep, jail, recovery): run the simulation fast
	if g.skipTo > 0 {
		for i := 0; i < 240 && w.Clock < g.skipTo; i++ {
			w.Step(dt)
			if i%30 == 29 && g.checkSkipInterrupt() {
				return
			}
		}
		if w.Clock >= g.skipTo {
			g.skipTo = 0
			g.skipInterruptible = false
			if g.skipDone != nil {
				g.skipDone()
			}
			g.fade = 1
		}
		return
	}
	g.routineTick()
	if g.skipTo > 0 {
		return
	}
	g.departureTick()
	w.CaptionsOn = g.Set.Captions
	if w.earlyYearsDue() && g.UI.top() == nil {
		g.UI.open(&EarlyYearsMenu{}) // a newborn's first years, before anything else
	}
	for _, msg := range w.pendingMsgs {
		g.UI.Say(nil, msg[0], msg[1])
	}
	w.pendingMsgs = nil
	if w.PlayerJustDied {
		w.PlayerJustDied = false
		g.UI.reset()
		g.UI.open(&DeathMenu{})
	}
	if g.Set.SurvivalSet {
		w.Survival = g.Set.Survival
	} else {
		w.Survival = 1
	}
	if g.Set.BodyPaceSet {
		w.BodyPace = g.Set.BodyPace
	} else {
		w.BodyPace = 2
	}
	w.Density = densityFor(g.Set.Population)
	bigText = g.Set.TextScale >= 2
	if w.Admin == nil {
		w.Admin = &AdminState{}
	}
	g.quietFrame = !g.UI.Modal()
	if o := w.pendingSign; o != nil && !g.UI.TopIs("sign") {
		w.pendingSign = nil
		g.UI.open(&SignMenu{Obj: o}) // letter the sign just put up
	}
	hadPanel := g.UI.Modal()
	g.UI.Update()
	modal := g.UI.Modal()
	if hadPanel && !modal {
		g.spendKeys() // the key that closed a panel goes no further
	}
	if w.Hitstop > 0 {
		w.Hitstop--
		return
	}
	if g.In.Pressed(e.AConsole) && !g.UI.TopIs("sin") && !g.UI.TopIs("sinkey") {
		g.In.Consume(e.AConsole)
		g.openSin()
		modal = g.UI.Modal()
	}
	if !modal || g.UI.TopIs("dialogue") || g.UI.TopIs("wheel") || g.UI.TopIs("build") {
		if !g.UI.Paused() {
			if w.Possessed != nil {
				g.updatePossessed(dt)
			} else {
				g.updatePlayer(dt, modal)
			}
			w.Step(dt)
			g.fastForward(dt)
			g.babySleepsOn(dt) // a sleeping baby's hours go by faster (BIRTH §36)
			if k := w.Admin.SimSpeed; k > 1 {
				steps := int(math.Min(k-1, 9))
				sdt := dt * (k - 1) / float64(steps)
				for i := 0; i < steps; i++ {
					w.Step(sdt)
				}
			}
			p := w.Player
			if w.Admin.On(CheatInfMana) {
				p.MP = p.MaxMP
			}
			if w.Admin.On(CheatInfStamina) {
				p.St = p.MaxSt
			}
			if w.Admin.On(CheatGod) && p.HP < p.MaxHP*0.5 {
				p.HP = p.MaxHP
			}
			g.updateCamera(dt)
			g.updateFades(dt)
			g.keepTimeline()
		}
	}
	if !modal && w.Crime.Arrest != nil && w.Crime.Jailed <= 0 {
		g.UI.open(&ArrestMenu{})
	}
	if w.Crime.Jailed > 0 && g.skipTo == 0 && !g.UI.TopIs("prison") && !g.UI.TopIs("talk") && !g.UI.TopIs("dialogue") {
		g.UI.open(&PrisonMenu{})
	}
	g.updateMusic()
	forgivingTiming = g.Set.SimpleTiming
	g.tipTick()
	if g.Mix != nil {
		duck := g.ms.gain // a musician as far off as they are (acoustics.go)
		if g.UI.Paused() {
			duck *= 0.4
		}
		g.Mix.MusicDuck = duck
	}
}

// SkipTime fast-forwards the world (the screen fades and the clock spins).
func (g *Game) SkipTime(to float64, msg string, done func()) {
	g.skipTo = to
	g.skipMsg = msg
	g.skipDone = done
}

// Step advances everything in the world that doesn't need input.
func (w *World) Step(dt float64) {
	w.Tick++
	dm := w.gameMinutes(dt)
	if w.Admin != nil && w.Admin.TimeFrozen {
		dm = 0
	}
	day := w.Day()
	hour := int(w.Hour())
	w.Clock += dm
	if w.Day() != day {
		w.newDay()
	}
	if int(w.Hour()) != hour && int(w.Hour()) == 18 {
		w.forecastNotice()
	}
	if int(w.Hour()) != hour && int(w.Hour()) == 8 {
		w.postMorning()
		w.marketMorning()
	}
	if int(w.Hour()) != hour {
		w.dressForWeather()
		w.guestDay()
		w.recoveryHour()  // a friend goes for the fallen's things (remains_recover.go)
		w.lostHour()      // and whoever comes on the lost finds them (remains_lost.go)
		w.rainButtsHour() // the rain fills the butts (water_vessels.go)
		w.huntsHour()     // and the Wardens after anything loose (loosehunt.go)
	}
	if int(w.Hour()) != hour && int(w.Hour()) == 9 {
		w.happeningsDay()
	}
	if int(w.Hour()) != hour && int(w.Hour()) == 14 {
		w.grandparentsVisit() // a grandparent comes round of a rest day (grandvisit.go)
	}
	if int(w.Hour()) != hour && int(w.Hour()) == 6 {
		w.crowsDay()         // first light
		w.birdCagesDay()     // kept birds fed, or a new one in after the seed (birdcage.go)
		w.birdCagesMorning() // and they sing
	}
	if int(w.Hour()) != hour && int(w.Hour()) == 7 {
		w.childMorning()
		w.courtNews()    // a royal child hears the court's talk (royals.go)
		w.siblingsDay()  // and brothers and sisters (siblings.go)
		w.mourningDay()  // and a child missing someone (childgrief.go)
		w.keepsakesDay() // and keepsakes let go (keepsakes.go)
	}
	if int(w.Hour()) != hour && w.Player != nil && w.Player.Name != "" {
		w.scanForRequests()
	}
	w.updateWeather(dm)
	if w.Season() == 3 || w.Weather.ForceSnow {
		w.Weather.Snow = w.Weather.Rain
	} else {
		w.Weather.Snow = 0
	}
	if w.Player != nil && w.Player.Name != "" {
		w.updatePlayerPassive(dt)
	}
	w.updateHops(dt)
	w.updateHorses(dt)
	w.updatePets(dt)
	w.cartTrade(dm)
	w.updateWildlife(dt)
	w.updateBugs(dt)
	w.updateHawk(dt)
	w.updateSnowballs(dt)
	w.updatePrints(dm)
	if w.thunderIn > 0 {
		if w.thunderIn -= dt; w.thunderIn <= 0 {
			w.Shake = math.Max(w.Shake, 2)
			if w.Sfx != nil {
				w.Sfx("thunder", 0, 0, nil, 0.8)
			}
			w.caption("thunder", nil)
		}
	}
	w.updateBreath(dt)
	w.updateDrips(dt)
	w.arrowsTick(dt)
	w.brawlTick()
	if int(w.Clock/10) != int((w.Clock-dm)/10) {
		w.brawlCheck()
	}
	if int(w.Clock/15) != int((w.Clock-dm)/15) {
		w.bugsAbout()
	}
	if int(w.Clock) != int(w.Clock-dm) {
		w.stallTick()
		w.updateCarcasses(1)
		w.moonHowls()
		w.updateCrows()
		w.updateCampfires(1)
		w.approachTick()
		w.nightSounds()
		w.spoilTick()
		w.homeFireTick()
		w.lampTick()
		w.crierTick()
		w.sheepTick()
		w.geeseTick()
		w.keepWormsUp()
		w.wormTick()
		w.birdsongTick()
		w.smellTick()
		w.fluxTick()
		w.meetingsTick()
		w.pilgrimTick()
		w.cuddleTick()
		w.careTick() // little ones' needs, crying and who comes (infancy.go)
		w.outingTick()
		w.rememberPlaceTick()
		w.schoolRun()
		w.lessonTick()
		w.helpTick()
		w.apprenticeTick() // your apprenticeship (apprentice_player.go)
		w.magicSkyTick(1)  // weather magic made fades (threads_fx.go)
		w.npcMagicMinute()
		w.lawMinute()
		w.hearingTick()
		if int(w.Clock)%10 == 0 {
			w.minderCheck()
			w.offerTick() // a parent's offer to play (family_time.go)
		}
		w.hawkMinute()
		w.huntsMinute() // hunters closing on a loose animal (loosehunt.go)
		if int(w.Clock)%60 == 0 {
			w.birdFoodTick()
		}
		w.longnightTick()
		w.floodTick()
		w.taleTick()
		w.fishRising()
		w.cageTick()
		w.glimmerdaceGlow()
		w.serviceTick()
		w.picnicTick()
		w.heatTick()
		w.derbyTick()
		w.tourneyTick()
		w.auctionTick()
		w.joinGathering()
		w.childTick()
		w.hayTick()
		w.midsummerTick()
		w.galeTick()
		w.watchTick()
		w.grinderTick()
		w.hedgehogTick()
		w.happeningTick()
		w.swallowsTick()
		w.ecoTick()
	}
	w.ceremoniesTick()
	w.mootTick()
	w.justiceTick()
	w.demoTick()
	w.updateRare(dt)
	w.updateRace(dt)
	for i := 0; i < len(w.Captions); i++ {
		w.Captions[i].T -= dt
		if w.Captions[i].T <= 0 {
			w.Captions = append(w.Captions[:i], w.Captions[i+1:]...)
			i--
		}
	}
	w.updateNPCs(dt)
	w.raceTick(dt)  // the Harvest Gallop, after the riders have moved (horserace.go)
	w.tiltTick(dt)  // and the lists (tilt.go)
	w.shoveTick(dt) // and the chalk circle (shove.go)
	w.followCarriers(dt)
	w.pillionTick(dt)   // whoever rides behind someone (ride_double.go)
	w.npcRidersTick(dt) // a villager's mount goes where they ride her (ride_family.go)
	w.snoringTick()     // and sleepers who snore, near you (snoring.go)
	w.heldPlayerTick()  // kept from home: the door, and slipping out (taken.go)
	w.updateMonsters(dt)
	w.updateProjectiles(dt)
	w.fxTick(dt) // what magic is doing to people (threads.go)
	w.updateFires(dt)
	w.updateParticles(dt)
	w.liveBirdsStep(dt)
	w.flushBirdNotes()
	if w.Player != nil && w.Player.Name != "" {
		w.updateCrime(dt)
		w.checkBoss()
	}
	w.updateWorldRhythm(dm)
	w.Flash = math.Max(0, w.Flash-dt*4)
	for _, m := range w.MapList {
		if m != w.Player.Map && w.Tick%8 != 0 {
			continue
		}
		for _, o := range m.Objects {
			if o.AnimRate > 0 {
				o.Anim += dt * o.AnimRate * (0.6 + w.Weather.Wind)
			}
			if o.HitT > 0 {
				o.HitT -= dt
			}
		}
	}
	k := 0
	for _, f := range w.Floaters {
		f.Life -= dt
		f.Y -= dt * 24
		if f.Life > 0 {
			w.Floaters[k] = f
			k++
		}
	}
	w.Floaters = w.Floaters[:k]
	k = 0
	for _, t := range w.Messages {
		t.T -= dt
		if t.T > 0 {
			w.Messages[k] = t
			k++
		}
	}
	w.Messages = w.Messages[:k]
}

func (w *World) updatePlayerPassive(dt float64) {
	a := w.Player
	if a.HurtT > 0 {
		a.HurtT -= dt
	}
	if a.Iframe > 0 {
		a.Iframe -= dt
	}
	if a.AnimLock > 0 {
		a.AnimLock -= dt
	}
	a.AnimT += dt
	a.trackStride()
	if a.BubbleT > 0 {
		a.BubbleT -= dt
	}
	w.updatePlayerStats(a, dt)
	w.updatePlayerNeeds(a, w.gameMinutes(dt))
	w.updateRacePower(a, dt)
	w.updateWarmth(a, w.gameMinutes(dt))
	w.updateDrink(a, w.gameMinutes(dt))
	if a.P.Snap == nil {
		w.snapDay()
	}
	w.updateInjuries(a, dt, w.gameMinutes(dt))
	if w.Tick%30 == 0 {
		w.checkRelics()
		w.playerExposure(30 * dt)
		w.raceRegen(w.Player, 30*dt)
	}
}

func (g *Game) updatePlayer(dt float64, modal bool) {
	w := g.W
	a := w.Player
	in := g.In
	if !modal && g.universalKeys() {
		return // the journal, the map, the time, pause: at any age, in any state (controls.go)
	}
	if a.Moving || modal {
		g.idleT = 0
	} else {
		g.idleT += dt
	}
	if a.KO {
		a.KOT -= dt
		if a.KOT <= 0 && g.skipTo == 0 {
			g.recoverFromKO()
		}
		return
	}
	if w.infantPlayer() {
		g.updateInfant(dt, modal) // a baby's own actions (infant_play.go)
		return
	}
	if a.hasFx("stone") {
		a.Moving = false // turned to stone by the Law of Truth: nothing moves until it passes
		return
	}
	if !modal {
		g.youngLimits(a) // what a growing body can't do yet (lifestage.go)
	}
	w.applyKnockback(a, dt)
	w.spentTick(a, dt)
	g.presence = w.presenceDrain(a, dt)
	if modal {
		if a.Seat == nil {
			a.SetAnim(AnIdle, HNone)
		}
		return
	}
	g.portalCD -= dt
	// carrying and gripping
	g.updateGrip(dt)
	if g.grip != nil {
		return
	}
	if a.Hauling != nil && in.Pressed(e.AAttack) {
		in.Consume(e.AAttack)
		w.DropProp(a, true)
		return
	}
	// combat and casting first (not with your arms full)
	if carryingLittle(a) && (in.Pressed(e.AAttack) || in.Pressed(e.ACast) || in.Pressed(e.ACast2) || in.Pressed(e.ACast3) || in.Pressed(e.ABlock)) {
		in.Consume(e.AAttack)
		in.Consume(e.ACast)
		in.Consume(e.ACast2)
		in.Consume(e.ACast3)
		in.Consume(e.ABlock)
		w.Toast("Your arms are full. Set them down first ({Grip}).", 0xe0d0b0)
	}
	g.updatePlayerCombat(a, dt)
	busy := a.Cb.AtkT > 0 || a.Cb.Dodge > 0 || a.Cb.Charging || a.Cb.Stun > 0 || a.hopDur > 0 || a.InTree != 0
	if in.Pressed(e.AJump) {
		in.Consume(e.AJump)
		msg := ""
		if a.InTree != 0 {
			msg = w.JumpFromTree(a)
		} else if !busy {
			msg = w.Jump(a, in.Held(e.ARun))
		}
		if msg != "" {
			w.Toast(msg, 0xd0e0c0)
		}
	}
	if in.Pressed(e.ACast) || in.Pressed(e.ACast2) || in.Pressed(e.ACast3) {
		// the three moves of your power (threads.go): N the first, Q the
		// second, F the third
		k := 2
		if in.Pressed(e.ACast2) {
			k = 3
		} else if in.Pressed(e.ACast3) {
			k = 1
		}
		g.castMoveAimed(k) // aimed by the mouse, or the way you face (magic_ui.go)
	}
	if rider := upWithSomeone(a); rider != nil {
		// up on a horse with a parent: you go where they ride (ride_family.go)
		a.Moving = false
		g.interact = nil
		if in.Pressed(e.AInteract) {
			in.Consume(e.AInteract)
			w.askToGetDown(a, rider)
		}
		return
	}
	// movement
	mx, my := in.MoveVector()
	moving := (mx != 0 || my != 0) && !busy && !a.Cb.Block
	w.mireStep(a, dt, moving, moving && in.Held(e.ARun))
	a.Moving = false
	if g.fight != nil {
		g.interact = nil
		g.updateFight(dt)
		return
	}
	if g.fishT > 0 {
		g.interact = nil // the rod's in your hands
		g.fishT -= dt
		a.SetAnim(AnFish, HRod)
		simple := g.Set == nil || g.Set.SimpleFishing
		if moving || in.Pressed(e.ACancel) {
			g.fishT = 0
		} else if g.fishT <= 0 {
			if w.legendBites(a) {
				if simple {
					w.landLegend(a)
					logCatch(a, ILegendPike, 1)
					w.derbyCatch(a, ILegendPike, w.fishWeight(ILegendPike))
					w.Sound("splash", a)
				} else {
					tx, ty, _ := w.fishTileAhead(a)
					g.startBite(a, FishCast{Region: -1}, tx, ty, INone, -1)
				}
				return
			}
			// your bait on the hook; what bites is one of the fish living
			// in the water you cast into
			bait := w.baitOn(a)
			if simple {
				if w.resolveCast(a, bait) != INone {
					w.Sound("splash", a)
				}
			} else if c, tx, ty, fi := w.biteFor(a, bait); fi >= 0 {
				g.startBite(a, c, tx, ty, bait, fi)
			}
		}
		return
	}
	if moving {
		if a.Seat != nil {
			w.StandUp(a)
		}
		l := math.Hypot(mx, my)
		if l > 1 {
			mx, my = mx/l, my/l
		}
		mx, my = veer(a.P, g.Time, mx, my)
		w.stumble(a, dt)
		speed := a.Speed
		running := in.Held(e.ARun) && a.St > 1 && !a.P.Sneaking && w.can(a, CapRun)
		if running {
			speed *= 1.6
			a.St = math.Max(0, a.St-dt*14*stickEase(a))
		}
		if a.Cb.Slow > 0 {
			speed *= 0.6
		}
		if wp := w.weaponOf(a); a.Cb.AtkT > 0 || drawingBow(a, wp) {
			speed *= moveFactor(wp, drawingBow(a, wp))
		}
		speed *= a.P.NeedSpeed() * a.P.SickSpeed() * a.P.DrinkSpeed() * a.P.ReliefSpeed()
		if a.P.Sneaking {
			speed *= 0.5
		}
		if a.P.powerActive(Human) {
			speed *= 1.3
		}
		if len(a.Fx) > 0 {
			speed *= fxSpeed(a) // haste, roots, weight (threads.go)
		}
		if a.Riding != nil {
			speed = a.Speed * w.mountPace(a, running) // the mount does the work
			if running {
				a.St = math.Min(a.MaxSt, a.St+dt*14) // and the running
			}
			w.mountTick(a, dt, running)
		}
		if a.P.Injury.Leg > 0 {
			speed *= 0.7
		}
		speed *= a.mireSpeed() * w.mudSpeed(a)
		if a.CarryingActor != nil || a.Hauling != nil {
			speed *= w.carrySpeed(a)
		}
		speed *= waterLoad(a) // full buckets and jars are heavy (water_vessels.go)
		if a.P.Equip[SlotBody] == IPlateArmour {
			speed *= 0.92
		}
		if a.P.Equip[SlotNeck] == IRelicHarp {
			speed *= 1.2
		}
		if w.Admin.On(CheatInfStamina) {
			a.St = a.MaxSt
		}
		if w.Admin != nil && w.Admin.SpeedMul > 0 {
			speed *= w.Admin.SpeedMul
		}
		saved := a.Ghost
		if w.Admin.On(CheatNoClip) || w.Admin.On(CheatFlight) {
			a.Ghost = true
			a.X += mx * speed * dt
			a.Y += my * speed * dt
			a.X = e.Clamp(a.X, 4, float64(a.Map.W*TS-4))
			a.Y = e.Clamp(a.Y, 4, float64(a.Map.H*TS-4))
		} else {
			w.movePlayer(a, mx*speed*dt, my*speed*dt)
		}
		a.Ghost = saved
		a.Moving = true
		a.Running = running
		if !in.UsingMouse || !a.Cb.Block {
			a.Dir = dirFromVec(mx, my)
			a.AimX, a.AimY = mx/math.Max(l, 1), my/math.Max(l, 1)
		}
		a.stepT -= dt
		if a.stepT <= 0 {
			a.stepT = 0.32
			if running {
				a.stepT = 0.22
			}
			w.Sound(w.stepSound(a), a)
		}
	}
	if in.UsingMouse && !moving {
		wx, wy := g.screenToWorld(in.MouseX, in.MouseY)
		dx, dy := wx-a.X, wy+8-a.Y
		if l := math.Hypot(dx, dy); l > 4 {
			a.AimX, a.AimY = dx/l, dy/l
			if !busy && a.Seat == nil {
				a.Dir = dirFromVec(dx, dy)
			}
		}
	}
	if !busy && a.AnimLock <= 0 {
		switch {
		case a.Moving && a.Running:
			a.SetAnim(AnRun, HNone)
		case a.Moving:
			a.SetAnim(AnWalk, HNone)
		case a.Seat != nil:
			a.SetAnim(AnSit, HNone)
		default:
			a.SetAnim(AnIdle, HNone)
		}
	}
	// portals (stairs, mine)
	tx, ty := a.TileXY()
	if p := a.Map.PortalAt(tx, ty); p != nil && !p.NPCOnly && g.portalCD <= 0 {
		x, y := tileCenter(p.ToX, p.ToY)
		w.Teleport(a, p.To, x, y)
		a.Dir = p.Dir
		g.portalCD = 0.6
		g.fade = 0.8
		g.Cam.init = false
		w.Sound("door", nil)
	}
	// interaction
	w.horseRules(a)
	if a.Riding != nil && in.Pressed(e.AInteract) {
		in.Consume(e.AInteract)
		w.Dismount(a)
	}
	if in.Pressed(e.ASneak) {
		in.Consume(e.ASneak)
		w.ToggleSneak(a)
	}
	bx, by, bw, bh := buildButtonRect()
	clicked := in.UsingMouse && in.MouseClicked(0) && in.MouseX >= bx && in.MouseX < bx+bw && in.MouseY >= by && in.MouseY < by+bh
	if (in.Pressed(e.ABuild) || clicked) && !modal {
		in.Consume(e.ABuild)
		if clicked {
			in.ConsumeMouse(0)
		}
		if a.Riding != nil || a.Seat != nil || a.InBoat != nil || g.fight != nil {
			w.Toast("Not now.", 0xd0d0d0)
		} else {
			g.UI.open(&BuildMenu{})
		}
	}
	if in.Pressed(e.AGesture) {
		in.Consume(e.AGesture)
		if a.Riding == nil && a.Seat == nil && a.InBoat == nil {
			g.UI.open(&GestureMenu{})
		}
	}
	if in.Pressed(e.AWhistle) {
		in.Consume(e.AWhistle)
		w.Toast(w.Whistle(a), 0xe0e0e0)
	}
	if in.Pressed(e.ARacePower) {
		in.Consume(e.ARacePower)
		msg := w.UseRacePower(a)
		if a.P.PowerCD == racePowers[a.P.Race].Cooldown {
			w.Float(a.Map, a.X, a.Y-44, msg, 0xffe060)
		} else if msg != "" {
			w.Toast(msg, 0xe0e0e0)
		}
	}
	g.interact = w.FindInteract(a)
	if a.Riding != nil {
		g.interact = nil
	}
	if in.Pressed(e.AInteract) && g.interact != nil {
		in.Consume(e.AInteract)
		g.doInteract(g.interact)
	}
	a.P.Insight = in.Held(e.AInsight)
	for i, act := range hotActions {
		if in.Pressed(act) {
			in.Consume(act)
			g.selectHot(i, true) // the slot lights up on the hotbar, empty or not
		}
	}
	if in.Wheel != 0 && !in.Held(e.ARun) {
		n := (a.P.HotSel - in.Wheel + 100) % 10
		g.selectHot(n, false)
	}
	if in.Pressed(e.AUse) {
		if id := a.P.Hotbar[a.P.HotSel]; a.Hauling == nil && hotMove(id) == 0 && (id == INone || a.Inv.Count(id) == 0) {
			w.Toast("Hotbar slot "+keyOf(hotActions[a.P.HotSel])+" is empty. Put something there from your inventory ("+keyOf(e.AInventory)+").", 0xd0d0d0)
		} else if a.Hauling != nil && a.Hauling.Placed {
			o := a.Hauling
			a.Hauling = nil
			w.ShowObject(o)
			w.Toast(w.PackUp(a, o), 0xe0e0e0)
		} else if k := hotMove(a.P.Hotbar[a.P.HotSel]); k > 0 {
			g.castMoveAimed(k)
		} else {
			g.UseItem(a.P.Hotbar[a.P.HotSel])
		}
	}
	if g.quietFrame && !modal && sayKeyed(in) {
		g.UI.open(&SayBar{}) // speak aloud
	}
}

// movePlayer is moveBy with the Sylph's ability to glide over water.
func (w *World) movePlayer(a *Actor, dx, dy float64) {
	if a.InBoat != nil {
		w.rowBoat(a, dx, dy)
		return
	}
	if a.Pushing != nil {
		w.pushMove(a, dx, dy)
		return
	}
	if a.P != nil && a.P.Race != Sylph {
		// anyone can swim, slowly, if their hands are free
		free := a.Hauling == nil && a.CarryingActor == nil
		sky := a.hasFx("skywalk") // Skywalk: over water as on a floor
		if a.Swimming {
			dx, dy = dx*0.5, dy*0.5
			if a.hasFx("waterform") {
				dx, dy = dx*2.6, dy*2.6 // Ocean Form: as if born to it
			}
		}
		hw := a.Size
		ok := func(x, y float64) bool {
			for _, c := range [][2]float64{{x - hw, y - 3}, {x + hw, y - 3}, {x - hw, y + 1}, {x + hw, y + 1}} {
				tx, ty := int(math.Floor(c[0]/TS)), int(math.Floor(c[1]/TS))
				t := a.Map.At(tx, ty)
				if !a.Map.In(tx, ty) || a.Map.Block[ty*a.Map.W+tx] != 0 {
					return false
				}
				if t.IsWater() {
					if sky {
						continue
					}
					if !free {
						return false
					}
					if t == TDeep && !w.can(a, CapSwim) {
						w.youngNote(a, "The water's too deep for you. You've not learnt to swim.")
						return false
					}
					continue
				}
				if !t.Walkable() {
					return false
				}
			}
			return true
		}
		if a.Map.Indoor || a.Map.Under || (!w.waterNear(a, dx, dy) && !a.Swimming && !sky) {
			w.moveBy(a, dx, dy)
		} else {
			if ok(a.X+dx, a.Y) {
				a.X += dx
			}
			if ok(a.X, a.Y+dy) {
				a.Y += dy
			}
		}
		wasSwimming := a.Swimming
		a.Swimming = !sky && a.Map.At(int(a.X)/TS, int(a.Y-2)/TS).IsWater()
		if a.Swimming && !wasSwimming {
			w.Emit(a.Map, PSplash, a.X, a.Y, 0, 8, 0xc0e0ff)
			w.Sound("splash", a)
		}
		if a.Swimming && (dx != 0 || dy != 0) && w.Rng.Chance(0.12) {
			w.Emit(a.Map, PSplash, a.X, a.Y-2, 0, 1, 0xc0e0ff)
		}
		return
	}
	if a.P != nil && a.P.Race == Sylph {
		hw := a.Size
		over := func(x, y float64) bool {
			for _, c := range [][2]float64{{x - hw, y - 3}, {x + hw, y - 3}, {x - hw, y + 1}, {x + hw, y + 1}} {
				tx, ty := int(math.Floor(c[0]/TS)), int(math.Floor(c[1]/TS))
				t := a.Map.At(tx, ty)
				if a.P.flying() && t != TVoid && a.Map.In(tx, ty) && a.Map.BldAt(tx, ty) < 0 {
					continue // on the wing: over hedges, rocks and water
				}
				if !(t.Walkable() && a.Map.Block[ty*a.Map.W+tx] == 0) && !t.IsWater() {
					return false
				}
			}
			return true
		}
		if over(a.X+dx, a.Y) {
			a.X += dx
		}
		if over(a.X, a.Y+dy) {
			a.Y += dy
		}
		if a.Map.At(int(a.X)/TS, int(a.Y)/TS).IsWater() {
			a.St = math.Max(0, a.St-0.15)
			if w.Rng.Chance(0.1) {
				w.Emit(a.Map, PSplash, a.X, a.Y, 0, 1, 0xc0e0ff)
			}
		}
		return
	}
	w.moveBy(a, dx, dy)
}

func (g *Game) doInteract(it *Interactable) {
	w := g.W
	a := w.Player
	if it.Ice {
		w.Toast(w.CutIceHole(a), 0xc8e4f8)
		return
	}
	if it.Tree {
		w.Toast(w.ClimbDown(a), 0xd0e0c0)
		return
	}
	if it.Mire {
		msg := w.HaulOut(a)
		if msg == "" {
			msg = w.CallForHelp(a)
		}
		w.Toast(msg, 0xd0e0c0)
		return
	}
	if it.Drink {
		w.Toast(w.AtTheWater(a), 0xa0d0ff)
		return
	}
	if it.Aside {
		w.Toast(w.StepAside(a), 0xd0e0c0)
		return
	}
	if it.Bank {
		g.fishT = (4 + w.Rng.Float()*3) * w.mealBite(a)
		return
	}
	if it.Door != nil {
		if a.Inv.Count(ILockpick) > 0 {
			g.UI.open(&LockMenu{Bld: it.Door})
		} else {
			w.Toast("Locked for the night. (A lockpick might open it.)", 0xc8c0b0)
		}
		return
	}
	if it.Act != nil && it.Act.Cart != nil {
		if a.Pushing == it.Act {
			w.LetGo(a)
		} else {
			g.UI.open(&CartMenu{Cart: it.Act})
		}
		return
	}
	if it.Act != nil && it.Act.Boat != nil {
		switch {
		case a.InBoat == nil:
			w.Toast(w.Board(a, it.Act), 0xc0e0ff)
		case it.Label == "Go ashore":
			w.GoAshore(a)
		default:
			g.fishT = 3.5 + w.Rng.Float()*3
		}
		return
	}
	if it.Act != nil && it.Act.Pet != nil {
		g.petInteract(it.Act)
		return
	}
	if it.Act != nil && it.Act.Horse != nil {
		h := it.Act
		if h.Horse.Owner == a.ID {
			g.UI.open(&HorseMenu{Horse: h})
		} else {
			w.Toast("You stroke the horse's neck. It snorts politely.", 0xe0e0e0)
		}
		return
	}
	if it.Act != nil && it.Act.folk != nil {
		w.Toast(w.AskFolk(a, it.Act), 0xe0d0b0) // a townsperson abroad
		if met := w.meetFolk(it.Act); met != nil {
			// someone of a place you live in: theirs are real people now (liveneighbours.go)
			if h := w.liveHomeOf(met); h != nil {
				where := "rough, in the town"
				if h.Name != "" {
					where = "in a house along the street"
				}
				w.Toast(fmt.Sprintf("You'll know %s again: the %s family live %s.", met.Name, h.Family, where), 0xd8e0c0)
			}
		}
		return
	}
	if it.Act != nil && strings.HasPrefix(it.Label, "Pickpocket") {
		w.Toast(w.Pickpocket(a, it.Act), 0xe0c0a0)
		return
	}
	if it.Act != nil {
		npc := it.Act
		a.FaceToward(npc.X, npc.Y)
		if npc.KO {
			w.Toast(firstName(npc.Name)+" is unconscious.", 0xc0c0c0)
			return
		}
		g.UI.open(&Wheel{NPC: npc})
		return
	}
	o := it.Obj
	msg := w.UseObject(a, o)
	if w.wantSkip > 0 {
		g.SkipTime(w.Clock+w.wantSkip, "A while passes...", nil)
		w.wantSkip = 0
	}
	if msg == "#lessons" {
		msg = g.SitLessons() // a child at their own town's school (liveplace.go)
		if msg == "#close" {
			msg = ""
		}
	}
	if strings.HasPrefix(msg, "town:") {
		g.openTownPlace(strings.TrimPrefix(msg, "town:"))
		return
	}
	switch msg {
	case "":
	case "sleep":
		g.UI.open(&SleepMenu{Bed: o})
	case "container":
		if !w.can(a, CapOpen) {
			w.Toast("You tug at the lid. It's too heavy for you yet.", 0xe0d0c0)
			break
		}
		g.UI.open(&ContainerMenu{Obj: o})
	case "notices":
		g.UI.open(&NoticeMenu{})
	case "champions":
		g.UI.open(&ChampionsMenu{})
	case "post":
		g.UI.open(&LetterMenu{})
	case "write":
		g.UI.open(&WriteMenu{})
	case "pigeon":
		g.UI.open(&WriteMenu{pigeon: true})
	case "stall":
		g.UI.open(&StallMenu{})
	case "wait":
		g.UI.open(&WaitMenu{Seat: o})
	case "campfire":
		g.UI.open(&CampfireMenu{Fire: o})
	case "homebath":
		g.HomeBath()
	case "wardrobe":
		g.UI.open(&LookMenu{})
	case "perform":
		g.UI.open(&PerformMenu{Stage: o})
	case "library":
		g.UI.open(&LibraryMenu{Obj: o})
	case "craft":
		st, _ := stationOf(o.Kind)
		g.UI.open(&CraftMenu{Obj: o, St: st})
	case "fish":
		g.fishT = (4 + w.Rng.Float()*3) * w.mealBite(a)
		a.FaceToward(o.X+float64(dirOfSpot(o))*20, o.Y)
	case "tub":
		g.UI.open(&TubMenu{Tub: o})
	case "trough":
		g.UI.open(&TroughMenu{Trough: o})
	case "cage":
		g.UI.open(&CageMenu{Cage: o}) // (birdcage.go)
	case "park":
		g.UI.open(&ParkMenu{Sign: o})
	case "site":
		if pj := w.projectByID(o.site); pj != nil {
			g.UI.open(&SiteMenu{pj: pj})
		}
	case "practise":
		g.UI.open(&PractiseMenu{})
	case "pond":
		if p := w.pondOf(o); p != nil {
			g.UI.open(&PondMenu{Pond: p})
		}
	case "icefish":
		// slower under the ice: the fish are sluggish in the cold
		g.fishT = (5 + w.Rng.Float()*3) * w.mealBite(a)
		a.FaceToward(o.X, o.Y-16)
	default:
		g.UI.Say(nil, "", msg)
	}
}

func dirOfSpot(o *Object) int {
	if len(o.Spots) > 0 && o.Spots[0].Dir == DirLeft {
		return -1
	}
	return 1
}

// UseItem eats, drinks or equips an item from the inventory.
func (g *Game) UseItem(id ItemID) {
	w := g.W
	a := w.Player
	if id == INone || a.Inv.Count(id) == 0 {
		return
	}
	it := Items[id]
	if textItem(id) && !w.can(a, CapRead) {
		w.Toast(w.cantRead(a), 0xc8c0b0) // letters are learned (BIRTH §92)
		return
	}
	switch {
	case id == ITreasureMap:
		w.Toast(w.ReadTreasureMap(a), 0xf0e0b0)
		return
	case id == ICarving && !w.isMinor(a):
		w.Toast(w.LookAtKeepsakes(a), 0xf0e0c0)
		return
	case isToy(id):
		w.Toast(w.PlayWithToy(a, id), 0xf0e0c0) // family_time.go
		return
	case id == IGauntlet:
		if a.P.Hawk == nil || a.P.Hawk.Gone != "" {
			msg := "You've no hawk to fly. The caravan master can bring a young one up from the Kingsbridge mews."
			if a.P.Hawk != nil {
				msg = a.P.Hawk.Name + " " + a.P.Hawk.Gone + ". " + msg
			}
			w.Toast(msg, 0xe0d0b0)
			return
		}
		g.UI.open(&HawkMenu{})
		return
	case id == IEmberTreatise:
		w.Toast(g.ReadTreatise(), 0xffc080)
		return
	case id == ISpoiled:
		w.Toast(w.Compost(a), 0xc8b890)
		return
	case isSeed(id):
		w.Toast(w.Sow(a, id), 0xd0e8a0)
		return
	case id == ISnare || id == IBeehiveKit:
		w.Toast(w.SetTrap(a, id), 0xd0e0c0)
		return
	case id == IBedroll || id == IStrawMat || id == ILeafBed:
		w.Toast(w.UnrollBedding(a, id), 0xd0e0c0)
		return
	case id == IWoodShovel:
		w.Toast(w.DigWorms(a), 0xd8c8a0)
		return
	case id == IBundle:
		o, msg := w.SetDownBundle(a)
		w.Toast(msg, 0xd8c8a0)
		if o != nil {
			g.UI.open(&ContainerMenu{Obj: o})
		}
		return
	case id == IManure:
		w.Toast(w.Manure(a), 0xd0e8a0)
		return
	case id == IBroom:
		w.Toast(w.Sweep(a), 0xd8c8a0)
		return
	case (id == IHammer || id == IStoneHammer) && w.wornHere(a) != nil:
		w.Toast(w.MendHere(a), 0xd8c8a0) // (otherwise a hammer is taken up as a weapon)
		return
	case id == IRaftKit:
		w.Toast(w.LaunchRaft(a), 0xd0e0f0)
		return
	case id == ISplint:
		msg := w.Splint(a)
		if msg == "" {
			w.Toast("Nothing's hurt that a splint would help.", 0xe0e0e0)
			return
		}
		a.Inv.Take(id, 1)
		w.Toast(msg, 0xa0ffa0)
		return
	case id == IScarecrow:
		w.Toast(w.PutUpScarecrow(a), 0xd0e0c0)
		return
	case id == IBirdSeed:
		w.Toast(w.ScatterSeed(a), 0xd0e0c0)
		return
	case id == IFirewood:
		w.Toast(w.BuildCampfire(a), 0xffd0a0)
		return
	case id == IFishTrap:
		w.Toast(w.SetFishTrap(a), 0xd0e0f0)
		return
	case id == ISpade:
		w.Toast(w.DigWorms(a), 0xd8c8a0)
		return
	case id == IPondStakes:
		w.Toast(w.MarkPond(a), 0xd8c8a0)
		return
	case isOutdoorKit(id):
		w.Toast(w.PlacePenPiece(a, id), 0xd8c8a0)
		return
	case id == ILiveTrap:
		w.Toast(w.SetLiveTrap(a), 0xd8c8a0)
		return
	case id == IFullTrap || id == ILedAnimal:
		w.Toast(w.LetOut(a), 0xd8e0a8)
		return
	case id == IHayeNet:
		w.Toast(w.SetHayeNet(a), 0xd8c8a0)
		return
	case id == IBugNet:
		if msg := w.SwingNet(a); msg != "" {
			w.Toast(msg, 0xd0e0c0)
		}
		return
	case id == IBandage:
		msg := w.Bandage(a)
		if msg == "" {
			w.Toast("You've no wounds to bind.", 0xe0e0e0)
			return
		}
		a.Inv.Take(id, 1)
		a.HP = math.Min(a.MaxHP, a.HP+it.Heal)
		w.Toast(msg, 0xa0ffa0)
		return
	case isKit(id):
		if msg := w.PlaceKit(a, id); msg != "" {
			w.Toast(msg, 0xe0e0e0)
		}
		return
	case id == IIronArm:
		if msg := w.FitIronArm(a); msg != "" {
			w.Toast(msg, 0xe0e0e0)
		}
		return
	case it.Weapon != nil && id != IPracticeSword && id != IClub && w.ageCan(a, "steel") != "":
		w.Toast(w.ageCan(a, "steel"), 0xe0c0a0)
		return
	case it.Weapon != nil:
		a.P.Weapon = id
		w.Toast("Equipped "+it.Name, 0xe0e0e0)
		w.Sound("pickup", a)
	case it.Slot != SlotNone:
		w.Toast(w.Equip(a, id), 0xe0e0e0)
	case drinkStrength[id] > 0 && w.ageCan(a, "ale") != "":
		w.Toast("You're too young for that. Better not.", 0xe0c0a0)
		return
	case it.Food > 0 || it.Heal > 0 || it.Mana > 0 || it.Drink > 0:
		a.Inv.Take(id, 1)
		a.P.eat(it)
		a.P.drankFor(it)
		w.ateFor(a.P, it)
		w.hiccupsFrom(a, id)
		w.tasteMood(a, id)
		a.P.soothe(id)
		w.drankFrom(a, id)
		w.rawFoodRisk(a, id)
		if w.remedyFor(a, id) {
			// a remedy of someone's own (inventions.go)
		} else if a.P.Sick != nil && (id == IPotion || id == IHerb) {
			if id == IPotion {
				w.Treat(a, 0.45)
			} else {
				w.Treat(a, 0.2)
			}
			if a.P.Sick == nil {
				w.Toast("The medicine has cleared it up.", 0xa0ffa0)
			} else {
				w.Toast("You feel a little better.", 0xa0ffa0)
			}
		}
		a.HP = math.Min(a.MaxHP, a.HP+it.Heal+it.Food*0.3)
		a.St = math.Min(a.MaxSt, a.St+it.Food)
		a.MP = math.Min(a.MaxMP, a.MP+it.Mana)
		a.PlayAnim(AnEat, it.Held, 0.8)
		if it.Drink > 0 && it.Held == HMug {
			a.PlayAnim(AnDrink, HMug, 0.8)
		}
		if msg := w.drinkEffects(a, id); msg != "" {
			w.Toast(msg, 0xf0d8a0)
		}
		w.Float(a.Map, a.X, a.Y-36, "+"+it.Name, 0xa0ffa0)
		w.Sound("pickup", a)
		if msg := w.ateMeal(a, id); msg != "" {
			w.Toast(msg, 0xf0d8a0)
		}
		if s, ok := drinkStrength[id]; ok && w.drinkAle(a, s) {
			g.passOut()
		}
	case id == IBook:
		w.hobby("books", 2)
		a.Inv.Take(id, 1)
		w.Grow(a, "arcana", 0.8, 0)
		w.Toast("You read the book cover to cover. (+Arcana)", 0xc0c0ff)
	case id == ITorch:
		a.Held = HTorch
	}
}

func (g *Game) recoverFromKO() {
	w := g.W
	a := w.Player
	a.P.Deaths++
	lost := a.Coins / 10
	a.Coins -= lost
	end := w.Clock + 6*60
	g.SkipTime(end, "You drift in and out of darkness...", func() {
		ch := w.BuildingByKind(BChapel)
		cot := w.objNamed(ch.Map, "Healing cot")
		x, y := ch.Center()
		if cot != nil {
			x, y = cot.X, cot.Y+20
		}
		a.KO = false
		a.HP = a.MaxHP
		a.St = a.MaxSt
		w.Teleport(a, ch.Map, x, y)
		w.Grow(a, "resolve", 1, 0)
		if al := w.ByName["Brother Aldo"]; al != nil {
			al.NPC.Remember(w, MemHelped, a.ID, 0.3, "was carried in half-dead")
		}
		g.UI.Say(w.ByName["Brother Aldo"], "Brother Aldo", "Easy now. Someone carried you in from the road. You'll live — the Dawn isn't done with you yet. (You lost "+itoa(lost)+" coins.)")
	})
}

// Draw renders the current frame.
func (g *Game) Draw(fb *Img) {
	defer g.beginLerp()() // positions as they are at this moment, between ticks
	bigText = g.Set != nil && g.Set.TextScale >= 2
	switch g.State {
	case StTitle:
		g.DrawWorld(fb)
		if g.fade > 0 {
			fb.BlendRect(0, 0, ScreenW, ScreenH, e.WithAlpha(0x000000, uint8(e.Clamp(g.fade*255, 0, 255))))
		}
		g.UI.Draw(fb)
		return
	case StCreate:
		fb.Clear(e.Hex(0x1a1420))
		g.UI.Draw(fb)
		return
	}
	if g.skipTo > 0 {
		fb.Clear(e.Hex(0x08060c))
		w := g.W
		fb.TextCentered(ScreenW/2, ScreenH/2-20, g.skipMsg, e.Hex(0xd8c8a8), 1)
		fb.TextCentered(ScreenW/2, ScreenH/2, "Day "+itoa(w.Day())+"  "+w.TimeString(), e.Hex(0xffe0a0), 2)
		return
	}
	g.DrawWorld(fb)
	g.drawFishShadows(fb)
	g.drawFishing(fb)
	g.drawRareOverlay(fb)
	if g.fade > 0 {
		// transitions fade the world only: the HUD and menus stay readable
		fb.BlendRect(0, 0, ScreenW, ScreenH, e.WithAlpha(0x000000, uint8(e.Clamp(g.fade*255, 0, 255))))
	}
	if g.photo && g.UI.top() == nil {
		g.drawPhotoHint(fb)
		return
	}
	g.drawOverlay(fb) // SIN's administrative overlay (sin_more.go)
	g.drawHUD(fb)
	g.drawCaptions(fb)
	g.drawPowerHUD(fb)
	g.drawSenses(fb)
	g.UI.Draw(fb)
}

// SavePath returns the save file for a slot.
func (g *Game) SavePath(slot int) string {
	return filepath.Join(g.SaveDir, "slot"+itoa(slot+1)+".json")
}

// waterNear: is there water where this step would go (so the swimming rules apply)?
func (w *World) waterNear(a *Actor, dx, dy float64) bool {
	for _, c := range [][2]float64{{a.X + dx - a.Size, a.Y + dy}, {a.X + dx + a.Size, a.Y + dy}, {a.X + dx, a.Y + dy - 4}, {a.X + dx, a.Y + dy + 2}} {
		if a.Map.At(int(math.Floor(c[0]/TS)), int(math.Floor(c[1]/TS))).IsWater() {
			return true
		}
	}
	return false
}
