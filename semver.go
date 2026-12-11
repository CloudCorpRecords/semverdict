// Semantic Versioning 2.0.0 parsing, precedence, bumping, and ranges.
package main

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const serverName = "semverdict"

// Version is a parsed semantic version. Build metadata is kept for
// round-tripping but never affects precedence, per semver 2.0.0 section 10.
type Version struct {
	Major, Minor, Patch uint64
	Pre                 []string // prerelease identifiers, empty for a release
	Build               string
}

var (
	// Official semver 2.0.0 grammar, with an optional leading v or =.
	semverRE = regexp.MustCompile(`^[v=]?(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)
	identRE  = regexp.MustCompile(`^(0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)$`)
)

// Parse parses a strict semver 2.0.0 version. A leading "v" or "=" and
// surrounding spaces are accepted; partial versions such as "1.2" are not
// (they are ranges, see Satisfies).
func Parse(s string) (Version, error) {
	s = strings.TrimSpace(s)
	m := semverRE.FindStringSubmatch(s)
	if m == nil {
		return Version{}, fmt.Errorf("invalid semantic version %q", s)
	}
	v := Version{Build: m[5]}
	nums := []*uint64{&v.Major, &v.Minor, &v.Patch}
	for i, p := range nums {
		n, err := strconv.ParseUint(m[i+1], 10, 64)
		if err != nil {
			return Version{}, fmt.Errorf("version number too large in %q", s)
		}
		*p = n
	}
	if m[4] != "" {
		v.Pre = strings.Split(m[4], ".")
	}
	return v, nil
}

func (v Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if len(v.Pre) > 0 {
		s += "-" + strings.Join(v.Pre, ".")
	}
	if v.Build != "" {
		s += "+" + v.Build
	}
	return s
}

// Compare returns -1, 0, or 1 by semver precedence (section 11): numeric
// core first, a release outranks its prereleases, prerelease identifiers
// compare numerically when numeric, numeric below alphanumeric, and a
// longer identifier list outranks a shorter prefix of itself.
func Compare(a, b Version) int {
	for _, p := range [][2]uint64{{a.Major, b.Major}, {a.Minor, b.Minor}, {a.Patch, b.Patch}} {
		if p[0] != p[1] {
			if p[0] < p[1] {
				return -1
			}
			return 1
		}
	}
	if len(a.Pre) == 0 || len(b.Pre) == 0 {
		switch {
		case len(a.Pre) == len(b.Pre):
			return 0
		case len(a.Pre) == 0:
			return 1
		default:
			return -1
		}
	}
	for i := 0; i < len(a.Pre) && i < len(b.Pre); i++ {
		x, y := a.Pre[i], b.Pre[i]
		if x == y {
			continue
		}
		xn, xErr := strconv.ParseUint(x, 10, 64)
		yn, yErr := strconv.ParseUint(y, 10, 64)
		switch {
		case xErr == nil && yErr == nil:
			// Numeric identifiers have no leading zeroes, but can exceed
			// uint64 in theory; ParseUint success means this path is safe.
			if xn < yn {
				return -1
			}
			return 1
		case xErr == nil:
			return -1
		case yErr == nil:
			return 1
		default:
			// Both alphanumeric, or numeric strings too large for uint64.
			// Digit-only strings compare by length first, then lexically.
			if isDigits(x) && isDigits(y) {
				if len(x) != len(y) {
					if len(x) < len(y) {
						return -1
					}
					return 1
				}
			} else if isDigits(x) {
				return -1
			} else if isDigits(y) {
				return 1
			}
			if x < y {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(a.Pre) < len(b.Pre):
		return -1
	case len(a.Pre) > len(b.Pre):
		return 1
	}
	return 0
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// Bump returns the next version for kind major, minor, patch, or
// prerelease. Bumping clears build metadata. Following the common release
// convention, bumping major/minor/patch of a prerelease of exactly that
// release just drops the prerelease (1.2.3-rc.1 patch-bumps to 1.2.3).
// preID names the prerelease line for prerelease bumps (default "rc"):
// a release becomes patch+1-<id>.0, the same line increments its counter,
// a different line restarts at .0.
func Bump(v Version, kind, preID string) (Version, error) {
	v.Build = ""
	switch kind {
	case "major":
		if len(v.Pre) == 0 || v.Minor != 0 || v.Patch != 0 {
			v.Major++
		}
		v.Minor, v.Patch, v.Pre = 0, 0, nil
	case "minor":
		if len(v.Pre) == 0 || v.Patch != 0 {
			v.Minor++
		}
		v.Patch, v.Pre = 0, nil
	case "patch":
		if len(v.Pre) == 0 {
			v.Patch++
		}
		v.Pre = nil
	case "prerelease":
		if preID == "" {
			preID = "rc"
		}
		if !identRE.MatchString(preID) || isDigits(preID) {
			return Version{}, fmt.Errorf("invalid prerelease id %q", preID)
		}
		if len(v.Pre) == 0 {
			v.Patch++
			v.Pre = []string{preID, "0"}
		} else if v.Pre[0] == preID {
			last := v.Pre[len(v.Pre)-1]
			if n, err := strconv.ParseUint(last, 10, 64); err == nil && len(v.Pre) > 1 {
				v.Pre = append(append([]string{}, v.Pre[:len(v.Pre)-1]...), strconv.FormatUint(n+1, 10))
			} else {
				v.Pre = append(append([]string{}, v.Pre...), "0")
			}
		} else {
			v.Pre = []string{preID, "0"}
		}
	default:
		return Version{}, fmt.Errorf("unknown bump %q (want major, minor, patch, or prerelease)", kind)
	}
	return v, nil
}

// --- Ranges ---------------------------------------------------------------
//
// A range is comparator sets joined by "||" (or). Inside a set, comparators
// are space separated (and). A comparator is one of:
//
//	1.2.3  =1.2.3  > >= < <=1.2.3     exact and inequalities
//	^1.2.3 ^0.2.3 ^0.0.3 ^1.2 ^1      caret: changes that do not modify the
//	                                  left-most non-zero component
//	~1.2.3 ~1.2 ~1                    tilde: patch-level (or minor) changes
//	1.2.x  1.x  x  *  1.2  1          wildcards and partial versions
//	1.2.3 - 2.3.4                     hyphen range, inclusive
//
// Semantics note: satisfaction is pure precedence. Unlike npm, a
// prerelease is not hidden from ranges that fail to mention its tuple;
// 1.5.0-rc.1 satisfies ^1.2.3 because its precedence is inside. That rule
// is simple to state, test, and predict, and it is documented in the README.

type bound struct {
	op string // ">=", "<", "<=", ">", "="
	v  Version
}

func (b bound) test(v Version) bool {
	c := Compare(v, b.v)
	switch b.op {
	case "=":
		return c == 0
	case ">":
		return c > 0
	case ">=":
		return c >= 0
	case "<":
		return c < 0
	case "<=":
		return c <= 0
	}
	return false
}

// partial is a possibly incomplete version in a range: -1 means wildcard.
type partial struct {
	nums  [3]int64
	pre   []string
	build string
}

var partialRE = regexp.MustCompile(`^[v=]?([0-9]+|[xX*])(?:\.([0-9]+|[xX*]))?(?:\.([0-9]+|[xX*]))?(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)

func parsePartial(s string) (partial, error) {
	var p partial
	p.nums = [3]int64{-1, -1, -1}
	if s == "*" || s == "x" || s == "X" || s == "" {
		return p, nil
	}
	m := partialRE.FindStringSubmatch(s)
	if m == nil {
		return p, fmt.Errorf("invalid version in range %q", s)
	}
	seenWild := false
	for i := 0; i < 3; i++ {
		g := m[i+1]
		if g == "" || g == "x" || g == "X" || g == "*" {
			seenWild = true
			continue
		}
		if seenWild {
			return p, fmt.Errorf("number after wildcard in %q", s)
		}
		if len(g) > 1 && g[0] == '0' {
			return p, fmt.Errorf("leading zero in %q", s)
		}
		n, err := strconv.ParseInt(g, 10, 64)
		if err != nil {
			return p, fmt.Errorf("version number too large in %q", s)
		}
		p.nums[i] = n
	}
	if m[4] != "" {
		if p.nums[2] < 0 {
			return p, fmt.Errorf("prerelease needs a full version in %q", s)
		}
		p.pre = strings.Split(m[4], ".")
	}
	p.build = m[5]
	return p, nil
}

func (p partial) floor() Version {
	v := Version{Pre: p.pre, Build: p.build}
	for i, n := range p.nums {
		if n < 0 {
			n = 0
		}
		switch i {
		case 0:
			v.Major = uint64(n)
		case 1:
			v.Minor = uint64(n)
		case 2:
			v.Patch = uint64(n)
		}
	}
	return v
}

// expand turns one comparator into primitive bounds. An empty result means
// "any version" (a bare wildcard).
func expand(tok string) ([]bound, error) {
	if tok == "*" || tok == "x" || tok == "X" {
		return nil, nil
	}
	op := ""
	rest := tok
	for _, cand := range []string{">=", "<=", ">", "<", "=", "^", "~"} {
		if strings.HasPrefix(tok, cand) {
			op, rest = cand, strings.TrimSpace(tok[len(cand):])
			break
		}
	}
	p, err := parsePartial(rest)
	if err != nil {
		return nil, err
	}
	if p.nums[0] < 0 {
		if op == ">" || op == "<" {
			// >* and <* match nothing; encode as an impossible pair.
			return []bound{{"<", Version{}}}, nil
		}
		return nil, nil
	}
	f := p.floor()
	full := p.nums[2] >= 0
	switch op {
	case "^":
		var hi Version
		switch {
		case p.nums[1] < 0: // ^1, ^0
			hi = Version{Major: f.Major + 1}
		case p.nums[2] < 0: // ^1.2, ^0.2, ^0.0
			if f.Major == 0 {
				hi = Version{Minor: f.Minor + 1}
			} else {
				hi = Version{Major: f.Major + 1}
			}
		case f.Major > 0:
			hi = Version{Major: f.Major + 1}
		case f.Minor > 0:
			hi = Version{Minor: f.Minor + 1}
		default:
			hi = Version{Patch: f.Patch + 1}
		}
		return []bound{{">=", f}, {"<", hi}}, nil
	case "~":
		if p.nums[1] < 0 {
			return []bound{{">=", f}, {"<", Version{Major: f.Major + 1}}}, nil
		}
		return []bound{{">=", f}, {"<", Version{Major: f.Major, Minor: f.Minor + 1}}}, nil
	case "", "=":
		if full {
			return []bound{{"=", f}}, nil
		}
		if p.nums[1] < 0 {
			return []bound{{">=", f}, {"<", Version{Major: f.Major + 1}}}, nil
		}
		return []bound{{">=", f}, {"<", Version{Major: f.Major, Minor: f.Minor + 1}}}, nil
	case ">=", "<":
		return []bound{{op, f}}, nil
	case ">":
		if full {
			return []bound{{">", f}}, nil
		}
		if p.nums[1] < 0 { // >1 means >=2.0.0
			return []bound{{">=", Version{Major: f.Major + 1}}}, nil
		}
		return []bound{{">=", Version{Major: f.Major, Minor: f.Minor + 1}}}, nil
	case "<=":
		if full {
			return []bound{{"<=", f}}, nil
		}
		if p.nums[1] < 0 { // <=1 means <2.0.0
			return []bound{{"<", Version{Major: f.Major + 1}}}, nil
		}
		return []bound{{"<", Version{Major: f.Major, Minor: f.Minor + 1}}}, nil
	}
	return nil, fmt.Errorf("invalid comparator %q", tok)
}

func parseSet(s string) ([]bound, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("empty comparator set in range")
	}
	// Hyphen range: "1.2.3 - 2.3" (spaces around the hyphen are required,
	// which is what keeps it distinct from a prerelease hyphen).
	if parts := strings.Split(s, " - "); len(parts) == 2 {
		lo, err := parsePartial(strings.TrimSpace(parts[0]))
		if err != nil {
			return nil, err
		}
		hi, err := parsePartial(strings.TrimSpace(parts[1]))
		if err != nil {
			return nil, err
		}
		if lo.nums[0] < 0 || hi.nums[0] < 0 {
			return nil, fmt.Errorf("wildcard endpoint in hyphen range %q", s)
		}
		bounds := []bound{{">=", lo.floor()}}
		hf := hi.floor()
		switch {
		case hi.nums[2] >= 0:
			bounds = append(bounds, bound{"<=", hf})
		case hi.nums[1] >= 0:
			bounds = append(bounds, bound{"<", Version{Major: hf.Major, Minor: hf.Minor + 1}})
		default:
			bounds = append(bounds, bound{"<", Version{Major: hf.Major + 1}})
		}
		return bounds, nil
	} else if len(parts) > 2 {
		return nil, fmt.Errorf("too many hyphens in range %q", s)
	}
	// Allow ">= 1.2.3" by gluing a bare operator to the next token.
	fields := strings.Fields(s)
	var toks []string
	for i := 0; i < len(fields); i++ {
		switch fields[i] {
		case ">", ">=", "<", "<=", "=", "^", "~":
			if i+1 >= len(fields) {
				return nil, fmt.Errorf("operator %q with no version", fields[i])
			}
			toks = append(toks, fields[i]+fields[i+1])
			i++
		default:
			toks = append(toks, fields[i])
		}
	}
	var bounds []bound
	for _, tok := range toks {
		b, err := expand(tok)
		if err != nil {
			return nil, err
		}
		bounds = append(bounds, b...)
	}
	return bounds, nil
}

// ParseRange validates a range and returns its comparator sets.
func ParseRange(s string) ([][]bound, error) {
	if strings.TrimSpace(s) == "" {
		return nil, fmt.Errorf("empty range")
	}
	var sets [][]bound
	for _, part := range strings.Split(s, "||") {
		set, err := parseSet(part)
		if err != nil {
			return nil, err
		}
		sets = append(sets, set)
	}
	return sets, nil
}

// Satisfies reports whether v is inside the range, by precedence.
func Satisfies(v Version, rangeStr string) (bool, error) {
	sets, err := ParseRange(rangeStr)
	if err != nil {
		return false, err
	}
	for _, set := range sets {
		ok := true
		for _, b := range set {
			if !b.test(v) {
				ok = false
				break
			}
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

// SortVersions parses and sorts version strings by precedence, ties broken
// by the string itself so build-metadata variants order deterministically.
func SortVersions(in []string, descending bool) ([]string, error) {
	type item struct {
		s string
		v Version
	}
	items := make([]item, 0, len(in))
	for _, s := range in {
		v, err := Parse(s)
		if err != nil {
			return nil, err
		}
		items = append(items, item{v.String(), v})
	}
	sort.SliceStable(items, func(i, j int) bool {
		c := Compare(items[i].v, items[j].v)
		if c == 0 {
			c = strings.Compare(items[i].s, items[j].s)
		}
		if descending {
			return c > 0
		}
		return c < 0
	})
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.s
	}
	return out, nil
}

// MaxSatisfying returns the highest-precedence version in the list that
// satisfies the range, or "" when none does.
func MaxSatisfying(in []string, rangeStr string) (string, error) {
	if _, err := ParseRange(rangeStr); err != nil {
		return "", err
	}
	best := ""
	var bestV Version
	for _, s := range in {
		v, err := Parse(s)
		if err != nil {
			return "", err
		}
		ok, _ := Satisfies(v, rangeStr)
		if ok && (best == "" || Compare(v, bestV) > 0) {
			best, bestV = v.String(), v
		}
	}
	return best, nil
}
