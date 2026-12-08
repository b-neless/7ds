package game

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// keyboard: keys pressed as the window presses them. Each key goes down,
// the frame maps the held keys through the player's bindings (Settings.Held,
// the same path as main_windows.go), the game runs a tick, and the key comes
// up again. Typed characters arrive as the window's WM_CHAR sends them.
type keyboard struct {
	g    *Game
	keys [256]bool
}

func (k *keyboard) frame() {
	for a := e.Action(0); a < e.NumActions; a++ {
		k.g.In.SetAction(a, k.g.Set.Held(a, &k.keys))
	}
	k.g.Update()
}

func (k *keyboard) tap(vk int) {
	in := k.g.In
	in.LastKey = vk
	k.keys[vk] = true
	switch {
	case vk >= 'A' && vk <= 'Z':
		in.Text = append(in.Text, rune(vk-'A'+'a'))
	case vk >= '0' && vk <= '9', vk == VKSpace:
		in.Text = append(in.Text, rune(vk))
	case vk == VKEnter:
		in.Text = append(in.Text, '\n')
	case vk == VKTab:
		in.Text = append(in.Text, '\t')
	case vk == VKBack:
		in.Backspace++
	}
	k.frame()
	k.keys[vk] = false
	k.frame()
}

func (k *keyboard) hold(vk, frames int) {
	k.keys[vk] = true
	for i := 0; i < frames; i++ {
		k.frame()
	}
	k.keys[vk] = false
	k.frame()
}

func (k *keyboard) top() string {
	if t := k.g.UI.top(); t != nil {
		return t.Name()
	}
	return ""
}

// newbornGame: a world with its valley, and you born into it (the same
// birth as a new game's, without the years of history before it).
func newbornGame(t *testing.T) *Game {
	t.Helper()
	w := GenerateWorld(777)
	w.SpawnRoster()
	w.Clock = 6.5 * 60
	w.unbornPlayer()
	var mother *Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n != nil && !n.Dead && !w.isChildNPC(a) && n.Home != nil && n.Spouse != 0 && w.canBear(a) {
			mother = a
			break
		}
	}
	if mother == nil {
		t.Fatal("no mother in the valley")
	}
	mother.NPC.Expecting = 1
	if w.deliverPlayer(mother) == nil {
		t.Fatal("no birth")
	}
	g := &Game{Set: DefaultSettings(), SaveDir: t.TempDir(), In: &e.Input{}, R: &Renderer{}}
	g.UI = newUI(g)
	g.beginBornLife(w)
	return g
}

// ageTo: the player's age, as if the years had gone by.
func ageTo(g *Game, years float64) {
	w := g.W
	p := w.Player
	if c := p.CarriedBy; c != nil {
		w.DropActor(c)
	}
	p.P.BornAt = w.absMinute() - years*DaysPerYear*1440
	p.P.Age = years
	w.refreshBabyLook(p) // drawn at that age too
}

