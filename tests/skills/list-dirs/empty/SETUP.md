# Scenario

**Feature**: empty registry soft message

```
empty skills.json / missing file -> stdout (no skill dirs registered)
```

## Preconditions

- No skills.json or empty skill_dirs.
- Root Setup creates an empty ConfigDir (no skills.json).
- Parent list-dirs Setup sets Args to `--list-dirs`.

## Steps

1. Inherit empty ConfigDir and `--list-dirs`; no leaf-local fixture work.
