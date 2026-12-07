package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	e "github.com/b-neless/7ds/engine"
)

type Settings struct {
	NoInterrupt   map[string]bool `json:",omitempty"` // what may not stop time passing
	Fullscreen    bool
	Scale         int
	VSync         bool
	FPSCap        int
	Master        float64
	Music         float64
	Sfx           float64
	Amb           float64
	Shake         float64
	ReduceFlash   bool
	NameTags      bool
	TextSpeed     float64
	DayLen        float64
	FireSpread    bool
	ShowFPS       bool
	FlatCamera    bool // turn off the handheld-style camera perspective
	Survival      int  // survival difficulty (SurvivalNames); default gentle
	SurvivalSet   bool
	TextScale     int  // 1 or 2
	ColorBlind    bool // add shapes to colour-coded markers
	Captions      bool // show sound captions
	SinEachRun    bool // require typing SIN again after every launch
	AllowFinish   bool // allow finishing downed people (off by default)
	Population    int  // PopNames: 0 normal, 1 bustling, 2 quiet
	Classic2D     bool // the old flat renderer, for very slow machines
	Trees3D       bool // low-poly trees instead of painted ones
	WorldRes      int  // the world's own resolution: 1, 2, 3 or 4 times 320x180 (render_quality.go)
	WorldResSet   bool
	HardTexels    bool // nearest-neighbour texels and sprites instead of smoothed edges
	SimpleFishing bool // strike and reel automatically, by the odds
	BodyPace      int  // how often bodily needs come up (BodyPaceNames)
	BodyPaceSet   bool
	HighContrast  bool // brighter text on darker panels (accessibility.go)
	SimpleTiming  bool // timing games forgive more (accessibility.go)
	NoTips        bool // turn off the first-time tips (accessibility.go)
	Bind          [e.NumActions][]int
	BindVer       int // the default keys' layout this file has (controls.go)
	path          string
}

// Windows virtual-key codes are used as the canonical key IDs.
const (
	VKBack  = 0x08
	VKTab   = 0x09
	VKEnter = 0x0D
	VKShift = 0x10
	VKCtrl  = 0x11
	VKEsc   = 0x1B
	VKSpace = 0x20
	VKLeft  = 0x25
	VKUp    = 0x26
	VKRight = 0x27
	VKDown  = 0x28
	VKF11   = 0x7A
	VKF12   = 0x7B
)

func DefaultBindings() [e.NumActions][]int {
	var b [e.NumActions][]int
	b[e.AUp] = []int{'W', VKUp}
	b[e.ADown] = []int{'S', VKDown}
	b[e.ALeft] = []int{'A', VKLeft}
	b[e.ARight] = []int{'D', VKRight}
	b[e.ARun] = []int{VKShift}
	b[e.AInteract] = []int{'E'}
	b[e.AAttack] = []int{'J'}
	b[e.ADodge] = []int{VKSpace}
	b[e.ABlock] = []int{'L'}
	b[e.ACast] = []int{'Q'}
	b[e.ACast2] = []int{'F'}
	b[e.AInsight] = []int{'V'}
	b[e.AInventory] = []int{'I', VKTab}
	b[e.AJournal] = []int{'U'}
	b[e.AMap] = []int{'M'}
	b[e.AMenu] = []int{VKEsc}
	b[e.AConfirm] = []int{VKEnter, 'E'}
	b[e.ACancel] = []int{VKEsc, VKBack}
	b[e.AHot1] = []int{'1'}
	b[e.AHot2] = []int{'2'}
	b[e.AHot3] = []int{'3'}
	b[e.AHot4] = []int{'4'}
	b[e.AHot5] = []int{'5'}
	b[e.AZoom] = []int{'Z'}
	b[e.AHot6] = []int{'6'}
	b[e.AHot7] = []int{'7'}
	b[e.AHot8] = []int{'8'}
	b[e.AHot9] = []int{'9'}
	b[e.AHot10] = []int{'0'}
	b[e.AGrip] = []int{'G'}
	b[e.AConsole] = []int{0xC0, 0x70}
	b[e.AUse] = []int{'R'}
	b[e.ACharacter] = []int{'C'}
	b[e.AWhistle] = []int{'H'}
	b[e.ARacePower] = []int{'X'}
	b[e.ASneak] = []int{VKCtrl}
	b[e.AGesture] = []int{'B'}
	b[e.APhoto] = []int{'P'}
	b[e.ABuild] = []int{'K'}
	b[e.AJump] = []int{'Y'}
	b[e.ATime] = []int{'T'}
	b[e.ACast3] = []int{'N'}
	return b
}

func KeyName(k int) string {
	switch k {
	case VKBack:
		return "Backspace"
	case VKTab:
		return "Tab"
	case VKEnter:
		return "Enter"
	case VKShift, 0xA0, 0xA1:
		return "Shift"
	case VKCtrl:
		return "Ctrl"
	case VKEsc:
		return "Esc"
	case VKSpace:
		return "Space"
	case VKLeft:
		return "Left"
	case VKUp:
		return "Up"
	case VKRight:
		return "Right"
	case VKDown:
		return "Down"
	}
	if (k >= '0' && k <= '9') || (k >= 'A' && k <= 'Z') {
		return string(rune(k))
	}
	if k >= 0x70 && k <= 0x7B {
		return fmt.Sprintf("F%d", k-0x6F)
	}
	return fmt.Sprintf("Key %d", k)
}

func DefaultSettings() *Settings {
	return &Settings{Scale: 0, VSync: true, FPSCap: 60, BindVer: bindVersion, Master: 0.8, Music: 0.6, Sfx: 0.8, Amb: 0.7, Shake: 1, NameTags: true, TextSpeed: 1, DayLen: 24, FireSpread: true, Bind: DefaultBindings(), Survival: 1, SurvivalSet: true, TextScale: 1}
}

// LoadSettings reads settings.json from dir (defaults if missing).
func LoadSettings(dir string) *Settings {
	s := DefaultSettings()
	s.path = filepath.Join(dir, "settings.json")
	if b, err := os.ReadFile(s.path); err == nil {
		s.BindVer = 0 // a file without it predates the layout's versions
		_ = json.Unmarshal(b, s)
	}
	for a := range s.Bind {
		if len(s.Bind[a]) == 0 {
			s.Bind[a] = DefaultBindings()[a]
		}
	}
	s.migrateBindings()
	if s.DayLen < 12 {
		s.DayLen = 24
	}
	if s.TextSpeed <= 0 {
		s.TextSpeed = 1
	}
	return s
}

func (s *Settings) Save() {
	if s.path == "" {
		return
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	_ = atomicWrite(s.path, b)
}

// atomicWrite writes to a temp file, syncs, then renames over the target.
func atomicWrite(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Held: whether an action's key is down, by the player's own bindings. The
// one path every key takes, from the window (main_windows.go) and in the
// tests alike.
func (s *Settings) Held(a e.Action, keys *[256]bool) bool {
	for _, k := range s.Bind[a] {
		if k >= 0 && k < 256 && keys[k] {
			return true
		}
	}
	return false
}
