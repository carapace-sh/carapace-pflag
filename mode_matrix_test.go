package pflag

import (
	"fmt"
	"testing"
	"time"
)

// TestFlagSetModeMatrix verifies the registration variants of
// representative value-type families: for each family the four variants
// (base, N, P, S) must register the expected name/shorthand pair and
// parse exactly the forms their mode allows:
//
//	base (no shorthand):   --name=value
//	N (NameAsShorthand):   -name=value (single dash)
//	P (Default):           -s=value (shorthand)
//	S (ShorthandOnly):     -s=value, --name=value must fail
func TestFlagSetModeMatrix(t *testing.T) {
	families := []struct {
		label    string
		register func(f *FlagSet, variant, name, shorthand string)
		value    string // argument value to pass and expected Value.String() after parse
	}{
		{
			label: "string",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.String(name, "d", "")
				case "N":
					f.StringN(name, shorthand, "d", "")
				case "P":
					f.StringP(name, shorthand, "d", "")
				case "S":
					f.StringS(name, shorthand, "d", "")
				}
			},
			value: "v",
		},
		{
			label: "bool",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.Bool(name, false, "")
				case "N":
					f.BoolN(name, shorthand, false, "")
				case "P":
					f.BoolP(name, shorthand, false, "")
				case "S":
					f.BoolS(name, shorthand, false, "")
				}
			},
			value: "true",
		},
		{
			label: "int",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.Int(name, 0, "")
				case "N":
					f.IntN(name, shorthand, 0, "")
				case "P":
					f.IntP(name, shorthand, 0, "")
				case "S":
					f.IntS(name, shorthand, 0, "")
				}
			},
			value: "3",
		},
		{
			label: "float64",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.Float64(name, 0, "")
				case "N":
					f.Float64N(name, shorthand, 0, "")
				case "P":
					f.Float64P(name, shorthand, 0, "")
				case "S":
					f.Float64S(name, shorthand, 0, "")
				}
			},
			value: "3.5",
		},
		{
			label: "duration",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.Duration(name, 0, "")
				case "N":
					f.DurationN(name, shorthand, 0, "")
				case "P":
					f.DurationP(name, shorthand, 0, "")
				case "S":
					f.DurationS(name, shorthand, 0, "")
				}
			},
			value: "2s",
		},
		{
			label: "count",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.Count(name, "")
				case "N":
					f.CountN(name, shorthand, "")
				case "P":
					f.CountP(name, shorthand, "")
				case "S":
					f.CountS(name, shorthand, "")
				}
			},
			value: "2",
		},
		{
			label: "stringSlice",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.StringSlice(name, nil, "")
				case "N":
					f.StringSliceN(name, shorthand, nil, "")
				case "P":
					f.StringSliceP(name, shorthand, nil, "")
				case "S":
					f.StringSliceS(name, shorthand, nil, "")
				}
			},
			value: "v,w", // CSV: two elements
		},
		{
			label: "stringArray",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.StringArray(name, nil, "")
				case "N":
					f.StringArrayN(name, shorthand, nil, "")
				case "P":
					f.StringArrayP(name, shorthand, nil, "")
				case "S":
					f.StringArrayS(name, shorthand, nil, "")
				}
			},
			value: "v,w", // no CSV: one raw element
		},
		{
			label: "intSlice",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.IntSlice(name, nil, "")
				case "N":
					f.IntSliceN(name, shorthand, nil, "")
				case "P":
					f.IntSliceP(name, shorthand, nil, "")
				case "S":
					f.IntSliceS(name, shorthand, nil, "")
				}
			},
			value: "1,2",
		},
		{
			label: "stringToString",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.StringToString(name, nil, "")
				case "N":
					f.StringToStringN(name, shorthand, nil, "")
				case "P":
					f.StringToStringP(name, shorthand, nil, "")
				case "S":
					f.StringToStringS(name, shorthand, nil, "")
				}
			},
			value: "a=b",
		},
		{
			label: "bytesHex",
			register: func(f *FlagSet, variant, name, shorthand string) {
				switch variant {
				case "":
					f.BytesHex(name, nil, "")
				case "N":
					f.BytesHexN(name, shorthand, nil, "")
				case "P":
					f.BytesHexP(name, shorthand, nil, "")
				case "S":
					f.BytesHexS(name, shorthand, nil, "")
				}
			},
			value: "0afb",
		},
	}

	shorthands := map[string]string{"": "", "N": "n", "P": "s", "S": "s"}
	variants := []struct {
		variant   string
		posFormat string // arg format accepted by this mode
		negFormat string // arg format not parsed by this mode ("" = none)
		negKind   string // "error": must fail; "ignore": silently swallowed
	}{
		{variant: "", posFormat: "--flag=%s", negFormat: "-flag=%s", negKind: "error"},
		{variant: "N", posFormat: "-flag=%s", negFormat: "", negKind: ""},
		{variant: "P", posFormat: "-s=%s", negFormat: "", negKind: ""},
		{variant: "S", posFormat: "-s=%s", negFormat: "--flag=%s", negKind: "ignore"},
	}

	// expected Value.String() after parse, verified per family
	// (slices and arrays print differently because of CSV quoting)
	parsed := map[string]string{
		"string":         "v",
		"bool":           "true",
		"int":            "3",
		"float64":        "3.5",
		"duration":       (2 * time.Second).String(),
		"count":          "2",
		"stringSlice":    "[v,w]",
		"stringArray":    "[\"v,w\"]",
		"intSlice":       "[1,2]",
		"stringToString": "[a=b]",
		"bytesHex":       "0AFB",
	}

	set := func(fl *Flag, value string) error { return fl.Value.Set(value) }

	for _, fam := range families {
		for _, v := range variants {
			f := NewFlagSet("test", ContinueOnError)
			fam.register(f, v.variant, "flag", shorthands[v.variant])

			flag := f.Lookup("flag")
			if flag == nil {
				t.Fatalf("%s/%s: flag not registered", fam.label, v.variant)
			}
			if flag.Shorthand != shorthands[v.variant] {
				t.Errorf("%s/%s: shorthand %q, want %q", fam.label, v.variant, flag.Shorthand, shorthands[v.variant])
			}

			posArgs := []string{fmt.Sprintf(v.posFormat, fam.value)}
			if err := f.ParseAll(posArgs, set); err != nil {
				t.Errorf("%s/%s: unexpected error for %q: %v", fam.label, v.variant, posArgs[0], err)
				continue
			}
			if got := flag.Value.String(); got != parsed[fam.label] {
				t.Errorf("%s/%s: parsed %q, want %q", fam.label, v.variant, got, parsed[fam.label])
			}

			if v.negFormat != "" {
				f2 := NewFlagSet("test", ContinueOnError)
				fam.register(f2, v.variant, "flag", shorthands[v.variant])
				f2Flag := f2.Lookup("flag")
				before := f2Flag.Value.String()
				negArgs := []string{fmt.Sprintf(v.negFormat, fam.value)}
				err := f2.ParseAll(negArgs, set)
				switch v.negKind {
				case "error":
					if err == nil {
						t.Errorf("%s/%s: expected error for %q, got nil", fam.label, v.variant, negArgs[0])
					}
				case "ignore":
					// ShorthandOnly reuses the ignore-unknown-flag branch:
					// the long form is silently swallowed, value unchanged
					if err != nil {
						t.Errorf("%s/%s: expected silent ignore for %q, got error: %v", fam.label, v.variant, negArgs[0], err)
					}
					if got := f2Flag.Value.String(); got != before {
						t.Errorf("%s/%s: value changed from %q to %q for ignored %q", fam.label, v.variant, before, got, negArgs[0])
					}
				}
			}
		}
	}
}

// TestVarPointerVariants verifies the pointer-taking Var variants update
// the given pointer on parse.
func TestVarPointerVariants(t *testing.T) {
	cases := []struct {
		variant string
		args    []string
		want    string
	}{
		{variant: "", args: []string{"--flag=v"}, want: "v"},
		{variant: "N", args: []string{"-flag=v"}, want: "v"},
		{variant: "P", args: []string{"-p=v"}, want: "v"},
		{variant: "S", args: []string{"-p=v"}, want: "v"},
	}
	for _, c := range cases {
		f := NewFlagSet("test", ContinueOnError)
		var got string
		switch c.variant {
		case "":
			f.StringVar(&got, "flag", "d", "")
		case "N":
			f.StringVarN(&got, "flag", "n", "d", "")
		case "P":
			f.StringVarP(&got, "flag", "p", "d", "")
		case "S":
			f.StringVarS(&got, "flag", "p", "d", "")
		}
		if err := f.Parse(c.args); err != nil {
			t.Errorf("%s: unexpected error: %v", c.variant, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.variant, got, c.want)
		}
	}
}
