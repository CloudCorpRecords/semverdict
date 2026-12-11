# BUILD - semverdict (Go)

Date: 2026-12-10. Lane C of the dependencies resume (Rene directives
2026-12-06, resumed 2026-12-10). Catalog spec: go-shell catalog,
semverdict. Layout modeled on the proven cronnext staged tool.

## What it does

Semantic versioning workbench. Strict semver 2.0.0 parsing (optional v or = prefix), section 11 precedence including numeric below alphanumeric and identifiers beyond uint64, major/minor/patch/prerelease bumps, and ranges: exact, inequalities, caret, tilde, wildcards, partials, hyphen, and/or. Satisfaction is pure precedence, documented against npm. Sort and max-satisfying included.

Fleet shape: one binary, CLI + MCP stdio server over the same logic
(tools: semver_parse, semver_compare, semver_bump, semver_satisfies, semver_sort). Go standard library only, zero external module
dependencies, no network access, deterministic explicit inputs.

## Gates (run 2026-12-10, clean go1.23.4 at ~/workspace/tools/go-clean)

```
$ gofmt -l .        (no output)
$ go vet ./...      (clean)
$ go test ./... -v -count=1
PASS
ok  github.com/CloudCorpRecords/semverdict
```

8 test functions, all passing (about 150 asserted cases): valid and invalid parsing, the section 11 precedence chain, compare edges, 16 bumps plus errors, 57 range verdicts, 12 range errors, sort and max.

CLI and MCP smoke (verified live, initialize + tools/list + tools/call
+ unknown-tool error over stdio): satisfies 1.9.0 ^1.2.3 -> true exit 0; 2.0.0 -> false exit 2; max ^1.0.0 -> 1.10.0; MCP semver_satisfies 0.2.9 in ^0.2.3 -> true.

Dedupe before build: name absent from mcp-rebuild-100/NAMES.json and
from the hold list; GitHub repo existence checked through the API at
publish time and recorded in the lane ledger.

## Files

- go.mod - module github.com/CloudCorpRecords/semverdict, go 1.23
- semver.go - core logic
- main.go - CLI
- tools.go - MCP tool definitions and dispatch
- mcp.go - MCP stdio transport (JSON-RPC 2.0, stdlib only)
- semver_test.go - unit tests
- README.md, LICENSE (MIT), server.json (io.github.CloudCorpRecords/semverdict)
- BUILD.md - this record
