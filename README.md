# semverdict

A semantic versioning workbench: parse and validate strict semver 2.0.0
versions, compare by precedence, bump, test versions against range
expressions, sort, and pick the highest version a range allows. Pure
local computation, Go standard library only, no network access and no
external dependencies.

Part of the CloudCorpRecords fleet: one binary that works as a CLI and
as an MCP server over the same logic.

## Install

```
go install github.com/CloudCorpRecords/semverdict@v0.1.0
```

## CLI

```
semverdict parse 1.2.3-rc.2+build.5 --json
# {"build":"build.5","isPrerelease":true,"major":1,"minor":2,"patch":3,
#  "prerelease":["rc","2"],"version":"1.2.3-rc.2+build.5"}

semverdict compare 1.0.0-rc.1 1.0.0      # -1
semverdict bump 1.2.3 minor              # 1.3.0
semverdict bump 1.2.3 prerelease         # 1.2.4-rc.0
semverdict bump 1.2.4-rc.0 prerelease    # 1.2.4-rc.1
semverdict satisfies 1.9.0 '^1.2.3'      # true, exit 0
semverdict satisfies 2.0.0 '^1.2.3'      # false, exit 2
semverdict max '^1.0.0' 1.2.0 1.10.0 2.0.0   # 1.10.0
semverdict sort 1.10.0 1.2.0 1.2.0-rc.1
semverdict validate 01.2.3               # invalid, exit 2
```

Exit codes are script friendly: 0 for success or a true verdict, 2 for
a false verdict (invalid version, unsatisfied range, no max), 1 for
usage and parse errors.

## Ranges

Exact (`1.2.3`, `=1.2.3`), inequalities (`>`, `>=`, `<`, `<=`), caret
(`^1.2.3`, `^0.2.3`, `^0.0.3`, `^1.2`, `^1`), tilde (`~1.2.3`, `~1.2`,
`~1`), wildcards and partials (`1.2.x`, `1.x`, `*`, `1.2`, `1`), hyphen
ranges (`1.2.3 - 2.3.4`, partial endpoints allowed), spaces for and,
and `||` for or. Partial inequalities follow the usual convention:
`>1.2` means at least 1.3.0 and `<=1` means below 2.0.0.

One deliberate difference from npm: satisfaction is pure precedence.
npm hides a prerelease from any range that fails to mention its
major/minor/patch tuple; here `1.5.0-rc.1` satisfies `^1.2.3` because
its precedence is inside the range, and `2.0.0-rc.1` does too because
it precedes 2.0.0. The rule is one sentence long, and the tests pin it.

Precedence itself is semver 2.0.0 section 11 exactly, including numeric
prerelease identifiers ranking below alphanumeric ones, build metadata
ignored, and identifiers too large for a 64-bit integer.

## MCP

`semverdict mcp` serves five tools over stdio: `semver_parse`,
`semver_compare`, `semver_bump`, `semver_satisfies`, and `semver_sort`
(which also answers max-satisfying when a range is given).

## Build and test

```
go build ./...
go test ./...
```

## License

MIT
