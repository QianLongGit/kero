package main

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"kero/internal/proto"
)

// The Files tab's global sort choice is saved in app.json and sent to the
// host's kerod whenever the tree lists a folder again.
func TestFilesTabSortPreference(t *testing.T) {
	a := testApp(t)
	s := &a.st.Sessions[0]
	dir := t.TempDir()
	s.Panes[0].Dir, s.Panes[1].Dir = dir, dir
	a.prefs.Side = sideFiles

	calls := make(chan proto.FSListParams, 16)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		if method != "fs.list" {
			return nil, errors.New("unexpected method " + method)
		}
		var p proto.FSListParams
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		calls <- p
		return proto.FSList{Dir: p.Dir, Home: "", Entries: []proto.FSEntry{{Name: "a.txt"}}}, nil
	})
	defer stop()
	a.local().cl = cl

	// A window marshals the listing answers onto its main thread. This queue
	// stands in for that thread while the test drives frames and input.
	upd := make(chan func(), 64)
	a.updateFn = func(fn func()) { upd <- fn }
	drain := func() {
		for {
			select {
			case fn := <-upd:
				fn()
			default:
				return
			}
		}
	}
	tt := ui.NewTester(a.view, 1600, 900)
	nextListing := func() proto.FSListParams {
		t.Helper()
		for start := time.Now(); ; {
			drain()
			tt.Frame()
			select {
			case p := <-calls:
				return p
			default:
			}
			if time.Since(start) > 2*time.Second {
				t.Fatal("no fs.list call arrived")
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	if got := nextListing().Sort; got != "" {
		t.Fatalf("the default listing asked for sort %q", got)
	}
	if err := tt.Click("Sort Files"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("Modification Time Descending"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := nextListing().Sort; got != "mtime-desc" {
		t.Fatalf("the refreshed listing asked for sort %q, want mtime-desc", got)
	}

	b, err := os.ReadFile(prefsPath())
	if err != nil {
		t.Fatal(err)
	}
	var saved prefs
	if err := json.Unmarshal(b, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.FilesSort != "mtime-desc" {
		t.Fatalf("saved FilesSort %q, want mtime-desc", saved.FilesSort)
	}
	reloaded := &App{}
	reloaded.loadPrefs()
	if reloaded.prefs.FilesSort != "mtime-desc" {
		t.Fatalf("reloaded FilesSort %q, want mtime-desc", reloaded.prefs.FilesSort)
	}
}
