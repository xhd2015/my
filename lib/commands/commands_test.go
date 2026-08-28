package commands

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

func TestAddAndDuplicateNote(t *testing.T) {
	cfg := t.TempDir()
	st := &Store{ConfigDir: cfg}
	cmd := "kool iterm2 tab-set run services"
	got, dup, err := st.Add(cmd, "tab-set run services", true)
	if err != nil || dup {
		t.Fatalf("add: %+v dup=%v err=%v", got, dup, err)
	}
	if got.Command != cmd || got.Note != "tab-set run services" || got.Name != "tab-set run services" {
		t.Fatalf("got=%+v", got)
	}

	got2, dup2, err := st.Add("  "+cmd+"  ", "renamed", true)
	if err != nil || !dup2 {
		t.Fatalf("dup=%v err=%v", dup2, err)
	}
	if got2.Note != "renamed" {
		t.Fatalf("note=%q", got2.Note)
	}

	entries, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("list=%d", len(entries))
	}
}

func TestAddWithoutNoteUsesCommandAsName(t *testing.T) {
	cfg := t.TempDir()
	st := &Store{ConfigDir: cfg}
	cmd := "echo hello"
	got, _, err := st.Add(cmd, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != cmd || got.Note != "" {
		t.Fatalf("got=%+v", got)
	}
}

func TestAddEmptyRejected(t *testing.T) {
	cfg := t.TempDir()
	st := &Store{ConfigDir: cfg}
	if _, _, err := st.Add("   ", "", false); err == nil {
		t.Fatal("expected error")
	}
}

func TestRemoveDropsUsage(t *testing.T) {
	cfg := t.TempDir()
	fixed := time.Date(2026, 8, 26, 12, 0, 0, 0, time.UTC)
	st := &Store{ConfigDir: cfg, Now: func() time.Time { return fixed }}
	cmd := "echo tracked"
	if _, _, err := st.Add(cmd, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.RecordUse(cmd); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Remove(cmd); err != nil {
		t.Fatal(err)
	}
	entries, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("still listed: %+v", entries)
	}
	if _, err := st.RecordUse(cmd); err == nil {
		t.Fatal("expected not registered after remove")
	}
}

func TestRecordUseAndRank(t *testing.T) {
	cfg := t.TempDir()
	fixed := time.Date(2026, 8, 26, 12, 0, 0, 0, time.UTC)
	now := fixed
	st := &Store{ConfigDir: cfg, Now: func() time.Time { return now }}
	a := "echo a"
	b := "echo b"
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
	if ranked[0].Command != b || ranked[0].UseCount != 2 {
		t.Fatalf("first=%+v", ranked[0])
	}
	if ranked[1].Command != a || ranked[1].UseCount != 1 {
		t.Fatalf("second=%+v", ranked[1])
	}
}

func TestRecordUseUnknownDoesNotWrite(t *testing.T) {
	cfg := t.TempDir()
	st := &Store{ConfigDir: cfg}
	_, err := st.RecordUse("echo nope")
	if err == nil {
		t.Fatal("expected error")
	}
	if _, statErr := os.Stat(commandsJSONPath(cfg)); !os.IsNotExist(statErr) {
		t.Fatal("commands.json must stay missing on unknown command")
	}
}
