package libskills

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
	skills, missing, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 0 || len(missing) != 0 {
		t.Fatalf("empty registry: skills=%d missing=%d", len(skills), len(missing))
	}
	if _, err := os.Stat(filepath.Join(home, ".config")); !os.IsNotExist(err) {
		t.Fatalf("wrote under HOME: %v", err)
	}
}

func TestListRootsPointsAndMissing(t *testing.T) {
	cfg, roots := seedRegistry(t)
	st := &Store{ConfigDir: cfg}
	skills, missing, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 1 || !strings.HasSuffix(missing[0], "gone") {
		t.Fatalf("missing=%v", missing)
	}
	got := map[string]Skill{}
	for _, s := range skills {
		got[s.Name] = s
		if s.UseCount != 0 || s.LastUsed != nil {
			t.Fatalf("unused %+v", s)
		}
	}
	if _, ok := got["alpha"]; !ok {
		t.Fatal("missing alpha")
	}
	if _, ok := got["beta"]; !ok {
		t.Fatal("missing beta")
	}
	if s, ok := got["outside"]; !ok {
		t.Fatal("missing pointed outside")
	} else if s.FMName != "out-fm" {
		t.Fatalf("fm=%q", s.FMName)
	}
	if _, ok := got["gone"]; ok {
		t.Fatal("missing root must not yield skills")
	}
	for _, s := range skills {
		if !strings.HasSuffix(s.Path, "SKILL.md") {
			t.Fatalf("path=%s", s.Path)
		}
		if s.Dir == "" {
			t.Fatal("dir empty")
		}
	}
	_ = roots
}

func TestRecordUseIncrementsAndRank(t *testing.T) {
	cfg, roots := seedRegistry(t)
	fixed := time.Date(2026, 8, 19, 12, 0, 0, 0, time.UTC)
	now := fixed
	st := &Store{ConfigDir: cfg, Now: func() time.Time { return now }}

	alpha := filepath.Join(roots["root"], "alpha", "SKILL.md")
	beta := filepath.Join(roots["root"], "beta", "SKILL.md")

	if _, err := st.RecordUse(beta); err != nil {
		t.Fatal(err)
	}
	now = fixed.Add(time.Minute)
	if _, err := st.RecordUse(beta); err != nil {
		t.Fatal(err)
	}
	now = fixed.Add(2 * time.Minute)
	got, err := st.RecordUse(alpha)
	if err != nil {
		t.Fatal(err)
	}
	if got.UseCount != 1 || got.LastUsed == nil {
		t.Fatalf("alpha %+v", got)
	}

	skills, _, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	ranked := Rank(skills)
	if ranked[0].Name != "beta" || ranked[0].UseCount != 2 {
		t.Fatalf("first=%+v", ranked[0])
	}
	if ranked[1].Name != "alpha" || ranked[1].UseCount != 1 {
		t.Fatalf("second=%+v", ranked[1])
	}
	if ranked[2].Name != "outside" {
		t.Fatalf("unused should follow by name, got %+v", ranked[2])
	}
}

func TestRecordUseUnknownDoesNotWrite(t *testing.T) {
	cfg, _ := seedRegistry(t)
	st := &Store{ConfigDir: cfg}
	_, err := st.RecordUse(filepath.Join(cfg, "nope", "SKILL.md"))
	if err == nil {
		t.Fatal("expected error")
	}
	if _, statErr := os.Stat(usageJSONPath(cfg)); !os.IsNotExist(statErr) {
		t.Fatal("usage file must stay missing on unknown path")
	}
}

func TestRankUseCountThenLastUsedThenName(t *testing.T) {
	t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Hour)
	in := []Skill{
		{Name: "b", Path: "/b", UseCount: 1, LastUsed: &t1},
		{Name: "a", Path: "/a", UseCount: 1, LastUsed: &t2},
		{Name: "z", Path: "/z", UseCount: 5, LastUsed: &t1},
		{Name: "m", Path: "/m"},
		{Name: "c", Path: "/c"},
	}
	got := Rank(in)
	want := []string{"z", "a", "b", "c", "m"}
	for i, name := range want {
		if got[i].Name != name {
			t.Fatalf("i=%d got=%s want=%s", i, got[i].Name, name)
		}
	}
}

func seedRegistry(t *testing.T) (cfg string, roots map[string]string) {
	t.Helper()
	cfg = t.TempDir()
	root := filepath.Join(cfg, "root")
	outside := filepath.Join(cfg, "outside")
	gone := filepath.Join(cfg, "gone")
	writeSkill(t, filepath.Join(root, "alpha"), "")
	writeSkill(t, filepath.Join(root, "beta"), "")
	writeSkill(t, outside, "---\nname: out-fm\n---\nbody\n")
	f := &File{
		SkillDirs: []SkillDirEntry{
			{Path: root, AddedAt: "2026-01-01T00:00:00Z"},
			{Path: gone, AddedAt: "2026-01-01T00:00:00Z"},
		},
		Points: map[string]PointEntry{
			"alias": {Path: outside, AddedAt: "2026-01-01T00:00:00Z"},
		},
	}
	if err := SaveFile(cfg, f); err != nil {
		t.Fatal(err)
	}
	return cfg, map[string]string{"root": root, "outside": outside}
}

func writeSkill(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if body == "" {
		body = "# skill\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
