package game

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	e "github.com/b-neless/7ds/engine"
)

// Checking for a new version (asked for by the player): the game asks the
// release page what the newest build is and tells you: up to date, or a
// newer one is out and where to get it (and it can open that page in your
// browser). It never downloads, replaces or starts a program itself.
func TestCheckForUpdates(t *testing.T) {
	latest := 130
	asset := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/latest" {
			t.Errorf("asked for %s: the game only reads the release's description", r.URL.Path)
			return
		}
		files := ""
		if asset {
			files = fmt.Sprintf(`{"name":"Everwoven.exe","browser_download_url":"http://%s/dl","size":1000}`, r.Host)
		}
		fmt.Fprintf(w, `{"tag_name":"build-%d","target_commitish":"abc123","assets":[%s]}`, latest, files)
	}))
	defer srv.Close()
	oldAPI, oldRun, oldOpen := updateAPI, BuildRun, OpenURL
	defer func() { updateAPI, BuildRun, OpenURL = oldAPI, oldRun, oldOpen }()
	updateAPI = srv.URL + "/latest"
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
	wait := func(u *updater) (int, string) {
		go u.run()
		for i := 0; i < 200; i++ {
			u.mu.Lock()
			st, msg := u.state, u.msg
			u.mu.Unlock()
			if st != 0 {
				return st, msg
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("the check never finished")
		return 0, ""
	}
	// up to date
	BuildRun = "130"
	if st, msg := wait(&updater{}); st != 1 || !strings.Contains(msg, "newest") {
		t.Fatalf("up to date: %d %q", st, msg)
	}
	// a newer one: told where to get it
	BuildRun = "120"
	if st, msg := wait(&updater{}); st != 5 || !strings.Contains(msg, updatePage) {
		t.Fatalf("a newer one: %d %q", st, msg)
	}
	// out, but its download not up yet
	asset = false
	if st, msg := wait(&updater{}); st != 4 || !strings.Contains(msg, "isn't there yet") {
		t.Fatalf("no download yet: %d %q", st, msg)
	}
	// unreachable: said so
	updateAPI = "http://127.0.0.1:1/latest"
	if st, msg := wait(&updater{}); st != 4 || !strings.Contains(msg, "Couldn't reach") {
		t.Fatalf("offline: %d %q", st, msg)
	}
	// the menu opens the page in the browser when asked
	updateAPI = srv.URL + "/latest"
	asset = true
	opened := ""
	OpenURL = func(u string) error { opened = u; return nil }
	g := newTestGame(t)
	menu := &UpdateMenu{}
	for i := 0; i < 300 && (menu.u == nil || menu.u.state == 0); i++ {
		menu.Update(g)
		time.Sleep(5 * time.Millisecond)
	}
	g.In.SetAction(e.AConfirm, true)
	menu.Update(g)
	if opened != updatePage || !strings.Contains(menu.opened, "open in your browser") {
		t.Fatalf("Enter didn't open the download page (%q)", opened)
	}
}