// Every key, at every age (FIXES §31, §41, §42, §95, §96): pressed as the
// window presses it, through the player's own bindings. Each one does
// something or says why it can't; the menus that manage the game open at
// any age and close again with their own key or Esc, without Esc going on
// to open the pause menu; and the player can still move afterwards.
func TestEveryKeyAtEveryAge(t *testing.T) {
	universal := map[e.Action]string{e.AJournal: "journal", e.AMap: "map", e.ATime: "time", e.AInventory: "inventory", e.ACharacter: "character", e.AMenu: "pause"}
	for _, age := range []float64{0, 2, 9, 30, 75} {
		g := newbornGame(t)
		if age > 0 {
			ageTo(g, age)
		}
		w := g.W
		p := w.Player
		k := &keyboard{g: g}
		run := func(where string) {
			for i := 0; i < 5; i++ {
				k.frame()
			}
			for n := 0; k.top() != "" && n < 10; n++ {
				k.tap(VKEsc)
			}
			if k.top() != "" {
				t.Fatalf("age %.0f %s: %q won't close", age, where, k.top())
			}
			baby := w.infantPlayer()
			for a := e.Action(0); a < e.NumActions; a++ {
				if a <= e.ARun || a == e.AConfirm || a == e.ACancel || a == e.AConsole || a == e.AInsight || len(g.Set.Bind[a]) == 0 {
					continue
				}
				vk := g.Set.Bind[a][0]
				for i := 0; i < 40; i++ {
					k.frame() // the last thing done is over
				}
				if k.top() == "arrest" {
					// a passer-by hit by an earlier key, and a Warden come for it (a
					// grown-up's due): the fine paid, and on
					p.Coins += w.Fine()
					w.ResolveArrest(0)
					g.UI.close(g.UI.top())
				}
				g.keyLog = nil
				k.tap(vk)
				var res string
				for _, ev := range g.keyLog {
					if ev.Action == a {
						res = ev.Result
					}
				}
				if want, ok := universal[a]; ok {
					got := k.top()
					if a == e.AJournal && baby {
						want = "infantjournal"
					}
					if got != want {
						t.Fatalf("age %.0f %s: %s (%s) opened %q, not the %s", age, where, e.ActionNames[a], KeyName(vk), got, want)
					}
					k.tap(VKEsc)
					if k.top() != "" {
						t.Fatalf("age %.0f %s: Esc closing the %s left %q open", age, where, want, k.top())
					}
					if a != e.AMenu {
						k.tap(vk)
						k.tap(vk) // its own key closes it again
						if k.top() != "" {
							t.Fatalf("age %.0f %s: %s didn't close on its own key (%q open)", age, where, want, k.top())
						}
					}
					continue
				}
				if res == "" || res == "nothing took it" {
					t.Fatalf("age %.0f %s: %s (%s) did nothing and said nothing (res %q; hauling %v carrying %v seat %v tree %v swim %v map %s top %q atk %v charge %v stun %v)", age, where, e.ActionNames[a], KeyName(vk), res, p.Hauling != nil, p.CarryingActor != nil, p.Seat != nil, p.InTree, p.Swimming, p.Map.ID, k.top(), p.Cb.AtkT, p.Cb.Charge, p.Cb.Stun)
				}
				for n := 0; k.top() != "" && n < 5; n++ {
					k.tap(VKEsc)
				}
			}
			// moving afterwards, as far as the age allows
			if !baby {
				for n := 0; k.top() != "" && n < 5; n++ {
					k.tap(VKEsc)
				}
				moved := false
				for _, d := range []int{'D', 'S', 'A', 'W'} {
					x0, y0 := p.X, p.Y
					k.hold(d, 20)
					moved = moved || p.X != x0 || p.Y != y0
				}
				if !moved {
					t.Fatalf("age %.0f %s: can't move after the menus", age, where)
				}
			}
		}
		run("indoors")
		// and out of doors, at the door of home (a baby carried out by
		// whoever has them)
		home := w.homeOfChild(p)
		if home == nil {
			continue
		}
		hx, hy := home.DoorTile(0)
		ox, oy := tileCenter(hx, hy+2)
		if c := p.CarriedBy; c != nil {
			w.Teleport(c, home.Map, ox, oy)
			w.Teleport(p, home.Map, c.X, c.Y)
		} else {
			w.Teleport(p, home.Map, ox, oy)
		}
		if w.BuildingAt(p.Map, p.X, p.Y) != nil {
			t.Fatalf("age %.0f: not out of doors", age)
		}
		run("outdoors")
	}
}

