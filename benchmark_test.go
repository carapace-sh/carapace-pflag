package pflag

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
)

func benchFlagSet(nFlags int) *FlagSet {
	fs := NewFlagSet("bench", ContinueOnError)
	fs.SetOutput(io.Discard)
	for i := 0; i < nFlags; i++ {
		name := "flag" + strconv.Itoa(i)
		fs.Bool(name, false, "")
		if i < 26 {
			fs.BoolP(name+"b", string(rune('a'+i)), false, "")
		} else {
			fs.Bool(name+"b", false, "")
		}
		fs.String(name+"s", "", "")
		fs.Int(name+"i", 0, "")
		fs.StringSlice(name+"ss", nil, "")
		fs.StringToString(name+"st", nil, "")
	}
	return fs
}

func BenchmarkNewFlagSet100(b *testing.B) {
	for i := 0; i < b.N; i++ {
		benchFlagSet(100)
	}
}

func BenchmarkLookup100(b *testing.B) {
	fs := benchFlagSet(100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fs.Lookup("flag50s")
	}
}

func BenchmarkParseBoolFlags(b *testing.B) {
	fs := benchFlagSet(10)
	args := []string{"--flag0", "--flag1=false", "--flag2=true"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseValueFlags(b *testing.B) {
	fs := benchFlagSet(10)
	args := []string{"--flag0s", "value", "--flag0i=42", "--flag1s=anothervalue"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseShorthand(b *testing.B) {
	fs := benchFlagSet(10)
	args := []string{"-a", "value", "--flag0i", "42"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseStringSlice(b *testing.B) {
	fs := benchFlagSet(10)
	args := []string{"--flag0ss", "a,b,c,d,e,f,g,h,i,j"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseStringToString(b *testing.B) {
	fs := benchFlagSet(10)
	args := []string{"--flag0st", "a=1,b=2,c=3,d=4"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseManyFlags(b *testing.B) {
	fs := benchFlagSet(10)
	args := make([]string, 0, 200)
	for i := 0; i < 10; i++ {
		args = append(args, "--flag"+strconv.Itoa(i), "value")
		args = append(args, "--flag"+strconv.Itoa(i)+"i="+strconv.Itoa(i))
		args = append(args, "--flag"+strconv.Itoa(i)+"s=hello")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseNargsSlice(b *testing.B) {
	fs := NewFlagSet("bench", ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringSliceN("list", "l", nil, "")
	flag := fs.Lookup("list")
	flag.Nargs = -1
	args := []string{"--list", "a", "b", "c", "d", "e", "f", "g", "h", "-x"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseAttachedValue(b *testing.B) {
	fs := benchFlagSet(10)
	args := []string{"--flag0s=value", "--flag0i=42"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseShortAttached(b *testing.B) {
	fs := benchFlagSet(10)
	fs.StringP("optarg", "o", "", "")
	args := []string{"-oattached", "--flag0i=42"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseShortDisabledDelimiter(b *testing.B) {
	fs := benchFlagSet(10)
	fs.StringP("raw", "r", "", "")
	raw := fs.Lookup("raw")
	raw.NoOptDefVal = " "
	raw.OptargDelimiter = DelimiterDisabled
	args := []string{"-rattached", "--flag0i=42"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseErrors(b *testing.B) {
	fs := benchFlagSet(10)
	args := []string{"--nosuchflag"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkFlagUsages(b *testing.B) {
	fs := benchFlagSet(100)
	for i := 0; i < b.N; i++ {
		_ = fs.FlagUsages()
	}
}

func BenchmarkFlagUsagesWrapped120(b *testing.B) {
	fs := benchFlagSet(100)
	for i := 0; i < b.N; i++ {
		_ = fs.FlagUsagesWrapped(120)
	}
}

func BenchmarkUnquoteUsage(b *testing.B) {
	fs := benchFlagSet(10)
	flags := make([]*Flag, 0, 50)
	fs.VisitAll(func(f *Flag) {
		flags = append(flags, f)
	})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, flag := range flags {
			name, usage := UnquoteUsage(flag)
			_, _ = name, usage
		}
	}
}

func BenchmarkSetString(b *testing.B) {
	fs := benchFlagSet(10)
	flag := fs.Lookup("flag5s")
	for i := 0; i < b.N; i++ {
		flag.Value.Set("some value")
	}
}

func BenchmarkSetStringSlice(b *testing.B) {
	fs := benchFlagSet(10)
	flag := fs.Lookup("flag5ss")
	for i := 0; i < b.N; i++ {
		flag.Value.Set("a,b,c,d,e")
	}
}

func BenchmarkSetStringToString(b *testing.B) {
	fs := benchFlagSet(10)
	flag := fs.Lookup("flag5st")
	for i := 0; i < b.N; i++ {
		flag.Value.Set("a=1,b=2,c=3")
	}
}

func BenchmarkSetIntSlice(b *testing.B) {
	fs := NewFlagSet("bench", ContinueOnError)
	fs.IntSlice("ints", nil, "")
	flag := fs.Lookup("ints")
	for i := 0; i < b.N; i++ {
		flag.Value.Set("1,2,3,4,5")
	}
}

func BenchmarkParseSingleLong10(b *testing.B) {
	fs := benchFlagSet(10)
	args := []string{"--flag5s", "value"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseSingleLong50(b *testing.B) {
	fs := benchFlagSet(50)
	args := []string{"--flag25s", "value"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseSingleLong100(b *testing.B) {
	fs := benchFlagSet(100)
	args := []string{"--flag50s", "value"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

func BenchmarkParseSingleLong200(b *testing.B) {
	fs := benchFlagSet(200)
	args := []string{"--flag150s", "value"}
	for i := 0; i < b.N; i++ {
		fs.Parse(args)
	}
}

var benchmarkSink = bytes.Buffer{}

func BenchmarkUsageOutput(b *testing.B) {
	fs := benchFlagSet(100)
	for i := 0; i < b.N; i++ {
		benchmarkSink.Reset()
		fs.PrintDefaults()
	}
}

func BenchmarkFormatFlags(b *testing.B) {
	fs := benchFlagSet(100)
	var sb strings.Builder
	for i := 0; i < b.N; i++ {
		sb.Reset()
		fs.VisitAll(func(f *Flag) {
			fmt.Fprintf(&sb, "%s=%s\n", f.Name, f.DefValue)
		})
	}
}
