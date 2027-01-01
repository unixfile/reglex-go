# reglex-go

Syntax highlighting lexers for 320 languages, compiled to Go code. They give the tokens of [chroma](https://github.com/alecthomas/chroma) v3.1.1, as chroma's own types, for a median 30 times fewer CPU cycles over 25 languages. `SpansAppend`, which gives positions in the text instead of strings, takes 165 times fewer than chroma's call.

## One language

```go
import "github.com/unixfile/reglex-go/json"

tokens, err := json.Lexer.Tokenise(text)
if err != nil {
	return err
}
for t := range tokens {
	fmt.Println(t.Type, t.Value)
}
```

`json.Lexer` is a `chroma.Lexer` too, so chroma's styles and formatters take its tokens. For HTML without chroma's formatter, `rt/html` of [reglex](https://github.com/unixfile/reglex) is faster:

```go
import "github.com/unixfile/reglex/rt/html"

page := html.Append(nil, json.Lexer, text)
```

A package has the name of its directory, except Go's own, which is `golexer`, since `go` is a keyword.

A language brings those it always calls, eg HTML brings CSS and JavaScript. Import the languages of code blocks, eg in Markdown, yourself.

## Every language

The root package has every language, with the functions of chroma's package `lexers`:

```go
import lexers "github.com/unixfile/reglex-go"

lexer := lexers.Get("go")
```

## The first build is slow, once

These lexers are fast because each language is a lot of Go code, and Go has to compile it. The first build of a program with all 320 languages takes minutes on every processor core. Go then keeps the result, and later builds take seconds.

You pay again only when the compiled code cannot be used again:

- a new version of this module or of Go
- another target, eg `GOOS=windows`, or `-race`
- another computer, or a CI job that starts with an empty cache

You pay only for the languages you import. The lexers run at full speed from the first text, since nothing is compiled when the program runs.

| Languages | First build | Program |
|---|---|---|
| JSON | under 1 s | 4 MB |
| 10 common ones | 26 s | 24 MB |
| all | 6 minutes | 356 MB |
| chroma's own, all | under 1 s | 8 MB |

The 10 are Bash, CSS, Go, HTML, Java, JavaScript, JSON, Markdown, Python and YAML. The build of all ran on 24 cores and takes longer on fewer. The others ran on a laptop processor with 18 threads. The times leave out Go's standard library and chroma's main package, which were built before.

The build of all also takes much memory, since Go compiles as many languages at once as the computer has threads. With eight at once it took 13.5 GB at the most, with four 9.8 GB and with two 6.3 GB. On a computer with 16 GB or less, write `go build -p 2`, or it may run out of memory. One language takes up to 3.6 GB, which is Sass.

To make the wait shorter:

- Import only the languages you need
- Build your program in the background once it imports them, while you work on something else:

```sh
go build ./... &
```

- In CI, keep the directory that `go env GOCACHE` names between runs

If every language, a small program and quick builds matter more to you than the last bit of speed, use [reglex-compact](https://github.com/unixfile/reglex-compact). It is still 23 times faster than chroma.

## Versions of chroma

- The lexers are made from those of chroma v3.1.1, and their tokens are compared with that version's
- The module needs chroma v3.1.1 or a later v3. It does not work with v2, whose types are others
- With a later chroma the lexers here stay those of v3.1.1. A language that chroma has added since comes from chroma itself, if you use the root package
- Haxe, HTTP, Raku and Plan 9 rc are always chroma's own in the root package

Two things differ from chroma's tokens: empty ones are left out, and some runs of one-character tokens of one type come as one.

## Changes

[reglex](https://github.com/unixfile/reglex) writes every file here. Send changes there.
