package skills

import (
	"io"
	"os"
)

// ColorMode selects ANSI color policy for human-facing skills output.
type ColorMode int

const (
	ColorAuto ColorMode = iota // default: TTY and no NO_COLOR
	ColorAlways                // --color
	ColorNever                 // --no-color
)

const (
	ansiReset  = "\x1b[0m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiGray   = "\x1b[90m"
)

// ResolveColor returns whether ANSI escapes should be emitted.
func ResolveColor(mode ColorMode, stdoutIsTTY bool, noColorEnv string) bool {
	switch mode {
	case ColorAlways:
		return true
	case ColorNever:
		return false
	default: // ColorAuto
		if noColorEnv != "" {
			return false
		}
		return stdoutIsTTY
	}
}

type colorStyle struct{ enabled bool }

func newColorStyle(enabled bool) colorStyle {
	return colorStyle{enabled: enabled}
}

func (c colorStyle) wrap(code, s string) string {
	if !c.enabled {
		return s
	}
	return code + s + ansiReset
}

func (c colorStyle) red(s string) string    { return c.wrap(ansiRed, s) }
func (c colorStyle) green(s string) string  { return c.wrap(ansiGreen, s) }
func (c colorStyle) yellow(s string) string { return c.wrap(ansiYellow, s) }
func (c colorStyle) gray(s string) string   { return c.wrap(ansiGray, s) }

func writerIsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	if err != nil {
		return false
	}
	return (st.Mode() & os.ModeCharDevice) != 0
}

func resolveStdoutTTY(opts Options, stdout io.Writer) bool {
	if opts.StdoutIsTTY != nil {
		return *opts.StdoutIsTTY
	}
	return writerIsTTY(stdout)
}
