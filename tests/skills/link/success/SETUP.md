# Scenario

**Feature**: link creates `~/.agents/skills/<name>/SKILL.md` symlink

```
link path -> mkdir if needed + symlink; stdout linked DEST -> SRC
```

## Preconditions

- Inherit link HomeDir; source skill exists.

## Steps

1. Descendants choose file vs directory source arg.
