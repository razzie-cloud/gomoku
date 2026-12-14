package web

import (
	"embed"
	"encoding/json"
	"github.com/razzie-cloud/gomoku/internal/game"
	"html/template"
	"io"
	"io/fs"
)

//go:embed templates.html static
var assets embed.FS
var templates = template.Must(template.New("gomoku").Funcs(template.FuncMap{
	"json": func(v any) string { b, _ := json.Marshal(v); return string(b) },
	"cells": func(s string) []string {
		out := []string{}
		for _, c := range s {
			out = append(out, string(c))
		}
		return out
	},
	"coord":  game.Coordinate,
	"inc":    func(n int) int { return n + 1 },
	"sizes":  func() []int { return []int{9, 13, 15, 19} },
	"levels": func() []int { return []int{1, 2, 3, 4, 5} },
}).ParseFS(assets, "templates.html"))

func Render(w io.Writer, name string, data any) error {
	return templates.ExecuteTemplate(w, name, data)
}
func Static() fs.FS { f, _ := fs.Sub(assets, "static"); return f }
