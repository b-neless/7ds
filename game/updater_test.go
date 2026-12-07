package game

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	e "github.com/b-neless/7ds/engine"
)

// Checking for a new version (asked for by the player): the game asks the
// release page what the newest build is, tells you if you're up to date,
// and if there's a newer one downloads it, checks it's a whole Windows
// program, puts it in place of the running one (keeping the old one aside
// until it's closed) and starts it. A broken or truncated download never
// replaces anything.
func TestCheckForUpdates(t *testing.T) {
	exeBody := append([]byte("MZ"), bytes.Repeat([]byte{7}, 200<<10)...)
	latest := 130
	short := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			fmt.Fprintf(w, `{"tag_name":"build-%d","target_commitish":"abc123","assets":[{"name":"Everwoven.exe","browser_download_url":"http://%s/dl","size":%d}]}`, latest, r.Host, len(exeBody))
		case "/dl":
			if short {
				w.Write(exeBody[:len(exeBody)/2])
				return
			}
			w.Write(exeBody)
		}
	}))
	defer srv.Close()
	oldAPI, oldRun, oldOS, oldRestart, oldExe := updateAPI, BuildRun, updateGOOS, updateRestart, updateExe
	defer func() {
		updateAPI, BuildRun, updateGOOS, updateRestart, updateExe = oldAPI, oldRun, oldOS, oldRestart, oldExe
	}()
	updateAPI = srv.URL + "/latest"
	updateGOOS = "windows"
	// the version
	BuildRun = "130"
	rel, err := fetchRelease(http.DefaultClient)
	if err != nil {
		t.Fatal(err)
	}
	if rel.newerThanThis() || rel.label() != "build 130" {
		t.Fatal("the same build counted as newer")
	}
	BuildRun = "120"
	if !rel.newerThanThis() {
		t.Fatal("a newer build wasn't seen")
	}
	// up to date: nothing happens
	BuildRun = "130"
	u := &updater{}
	u.run(t.TempDir())
	if u.state != 1 || !strings.Contains(u.msg, "newest") {
		t.Fatalf("up to date: %d %q", u.state, u.msg)
	}
	// a newer one: downloaded, checked, swapped in
	dir := t.TempDir()
	exe := filepath.Join(dir, "Everwoven.exe")
	os.WriteFile(exe, []byte("MZ the old game"), 0o755)
	if err := downloadTo(http.DefaultClient, srv.URL+"/dl", exe+".new", int64(len(exeBody)), nil); err != nil {
		t.Fatal(err)
	}
	if err := swapIn(exe, exe+".new"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); !bytes.Equal(b, exeBody) {
		t.Fatal("the new version isn't in place")
	}
	if b, _ := os.ReadFile(exe + ".old"); string(b) != "MZ the old game" {
		t.Fatal("the old one wasn't kept aside")
	}
	// a truncated download is refused
	short = true
	if err := downloadTo(http.DefaultClient, srv.URL+"/dl", filepath.Join(dir, "x.new"), int64(len(exeBody)), nil); err == nil {
		t.Fatal("a truncated download was accepted")
	}
	short = false
	if err := downloadTo(http.DefaultClient, srv.URL+"/latest", filepath.Join(dir, "y.new"), 0, nil); err == nil {
		t.Fatal("something that isn't a program was accepted")
	}
	// the menu, end to end: downloads, swaps, starts the new version, and
	// the game closes
	BuildRun = "100"
	game := filepath.Join(t.TempDir(), "Everwoven.exe")
	os.WriteFile(game, []byte("MZ an older game"), 0o755)
	updateExe = func() (string, error) { return game, nil }
	g := NewGame(DefaultSettings(), t.TempDir(), nil)
	started := ""
	updateRestart = func(p string) error { started = p; return nil }
	m := &UpdateMenu{}
	for i := 0; i < 3000 && !g.Quit; i++ {
		m.Update(g)
		m.Draw(g, e.NewImage(ScreenW, ScreenH))
		time.Sleep(2 * time.Millisecond)
	}
	if !g.Quit || started != game {
		m.u.mu.Lock()
		defer m.u.mu.Unlock()
		t.Fatalf("the update didn't finish: state %d %q", m.u.state, m.u.msg)
	}
	if b, _ := os.ReadFile(game); !bytes.Equal(b, exeBody) {
		t.Fatal("the menu didn't put the new version in place")
	}
	// up to date through the menu: says so, and goes back
	BuildRun = "130"
	m = &UpdateMenu{}
	g.Quit = false
	for i := 0; i < 3000; i++ {
		m.Update(g)
		m.u.mu.Lock()
		st := m.u.state
		m.u.mu.Unlock()
		if st != 0 {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if m.u.state != 1 || g.Quit {
		t.Fatalf("up to date through the menu: %d", m.u.state)
	}
}
