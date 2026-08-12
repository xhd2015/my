# Scenario

**Feature**: no skill_dirs and no points → error + hint

```
empty registry -> error: no skill dirs registered + add-dir hint, exit 1
```

## Preconditions

- Missing or empty skills.json.
- Root Setup creates an empty ConfigDir (no skills.json).
- Parent list Setup sets Args to `--list`.

## Steps

1. Inherit empty ConfigDir and `--list`; no leaf-local fixture work.
