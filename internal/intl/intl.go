package intl

import (
	"encoding/json"
	"fmt"

	"golang.org/x/text/language"

	"be-ams-sv/lang"
)

type Localizer struct {
	messages map[Key]string
}

var (
	english    = mustLoad("en")
	indonesian = mustLoad("id")

	localizers = []Localizer{english, indonesian}
	matcher    = language.NewMatcher([]language.Tag{language.English, language.Indonesian})
)

func mustLoad(code string) Localizer {
	data, err := lang.Files.ReadFile(code + ".json")
	if err != nil {
		panic(err)
	}
	var messages map[Key]string
	if err := json.Unmarshal(data, &messages); err != nil {
		panic(fmt.Errorf("parse %s messages: %w", code, err))
	}
	return Localizer{messages}
}

func FromHeader(acceptLanguage string) Localizer {
	_, i := language.MatchStrings(matcher, acceptLanguage)
	return localizers[i]
}

func (l Localizer) Text(key Key, args ...any) string {
	text, ok := l.messages[key]
	if !ok {
		return string(key)
	}
	if len(args) == 0 {
		return text
	}
	return fmt.Sprintf(text, args...)
}
