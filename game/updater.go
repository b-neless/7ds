package game

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	e "github.com/b-neless/7ds/engine"
)

// Checking for a new version. The game never goes online by itself: only
// when you choose "Check for updates" on the title screen does it ask the
// project's public GitHub page what the newest tested build is, and tell
// you. If there's a newer one, it can open the download page in your
// browser; you download it and put it in place of this one yourself (your
// saves are in their own folder and carry over). The game never downloads,
// replaces or starts a program itself: a game that rewrites its own .exe
// and runs what it fetched looks, to a virus scanner, exactly like
// something it should stop, so this one doesn't.

// BuildRun and BuildSHA say which build this is. The release builder sets
// them (-ldflags -X); a copy built by hand has neither.
var (
	BuildRun = ""
	BuildSHA = ""
)

// where to ask (tests point this at a server of their own)
var (
	updateAPI   = "https://api.github.com/repos/b-neless/7ds/releases/latest"
	updateAsset = "Everwoven.exe"
	updatePage  = "https://github.com/b-neless/7ds/releases/latest"
)

// OpenURL opens a web page in the player's own browser (set by the
// platform layer; nil where it can't).
var OpenURL func(url string) error

// BuildLabel: this build, in words.
func BuildLabel() string {
	if BuildRun == "" {
		return "own build"
	}
	return "build " + BuildRun
}

// releaseInfo: what the newest release says of itself.
type releaseInfo struct {
	Tag    string `json:"tag_name"`
	SHA    string `json:"target_commitish"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
		Size int64  `json:"size"`
	} `json:"assets"`
}

func (r *releaseInfo) run() int {
	n, err := strconv.Atoi(strings.TrimPrefix(r.Tag, "build-"))
	if err != nil {
		return 0
	}
	return n
}

// asset: the exe in the release.
func (r *releaseInfo) asset() (string, int64) {
	for _, a := range r.Assets {
		if strings.EqualFold(a.Name, updateAsset) {
			return a.URL, a.Size
		}
	}
	return "", 0
}

// label: the newest build, in words.
func (r *releaseInfo) label() string {
	if n := r.run(); n > 0 {
		return fmt.Sprintf("build %d", n)
	}
	return r.Tag
}

// newerThanThis: whether the release is a newer build than this one.
func (r *releaseInfo) newerThanThis() bool {
	cur, _ := strconv.Atoi(BuildRun)
	if n := r.run(); n > 0 && cur > 0 {
		return n > cur
	}
	if BuildSHA != "" && r.SHA != "" {
		return !strings.HasPrefix(r.SHA, BuildSHA) && !strings.HasPrefix(BuildSHA, r.SHA)
	}
	return BuildRun == "" // a hand-built copy can't tell: the release is offered
}

func fetchRelease(client *http.Client) (*releaseInfo, error) {
	req, err := http.NewRequest("GET", updateAPI, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Everwoven-updater")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var r releaseInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

// updater: the check, run away from the game's own loop so the window
// keeps drawing while it asks.
type updater struct {
	mu     sync.Mutex
	state  int // 0 checking, 1 up to date, 4 failed, 5 a newer one is out
	msg    string
	latest string
}

func (u *updater) set(state int, msg string) {
	u.mu.Lock()
	u.state, u.msg = state, msg
	u.mu.Unlock()
}

// run: ask what the newest build is, and say.
func (u *updater) run() {
	client := &http.Client{Timeout: 20 * time.Second}
	rel, err := fetchRelease(client)
	if err != nil {
		u.set(4, "Couldn't reach GitHub to check: "+err.Error()+". Are you online?")
		return
	}
	u.mu.Lock()
	u.latest = rel.label()
	u.mu.Unlock()
	if !rel.newerThanThis() {
		u.set(1, fmt.Sprintf("You have the newest version (%s).", BuildLabel()))
		return
	}
	if url, _ := rel.asset(); url == "" {
		u.set(4, fmt.Sprintf("%s is out, but its download isn't there yet. Try again in a few minutes.", rel.label()))
		return
	}
	u.set(5, fmt.Sprintf("%s is out. Download Everwoven.exe from the release page and put it in place of this one; your saves carry over.\n%s", rel.label(), updatePage))
}

// UpdateMenu: checking, and the way to the download page.
type UpdateMenu struct {
	u       *updater
	started bool
	opened  string
}

func (m *UpdateMenu) Name() string { return "update" }

func (m *UpdateMenu) Update(g *Game) bool {
	in := g.In
	if !m.started {
		m.started = true
		m.u = &updater{msg: "Asking GitHub for the newest version..."}
		go m.u.run()
	}
	m.u.mu.Lock()
	state := m.u.state
	m.u.mu.Unlock()
	if state == 0 {
		return false // working: wait for it
	}
	if state == 5 && in.Pressed(e.AConfirm) && OpenURL != nil && m.opened == "" {
		in.Consume(e.AConfirm)
		if err := OpenURL(updatePage); err != nil {
			m.opened = "Couldn't open the browser: " + err.Error()
		} else {
			m.opened = "The download page is open in your browser."
		}
		return false
	}
	if in.Pressed(e.AConfirm) || in.Pressed(e.ACancel) || in.Pressed(e.AMenu) || in.MouseClicked(0) {
		in.Consume(e.AConfirm)
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		in.ConsumeMouse(0)
		return true
	}
	return false
}

func (m *UpdateMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x80000000)
	panel(fb, 110, 110, 420, 140)
	header(fb, 126, 120, "Check for a new version")
	if m.u == nil {
		return
	}
	m.u.mu.Lock()
	state, msg := m.u.state, m.u.msg
	m.u.mu.Unlock()
	fb.Text(126, 146, "This copy: "+BuildLabel(), uiInk2, 1)
	y := 162
	for _, para := range strings.Split(msg, "\n") {
		for _, l := range e.Wrap(para, 390) {
			fb.Text(126, y, l, uiInk, 1)
			y += 11
		}
	}
	switch {
	case state == 0:
		dots := strings.Repeat(".", int(g.Time*3)%4)
		fb.Text(126, 236, "Working"+dots, uiInk2, 1)
	case m.opened != "":
		fb.Text(126, 224, m.opened, uiInk2, 1)
		fb.Text(126, 236, "Press Enter or click to go back.", uiInk2, 1)
	case state == 5 && OpenURL != nil:
		fb.Text(126, 236, "Enter: open the download page.  Esc: go back.", uiInk2, 1)
	default:
		fb.Text(126, 236, "Press Enter or click to go back.", uiInk2, 1)
	}
}
