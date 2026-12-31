package daemon

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"kero/internal/git"
	"kero/internal/proto"
)

func TestHostPath(t *testing.T) {
	home := proto.Home()
	abs := filepath.Join(home, "x")
	for in, want := range map[[2]string]string{
		{"", ""}:             home,
		{"~", ""}:            home,
		{"~/code", ""}:       filepath.Join(home, "code"),
		{abs, "/elsewhere"}:  abs,
		{"src/a.go", abs}:    filepath.Join(abs, "src", "a.go"),
		{"src/a.go", ""}:     filepath.Join(home, "src", "a.go"),
		{"../y", abs}:        filepath.Join(home, "y"),
		{"lib", "~/project"}: filepath.Join(home, "project", "lib"),
	} {
		if got := hostPath(in[0], in[1]); got != want {
			t.Errorf("hostPath(%q, %q) = %q, want %q", in[0], in[1], got, want)
		}
	}
}

func TestFSListAndStat(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []string{"b-dir", "A-dir", ".hidden", "repo/.git"} {
		os.MkdirAll(filepath.Join(dir, d), 0o755)
	}
	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("hi"), 0o644)
	l, err := fsList(proto.FSListParams{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range l.Entries {
		names = append(names, e.Name)
		if e.Name == "repo" && !e.Repo {
			t.Error("repo is not a repository")
		}
	}
	if got := strings.Join(names, ","); got != "A-dir,b-dir,repo,file.txt" {
		t.Errorf("listed %s", got)
	}
	if l.Parent != filepath.Dir(dir) || l.Dir != dir {
		t.Errorf("dir %q, parent %q", l.Dir, l.Parent)
	}
	if l, _ := fsList(proto.FSListParams{Dir: dir, Hidden: true}); len(l.Entries) != 5 {
		t.Errorf("with hidden: %d entries", len(l.Entries))
	}
	if _, err := fsList(proto.FSListParams{Dir: filepath.Join(dir, "none")}); err == nil {
		t.Error("listed a directory that is none")
	}
	st := fsStat(proto.FSStatParams{Path: "file.txt", Base: dir})
	if !st.Exists || st.Dir || st.Size != 2 || st.Path != filepath.Join(dir, "file.txt") {
		t.Errorf("stat %+v", st)
	}
	if st := fsStat(proto.FSStatParams{Path: "nope", Base: dir}); st.Exists {
		t.Errorf("stat of nothing %+v", st)
	}
	if r, err := fsRead(proto.FSReadParams{Path: filepath.Join(dir, "file.txt")}); err != nil || string(r.Data) != "hi" {
		t.Errorf("read %q, %v", r.Data, err)
	}
	if _, err := fsRead(proto.FSReadParams{Path: filepath.Join(dir, "file.txt"), Max: 1}); err == nil {
		t.Error("read past Max")
	}
	if _, err := fsRead(proto.FSReadParams{Path: dir}); err == nil {
		t.Error("read a directory")
	}
}

// fsDelete takes a file, and a folder with all that is in it; what is not
// there is no file to delete, an error as any other.
func TestFSDelete(t *testing.T) {
	d := testDaemon(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	sub := filepath.Join(dir, "sub")
	inner := filepath.Join(sub, "b.txt")
	os.WriteFile(file, []byte("a"), 0o600)
	os.MkdirAll(sub, 0o755)
	os.WriteFile(inner, []byte("b"), 0o600)

	if err := d.fsDelete(proto.FSDeleteParams{Path: file}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("the file is still there: %v", err)
	}
	if err := d.fsDelete(proto.FSDeleteParams{Path: sub}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(inner); !os.IsNotExist(err) {
		t.Error("a folder's files outlived it")
	}
	if err := d.fsDelete(proto.FSDeleteParams{Path: filepath.Join(dir, "none")}); err == nil {
		t.Error("deleted what is not there")
	}
}

// The method answers over the connection, as a client calls it.
func TestFSWriteCall(t *testing.T) {
	d := testDaemon(t)
	file := filepath.Join(t.TempDir(), "a.txt")
	os.WriteFile(file, []byte("one"), 0o644)
	raw, err := json.Marshal(proto.FSWriteParams{Path: file, Text: "two", Hash: git.Hash([]byte("one"))})
	if err != nil {
		t.Fatal(err)
	}
	res, err := d.call(nil, "fs.write", raw)
	hash, ok := res.(string)
	if err != nil || !ok || hash != git.Hash([]byte("two")) {
		t.Errorf("call gave %v, %v", res, err)
	}
	if r, _ := fsRead(proto.FSReadParams{Path: file}); string(r.Data) != "two" {
		t.Errorf("the file holds %q", r.Data)
	}
}

func TestPasteFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("XDG_RUNTIME_DIR", "")
	if runtime.GOOS == "windows" {
		t.Setenv("TMP", tmp)
		t.Setenv("TEMP", tmp)
	}
	r, err := pasteFile(proto.PasteFileParams{Name: "../../etc/shot one.png", Data: []byte("png")})
	if err != nil {
		t.Fatal(err)
	}
	dir, _ := pasteDir()
	if !strings.HasPrefix(r.Path, dir) || filepath.Base(r.Path) != "shot one.png" {
		t.Errorf("pasted at %s, not in %s", r.Path, dir)
	}
	if b, _ := os.ReadFile(r.Path); string(b) != "png" {
		t.Errorf("pasted %q", b)
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(filepath.Dir(filepath.Dir(r.Path))); st.Mode().Perm() != 0o700 {
			t.Errorf("the paste directory is %v", st.Mode().Perm())
		}
	}
	// Two of one name stay apart.
	r2, _ := pasteFile(proto.PasteFileParams{Name: "shot one.png", Data: []byte("2")})
	if r2.Path == r.Path {
		t.Error("a second paste of a name took the first's place")
	}
	if _, err := pasteFile(proto.PasteFileParams{Name: "big", Data: make([]byte, maxPaste+1)}); err == nil {
		t.Error("pasted a file past the limit")
	}
	if r, _ := pasteFile(proto.PasteFileParams{Name: "", Data: []byte("x")}); filepath.Base(r.Path) != "pasted" {
		t.Errorf("a file of no name pasted as %s", r.Path)
	}
}

// A paste directory someone else could reach is made private, or refused
// when it is not the user's to make so.
func TestPasteDirPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permissions are Unix's")
	}
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("XDG_RUNTIME_DIR", "")
	base := filepath.Join(tmp, fmt.Sprintf("kero-%d", os.Getuid()))
	os.Mkdir(base, 0o777)
	os.Chmod(base, 0o777)
	if _, err := pasteDir(); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(base); st.Mode().Perm() != 0o700 {
		t.Errorf("the base is %v", st.Mode().Perm())
	}
	// A link where the directory goes, as another user could plant.
	os.RemoveAll(base)
	os.Symlink(t.TempDir(), base)
	if _, err := pasteDir(); err == nil {
		t.Error("pasted through a link")
	}
}

