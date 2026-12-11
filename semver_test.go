package main

import (
	"reflect"
	"testing"
)

func mustParse(t *testing.T, s string) Version {
	t.Helper()
	v, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return v
}

func TestParseValid(t *testing.T) {
	cases := map[string]string{
		"0.0.0": "0.0.0", "1.2.3": "1.2.3", "v1.2.3": "1.2.3", "=1.2.3": "1.2.3",
		" 1.2.3 ": "1.2.3", "10.20.30": "10.20.30", "1.0.0-alpha": "1.0.0-alpha",
		"1.0.0-alpha.1": "1.0.0-alpha.1", "1.0.0-0.3.7": "1.0.0-0.3.7",
		"1.0.0-x-y-z.-": "1.0.0-x-y-z.-", "1.0.0+21AF26D3": "1.0.0+21AF26D3",
		"1.0.0-rc.1+build.5": "1.0.0-rc.1+build.5", "1.0.0+0.3.7": "1.0.0+0.3.7",
	}
	for in, want := range cases {
		if got := mustParse(t, in).String(); got != want {
			t.Errorf("Parse(%q) = %q, want %q", in, got, want)
		}
	}
	v := mustParse(t, "1.2.3-rc.2+sha.abc")
	if v.Major != 1 || v.Minor != 2 || v.Patch != 3 || !reflect.DeepEqual(v.Pre, []string{"rc", "2"}) || v.Build != "sha.abc" {
		t.Errorf("parts wrong: %+v", v)
	}
}

func TestParseInvalid(t *testing.T) {
	for _, s := range []string{"", "1", "1.2", "1.2.3.4", "01.2.3", "1.02.3", "1.2.03",
		"1.2.3-01", "1.2.3-", "1.2.3+", "1.2.3-rc..1", "a.b.c", "1.2.x", "-1.2.3",
		"1.2.3 rc", "v1.2", "1.2.3-rc_1", "99999999999999999999.0.0"} {
		if _, err := Parse(s); err == nil {
			t.Errorf("Parse(%q) should fail", s)
		}
	}
}

func TestPrecedenceChain(t *testing.T) {
	// The ordering example from semver 2.0.0 section 11.
	chain := []string{"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta",
		"1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0"}
	for i := 0; i+1 < len(chain); i++ {
		a, b := mustParse(t, chain[i]), mustParse(t, chain[i+1])
		if Compare(a, b) != -1 || Compare(b, a) != 1 || Compare(a, a) != 0 {
			t.Errorf("%s should precede %s", chain[i], chain[i+1])
		}
	}
}

func TestCompareEdges(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"2.0.0", "1.999.999", 1}, {"1.2.0", "1.10.0", -1}, // numeric, not lexical
		{"1.0.0+build.1", "1.0.0+build.2", 0}, // build ignored
		{"1.0.0-rc.1+b1", "1.0.0-rc.1", 0},
		{"1.0.0-1", "1.0.0-alpha", -1}, // numeric below alphanumeric
		{"1.0.0-alpha", "1.0.0-beta", -1},
		{"1.0.0-rc.2", "1.0.0-rc.10", -1},
		{"1.0.0-99999999999999999999", "1.0.0-9999999999999999999", 1}, // beyond uint64
		{"1.0.0-99999999999999999999", "1.0.0-alpha", -1},
		{"0.1.0", "0.1.0-0", 1},
	}
	for _, c := range cases {
		if got := Compare(mustParse(t, c.a), mustParse(t, c.b)); got != c.want {
			t.Errorf("Compare(%s,%s)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestBump(t *testing.T) {
	cases := []struct{ in, kind, pre, want string }{
		{"1.2.3", "major", "", "2.0.0"}, {"1.2.3", "minor", "", "1.3.0"},
		{"1.2.3", "patch", "", "1.2.4"}, {"0.0.0", "patch", "", "0.0.1"},
		{"1.2.3-rc.1", "patch", "", "1.2.3"}, {"1.2.0-rc.1", "minor", "", "1.2.0"},
		{"1.2.3-rc.1", "minor", "", "1.3.0"}, {"2.0.0-rc.1", "major", "", "2.0.0"},
		{"1.2.3-rc.1", "major", "", "2.0.0"}, {"1.2.3+build", "patch", "", "1.2.4"},
		{"1.2.3", "prerelease", "", "1.2.4-rc.0"},
		{"1.2.3", "prerelease", "alpha", "1.2.4-alpha.0"},
		{"1.2.4-rc.0", "prerelease", "", "1.2.4-rc.1"},
		{"1.2.4-rc.9", "prerelease", "", "1.2.4-rc.10"},
		{"1.2.4-alpha.3", "prerelease", "rc", "1.2.4-rc.0"},
		{"1.2.4-rc", "prerelease", "", "1.2.4-rc.0"},
	}
	for _, c := range cases {
		got, err := Bump(mustParse(t, c.in), c.kind, c.pre)
		if err != nil || got.String() != c.want {
			t.Errorf("Bump(%s,%s,%s)=%s,%v want %s", c.in, c.kind, c.pre, got, err, c.want)
		}
	}
	if _, err := Bump(mustParse(t, "1.0.0"), "huge", ""); err == nil {
		t.Error("unknown bump should fail")
	}
	if _, err := Bump(mustParse(t, "1.0.0"), "prerelease", "01"); err == nil {
		t.Error("numeric prerelease id should fail")
	}
	if _, err := Bump(mustParse(t, "1.0.0"), "prerelease", "a_b"); err == nil {
		t.Error("bad prerelease id should fail")
	}
}

func TestSatisfies(t *testing.T) {
	cases := []struct {
		v, r string
		want bool
	}{
		{"1.2.3", "1.2.3", true}, {"1.2.4", "1.2.3", false}, {"1.2.3", "=1.2.3", true},
		{"1.2.3+b", "1.2.3", true},
		{"1.9.9", "^1.2.3", true}, {"2.0.0", "^1.2.3", false}, {"1.2.2", "^1.2.3", false},
		{"0.2.9", "^0.2.3", true}, {"0.3.0", "^0.2.3", false},
		{"0.0.3", "^0.0.3", true}, {"0.0.4", "^0.0.3", false},
		{"1.9.0", "^1.2", true}, {"0.2.9", "^0.2", true}, {"0.3.0", "^0.2", false},
		{"0.0.9", "^0.0", true}, {"0.1.0", "^0.0", false},
		{"1.9.9", "^1", true}, {"0.9.9", "^0", true}, {"1.0.0", "^0", false},
		{"1.2.9", "~1.2.3", true}, {"1.3.0", "~1.2.3", false}, {"1.2.2", "~1.2.3", false},
		{"1.2.9", "~1.2", true}, {"1.9.9", "~1", true}, {"2.0.0", "~1", false},
		{"1.2.9", "1.2.x", true}, {"1.3.0", "1.2.x", false}, {"1.9.0", "1.x", true},
		{"9.9.9", "*", true}, {"0.0.1-rc.1", "*", true}, {"1.2.5", "1.2", true},
		{"1.5.0", "1", true}, {"2.0.0", "1", false},
		{"1.5.0", ">=1.2.3 <2.0.0", true}, {"2.0.0", ">=1.2.3 <2.0.0", false},
		{"1.5.0", ">= 1.2.3 < 2.0.0", true},
		{"2.0.0", ">1", true}, {"1.9.9", ">1", false}, {"1.3.0", ">1.2", true},
		{"1.9.9", "<=1", true}, {"2.0.0", "<=1", false}, {"1.2.9", "<=1.2", true},
		{"1.2.0", "<1.2", false}, {"1.1.9", "<1.2", true},
		{"2.3.4", "1.2.3 - 2.3.4", true}, {"2.3.5", "1.2.3 - 2.3.4", false},
		{"2.3.9", "1.2 - 2.3", true}, {"2.4.0", "1.2 - 2.3", false},
		{"2.9.9", "1.2.3 - 2", true}, {"3.0.0", "1.2.3 - 2", false},
		{"3.1.0", "^1.0.0 || ^3.0.0", true}, {"2.1.0", "^1.0.0 || ^3.0.0", false},
		// Documented precedence semantics: prereleases are not hidden.
		{"1.5.0-rc.1", "^1.2.3", true}, {"2.0.0-rc.1", "^1.2.3", true},
		{"1.2.3-rc.1", "^1.2.3", false},
		{"1.2.3-rc.2", ">=1.2.3-rc.1 <1.2.3", true},
		{"1.0.0", ">*", false}, {"1.0.0", "x", true},
	}
	for _, c := range cases {
		got, err := Satisfies(mustParse(t, c.v), c.r)
		if err != nil || got != c.want {
			t.Errorf("Satisfies(%s,%q)=%v,%v want %v", c.v, c.r, got, err, c.want)
		}
	}
}

func TestRangeErrors(t *testing.T) {
	for _, r := range []string{"", " ", "^^1.2.3", "1.2.3.4", ">= ", "1.x.3",
		"01.2.3", "1.2 - ", "1 - 2 - 3", "^", "1.2-rc.1", "banana", "^1.0.0 ||"} {
		if _, err := ParseRange(r); err == nil {
			t.Errorf("ParseRange(%q) should fail", r)
		}
	}
}

func TestSortAndMax(t *testing.T) {
	in := []string{"1.10.0", "1.2.0", "1.2.0-rc.1", "2.0.0", "0.9.9", "1.2.0+build"}
	got, err := SortVersions(in, false)
	want := []string{"0.9.9", "1.2.0-rc.1", "1.2.0", "1.2.0+build", "1.10.0", "2.0.0"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("sort = %v, %v want %v", got, err, want)
	}
	desc, _ := SortVersions(in, true)
	if desc[0] != "2.0.0" || desc[len(desc)-1] != "0.9.9" {
		t.Errorf("desc = %v", desc)
	}
	best, err := MaxSatisfying(in, "^1.0.0")
	if err != nil || best != "1.10.0" {
		t.Errorf("max = %q, %v", best, err)
	}
	if best, _ := MaxSatisfying(in, "^5.0.0"); best != "" {
		t.Errorf("max with no match = %q", best)
	}
	if _, err := SortVersions([]string{"nope"}, false); err == nil {
		t.Error("sort of invalid should fail")
	}
	if _, err := MaxSatisfying(in, "banana"); err == nil {
		t.Error("max with bad range should fail")
	}
}
