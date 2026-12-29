package lexers

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v3"
	theirs "github.com/alecthomas/chroma/v3/lexers"
	"github.com/unixfile/reglex/rt"
)

func nameOf(l chroma.Lexer) string {
	if l == nil {
		return "none"
	}
	return l.Config().Name
}

// TestSameLexers finds the lexers by all that chroma finds its own by.
func TestSameLexers(t *testing.T) {
	for _, aliases := range []bool{false, true} {
		if !slices.Equal(Names(aliases), theirs.Names(aliases)) {
			t.Errorf("Names(%v) differs", aliases)
		}
		if !slices.Equal(Aliases(aliases), theirs.Aliases(aliases)) {
			t.Errorf("Aliases(%v) differs", aliases)
		}
	}
	same := func(how, by string, got, want chroma.Lexer) {
		if nameOf(got) != nameOf(want) {
			t.Errorf("%s(%q) gives %s, chroma's %s", how, by, nameOf(got), nameOf(want))
		}
	}
	for _, l := range theirs.All() {
		c := l.Config()
		for _, n := range append([]string{c.Name, strings.ToUpper(c.Name)}, c.Aliases...) {
			same("Get", n, Get(n), theirs.Get(n))
		}
		for _, n := range slices.Concat(c.Filenames, c.AliasFilenames) {
			n = strings.NewReplacer("*", "a", "?", "a", "[", "", "]", "").Replace(n)
			same("Match", n, Match(n), theirs.Match(n))
			same("Get", n, Get(n), theirs.Get(n))
		}
		for _, m := range c.MimeTypes {
			same("MatchMimeType", m, MatchMimeType(m), theirs.MatchMimeType(m))
		}
	}
	same("Get", "no such language", Get("no such language"), theirs.Get("no such language"))
}

// tokens gives the tokens without empty ones, neighbours of a type as one.
func tokens(t *testing.T, l chroma.Lexer, text string) []chroma.Token {
	it, err := l.Tokenise(text)
	if err != nil {
		t.Fatal(err)
	}
	var out []chroma.Token
	for k := range it {
		switch n := len(out); {
		case k.Value == "":
		case n > 0 && out[n-1].Type == k.Type:
			out[n-1].Value += k.Value
		default:
			out = append(out, k)
		}
	}
	return out
}

// TestSameTokens lexes the samples, and is of use in the finished module.
// REGLEX_SAMPLES names chroma's directory lexers/testdata.
func TestSameTokens(t *testing.T) {
	dir := os.Getenv("REGLEX_SAMPLES")
	if dir == "" {
		t.Skip("REGLEX_SAMPLES is not set")
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.actual"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no samples in %s: %v", dir, err)
	}
	more, _ := filepath.Glob(filepath.Join(dir, "*", "*.actual"))
	files = append(files, more...)
	ours, chromas := 0, 0
	for _, l := range All() {
		if _, ok := l.(*rt.Lexer); ok {
			ours++
		} else {
			chromas++
		}
	}
	t.Logf("%d lexers of reglex, %d of chroma, %d samples", ours, chromas, len(files))
	for _, f := range files {
		name, _, _ := strings.Cut(filepath.Base(f), ".")
		if d := filepath.Dir(f); d != filepath.Clean(dir) {
			name = filepath.Base(d)
		}
		want := theirs.Get(name)
		if want == nil {
			t.Logf("no lexer for %s", f)
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		got := Get(want.Config().Name)
		if !slices.Equal(tokens(t, got, string(b)), tokens(t, want, string(b))) {
			t.Errorf("%s: the tokens of %s differ", f, want.Config().Name)
		}
		if got.AnalyseText(string(b)) != want.AnalyseText(string(b)) {
			t.Errorf("%s: AnalyseText of %s differs", f, want.Config().Name)
		}
	}
}
