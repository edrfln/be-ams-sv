package intl

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

func TestFromHeader(t *testing.T) {
	const en, id = "This field is required", "Bagian ini wajib diisi"
	tests := []struct{ header, want string }{
		{"", en},
		{"en", en},
		{"en-US,en;q=0.9", en},
		{"id", id},
		{"id-ID,id;q=0.9,en;q=0.8", id},
		{"en;q=0.5,id;q=0.9", id},
		{"fr", en},
		{"not a header;;", en},
	}
	for _, tt := range tests {
		t.Run(tt.header, func(t *testing.T) {
			if got := FromHeader(tt.header).Text(Required); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func declaredKeys(t *testing.T) map[Key]bool {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "keys.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	keys := make(map[Key]bool)
	ast.Inspect(file, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			key, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatal(err)
			}
			keys[Key(key)] = true
		}
		return true
	})
	if len(keys) == 0 {
		t.Fatal("no keys found in keys.go")
	}
	return keys
}

func TestLocalesMatchKeys(t *testing.T) {
	keys := declaredKeys(t)
	for lang, localizer := range map[string]Localizer{"en": english, "id": indonesian} {
		for key := range keys {
			if localizer.messages[key] == "" {
				t.Errorf("%s.json has no text for %s", lang, key)
			}
		}
		for key := range localizer.messages {
			if !keys[key] {
				t.Errorf("%s.json has %s, which is not in keys.go", lang, key)
			}
		}
	}
	for key := range keys {
		for _, verb := range []string{"%s", "%d"} {
			if strings.Count(english.messages[key], verb) != strings.Count(indonesian.messages[key], verb) {
				t.Errorf("%s uses %s differently in each language", key, verb)
			}
		}
	}
}
