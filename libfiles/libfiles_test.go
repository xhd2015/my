package libfiles

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestListNeverTouchesHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("MY_CONFIG_DIR", "")
	cfg := t.TempDir()
	st := &Store{ConfigDir: cfg}
	entries, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("empty registry: %d", len(entries))
	}
	if _, err := os.Stat(filepath.Join(home, ".config")); !os.IsNotExist(err) {
		t.Fatalf("wrote under HOME: %v", err)
	}
}

func TestAddMissingAndExisting(t *testing.T) {
	cfg := t.TempDir()
	st := &Store{ConfigDir: cfg}
	missing := filepath.Join(cfg, "not-yet", "draft.md")
	got, dup, err := st.Add(missing, "future", true)
	if err != nil || dup {
		t.Fatalf("add missing: %+v dup=%v err=%v", got, dup, err)
	}
	if got.Exists || got.Path != missing {
		t.Fatalf("got=%+v", got)
	}
	if got.Note != "future" || got.Name != "future" {
		t.Fatalf("note/name %+v", got)
	}

	existFile := filepath.Join(cfg, "real.txt")
	if err := os.WriteFile(existFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got2, _, err := st.Add(existFile, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !got2.Exists || got2.IsDir || got2.Name != "real.txt" {
		t.Fatalf("existing file %+v", got2)
	}

	dirPath := filepath.Join(cfg, "subdir")
	if err := os.Mkdir(dirPath, 0o755); err != nil {
		t.Fatal(err)
	}
	got3, _, err := st.Add(dirPath, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !got3.Exists || !got3.IsDir {
		t.Fatalf("dir %+v", got3)
	}

	entries, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("list=%d", len(entries))
	}
}

func TestAddDuplicateUpdatesNote(t *testing.T) {
	cfg := t.TempDir()
	st := &Store{ConfigDir: cfg}
	p := filepath.Join(cfg, "a.md")
	if _, _, err := st.Add(p, "", false); err != nil {
		t.Fatal(err)
	}
	got, dup, err := st.Add(p, "label", true)
	if err != nil || !dup {
		t.Fatalf("dup=%v err=%v", dup, err)
	}
	if got.Note != "label" {
		t.Fatalf("note=%q", got.Note)
	}
}

func TestRemoveDropsUsage(t *testing.T) {
	cfg := t.TempDir()
	fixed := time.Date(2026, 8, 26, 12, 0, 0, 0, time.UTC)
	st := &Store{ConfigDir: cfg, Now: func() time.Time { return fixed }}
	p := filepath.Join(cfg, "tracked.md")
	if _, _, err := st.Add(p, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.RecordUse(p); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Remove(p); err != nil {
		t.Fatal(err)
	}
	entries, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("still listed: %+v", entries)
	}
	if _, err := st.RecordUse(p); err == nil {
		t.Fatal("expected not registered after remove")
	}
}

func TestMovePreservesUsage(t *testing.T) {
	cfg := t.TempDir()
	fixed := time.Date(2026, 8, 26, 12, 0, 0, 0, time.UTC)
	now := fixed
	st := &Store{ConfigDir: cfg, Now: func() time.Time { return now }}
	old := filepath.Join(cfg, "old.md")
	neu := filepath.Join(cfg, "new.md")
	if _, _, err := st.Add(old, "keep-me", true); err != nil {
		t.Fatal(err)
	}
	if _, err := st.RecordUse(old); err != nil {
		t.Fatal(err)
	}
	now = fixed.Add(time.Minute)
	if _, err := st.RecordUse(old); err != nil {
		t.Fatal(err)
	}
	got, err := st.Move(old, neu)
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != neu || got.Note != "keep-me" || got.UseCount != 2 {
		t.Fatalf("moved %+v", got)
	}
	entries, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Path != neu || entries[0].UseCount != 2 {
		t.Fatalf("list %+v", entries)
	}
}

func TestMoveRejectsDestinationTaken(t *testing.T) {
	cfg := t.TempDir()
	st := &Store{ConfigDir: cfg}
	a := filepath.Join(cfg, "a")
	b := filepath.Join(cfg, "b")
	if _, _, err := st.Add(a, "", false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.Add(b, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Move(a, b); err == nil {
		t.Fatal("expected destination already registered")
	}
}

func TestRecordUseAndRank(t *testing.T) {
	cfg := t.TempDir()
	fixed := time.Date(2026, 8, 26, 12, 0, 0, 0, time.UTC)
	now := fixed
	st := &Store{ConfigDir: cfg, Now: func() time.Time { return now }}
	a := filepath.Join(cfg, "a.md")
	b := filepath.Join(cfg, "b.md")
	if _, _, err := st.Add(a, "", false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.Add(b, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.RecordUse(a); err != nil {
		t.Fatal(err)
	}
	now = fixed.Add(time.Minute)
	if _, err := st.RecordUse(b); err != nil {
		t.Fatal(err)
	}
	now = fixed.Add(2 * time.Minute)
	if _, err := st.RecordUse(b); err != nil {
		t.Fatal(err)
	}
	entries, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	ranked := Rank(entries)
	if ranked[0].Path != b || ranked[0].UseCount != 2 {
		t.Fatalf("first=%+v", ranked[0])
	}
	if ranked[1].Path != a || ranked[1].UseCount != 1 {
		t.Fatalf("second=%+v", ranked[1])
	}
}

func TestRecordUseUnknownDoesNotWrite(t *testing.T) {
	cfg := t.TempDir()
	st := &Store{ConfigDir: cfg}
	_, err := st.RecordUse(filepath.Join(cfg, "nope.md"))
	if err == nil {
		t.Fatal("expected error")
	}
	if _, statErr := os.Stat(filesJSONPath(cfg)); !os.IsNotExist(statErr) {
		t.Fatal("files.json must stay missing on unknown path")
	}
}
