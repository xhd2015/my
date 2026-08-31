package skills

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// agentsSkillsRoot is $HOME/.agents/skills (HomeDir-injectable).
func agentsSkillsRoot(home string) string {
	return filepath.Join(home, ".agents", "skills")
}

// resolveLinkSource accepts a SKILL.md file or a skill directory containing one.
// Returns absolute skill dir, absolute SKILL.md path, and skill name (dir basename).
func resolveLinkSource(path string, disp pathDisplay) (skillDir, skillMD, name string, errMsg string) {
	abs, err := resolvePath(path)
	if err != nil {
		return "", "", "", fmt.Sprintf("error: %v", err)
	}

	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", "", fmt.Sprintf("error: path not found: %s", disp.format(abs))
		}
		return "", "", "", fmt.Sprintf("error: %v", err)
	}

	skillDir = abs
	if !info.IsDir() {
		if filepath.Base(abs) != "SKILL.md" {
			return "", "", "", fmt.Sprintf("error: path is not a skill directory or SKILL.md: %s", disp.format(abs))
		}
		skillDir = filepath.Dir(abs)
	}

	md, ok := skillMDValid(skillDir)
	if !ok {
		return "", "", "", fmt.Sprintf("error: skill directory missing SKILL.md: %s", disp.format(skillDir))
	}
	skillDir, err = filepath.Abs(skillDir)
	if err != nil {
		return "", "", "", fmt.Sprintf("error: %v", err)
	}
	md, err = filepath.Abs(md)
	if err != nil {
		return "", "", "", fmt.Sprintf("error: %v", err)
	}
	return skillDir, md, filepath.Base(skillDir), ""
}

type linkProbe struct {
	destDir    string
	destLink   string
	needMkdir  bool
	alreadyOK  bool
	conflict   string // non-empty => hard error (display-ready)
	existingTo string // readlink target when symlink present (abs if resolvable)
}

func probeLinkDest(destDir, destLink, wantMD string, disp pathDisplay) linkProbe {
	p := linkProbe{destDir: destDir, destLink: destLink}

	dirInfo, dirErr := os.Stat(destDir)
	switch {
	case dirErr == nil && !dirInfo.IsDir():
		p.conflict = fmt.Sprintf("error: agents skill path is not a directory: %s", disp.format(destDir))
		return p
	case dirErr != nil && os.IsNotExist(dirErr):
		p.needMkdir = true
	case dirErr != nil:
		p.conflict = fmt.Sprintf("error: %v", dirErr)
		return p
	}

	fi, err := os.Lstat(destLink)
	if err != nil {
		if os.IsNotExist(err) {
			return p
		}
		p.conflict = fmt.Sprintf("error: %v", err)
		return p
	}

	if fi.Mode()&os.ModeSymlink == 0 {
		p.conflict = fmt.Sprintf("error: destination exists and is not a symlink: %s", disp.format(destLink))
		return p
	}

	target, err := os.Readlink(destLink)
	if err != nil {
		p.conflict = fmt.Sprintf("error: %v", err)
		return p
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(destDir, target)
	}
	target, err = filepath.Abs(target)
	if err != nil {
		p.conflict = fmt.Sprintf("error: %v", err)
		return p
	}
	p.existingTo = target

	if filepath.Clean(target) == filepath.Clean(wantMD) {
		p.alreadyOK = true
		return p
	}
	p.conflict = fmt.Sprintf("error: destination already linked elsewhere: %s -> %s", disp.format(destLink), disp.format(target))
	return p
}

func runLink(stdout, stderr io.Writer, opts Options, source string, dryRun bool, style colorStyle, disp pathDisplay) int {
	home, err := resolveHomeDir(opts)
	if err != nil {
		fmt.Fprintln(stderr, style.red(fmt.Sprintf("error: %v", err)))
		return 1
	}

	skillDir, skillMD, name, errMsg := resolveLinkSource(source, disp)
	_ = skillDir
	if errMsg != "" {
		fmt.Fprintln(stderr, style.red(errMsg))
		return 1
	}

	destDir := filepath.Join(agentsSkillsRoot(home), name)
	destLink := filepath.Join(destDir, "SKILL.md")
	probe := probeLinkDest(destDir, destLink, skillMD, disp)
	if probe.conflict != "" {
		fmt.Fprintln(stderr, style.red(probe.conflict))
		return 1
	}

	if dryRun {
		if probe.alreadyOK {
			fmt.Fprintf(stdout, "%s skip: already linked %s -> %s\n",
				style.gray("[dry-run]"),
				disp.format(destLink),
				disp.format(skillMD),
			)
			return 0
		}
		if probe.needMkdir {
			fmt.Fprintf(stdout, "%s would mkdir %s\n", style.gray("[dry-run]"), disp.format(destDir))
		}
		fmt.Fprintf(stdout, "%s would ln -s %s %s\n",
			style.gray("[dry-run]"),
			disp.format(skillMD),
			disp.format(destLink),
		)
		return 0
	}

	if probe.alreadyOK {
		fmt.Fprintf(stdout, "%s: %s -> %s\n",
			style.green("already linked"),
			disp.format(destLink),
			disp.format(skillMD),
		)
		return 0
	}

	if probe.needMkdir {
		if err := os.MkdirAll(destDir, 0o755); err != nil {
			fmt.Fprintln(stderr, style.red(fmt.Sprintf("error: %v", err)))
			return 1
		}
	}

	if err := os.Symlink(skillMD, destLink); err != nil {
		fmt.Fprintln(stderr, style.red(fmt.Sprintf("error: %v", err)))
		return 1
	}
	fmt.Fprintf(stdout, "%s %s -> %s\n",
		style.green("linked"),
		disp.format(destLink),
		disp.format(skillMD),
	)
	return 0
}
