package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Hungarian words that carry no accent.
var unaccented = regexp.MustCompile(`(?i)\b(hang|hangszintek|csatlakozott|lecsatlakozott|hiba|kapu|nincs|nem|vagy|rossz|mentett|egy)\b`)

// The log, the command line and errors are English; what the user reads in
// the browser comes from the dictionaries in msg.
func TestGoSourcesAreEnglish(t *testing.T) {
	const accented = "áéíóöőúüűÁÉÍÓÖŐÚÜŰ"
	files := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING && unaccented.MatchString(l.Value) {
				t.Errorf("%s: %s", files.Position(l.Pos()), l.Value)
			}
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING && strings.ContainsAny(l.Value, accented) {
				t.Errorf("%s: %s", files.Position(l.Pos()), l.Value)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