// Asked, fs.list marks what git ignores in a worktree, and nothing
// outside one.
func TestFSListIgnored(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("node_modules/\n*.log\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "node_modules", "x"), 0o755)
	os.MkdirAll(filepath.Join(dir, "src"), 0o755)
	os.WriteFile(filepath.Join(dir, "debug.log"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), nil, 0o644)
	l, err := fsList(proto.FSListParams{Dir: dir, Hidden: true, Ignored: true})
	if err != nil {
		t.Fatal(err)
	}
	var ignored []string
	for _, e := range l.Entries {
		if e.Ignored {
			ignored = append(ignored, e.Name)
		}
	}
	if got := strings.Join(ignored, ","); got != "node_modules,debug.log" {
		t.Errorf("ignored %q, want node_modules,debug.log", got)
	}
	if l, err := fsList(proto.FSListParams{Dir: t.TempDir(), Ignored: true}); err != nil || len(l.Entries) != 0 {
		t.Errorf("outside a worktree: %v, %v", l.Entries, err)
	}
}

// fs.list sorts the requested way, folders always first. A folder's
// modification time is the newest file below it, not its own mtime.
func TestFSListSort(t *testing.T) {
	dir := t.TempDir()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, d := range []string{"old-dir", "new-dir", "empty-dir"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, at := range map[string]time.Time{
		"z.txt": base.Add(time.Hour),
		"a.txt": base,
		"m.txt": base.Add(2 * time.Hour),
	} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	oldFile := filepath.Join(dir, "old-dir", "child.txt")
	if err := os.WriteFile(oldFile, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(oldFile, base.Add(time.Minute), base.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	nestedFile := filepath.Join(dir, "new-dir", "deeper", "nested.txt")
	if err := os.MkdirAll(filepath.Dir(nestedFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(nestedFile, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	newest := base.Add(4 * time.Hour)
	if err := os.Chtimes(nestedFile, newest, newest); err != nil {
		t.Fatal(err)
	}
	// A folder's own mtime must not hide a newer descendant, and an empty
	// folder falls back to its own mtime.
	for name, at := range map[string]time.Time{
		"new-dir":   base,
		"old-dir":   base.Add(5 * time.Hour),
		"empty-dir": base.Add(3 * time.Hour),
	} {
		p := filepath.Join(dir, name)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}

	list := func(sort string) []string {
		l, err := fsList(proto.FSListParams{Dir: dir, Sort: sort})
		if err != nil {
			t.Fatal(err)
		}
		names := make([]string, len(l.Entries))
		for i, e := range l.Entries {
			names[i] = e.Name
		}
		return names
	}
	for sort, want := range map[string][]string{
		"":           {"empty-dir", "new-dir", "old-dir", "a.txt", "m.txt", "z.txt"},
		"name-asc":   {"empty-dir", "new-dir", "old-dir", "a.txt", "m.txt", "z.txt"},
		"name-desc":  {"old-dir", "new-dir", "empty-dir", "z.txt", "m.txt", "a.txt"},
		"mtime-asc":  {"old-dir", "empty-dir", "new-dir", "a.txt", "z.txt", "m.txt"},
		"mtime-desc": {"new-dir", "empty-dir", "old-dir", "m.txt", "z.txt", "a.txt"},
	} {
		if got := list(sort); !slices.Equal(got, want) {
			t.Errorf("sort %q: got %v, want %v", sort, got, want)
		}
	}
}

// Dependency and SDK directories do not contribute their contents to a
// folder's modification time, while remaining visible in the listing.
func TestFSListSortIgnoresDependencyDirs(t *testing.T) {
	dir := t.TempDir()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	write := func(p string, at time.Time) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	work := filepath.Join(dir, "work")
	other := filepath.Join(dir, "other")
	write(filepath.Join(work, "main.go"), base.Add(time.Hour))
	write(filepath.Join(work, "src", "main.go"), base.Add(time.Hour))
	for _, d := range []string{
		".git", ".hg", ".svn", "node_modules", ".npm", ".yarn", ".pnpm-store",
		"vendor", ".cargo", ".rustup", "target", "pkg/mod", ".cache",
		".venv", "__pycache__", ".gradle", ".m2", ".sdkman",
	} {
		write(filepath.Join(work, filepath.FromSlash(d), "ignored.txt"), base.Add(10*time.Hour))
	}
	write(filepath.Join(other, "main.go"), base.Add(2*time.Hour))
	for _, d := range []string{work, other, filepath.Join(work, "src")} {
		if err := os.Chtimes(d, base, base); err != nil {
			t.Fatal(err)
		}
	}
	// node_modules is a listed folder, but its own mtime, not its dependencies'
	// newer files, is its sort time.
	nodeModules := filepath.Join(work, "node_modules")
	if err := os.Chtimes(nodeModules, base.Add(-time.Hour), base.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}

	list := func(p, sort string) []string {
		l, err := fsList(proto.FSListParams{Dir: p, Sort: sort})
		if err != nil {
			t.Fatal(err)
		}
		names := make([]string, len(l.Entries))
		for i, e := range l.Entries {
			names[i] = e.Name
		}
		return names
	}
	if got, want := strings.Join(list(dir, "mtime-desc"), ","), "other,work"; got != want {
		t.Errorf("mtime-desc: got %s, want %s", got, want)
	}
	got := list(work, "mtime-desc")
	if src, dep := slices.Index(got, "src"), slices.Index(got, "node_modules"); src < 0 || dep < 0 || src > dep {
		t.Errorf("dependency folder order: got %v, want src before node_modules", got)
	}
}

// A symlinked directory is not followed while finding a folder's newest
// descendant, so a link cycle cannot make the listing scan forever.
func TestFSListSortDoesNotFollowSymlinkDirectories(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs privileges on Windows")
	}
	dir := t.TempDir()
	folder := filepath.Join(dir, "folder")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(folder, "child.txt")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(file, at, at); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(folder, filepath.Join(folder, "loop")); err != nil {
		t.Fatal(err)
	}
	l, err := fsList(proto.FSListParams{Dir: dir, Sort: "mtime-desc"})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Entries) != 1 || l.Entries[0].Name != "folder" {
		t.Fatalf("listed %+v", l.Entries)
	}
}

// An unreadable nested folder contributes its own time to its parent's
// maximum, rather than disappearing from the scan.
func TestFSListSortUnreadableNestedFolderFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permissions are Unix's")
	}
	dir := t.TempDir()
	folder := filepath.Join(dir, "folder")
	other := filepath.Join(dir, "other")
	unreadable := filepath.Join(folder, "unreadable")
	for _, d := range []string{folder, other, unreadable} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	child := filepath.Join(folder, "child.txt")
	if err := os.WriteFile(child, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for p, at := range map[string]time.Time{
		child:      base.Add(time.Hour),
		folder:     base,
		other:      base.Add(2 * time.Hour),
		unreadable: base.Add(3 * time.Hour),
	} {
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(unreadable, 0o755)
	if _, err := os.ReadDir(unreadable); err == nil {
		t.Skip("this user can read a directory without permission bits")
	}
	list := func(sort string) []string {
		l, err := fsList(proto.FSListParams{Dir: dir, Sort: sort})
		if err != nil {
			t.Fatal(err)
		}
		names := make([]string, len(l.Entries))
		for i, e := range l.Entries {
			names[i] = e.Name
		}
		return names
	}
	for sort, want := range map[string][]string{
		"mtime-asc":  {"other", "folder"},
		"mtime-desc": {"folder", "other"},
	} {
		if got := list(sort); !slices.Equal(got, want) {
			t.Errorf("sort %q: got %v, want %v", sort, got, want)
		}
	}
}

// A symlink to a directory is not a descendant file, and its target is not
// walked while finding a folder's newest file.
func TestFSListSortDoesNotCountSymlinkedDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs privileges on Windows")
	}
	dir := t.TempDir()
	folder := filepath.Join(dir, "folder")
	other := filepath.Join(dir, "other")
	target := t.TempDir()
	for _, d := range []string{folder, other} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	child := filepath.Join(folder, "child.txt")
	targetFile := filepath.Join(target, "target.txt")
	for _, p := range []string{child, targetFile} {
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	for p, at := range map[string]time.Time{
		child:      now.Add(-2 * time.Hour),
		targetFile: now,
		folder:     now.Add(-3 * time.Hour),
		other:      now.Add(-time.Hour),
	} {
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(target, filepath.Join(folder, "link")); err != nil {
		t.Fatal(err)
	}
	list := func(sort string) []string {
		l, err := fsList(proto.FSListParams{Dir: dir, Sort: sort})
		if err != nil {
			t.Fatal(err)
		}
		names := make([]string, len(l.Entries))
		for i, e := range l.Entries {
			names[i] = e.Name
		}
		return names
	}
	for sort, want := range map[string][]string{
		"mtime-asc":  {"folder", "other"},
		"mtime-desc": {"other", "folder"},
	} {
		if got := list(sort); !slices.Equal(got, want) {
			t.Errorf("sort %q: got %v, want %v", sort, got, want)
		}
	}
}

// An unreadable folder keeps its own modification time for sorting without
// turning the listing into an error.
func TestFSListSortUnreadableFolderFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permissions are Unix's")
	}
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty")
	unreadable := filepath.Join(dir, "unreadable")
	for _, d := range []string{empty, unreadable} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(empty, base, base); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(unreadable, base.Add(time.Hour), base.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(unreadable, 0o755)
	if _, err := os.ReadDir(unreadable); err == nil {
		t.Skip("this user can read a directory without permission bits")
	}
	l, err := fsList(proto.FSListParams{Dir: dir, Sort: "mtime-desc"})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Entries) != 2 || l.Entries[0].Name != "unreadable" || l.Entries[1].Name != "empty" {
		t.Fatalf("listed %+v", l.Entries)
	}
}

// fs.write writes a file as it was read, keeping its mode, but not one
// changed meanwhile, unless forced.
func TestFSWrite(t *testing.T) {
	p := testPane(t)
	d := p.d
	dir := t.TempDir()
	file := filepath.Join(dir, "a.sh")
	os.WriteFile(file, []byte("echo a\n"), 0o755)
	d.panes = map[string]*pane{"p": p}
	p.info.Dir = dir

	h, err := d.fsWrite(proto.FSWriteParams{Path: file, Hash: git.Hash([]byte("echo a\n")), Text: "echo b\n"})
	if b, _ := os.ReadFile(file); err != nil || string(b) != "echo b\n" || h != git.Hash(b) {
		t.Fatalf("wrote %q, %q, %v", b, h, err)
	}
	if st, _ := os.Stat(file); st.Mode().Perm() != 0o755 {
		t.Errorf("the mode is %v", st.Mode().Perm())
	}
	if _, err := d.fsWrite(proto.FSWriteParams{Path: file, Hash: git.Hash([]byte("echo a\n")), Text: "echo c\n"}); !errors.Is(err, git.ErrChanged) {
		t.Errorf("wrote over a file changed meanwhile: %v", err)
	}
	if b, _ := os.ReadFile(file); string(b) != "echo b\n" {
		t.Errorf("the file is %q", b)
	}
	if _, err := d.fsWrite(proto.FSWriteParams{Path: file, Hash: "stale", Text: "echo c\n", Force: true}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(file); string(b) != "echo c\n" {
		t.Errorf("forced, the file is %q", b)
	}
	_ = h
}

// fs.create makes a file or a folder, with the folders it is in, but none
// there already; fs.rename moves one where nothing is, or to another case
// of its name; fs.delete deletes one and what is in it; none of the three
// touches a volume's root or the home.
func TestFSCreateRenameDelete(t *testing.T) {
	d := testPane(t).d
	dir := t.TempDir()
	file := filepath.Join(dir, "src", "a.go")
	if err := d.fsCreate(proto.FSCreateParams{Path: file}); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(file); err != nil || st.Size() != 0 || st.IsDir() {
		t.Fatalf("made %v, %v", st, err)
	}
	if err := d.fsCreate(proto.FSCreateParams{Path: file}); err == nil {
		t.Error("made a file over one there")
	}
	if err := d.fsCreate(proto.FSCreateParams{Path: filepath.Join(dir, "docs"), Dir: true}); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(filepath.Join(dir, "docs")); err != nil || !st.IsDir() {
		t.Errorf("made %v, %v", st, err)
	}

	os.WriteFile(filepath.Join(dir, "b.go"), []byte("b"), 0o644)
	if err := d.fsRename(proto.FSRenameParams{From: file, To: filepath.Join(dir, "b.go")}); err == nil {
		t.Error("renamed over a file there")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "b.go")); string(b) != "b" {
		t.Error("renaming over b.go changed it")
	}
	moved := filepath.Join(dir, "docs", "c.go")
	if err := d.fsRename(proto.FSRenameParams{From: file, To: moved}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(moved); err != nil {
		t.Error(err)
	}
	if err := d.fsRename(proto.FSRenameParams{From: moved, To: filepath.Join(dir, "docs", "C.go")}); err != nil {
		t.Errorf("renaming to another case: %v", err)
	}

	if err := d.fsDelete(proto.FSDeleteParams{Path: filepath.Join(dir, "docs")}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs")); !os.IsNotExist(err) {
		t.Error("the folder stayed")
	}
	for _, p := range []string{"/", proto.Home(), "relative/x"} {
		if err := d.fsDelete(proto.FSDeleteParams{Path: p}); err == nil {
			t.Errorf("deleted %q", p)
		}
	}
}
