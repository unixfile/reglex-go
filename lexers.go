package lexers

import (
	"github.com/alecthomas/chroma/v3"
	theirs "github.com/alecthomas/chroma/v3/lexers"
	"github.com/unixfile/reglex/rt"
)

// byHand are the lexers that chroma writes in Go. They stay chroma's own.
// reglex has none for the first three, and that of Plan 9 rc comes from an
// XML file that chroma does not use.
var byHand = map[string]bool{"Haxe": true, "HTTP": true, "Raku": true, "Plan 9 rc": true}

// GlobalLexerRegistry holds the lexers this package gives.
var GlobalLexerRegistry = func() *chroma.LexerRegistry {
	reg := chroma.NewLexerRegistry()
	for _, c := range theirs.All() {
		name := c.Config().Name
		l := rt.Registered(name)
		if l == nil || byHand[name] {
			reg.Register(c)
			continue
		}
		// The generated config lacks what lexing does not need, eg MIME types.
		l.Conf = c.Config()
		l.SetAnalyser(c.AnalyseText)
		reg.Register(l)
	}
	return reg
}()

// Fallback is the lexer for a text that no other is found for.
var Fallback = theirs.Fallback

// All gives the lexers, sorted by name.
func All() []chroma.Lexer { return GlobalLexerRegistry.All() }

// Names gives the names of the lexers, and their aliases too if asked.
func Names(withAliases bool) []string { return GlobalLexerRegistry.Names(withAliases) }

// Aliases gives the aliases of the lexers. A lexer without one is left out
// or gives its name.
func Aliases(skipWithoutAliases bool) []string {
	return GlobalLexerRegistry.Aliases(skipWithoutAliases)
}

// Get gives the lexer of a name, an alias or a file name, or nil.
func Get(name string) chroma.Lexer { return GlobalLexerRegistry.Get(name) }

// MatchMimeType gives the lexer of a MIME type, or nil.
func MatchMimeType(mimeType string) chroma.Lexer {
	return GlobalLexerRegistry.MatchMimeType(mimeType)
}

// Match gives the lexer of a file name, or nil.
func Match(filename string) chroma.Lexer { return GlobalLexerRegistry.Match(filename) }

// Register adds a lexer.
func Register(lexer chroma.Lexer) chroma.Lexer { return GlobalLexerRegistry.Register(lexer) }

// Analyse gives the lexer that scores a text highest, or nil.
func Analyse(text string) chroma.Lexer { return GlobalLexerRegistry.Analyse(text) }
