# Scenario

**Feature**: `--dry-run` observes and prints would/skip; never mutates

```
link … --dry-run -> [dry-run] lines; agents tree unchanged
```

## Preconditions

- Inherit link HomeDir.

## Steps

1. Descendants set source state and Args including `--dry-run`.
