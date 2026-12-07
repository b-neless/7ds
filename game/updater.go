package game

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	e "github.com/b-neless/7ds/engine"
)

// Updating the game. The game never goes online by itself: only when you
// choose "Check for a new version" on the title screen does it ask the
// project's public GitHub page what the newest tested build is. If it's
// newer than this one, it downloads it, checks it's a whole Windows
// program, puts it in place of this one and starts it; your saves are in
// their own folder and carry over. If the game's folder can't be written
// to, the new version is saved beside your saves and you're told where.

// BuildRun and BuildSHA say which build this is. The release builder sets
// them (-ldflags -X); a copy built by hand has neither.
var (
	BuildRun = ""
	BuildSHA = ""
)

// where to ask (tests point these at a server of their own)
var (
	updateAPI     = "https://api.github.com/repos/b-neless/7ds/releases/latest"
	updateAsset   = "Everwoven.exe"
	updateRestart = func(exe string) error { return exec.Command(exe).Start() }
	updateGOOS    = runtime.GOOS
	updateExe     = os.Executable
)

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

// updater: the check and the download, run away from the game's own loop
// so the window keeps drawing while it works.
type updater struct {
	mu        sync.Mutex
	state     int // 0 checking, 1 up to date, 2 downloading, 3 installed, 4 failed, 5 newer but not installable here, 6 saved elsewhere
	msg       string
	got, size int64
	latest    string
	exe       string // the program to start once it's in place
}

func (u *updater) set(state int, msg string) {
	u.mu.Lock()
	u.state, u.msg = state, msg
	u.mu.Unlock()
}

func (u *updater) progress(got int64) {
	u.mu.Lock()
	u.got = got
	u.mu.Unlock()
}

// run: ask, and if there's a newer build, fetch it and put it in place.
func (u *updater) run(saveDir string) {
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
	url, size := rel.asset()
	if url == "" {
		u.set(4, fmt.Sprintf("%s is out, but its download isn't there yet. Try again in a few minutes.", rel.label()))
		return
	}
	if updateGOOS != "windows" {
		u.set(5, fmt.Sprintf("%s is out. The download is the Windows game: get it from github.com/b-neless/7ds/releases.", rel.label()))
		return
	}
	u.mu.Lock()
	u.state, u.size, u.msg = 2, size, fmt.Sprintf("Downloading %s...", rel.label())
	u.mu.Unlock()
	exe, err := updateExe()
	if err == nil {
		exe, _ = filepath.EvalSymlinks(exe)
	}
	if err != nil || exe == "" {
		u.set(4, "Couldn't tell where the game is kept.")
		return
	}
	dl := &http.Client{Timeout: 10 * time.Minute}
	fresh := exe + ".new"
	if err := downloadTo(dl, url, fresh, size, u.progress); err != nil {
		os.Remove(fresh)
		// the game's folder may not be ours to write: save it with the saves
		alt := filepath.Join(saveDir, "Everwoven-"+strings.ReplaceAll(rel.label(), " ", "-")+".exe")
		if err2 := downloadTo(dl, url, alt, size, u.progress); err2 == nil {
			u.set(6, fmt.Sprintf("%s is downloaded, but this folder can't be written to, so it's saved here instead:\n%s\nClose the game and run that one.", rel.label(), alt))
			return
		}
		u.set(4, "The download failed: "+err.Error())
		return
	}
	if err := swapIn(exe, fresh); err != nil {
		os.Remove(fresh)
		u.set(4, "Couldn't put the new version in place: "+err.Error())
		return
	}
	u.mu.Lock()
	u.state, u.exe = 3, exe
	u.msg = fmt.Sprintf("Updated to %s. Starting it now; your saves come with you.", rel.label())
	u.mu.Unlock()
}

// downloadTo: fetch the new exe into a file, and check it's whole and is
// a Windows program before anything is replaced.
func downloadTo(client *http.Client, url, dest string, size int64, progress func(int64)) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Everwoven-updater")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("the download answered %s", resp.Status)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	var got int64
	head := make([]byte, 0, 2)
	buf := make([]byte, 64<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if len(head) < 2 {
				head = append(head, buf[:min(n, 2-len(head))]...)
			}
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return werr
			}
			got += int64(n)
			if progress != nil {
				progress(got)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return rerr
		}
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	switch {
	case size > 0 && got != size:
		return fmt.Errorf("it came down incomplete (%d of %d bytes)", got, size)
	case !bytes.Equal(head, []byte("MZ")):
		return errors.New("what came down isn't a Windows program")
	case got < 64<<10:
		return errors.New("what came down is far too small to be the game")
	}
	return nil
}

// swapIn: the running program steps aside (Windows lets a running exe be
// renamed, not overwritten) and the new one takes its name. If that fails
// halfway, the old one is put back.
func swapIn(exe, fresh string) error {
	old := exe + ".old"
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return err
	}
	if err := os.Rename(fresh, exe); err != nil {
		os.Rename(old, exe)
		return err
	}
	return nil
}

// CleanupAfterUpdate: the old copy left behind by an update is removed
// once it's no longer running (called at startup).
func CleanupAfterUpdate() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	old := exe + ".old"
	if _, err := os.Stat(old); err != nil {
		return
	}
	go func() {
		for i := 0; i < 20; i++ {
			if os.Remove(old) == nil {
				return
			}
			time.Sleep(500 * time.Millisecond) // the old one may still be closing
		}
	}()
}

// UpdateMenu: checking, downloading, and starting the new version.
type UpdateMenu struct {
	u       *updater
	started bool
	t       float64
}

func (m *UpdateMenu) Name() string { return "update" }

func (m *UpdateMenu) Update(g *Game) bool {
	in := g.In
	m.t += 1.0 / 60
	if !m.started {
		m.started = true
		m.u = &updater{msg: "Asking GitHub for the newest version..."}
		go m.u.run(g.SaveDir)
	}
	m.u.mu.Lock()
	state, exe := m.u.state, m.u.exe
	m.u.mu.Unlock()
	if state == 3 && exe != "" {
		if m.t > 1.2 { // long enough to read
			m.u.mu.Lock()
			m.u.exe = ""
			m.u.mu.Unlock()
			if err := updateRestart(exe); err != nil {
				m.u.set(4, "The new version is in place, but couldn't be started: "+err.Error()+". Close the game and open it again.")
				return false
			}
			g.Quit = true
		}
		return false
	}
	if state == 0 || state == 2 {
		m.t = 0
		return false // working: wait for it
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
	state, msg, got, size := m.u.state, m.u.msg, m.u.got, m.u.size
	m.u.mu.Unlock()
	fb.Text(126, 146, "This copy: "+BuildLabel(), uiInk2, 1)
	y := 162
	for _, para := range strings.Split(msg, "\n") {
		for _, l := range e.Wrap(para, 390) {
			fb.Text(126, y, l, uiInk, 1)
			y += 11
		}
	}
	if state == 2 {
		bar(fb, 126, y+6, 388, 8, float64(got), float64(max(size, got, 1)), 0x6a9a4a, "")
		if size > 0 {
			fb.Text(126, y+18, fmt.Sprintf("%.1f of %.1f MB", float64(got)/(1<<20), float64(size)/(1<<20)), uiInk2, 1)
		}
	}
	if state == 0 || state == 2 {
		dots := strings.Repeat(".", int(g.Time*3)%4)
		fb.Text(126, 236, "Working"+dots, uiInk2, 1)
	} else if state != 3 {
		fb.Text(126, 236, "Press Enter or click to go back.", uiInk2, 1)
	}
}
