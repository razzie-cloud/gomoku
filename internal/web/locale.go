package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"golang.org/x/text/language"
)

// Language's zero value uses the English source messages.
type Language string

const (
	English   Language = ""
	Hungarian Language = "hu"
)

//go:embed locale/*.json
var catalogFiles embed.FS

var catalogs, supported, matcher = loadCatalogs(catalogFiles)

// Catalog filenames are BCP 47 tags. English source messages are the fallback.
func loadCatalogs(files fs.FS) (map[Language]map[string]string, []Language, language.Matcher) {
	catalogs := map[Language]map[string]string{}
	supported := []Language{English}
	tags := []language.Tag{language.English}
	names, err := fs.Glob(files, "locale/*.json")
	if err != nil {
		panic(err)
	}
	for _, name := range names {
		tag, err := language.Parse(strings.TrimSuffix(path.Base(name), ".json"))
		if err != nil || tag == language.Und || tag == language.English {
			panic("invalid translation catalog: " + name)
		}
		key := Language(tag.String())
		if _, exists := catalogs[key]; exists {
			panic("duplicate translation catalog: " + name)
		}
		raw, err := fs.ReadFile(files, name)
		if err != nil {
			panic(err)
		}
		var messages map[string]string
		if err := json.Unmarshal(raw, &messages); err != nil {
			panic(err)
		}
		if len(messages) == 0 {
			panic("empty translation catalog: " + name)
		}
		for source, translated := range messages {
			if strings.TrimSpace(source) == "" || strings.TrimSpace(translated) == "" {
				panic("empty translation in " + name)
			}
		}
		catalogs[key] = messages
		supported = append(supported, key)
		tags = append(tags, tag)
	}
	return catalogs, supported, language.NewMatcher(tags)
}

// Supported returns every embedded language, with English first.
func Supported() []Language { return append([]Language(nil), supported...) }

func SelectLanguage(accept string) Language {
	_, index := language.MatchStrings(matcher, accept)
	return supported[index]
}

func (l Language) Tag() string {
	if _, ok := catalogs[l]; ok {
		return string(l)
	}
	return "en"
}

func (l Language) T(source string, args ...any) string {
	if translated := catalogs[l][source]; translated != "" {
		source = translated
	}
	if len(args) == 0 {
		return source
	}
	return fmt.Sprintf(source, args...)
}

func (l Language) Count(count int, singular, plural string) string {
	if count == 1 {
		return l.T(singular, count)
	}
	return l.T(plural, count)
}

func (l Language) BrowserMessages() map[string]string {
	return map[string]string{
		"X": l.T("X"), "O": l.T("O"),
		"Winning line": l.T("Winning line"),
		"Preferences could not be saved in this browser.": l.T("Preferences could not be saved in this browser."),
		"Resume": l.T("Resume"), "Archive game": l.T("Archive game"),
		"Leave before the request result is known?": l.T("Leave before the request result is known?"),
		"Black": l.T("Black"),
		"Changing the size clears the position. Continue?":               l.T("Changing the size clears the position. Continue?"),
		"Connection interrupted. Reopen your link or reload.":            l.T("Connection interrupted. Reopen your link or reload."),
		"Connection interrupted. Retrying\u2026":                         l.T("Connection interrupted. Retrying\u2026"),
		"Empty":                                                          l.T("Empty"),
		"Leave this unsaved position?":                                   l.T("Leave this unsaved position?"),
		"Sending request\u2026":                                          l.T("Sending request\u2026"),
		"The request may have arrived. Retry to check its saved result.": l.T("The request may have arrived. Retry to check its saved result."),
		"White": l.T("White"),
	}
}
