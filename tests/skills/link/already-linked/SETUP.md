# Scenario

**Feature**: identical existing symlink → already linked (no write)

```
pre-existing correct symlink -> stdout already linked; FS unchanged
```

## Preconditions

- Dest symlink already points at source SKILL.md.

## Steps

1. Descendants pre-create link; run `link` again.
