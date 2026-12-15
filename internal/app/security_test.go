package app

import (
	"context"
	"github.com/google/uuid"
	"github.com/razzie-cloud/gomoku/internal/bot"
	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/store"
	"github.com/razzie-cloud/gomoku/tests/testdb"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHostIdentityOriginAndCSP(t *testing.T) {
	f := newHTTPFixture(t, store.New(nil))
	if _, e := New(f.cfg, nil, nil, nil); e == nil {
		t.Fatal("unsigned fallback")
	}
	for _, origin := range []string{f.cfg.Origin, f.cfg.ShareOrigin} {
		w := response(f.handler, httptest.NewRequest("GET", origin+"/static/gomoku.js", nil))
		if w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "public") {
			t.Fatal("public assets", w.Code)
		}
	}
	for _, path := range []string{"/matches/new", "/puzzles", "/create", "/healthz"} {
		r := httptest.NewRequest("GET", f.cfg.ShareOrigin+path, nil)
		f.sign(r, f.owner, true)
		if w := response(f.handler, r); w.Code != 404 {
			t.Fatal("public owner route", path, w.Code)
		}
	}
	for _, mutate := range []int{0, 1, 2, 3} {
		r := httptest.NewRequest("GET", f.cfg.Origin+"/matches/new", nil)
		switch mutate {
		case 1:
			r.Header.Set("X-Auth-Request-User", f.owner)
			r.Header.Set("X-Auth-Request-Name", "Alice")
		case 2:
			f.sign(r, f.owner, false)
			r.Header.Add("X-Auth-Request-User", f.owner)
		case 3:
			f.sign(r, f.owner, false)
			r.URL.RawQuery = "tampered=1"
		}
		if w := response(f.handler, r); w.Code != 401 {
			t.Fatal("identity spoof", mutate, w.Code)
		}
	}
	for _, origin := range []string{"", "null", "https://evil.example", f.cfg.Origin} {
		r := httptest.NewRequest("POST", f.cfg.ShareOrigin+"/guest-sessions", strings.NewReader("token=x"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if w := response(f.handler, r); w.Code != 403 {
			t.Fatal("origin", origin, w.Code)
		}
	}
	r := httptest.NewRequest("POST", f.cfg.ShareOrigin+"/guest-sessions", strings.NewReader("token="+strings.Repeat("a", 17000)))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Origin", f.cfg.ShareOrigin)
	if w := response(f.handler, r); w.Code != 422 {
		t.Fatal("body bound", w.Code)
	}
	r = httptest.NewRequest("GET", f.cfg.ShareOrigin+"/g", nil)
	f.sign(r, f.owner, true)
	w := response(f.handler, r)
	if w.Code != 200 || strings.Contains(w.Body.String(), "alice") || strings.Contains(w.Body.String(), "class=\"identity\"") {
		t.Fatal("guest shell", w.Code, w.Body.String())
	}
	if strings.Contains(w.Header().Get("Content-Security-Policy"), "unsafe-inline") {
		t.Fatal("inline CSP")
	}
	for _, language := range []string{"en", "hu"} {
		r = httptest.NewRequest("GET", f.cfg.Origin+"/create", nil)
		r.Header.Set("Accept-Language", language)
		f.sign(r, f.owner, true)
		w = response(f.handler, r)
		if w.Code != 200 || w.Header().Get("Content-Language") != language {
			t.Fatal("localized setup", language, w.Code, w.Body.String())
		}
	}
	r = httptest.NewRequest("HEAD", "http://127.0.0.1:8080/healthz", nil)
	if w := response(f.handler, r); w.Code != 200 || w.Body.Len() != 0 {
		t.Fatal("probe")
	}
}

func TestSingleGameCreator(t *testing.T) {
	f := newHTTPFixture(t, store.New(nil))
	for _, path := range []string{"/matches/new", "/create"} {
		r := httptest.NewRequest("GET", f.cfg.Origin+path, nil)
		f.sign(r, f.owner, false)
		w := response(f.handler, r)
		body := w.Body.String()
		if w.Code != 200 || !strings.Contains(body, `id="editor-board"`) || !strings.Contains(body, `name="cells" value="`+game.Empty(15).Cells+`"`) || !strings.Contains(body, `name="turn"`) {
			t.Fatalf("editable empty creator at %s: status %d", path, w.Code)
		}
		for _, removed := range []string{`id="new-game-menu"`, `Switch to normal game`, `Create a custom game`} {
			if strings.Contains(body, removed) {
				t.Fatalf("obsolete creator UI %q at %s", removed, path)
			}
		}
	}
}

func TestCreateFailureRetainsCustomDraftAndRetryID(t *testing.T) {
	s := store.New(testdb.Open(t, 1))
	s.Bot = func(context.Context, game.Position, int) (int, error) { return 0, bot.ErrUnavailable }
	f := newHTTPFixture(t, s)
	p := game.Empty(13)
	b := []byte(p.Cells)
	b[30] = 'w'
	p.Cells = string(b)
	p.Turn = "b"
	request := uuid.NewString()
	form := url.Values{"size": {"13"}, "cells": {p.Cells}, "turn": {"b"}, "color": {"w"}, "opponent": {"bot"}, "level": {"3"}, "request_id": {request}, "editor": {"true"}}
	send := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", f.cfg.Origin+"/matches", strings.NewReader(form.Encode()))
		r.Header.Set("Origin", f.cfg.Origin)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		f.sign(r, f.owner, false)
		return response(f.handler, r)
	}
	w := send()
	if w.Code != 503 || !strings.Contains(w.Body.String(), `value="`+p.Cells+`"`) || !strings.Contains(w.Body.String(), `value="`+request+`"`) {
		t.Fatal("draft/retry lost", w.Code)
	}
	s.Bot = func(ctx context.Context, p game.Position, _ int) (int, error) { return game.TacticalReply(ctx, p) }
	w = send()
	if w.Code != 200 || !strings.Contains(w.Body.String(), `id="match"`) {
		t.Fatal("retry failed", w.Code)
	}
	rows, e := s.List(t.Context(), f.owner, false, "")
	if e != nil || len(rows) != 1 {
		t.Fatal("creation retry", e)
	}
}
