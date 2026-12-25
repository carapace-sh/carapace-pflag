//go:build go1.18

package pflag

import (
	"io"
	"reflect"
	"strings"
	"testing"
)

// FuzzParse feeds arbitrary argument strings into a flag set combining
// all fork-specific parsing features (default/shorthand-only/name-as-
// shorthand modes, disabled delimiter, custom delimiter) to ensure
// parsing either succeeds or fails with an error, and never panics or
// produces mode-dependent results for the same input.
func FuzzParse(f *testing.F) {
	seeds := []string{
		"",
		"-r",
		"-rvalue",
		"-r=a",
		"-r=",
		"-rvv",
		"-b=true",
		"-abc",
		"-rootvalue",
		"-longname=x",
		"-longnamevalue",
		"-c:x",
		"--",
		"--flag=value",
		"--=value",
		"-=x",
		"-h",
		"-r=a -s=v -b=true",
		"-r -root=x value -- -b",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	newFuzzFlagSet := func(prefix rune, interspersed bool) (*FlagSet, *[]string) {
		fs := NewFlagSet("fuzz", ContinueOnError)
		fs.SetOutput(io.Discard)
		fs.SetPrefix(prefix)
		fs.SetInterspersed(interspersed)
		fs.StringP("r", "r", "", "r flag")
		fs.Lookup("r").NoOptDefVal = " "
		fs.Lookup("r").OptargDelimiter = DelimiterDisabled
		fs.StringS("root", "root", "", "root flag")
		fs.Lookup("root").NoOptDefVal = " "
		fs.Lookup("root").OptargDelimiter = DelimiterDisabled
		fs.StringN("longname", "l", "", "longname flag")
		fs.Lookup("longname").NoOptDefVal = " "
		fs.Lookup("longname").OptargDelimiter = DelimiterDisabled
		fs.BoolP("b", "b", false, "b flag")
		fs.StringP("colon", "c", "", "colon flag")
		fs.Lookup("colon").OptargDelimiter = ':'
		fs.StringSliceP("nargs", "m", nil, "greedy nargs flag")
		fs.Lookup("nargs").Nargs = -1
		got := &[]string{}
		return fs, got
	}

	parse := func(fs *FlagSet, got *[]string, args []string) error {
		return fs.ParseAll(args, func(flag *Flag, value string) error {
			*got = append(*got, flag.Name, value)
			return nil
		})
	}

	f.Fuzz(func(t *testing.T, input string) {
		args := strings.Split(input, " ")

		// parsing must never panic and must be deterministic per input,
		// across prefix and interspersed settings
		for _, prefix := range []rune{'-', '&'} {
			for _, interspersed := range []bool{true, false} {
				fs, got := newFuzzFlagSet(prefix, interspersed)
				err := parse(fs, got, args)

				// parsing the same input on a fresh flag set must be deterministic
				fs2, got2 := newFuzzFlagSet(prefix, interspersed)
				err2 := parse(fs2, got2, args)
				if (err == nil) != (err2 == nil) {
					t.Fatalf("nondeterministic success for %q (prefix %q): %v vs %v", input, prefix, err, err2)
				}
				if *got != nil && !reflect.DeepEqual(*got, *got2) {
					t.Fatalf("nondeterministic result for %q (prefix %q): %v vs %v", input, prefix, *got, *got2)
				}
			}
		}
	})
}
