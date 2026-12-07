package engine

// Action is an abstract, rebindable input.
type Action int

const (
	AUp Action = iota
	ADown
	ALeft
	ARight
	ARun
	AInteract
	AAttack
	ADodge
	ABlock
	ACast
	ACast2
	AInsight
	AInventory
	AJournal
	AMap
	AMenu
	AConfirm
	ACancel
	AHot1
	AHot2
	AHot3
	AHot4
	AHot5
	AZoom
	AHot6
	AHot7
	AHot8
	AHot9
	AHot10
	AGrip
	AConsole
	AUse
	ACharacter
	AWhistle
	ARacePower
	ASneak
	AGesture
	APhoto
	ABuild
	AJump
	ATime
	ACast3 // a power's first move (the Seven Threads)
	NumActions
)

var ActionNames = [NumActions]string{
	"Move up", "Move down", "Move left", "Move right", "Run", "Interact / Talk",
	"Attack (hold: heavy)", "Dodge roll", "Block / Parry", "Magic: Move II", "Magic: Move III",
	"Insight (read power)", "Inventory", "Journal", "World map", "Pause menu",
	"Confirm", "Cancel", "Hotbar 1", "Hotbar 2", "Hotbar 3", "Hotbar 4", "Hotbar 5", "Toggle zoom",
	"Hotbar 6", "Hotbar 7", "Hotbar 8", "Hotbar 9", "Hotbar 10", "Grip / Carry / Drop", "Console", "Use selected item", "Character & equipment", "Whistle for your horse", "Racial power", "Sneak", "Gesture", "Photo mode (hide HUD)", "Build mode", "Jump", "Time (speed, waiting, routines)", "Magic: Move I",
}

// Input is the per-tick input state. Platforms write into it; the game reads.
type Input struct {
	down, prev, latched [NumActions]bool
	MouseX, MouseY      int
	MouseMoved          bool
	mouse, mousePrev    [3]bool
	mouseLatch          [3]bool
	Wheel               int
	Text                []rune
	Backspace           int
	LastKey             int // raw platform key code pressed this tick (for rebinding)
	AxisX, AxisY        float64
	UsingPad            bool
	UsingMouse          bool
}

func (in *Input) SetAction(a Action, down bool) {
	if down && !in.down[a] {
		in.latched[a] = true
	}
	in.down[a] = down
}

func (in *Input) SetMouse(btn int, down bool) {
	if btn < 0 || btn > 2 {
		return
	}
	if down && !in.mouse[btn] {
		in.mouseLatch[btn] = true
	}
	in.mouse[btn] = down
}

func (in *Input) Held(a Action) bool     { return in.down[a] }
func (in *Input) Pressed(a Action) bool  { return in.latched[a] || (in.down[a] && !in.prev[a]) }
func (in *Input) Released(a Action) bool { return !in.down[a] && in.prev[a] }

func (in *Input) MouseHeld(b int) bool { return in.mouse[b] }
func (in *Input) MouseClicked(b int) bool {
	return in.mouseLatch[b] || (in.mouse[b] && !in.mousePrev[b])
}

// Consume clears a pressed edge so that only one consumer reacts to it.
func (in *Input) Consume(a Action) { in.latched[a] = false; in.prev[a] = in.down[a] }

func (in *Input) ConsumeMouse(b int) { in.mouseLatch[b] = false; in.mousePrev[b] = in.mouse[b] }

// ReleaseAll forgets all held inputs (e.g. on focus loss).
func (in *Input) ReleaseAll() {
	for i := range in.down {
		in.down[i] = false
	}
	for i := range in.mouse {
		in.mouse[i] = false
	}
	in.AxisX, in.AxisY = 0, 0
}

// EndTick must be called after each fixed update.
func (in *Input) EndTick() {
	in.prev = in.down
	in.mousePrev = in.mouse
	for i := range in.latched {
		in.latched[i] = false
	}
	for i := range in.mouseLatch {
		in.mouseLatch[i] = false
	}
	in.Text = in.Text[:0]
	in.Backspace = 0
	in.Wheel = 0
	in.LastKey = 0
	in.MouseMoved = false
}

// MoveVector returns the movement direction from digital or analog input.
func (in *Input) MoveVector() (float64, float64) {
	x, y := in.AxisX, in.AxisY
	if in.down[ALeft] {
		x -= 1
	}
	if in.down[ARight] {
		x += 1
	}
	if in.down[AUp] {
		y -= 1
	}
	if in.down[ADown] {
		y += 1
	}
	if x > 1 {
		x = 1
	}
	if x < -1 {
		x = -1
	}
	if y > 1 {
		y = 1
	}
	if y < -1 {
		y = -1
	}
	return x, y
}
