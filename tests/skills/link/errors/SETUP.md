# Scenario

**Feature**: link hard-fails on missing/invalid source or conflicting dest

```
bad Args / dest conflict -> error: …; exit 1; no partial link when conflict
```

## Preconditions

- Inherit link HomeDir.

## Steps

1. Descendants set failing fixtures.
