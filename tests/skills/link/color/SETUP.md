# Scenario

**Feature**: `--color` / `--no-color` gate ANSI on link status lines

```
link … --color|--no-color -> green status token present/absent
```

## Preconditions

- Harness stdout is a pipe (auto off); force flags own color.

## Steps

1. Descendants set color flags on a successful link.
