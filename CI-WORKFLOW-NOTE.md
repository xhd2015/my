# CI workflow note

## status

`updated`

## branch / remote / push

| Field | Value |
|-------|--------|
| Branch | `master-2026-08-06-use-go-best-practice-to-review-current-project` |
| Remote | `ssh://git@github.com/xhd2015/my.git` (`origin`) |
| Upstream | `origin/master-2026-08-06-use-go-best-practice-to-review-current-project` (set on push) |
| Push result | **success** — `c4cc399..af64f5a  HEAD -> master-2026-08-06-use-go-best-practice-to-review-current-project` |
| Commit SHA | `af64f5a08dc7e5e6f5f3c12127079d5da9e22ba9` (short: `af64f5a`) |
| Commit subject | `ci: align GitHub Actions test workflow with doctest pattern` |

## paths changed (in push commit)

- `.github/workflows/test.yml` — full doctest-pattern CI
- `script/ci/coverage-package-table.py` — package breakdown helper for step summary

## how to view Actions for this push

- Repo: https://github.com/xhd2015/my
- Actions (all): https://github.com/xhd2015/my/actions
- Filter by branch: https://github.com/xhd2015/my/actions?query=branch%3Amaster-2026-08-06-use-go-best-practice-to-review-current-project
- Workflow file on branch: https://github.com/xhd2015/my/blob/master-2026-08-06-use-go-best-practice-to-review-current-project/.github/workflows/test.yml
- Commit: https://github.com/xhd2015/my/commit/af64f5a08dc7e5e6f5f3c12127079d5da9e22ba9

## how this differs from doctest’s workflow

| Area | doctest reference | this repo (`my`) |
|------|-------------------|------------------|
| Runner | `ubuntu-latest` + `setup-go` from `go.mod` | same |
| `COVERPKG` | `github.com/xhd2015/doctest/...` | `github.com/xhd2015/my/...` |
| Doctest install | `go install ./cmd/doctest` (this checkout) | `go install github.com/xhd2015/doctest/cmd/doctest@latest` (consumer) |
| Discovery | `--label '!e2e'` + cover | same |
| E2E | `--label e2e` + cover | same stage kept for full pattern (few/no e2e leaves today) |
| xgo merge | gotest + discovery + e2e | same |
| Package table | `script/ci/coverage-package-table.py` for `doctest` module | same helper, module prefix `github.com/xhd2015/my/` |
| Artifacts | three profiles + merged | same |

## prior gaps closed

Previous workflow used a `golang:` container, bare `go test` / `doctest --label-all`, and no coverage merge/summary/artifacts. Now matches the doctest pattern with module-appropriate paths.
