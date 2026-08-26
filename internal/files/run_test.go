package files

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunAddListMoveRemove(t *testing.T) {
	cfg := t.TempDir()
	var out, errBuf bytes.Buffer
	missing := filepath.Join(cfg, "gone", "draft.md")
	code := Run([]string{"--add", missing, "--note", "future"}, Options{
		ConfigDir: cfg,
		Stdout:    &out,
		Stderr:    &errBuf,
	})
	if code != 0 {
		t.Fatalf("add code=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "added:") {
		t.Fatalf("stdout=%q", out.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run([]string{"--list"}, Options{ConfigDir: cfg, Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("list code=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "missing") || !strings.Contains(out.String(), "future") {
		t.Fatalf("list=%q", out.String())
	}

	reloc := filepath.Join(cfg, "relocated.md")
	out.Reset()
	errBuf.Reset()
	code = Run([]string{"--mv", missing, reloc}, Options{ConfigDir: cfg, Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("mv code=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "moved:") {
		t.Fatalf("mv stdout=%q", out.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run([]string{"--rm", reloc}, Options{ConfigDir: cfg, Stdout: &out, Stderr: &errBuf})
	if code != 0 {
		t.Fatalf("rm code=%d stderr=%s", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = Run([]string{"--list"}, Options{ConfigDir: cfg, Stdout: &out, Stderr: &errBuf})
	if code != 1 {
		t.Fatalf("empty list want exit 1, got %d stdout=%q", code, out.String())
	}
	if !strings.Contains(errBuf.String(), "no paths registered") {
		t.Fatalf("stderr=%q", errBuf.String())
	}
}

func TestRunMoveRequiresTwoArgs(t *testing.T) {
	cfg := t.TempDir()
	var errBuf bytes.Buffer
	code := Run([]string{"--mv", "only-one"}, Options{ConfigDir: cfg, Stderr: &errBuf, Stdout: ioDiscard{}})
	if code != 1 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(errBuf.String(), "exactly 2") {
		t.Fatalf("stderr=%q", errBuf.String())
	}
}

func TestRunHelp(t *testing.T) {
	// less-flags Help writes to os.Stdout; we only assert exit 0 + ErrHelp path.
	code := Run([]string{"--help"}, Options{Stdout: ioDiscard{}, Stderr: ioDiscard{}})
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }
