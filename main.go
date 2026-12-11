// semverdict: semantic versioning workbench.
//
// Usage:
//
//	semverdict parse <version> [--json]
//	semverdict validate <version>
//	semverdict compare <a> <b>
//	semverdict bump <version> <major|minor|patch|prerelease> [--pre rc]
//	semverdict satisfies <version> <range>
//	semverdict sort [--desc] <version>...
//	semverdict max <range> <version>...
//	semverdict mcp
//
// Exit codes: 0 success (or a true verdict), 1 error, 2 a false verdict
// for validate, satisfies, and max with no match, so scripts can branch
// on $? without parsing output. All computation is local and deterministic.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "semverdict:", err)
	}
	os.Exit(code)
}

func run(args []string) (int, error) {
	if len(args) == 0 {
		usage()
		return 1, fmt.Errorf("no command given")
	}
	switch args[0] {
	case "parse":
		return 0, cmdParse(args[1:])
	case "validate":
		return cmdValidate(args[1:])
	case "compare":
		return 0, cmdCompare(args[1:])
	case "bump":
		return 0, cmdBump(args[1:])
	case "satisfies":
		return cmdSatisfies(args[1:])
	case "sort":
		return 0, cmdSort(args[1:])
	case "max":
		return cmdMax(args[1:])
	case "mcp":
		return 0, serveMCP()
	case "-h", "--help", "help":
		usage()
		return 0, nil
	default:
		usage()
		return 1, fmt.Errorf("unknown command %q", args[0])
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `semverdict - semantic versioning workbench

Commands:
  parse <version> [--json]        Show the parts of a version.
  validate <version>              Print "valid" (exit 0) or the error (exit 2).
  compare <a> <b>                 Print -1, 0, or 1 by semver precedence.
  bump <version> <kind> [--pre rc]
                                  kind is major, minor, patch, or prerelease.
  satisfies <version> <range>     Print true/false; exit 0 when true, 2 when false.
  sort [--desc] <version>...      Print versions in precedence order.
  max <range> <version>...        Highest version in the range (exit 2 if none).
  mcp                             Serve the same operations over MCP stdio.

Ranges: exact, > >= < <=, caret ^1.2.3, tilde ~1.2.3, wildcards 1.2.x,
partials 1.2, hyphen "1.2.3 - 2.3.4", space for and, || for or.
Satisfaction is pure precedence: prereleases are not hidden from ranges.
`)
}

func versionMap(v Version) map[string]any {
	pre := v.Pre
	if pre == nil {
		pre = []string{}
	}
	return map[string]any{
		"version": v.String(), "major": v.Major, "minor": v.Minor, "patch": v.Patch,
		"prerelease": pre, "build": v.Build, "isPrerelease": len(v.Pre) > 0,
	}
}

func cmdParse(args []string) error {
	fs := flag.NewFlagSet("parse", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "emit JSON")
	// Flags may come after the version.
	var pos, flags []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
		} else {
			pos = append(pos, a)
		}
	}
	if err := fs.Parse(flags); err != nil {
		return err
	}
	if len(pos) != 1 {
		return fmt.Errorf("parse needs exactly one version")
	}
	v, err := Parse(pos[0])
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(versionMap(v))
	}
	fmt.Printf("version: %s\nmajor: %d\nminor: %d\npatch: %d\n", v, v.Major, v.Minor, v.Patch)
	if len(v.Pre) > 0 {
		fmt.Printf("prerelease: %s\n", strings.Join(v.Pre, "."))
	}
	if v.Build != "" {
		fmt.Printf("build: %s\n", v.Build)
	}
	return nil
}

func cmdValidate(args []string) (int, error) {
	if len(args) != 1 {
		return 1, fmt.Errorf("validate needs exactly one version")
	}
	if _, err := Parse(args[0]); err != nil {
		fmt.Println("invalid:", err)
		return 2, nil
	}
	fmt.Println("valid")
	return 0, nil
}

func cmdCompare(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("compare needs two versions")
	}
	a, err := Parse(args[0])
	if err != nil {
		return err
	}
	b, err := Parse(args[1])
	if err != nil {
		return err
	}
	fmt.Println(Compare(a, b))
	return nil
}

func cmdBump(args []string) error {
	fs := flag.NewFlagSet("bump", flag.ContinueOnError)
	pre := fs.String("pre", "rc", "prerelease id")
	var pos, flags []string
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "-") {
			flags = append(flags, args[i])
			if (args[i] == "--pre" || args[i] == "-pre") && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, args[i])
		}
	}
	if err := fs.Parse(flags); err != nil {
		return err
	}
	if len(pos) != 2 {
		return fmt.Errorf("bump needs a version and a kind")
	}
	v, err := Parse(pos[0])
	if err != nil {
		return err
	}
	out, err := Bump(v, pos[1], *pre)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

func cmdSatisfies(args []string) (int, error) {
	if len(args) < 2 {
		return 1, fmt.Errorf("satisfies needs a version and a range")
	}
	v, err := Parse(args[0])
	if err != nil {
		return 1, err
	}
	ok, err := Satisfies(v, strings.Join(args[1:], " "))
	if err != nil {
		return 1, err
	}
	fmt.Println(ok)
	if !ok {
		return 2, nil
	}
	return 0, nil
}

func cmdSort(args []string) error {
	desc := false
	var pos []string
	for _, a := range args {
		if a == "--desc" || a == "-desc" {
			desc = true
		} else {
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		return fmt.Errorf("sort needs at least one version")
	}
	out, err := SortVersions(pos, desc)
	if err != nil {
		return err
	}
	for _, s := range out {
		fmt.Println(s)
	}
	return nil
}

func cmdMax(args []string) (int, error) {
	if len(args) < 2 {
		return 1, fmt.Errorf("max needs a range and at least one version")
	}
	best, err := MaxSatisfying(args[1:], args[0])
	if err != nil {
		return 1, err
	}
	if best == "" {
		fmt.Println("none")
		return 2, nil
	}
	fmt.Println(best)
	return 0, nil
}
