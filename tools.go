package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

var errUnknownTool = errors.New("unknown tool")

func strProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

var toolDefs = []map[string]any{
	{"name": "semver_parse", "description": "Parse and validate a semantic version into its parts.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"version": strProp("Version such as 1.2.3-rc.1+build.5.")}, "required": []string{"version"}}},
	{"name": "semver_compare", "description": "Compare two versions by semver precedence; returns -1, 0, or 1.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"a": strProp("First version."), "b": strProp("Second version.")}, "required": []string{"a", "b"}}},
	{"name": "semver_bump", "description": "Bump a version: major, minor, patch, or prerelease.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"version": strProp("Version to bump."), "kind": strProp("major, minor, patch, or prerelease."), "pre": strProp("Prerelease id, default rc.")}, "required": []string{"version", "kind"}}},
	{"name": "semver_satisfies", "description": "Test a version against a range: exact, comparators, caret, tilde, wildcards, hyphen, ||.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"version": strProp("Version to test."), "range": strProp("Range expression such as ^1.2.3 or >=1.0.0 <2.0.0.")}, "required": []string{"version", "range"}}},
	{"name": "semver_sort", "description": "Sort versions by precedence, optionally descending, or pick the max satisfying a range when range is given.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"versions":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Versions to sort."},
			"descending": map[string]any{"type": "boolean", "description": "Sort highest first."},
			"range":      strProp("When set, return only the highest version satisfying this range."),
		}, "required": []string{"versions"}}},
}

func callTool(name string, raw json.RawMessage) (string, error) {
	var args struct {
		Version    string   `json:"version"`
		A          string   `json:"a"`
		B          string   `json:"b"`
		Kind       string   `json:"kind"`
		Pre        string   `json:"pre"`
		Range      string   `json:"range"`
		Versions   []string `json:"versions"`
		Descending bool     `json:"descending"`
	}
	_ = json.Unmarshal(raw, &args)
	marshal := func(v any) (string, error) { b, err := json.Marshal(v); return string(b), err }
	switch name {
	case "semver_parse":
		v, err := Parse(args.Version)
		if err != nil {
			return marshal(map[string]any{"valid": false, "error": err.Error()})
		}
		m := versionMap(v)
		m["valid"] = true
		return marshal(m)
	case "semver_compare":
		a, err := Parse(args.A)
		if err != nil {
			return "", err
		}
		b, err := Parse(args.B)
		if err != nil {
			return "", err
		}
		return marshal(map[string]any{"comparison": Compare(a, b)})
	case "semver_bump":
		v, err := Parse(args.Version)
		if err != nil {
			return "", err
		}
		out, err := Bump(v, args.Kind, args.Pre)
		if err != nil {
			return "", err
		}
		return marshal(map[string]any{"version": out.String()})
	case "semver_satisfies":
		v, err := Parse(args.Version)
		if err != nil {
			return "", err
		}
		ok, err := Satisfies(v, args.Range)
		if err != nil {
			return "", err
		}
		return marshal(map[string]any{"satisfies": ok})
	case "semver_sort":
		if len(args.Versions) == 0 {
			return "", fmt.Errorf("versions must not be empty")
		}
		if args.Range != "" {
			best, err := MaxSatisfying(args.Versions, args.Range)
			if err != nil {
				return "", err
			}
			if best == "" {
				return marshal(map[string]any{"max": nil})
			}
			return marshal(map[string]any{"max": best})
		}
		out, err := SortVersions(args.Versions, args.Descending)
		if err != nil {
			return "", err
		}
		return marshal(map[string]any{"versions": out})
	}
	return "", errUnknownTool
}
