package libtemplates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestListNeverTouchesHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("MY_CONFIG_DIR", "")
	cfg := t.TempDir()
	st := &Store{ConfigDir: cfg}
	templates, missing, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) != 0 || len(missing) != 0 {
		t.Fatalf("empty registry: templates=%d missing=%d", len(templates), len(missing))
	}
	if _, err := os.Stat(filepath.Join(home, ".config")); !os.IsNotExist(err) {
		t.Fatalf("wrote under HOME: %v", err)
	}
}

func TestListRootsAndMissing(t *testing.T) {
	cfg, roots := seedRegistry(t)
	st := &Store{ConfigDir: cfg}
	templates, missing, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 1 || !strings.HasSuffix(missing[0], "gone") {
		t.Fatalf("missing=%v", missing)
	}
	got := map[string]Template{}
	for _, tmpl := range templates {
		got[tmpl.Name] = tmpl
		if tmpl.UseCount != 0 || tmpl.LastUsed != nil {
			t.Fatalf("unused %+v", tmpl)
		}
	}
	if s, ok := got["brainstorm sink"]; !ok {
		t.Fatal("missing brainstorm sink")
	} else if !strings.Contains(s.Body, "/brainstorm following") {
		t.Fatalf("body=%q", s.Body)
	} else if s.Description == "" {
		t.Fatal("expected description")
	}
	if _, ok := got["plain"]; !ok {
		t.Fatal("missing plain (no frontmatter)")
	}
	if _, ok := got["gone"]; ok {
		t.Fatal("missing root must not yield templates")
	}
	_ = roots
}

func TestRecordUseIncrementsAndRank(t *testing.T) {
	cfg, roots := seedRegistry(t)
	fixed := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	now := fixed
	st := &Store{ConfigDir: cfg, Now: func() time.Time { return now }}

	sink := filepath.Join(roots["root"], "brainstorm-sink.md")
	plain := filepath.Join(roots["root"], "plain.md")

	if _, err := st.RecordUse(plain); err != nil {
		t.Fatal(err)
	}
	now = fixed.Add(time.Minute)
	if _, err := st.RecordUse(plain); err != nil {
		t.Fatal(err)
	}
	now = fixed.Add(2 * time.Minute)
	got, err := st.RecordUse(sink)
	if err != nil {
		t.Fatal(err)
	}
	if got.UseCount != 1 || got.LastUsed == nil {
		t.Fatalf("sink %+v", got)
	}

	templates, _, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	ranked := Rank(templates)
	if ranked[0].Name != "plain" || ranked[0].UseCount != 2 {
		t.Fatalf("first=%+v", ranked[0])
	}
	if Title(ranked[1]) != "brainstorm sink" || ranked[1].UseCount != 1 {
		t.Fatalf("second=%+v", ranked[1])
	}
}

func TestRecordUseUnknownDoesNotWrite(t *testing.T) {
	cfg, _ := seedRegistry(t)
	st := &Store{ConfigDir: cfg}
	_, err := st.RecordUse(filepath.Join(cfg, "nope.md"))
	if err == nil {
		t.Fatal("expected error")
	}
	if _, statErr := os.Stat(usageJSONPath(cfg)); !os.IsNotExist(statErr) {
		t.Fatal("usage file must stay missing on unknown path")
	}
}

func TestSplitFrontmatterBody(t *testing.T) {
	fm, body, ok := splitFrontmatter("---\nname: x\n---\nhello\n")
	if !ok || !strings.Contains(fm, "name: x") || strings.TrimSpace(body) != "hello" {
		t.Fatalf("fm=%q body=%q ok=%v", fm, body, ok)
	}
	_, body2, ok2 := splitFrontmatter("no fm\n")
	if ok2 || body2 != "no fm\n" {
		t.Fatalf("no-fm body=%q ok=%v", body2, ok2)
	}
}

func seedRegistry(t *testing.T) (cfg string, roots map[string]string) {
	t.Helper()
	cfg = t.TempDir()
	root := filepath.Join(cfg, "root")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTemplate(t, filepath.Join(root, "brainstorm-sink.md"), `---
name: brainstorm sink
description: Sink knowledge about X via SINK.md
tags: [brainstorm, sink]
---
/brainstorm following ~/seatalk-local-bot/knowledge-base-hub/SINK.md, propose sink knowledge about X
`)
	writeTemplate(t, filepath.Join(root, "plain.md"), "plain body only\n")
	gone := filepath.Join(cfg, "gone")
	if err := SaveFile(cfg, &File{
		TemplateDirs: []TemplateDirEntry{
			{Path: root, AddedAt: "2026-01-01T00:00:00Z"},
			{Path: gone, AddedAt: "2026-01-01T00:00:00Z"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	return cfg, map[string]string{"root": root, "gone": gone}
}

func writeTemplate(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
