package pflag

import (
	"os"
	"testing"
)

// TestCommandLineTopLevelDelegates verifies the package-level convenience
// functions operate on CommandLine: registration, lookup, prefix handling
// and parsing of os.Args.
func TestCommandLineTopLevelDelegates(t *testing.T) {
	// save and restore global state: other tests rely on CommandLine's
	// registered test flags
	oldCommandLine, oldUsage := CommandLine, Usage
	ResetForTesting(func() {})
	defer func() { CommandLine, Usage = oldCommandLine, oldUsage }()

	StringN("stringa", "a", "0", "string value")
	IntP("inta", "i", 0, "int value")
	BoolS("boola", "b", false, "bool value")
	SetPrefix('-')

	if Lookup("stringa") == nil || Lookup("inta") == nil || Lookup("boola") == nil {
		t.Fatal("flags not registered on CommandLine")
	}
	if ShorthandLookup("a") == nil || ShorthandLookup("i") == nil || ShorthandLookup("b") == nil {
		t.Fatal("shorthands not registered on CommandLine")
	}
	if Prefix() != '-' {
		t.Errorf("Prefix() = %q, want %q", Prefix(), '-')
	}

	// the top-level delegates parse os.Args, like the stdlib flag package
	oldArgs := os.Args
	os.Args = []string{"program", "-stringa=v", "-i=3", "-b"}
	defer func() { os.Args = oldArgs }()

	Parse()

	if !Parsed() {
		t.Error("Parsed() = false after Parse")
	}
	if NFlag() != 3 {
		t.Errorf("NFlag() = %d, want 3", NFlag())
	}
	if NArg() != 0 {
		t.Errorf("NArg() = %d, want 0", NArg())
	}
	if got := *Lookup("stringa").Value.(*stringValue); got != "v" {
		t.Errorf("stringa = %q, want %q", got, "v")
	}
	if got := *Lookup("inta").Value.(*intValue); got != 3 {
		t.Errorf("inta = %d, want 3", got)
	}
	if got := *Lookup("boola").Value.(*boolValue); !got {
		t.Error("boola = false, want true")
	}

	// top-level Set mutates via name
	if err := Set("inta", "5"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := *Lookup("inta").Value.(*intValue); got != 5 {
		t.Errorf("inta after Set = %d, want 5", got)
	}
}

// TestCommandLineTopLevelParseAll verifies the top-level ParseAll delegate.
func TestCommandLineTopLevelParseAll(t *testing.T) {
	oldCommandLine, oldUsage := CommandLine, Usage
	ResetForTesting(func() {})
	defer func() { CommandLine, Usage = oldCommandLine, oldUsage }()

	StringP("stringa", "a", "0", "string value")

	oldArgs := os.Args
	os.Args = []string{"program", "-a=v"}
	defer func() { os.Args = oldArgs }()

	got := []string{}
	ParseAll(func(flag *Flag, value string) error {
		got = append(got, flag.Name, value)
		return nil
	})
	want := []string{"stringa", "v"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got %v, want %v", got, want)
	}
}
