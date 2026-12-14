package web

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestLocalizationCoverage(t *testing.T) {
	raw, e := os.ReadFile("templates.html")
	if e != nil {
		t.Fatal(e)
	}
	re := regexp.MustCompile(`\.T "([^"]+)"`)
	for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
		if catalogs[Hungarian][m[1]] == "" {
			t.Error("missing Hungarian", m[1])
		}
	}
	for key := range English.BrowserMessages() {
		if catalogs[Hungarian][key] == "" {
			t.Error("missing browser translation", key)
		}
	}
	if SelectLanguage("hu-HU").Tag() != "hu" || SelectLanguage("de").Tag() != "en" {
		t.Fatal("negotiation")
	}
	for key, value := range catalogs[Hungarian] {
		if strings.TrimSpace(value) == "" || strings.Count(key, "%d") != strings.Count(value, "%d") || strings.Count(key, "%s") != strings.Count(value, "%s") {
			t.Error("placeholder mismatch", key)
		}
	}
}