// The keys still work after a save and a load, and the time menu is T.
func TestKeysAfterSaveAndLoad(t *testing.T) {
	g := newbornGame(t)
	if err := g.Save(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(1); err != nil {
		t.Fatal(err)
	}
	k := &keyboard{g: g}
	for n := 0; k.top() != "" && n < 10; n++ {
		k.tap(VKEsc)
	}
	for vk, want := range map[int]string{'T': "time", 'U': "infantjournal", 'M': "map"} {
		for n := 0; k.top() != "" && n < 10; n++ {
			k.tap(VKEsc) // whatever's been said meanwhile
		}
		k.tap(vk)
		if k.top() != want {
			t.Fatalf("after loading, %c opened %q", vk, k.top())
		}
		k.tap(VKEsc)
	}
}

// Rebinding (FIXES §44): a key taken by another action in play is moved
// off it and the player told; a settings file from before T was the time
// key is brought up to date once; resetting puts everything back.
func TestRebindingKeys(t *testing.T) {
	s := DefaultSettings()
	if !hasKey(s.Bind[e.ATime], 'T') || hasKey(s.Bind[e.ASneak], 'T') {
		t.Fatal("T should be the time menu, not sneaking")
	}
	msg := s.rebind(e.AJournal, 'M')
	if !hasKey(s.Bind[e.AJournal], 'M') || len(s.Bind[e.AMap]) != 0 || !strings.Contains(msg, "World map") {
		t.Fatalf("a conflicting rebind: %q, map keys %v", msg, s.Bind[e.AMap])
	}
	// Esc can be both Pause and Cancel; E both Interact and Confirm
	if len(DefaultSettings().bindConflicts(e.AInteract, 'E')) != 0 {
		t.Fatal("Interact and Confirm sharing E is no conflict")
	}
	// no two actions in play share a key by default
	d := DefaultSettings()
	for a := e.Action(0); a < e.NumActions; a++ {
		for _, k := range d.Bind[a] {
			if c := d.bindConflicts(a, k); len(c) > 0 {
				t.Fatalf("%s and %s share %s", e.ActionNames[a], e.ActionNames[c[0]], KeyName(k))
			}
		}
	}
	// an old file
	dir := t.TempDir()
	old := DefaultSettings()
	old.Bind[e.ASneak] = []int{VKCtrl, 'T'}
	old.Bind[e.ATime] = []int{'O'}
	old.BindVer = 0
	old.path = filepath.Join(dir, "settings.json")
	b, _ := json.Marshal(old)
	var m map[string]any
	json.Unmarshal(b, &m)
	delete(m, "BindVer")
	b, _ = json.Marshal(m)
	os.WriteFile(old.path, b, 0o644)
	got := LoadSettings(dir)
	if !hasKey(got.Bind[e.ATime], 'T') || hasKey(got.Bind[e.ASneak], 'T') || got.BindVer != bindVersion {
		t.Fatalf("an old file wasn't brought up to date: time %v sneak %v", got.Bind[e.ATime], got.Bind[e.ASneak])
	}
	// a player's own choice is kept
	mine := DefaultSettings()
	mine.Bind[e.ATime] = []int{'O'}
	mine.path = filepath.Join(dir, "settings.json")
	mine.Save()
	if got := LoadSettings(dir); !hasKey(got.Bind[e.ATime], 'O') {
		t.Fatal("a key the player chose was moved")
	}
}

// Input focus (FIXES §46): after speaking aloud, after the time menu, after
// the build menu, the player moves again; Esc closing one thing doesn't
// open the next.
func TestFocusComesBack(t *testing.T) {
	g := newbornGame(t)
	ageTo(g, 25)
	w := g.W
	p := w.Player
	k := &keyboard{g: g}
	for n := 0; k.top() != "" && n < 10; n++ {
		k.tap(VKEsc)
	}
	moves := func(what string) {
		t.Helper()
		for n := 0; k.top() == "dialogue" && n < 5; n++ {
			k.tap(VKEsc) // whatever was said meanwhile
		}
		moved := false
		for _, d := range []int{'D', 'S', 'A', 'W'} {
			x0, y0 := p.X, p.Y
			k.hold(d, 15)
			moved = moved || p.X != x0 || p.Y != y0
		}
		if !moved {
			t.Fatalf("no movement after %s (panel %q)", what, k.top())
		}
	}
	k.tap(VKEnter)
	if k.top() != "say" {
		t.Fatalf("Enter opened %q", k.top())
	}
	for _, c := range "hello" {
		k.tap(int(c - 'a' + 'A'))
	}
	k.tap(VKEnter)
	for n := 0; k.top() != "" && n < 5; n++ {
		k.tap(VKEsc) // anyone who answered
	}
	moves("speaking")
	k.tap('T')
	k.tap(VKEsc)
	if k.top() != "" {
		t.Fatalf("Esc on the time menu left %q", k.top())
	}
	moves("the time menu")
	k.tap('K')
	k.tap(VKEsc)
	for n := 0; k.top() != "" && n < 3; n++ {
		k.tap(VKEsc)
	}
	moves("the build menu")
	k.tap('I')
	k.tap('I')
	moves("the inventory")
}
