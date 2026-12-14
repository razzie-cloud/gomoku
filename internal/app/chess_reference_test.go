package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/razzie-cloud/gomoku/internal/web"
	"github.com/razzie-cloud/gomoku/tests/browser"
	"html/template"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type chessShell struct {
	Page
	Origin  string
	Catalog map[string]string
}

func (p chessShell) T(key string, args ...any) string {
	if value := p.Catalog[key]; value != "" {
		key = value
	}
	if len(args) > 0 {
		return fmt.Sprintf(key, args...)
	}
	return key
}
func chessReference(t *testing.T, req browser.Request) browser.Response {
	t.Helper()
	const root = "../../../chess/internal/web"
	name := strings.TrimPrefix(strings.SplitN(req.URL, "chess.example", 2)[1], "/")
	if strings.HasPrefix(name, "static/") {
		raw, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			return browser.Response{Status: 404}
		}
		return browser.Response{Body: raw, Type: mime.TypeByExtension(filepath.Ext(name)), Status: 200}
	}
	source, e := os.ReadFile(filepath.Join(root, "templates.html"))
	if e != nil {
		t.Fatal(e)
	}
	tpl, e := template.New("reference").Funcs(template.FuncMap{"json": func(v any) string { raw, _ := json.Marshal(v); return string(raw) }, "inc": func(n int) int { return n + 1 }, "ply": func(n int) int { return n/2 + 1 }}).Parse(string(source))
	if e != nil {
		t.Fatal(e)
	}
	language := web.English
	for key, value := range req.Headers {
		if strings.EqualFold(key, "Accept-Language") {
			language = web.SelectLanguage(value)
		}
	}
	p := chessShell{Page: Page{Language: language, User: identity{ID: "reference", Name: "alice", Admin: true}, Title: "Reference", Home: "https://home.example", Account: "https://auth.example"}, Origin: "https://chess.example"}
	if language.Tag() == "hu" {
		raw, e := os.ReadFile(filepath.Join(root, "locale/hu.json"))
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(raw, &p.Catalog); e != nil {
			t.Fatal(e)
		}
	}
	var out bytes.Buffer
	if e = tpl.ExecuteTemplate(&out, "top", p); e != nil {
		t.Fatal(e)
	}
	out.WriteString(`<h1>Reference</h1><div style="height:2000px"></div>`)
	if e = tpl.ExecuteTemplate(&out, "bottom", p); e != nil {
		t.Fatal(e)
	}
	return browser.Response{Body: out.Bytes(), Status: 200, Type: "text/html", Headers: map[string]string{"Content-Security-Policy": "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'"}}
}
