package game

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// EVERWOVEN stays medieval fantasy, permanently: nothing the player can
// read (item names and descriptions, books, dialogue, notices, the
// chronicle's phrasing) may speak of industrial, modern or science-fiction
// things, and the world holds no floating islands, aliens, meteorites or
// time distortions. Lightning is a magical affinity, never a technology.
var anachronisms = regexp.MustCompile(`(?i)\b(electric\w*|electronic\w*|electricity|power ?station|power ?grid|light ?bulb|batter(y|ies)|steam ?engines?|steam-?powered|engines?|motors?|motorcar|automobiles?|cars|steam trains?|train stations?|railways?|locomotives?|aeroplanes?|airplanes?|aircraft|airships?|helicopters?|factor(y|ies)|industrial|guns?|rifles?|pistols?|muskets?|firearms?|gunpowder|cannons?|bullets?|telephones?|telegraph\w*|radios?|televisions?|computers?|robots?|lasers?|spaceships?|rockets?|aliens?|extraterrestrial|meteorites?|outer space|floating islands?|time travel|time loops?|time machines?|clockwork automat\w*|steampunk|plastic)\b`)

// metaText: out-of-world text about the game itself (the credits).
var metaText = map[string]bool{"Engine: custom software renderer written in Go.": true}

func TestStaysMedieval(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			// text a person reads has spaces in it; keys and identifiers don't
			if !strings.Contains(s, " ") || metaText[s] {
				return true
			}
			if m := anachronisms.FindString(s); m != "" {
				t.Errorf("%s: %q isn't medieval: %q", fset.Position(lit.Pos()), m, s)
			}
			return true
		})
	}
}
