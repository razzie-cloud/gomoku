package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/razzie-cloud/gomoku/internal/bot"
	"github.com/razzie-cloud/gomoku/internal/config"
	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/gatewayidentity"
	"github.com/razzie-cloud/gomoku/internal/health"
	"github.com/razzie-cloud/gomoku/internal/logging"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"github.com/razzie-cloud/gomoku/internal/store"
	"github.com/razzie-cloud/gomoku/internal/web"
)

type identity struct {
	ID, Name string
	Admin    bool
}
type identityKey struct{}
type Server struct {
	cfg                  config.Config
	store                *store.Store
	verifier             *gatewayidentity.Verifier
	health               *health.Monitor
	ownerHost, shareHost string
	protected, public    *http.ServeMux
}
type Page struct {
	web.Language
	User                                                                      identity
	Title, Home, Account, Error, RequestID, Base, Next, PlayURL, ViewURL, App string
	Active                                                                    string
	Setup                                                                     store.Setup
	Match                                                                     *store.Snapshot
	Matches                                                                   []store.Match
	RestoreSize, Archive, Editor, CanPlay, CanUndo, BotEnabled                bool
	Position                                                                  game.Position
	Puzzles                                                                   []puzzle.Puzzle
	Puzzle                                                                    *puzzle.Puzzle
	Completed                                                                 map[string]bool
	NextPuzzle                                                                string
	Solved                                                                    bool
	PuzzleState                                                               puzzle.State
	PuzzleBranches                                                            []PuzzleBranch
}

func (p Page) LastCell() int {
	if p.Match == nil || len(p.Match.Moves) == 0 {
		return -1
	}
	return p.Match.Moves[len(p.Match.Moves)-1].Cell
}

func (p Page) Color(c string) string {
	if c == "b" {
		return p.T("Black")
	}
	if c == "w" {
		return p.T("White")
	}
	return p.T("Empty")
}
func (p Page) Level(n int) string {
	if n < 1 || n > 5 {
		return ""
	}
	return p.T([]string{"Easiest", "Easy", "Medium", "Hard", "Hardest"}[n-1])
}

// PlayerText keeps the localized sentence intact when the browser changes pieces.
type PlayerText struct {
	Color, Message, Text string
}

func (p Page) PlayerText(source, color string) PlayerText {
	if source == "" {
		return PlayerText{Color: color, Text: p.Color(color)}
	}
	return PlayerText{Color: color, Message: p.T(source), Text: p.T(source, p.Color(color))}
}

func (p Page) Status(m store.Match) PlayerText {
	if m.Result == "draw" {
		return PlayerText{Text: p.T("Draw")}
	}
	if m.Result != "" {
		return p.PlayerText("%s wins", m.Result)
	}
	if m.UndoStatus == "pending" {
		return PlayerText{Text: p.T("Waiting for undo approval")}
	}
	if m.Status == "pending" {
		return PlayerText{Text: p.T("Waiting for guest")}
	}
	return p.PlayerText("%s to move", m.Position.Turn)
}
func (p Page) Opponent(m store.Match) string {
	if m.Opponent == "bot" {
		return p.T("Rapfi · %s", p.Level(m.Level))
	}
	return m.GuestName
}
func (p Page) UndoNotice() string {
	if p.Match == nil {
		return ""
	}
	m := p.Match
	if m.Opponent == "bot" || m.Role == "viewer" {
		return ""
	}
	switch m.UndoStatus {
	case "pending":
		if m.UndoColor == m.Color {
			return p.T("Your undo request is waiting for approval.")
		}
		return p.T("Your opponent requested an undo.")
	case "rejected":
		return p.T("Undo rejected.")
	case "approved":
		if m.UndoApprovedAt != nil && time.Since(*m.UndoApprovedAt) < 30*time.Second {
			return p.T("Undo approved.")
		}
	}
	return ""
}
func New(cfg config.Config, st *store.Store, v *gatewayidentity.Verifier, h *health.Monitor) (http.Handler, error) {
	if v == nil {
		return nil, errors.New("signed gateway identity is required")
	}
	u, e := url.Parse(cfg.Origin)
	if e != nil {
		return nil, e
	}
	g, e := url.Parse(cfg.ShareOrigin)
	if e != nil {
		return nil, e
	}
	s := &Server{cfg: cfg, store: st, verifier: v, health: h, ownerHost: u.Host, shareHost: g.Host, protected: http.NewServeMux(), public: http.NewServeMux()}
	s.routes()
	return logging.Middleware(s), nil
}
func (s *Server) routes() {
	p, g := s.protected, s.public
	p.HandleFunc("GET /{$}", s.list)
	p.HandleFunc("GET /matches", s.list)
	p.HandleFunc("GET /matches/archive", s.list)
	p.HandleFunc("GET /matches/new", s.setup)
	p.HandleFunc("GET /create", s.setup)
	p.HandleFunc("POST /matches", s.create)
	p.HandleFunc("GET /matches/{id}", s.match)
	p.HandleFunc("GET /matches/{id}/state", s.match)
	for _, a := range []string{"moves", "undo", "undo-approve", "undo-reject", "resign", "archive", "resume", "delete", "guest-link", "view-link"} {
		p.HandleFunc("POST /matches/{id}/"+a, s.mutate)
	}
	p.HandleFunc("GET /puzzles", s.puzzles)
	p.HandleFunc("GET /puzzles/{puzzle}", s.puzzle)
	p.HandleFunc("POST /puzzles/{puzzle}", s.puzzle)
	g.HandleFunc("GET /g", s.guest)
	g.HandleFunc("POST /guest-sessions", s.exchange)
	for _, base := range []string{"/play/{id}", "/watch/{token}"} {
		g.HandleFunc("GET "+base, s.match)
		g.HandleFunc("GET "+base+"/state", s.match)
	}
	for _, a := range []string{"moves", "undo", "undo-approve", "undo-reject", "resign"} {
		g.HandleFunc("POST /play/{id}/"+a, s.mutate)
	}
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Content-Security-Policy", `default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'; object-src 'none'`)
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	if r.Host != s.ownerHost && r.Host != s.shareHost {
		host := r.Host
		if h, _, e := net.SplitHostPort(host); e == nil {
			host = h
		}
		ip := net.ParseIP(host)
		if (host == "localhost" || ip != nil && (ip.IsLoopback() || ip.IsPrivate())) && s.health.Handle(w, r) {
			return
		}
		http.NotFound(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/static/") {
		logging.SetRoute(r.Context(), "/static/")
		web.ServeStatic(w, r)
		return
	}
	if r.Method == "POST" {
		origin := s.cfg.Origin
		if r.Host == s.shareHost {
			origin = s.cfg.ShareOrigin
		}
		if len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != origin {
			s.errorText(w, r, "Submit this form from Gomoku.", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		if r.ParseForm() != nil {
			s.errorText(w, r, "The form is too large or invalid.", 422)
			return
		}
	}
	if r.Host == s.shareHost {
		_, pat := s.public.Handler(r)
		logging.SetRoute(r.Context(), pat)
		s.public.ServeHTTP(w, r)
		return
	}
	if s.verifier.Verify(r, false) != nil {
		w.Header().Set("HX-Refresh", "true")
		s.errorText(w, r, "Your cloud session expired. Sign in again.", 401)
		return
	}
	id := r.Header.Get("X-Auth-Request-User")
	u, e := uuid.Parse(id)
	if e != nil || u.String() != id {
		s.errorText(w, r, "Verified identity required.", 403)
		return
	}
	r = r.WithContext(context.WithValue(r.Context(), identityKey{}, identity{id, r.Header.Get("X-Auth-Request-Name"), s.verifier.IsAdmin(r)}))
	_, pat := s.protected.Handler(r)
	logging.SetRoute(r.Context(), pat)
	s.protected.ServeHTTP(w, r)
}
func (s *Server) page(r *http.Request, title string) Page {
	u, _ := r.Context().Value(identityKey{}).(identity)
	l := web.SelectLanguage(r.Header.Get("Accept-Language"))
	return Page{Language: l, User: u, Title: l.T(title), Home: s.cfg.LandingOrigin, App: s.cfg.Origin, Account: s.verifier.AccountURL(s.cfg.LandingOrigin), RequestID: uuid.NewString(), BotEnabled: s.store.Bot != nil}
}
func (s *Server) render(w http.ResponseWriter, r *http.Request, name string, p Page, status int) {
	var b bytes.Buffer
	if e := web.Render(&b, name, p); e != nil {
		logging.Fail(r.Context(), slog.LevelError, "render", e)
		s.errorText(w, r, "Gomoku is temporarily unavailable. Please retry.", 503)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Language", p.Language.Tag())
	w.Header().Add("Vary", "Accept-Language")
	w.Header().Add("Vary", "HX-Request")
	w.WriteHeader(status)
	if r.Method != "HEAD" {
		_, _ = w.Write(b.Bytes())
	}
}
func (s *Server) errorText(w http.ResponseWriter, r *http.Request, key string, status int) {
	l := web.SelectLanguage(r.Header.Get("Accept-Language"))
	w.Header().Set("Content-Language", l.Tag())
	http.Error(w, l.T(key), status)
}
func (s *Server) failure(w http.ResponseWriter, r *http.Request, e error) {
	status, key := 503, "Gomoku is temporarily unavailable. Please retry."
	switch {
	case errors.Is(e, store.ErrDenied):
		status, key = 404, store.ErrDenied.Error()
	case errors.Is(e, store.ErrConflict):
		status, key = 409, store.ErrConflict.Error()
	case errors.Is(e, store.ErrPayload):
		status, key = 409, store.ErrPayload.Error()
	case errors.Is(e, store.ErrInvalid), errors.Is(e, game.ErrInvalid):
		status, key = 422, store.ErrInvalid.Error()
	case errors.Is(e, bot.ErrUnavailable):
		key = bot.ErrUnavailable.Error()
	default:
		logging.Fail(r.Context(), slog.LevelError, "request", e)
	}
	if r.Header.Get("X-Gomoku-Request") == "true" {
		s.errorText(w, r, key, status)
		return
	}
	p := s.page(r, "Gomoku")
	p.Error = p.T(key)
	s.render(w, r, "error", p, status)
}
func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "Sessions")
	p.Active = "sessions"
	p.Archive = strings.HasSuffix(r.URL.Path, "/archive")
	if p.Archive {
		p.Title = p.T("Archive")
		p.Active = "archive"
	}
	rows, e := s.store.List(r.Context(), p.User.ID, p.Archive, r.URL.Query().Get("before"))
	if e != nil {
		s.failure(w, r, e)
		return
	}
	if r.URL.Path == "/" && len(rows) == 0 {
		http.Redirect(w, r, "/matches/new", 303)
		return
	}
	p.Matches = rows
	if len(rows) == 25 {
		m := rows[len(rows)-1]
		p.Next = r.URL.Path + "?before=" + url.QueryEscape(m.UpdatedAt.Format(time.RFC3339Nano)+"|"+m.ID)
	}
	s.render(w, r, "list", p, 200)
}
func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "New game")
	p.Active = "new"
	p.Editor = r.URL.Path == "/create"
	p.RestoreSize = !r.URL.Query().Has("size")
	n, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if !game.ValidSize(n) {
		n = 15
	}
	p.Setup = store.Setup{Color: "b", Opponent: "guest", Initial: game.Empty(n), Level: 3}
	p.Position = p.Setup.Initial
	s.render(w, r, "setup", p, 200)
}
func setupForm(r *http.Request) store.Setup {
	n, _ := strconv.Atoi(r.Form.Get("size"))
	level, _ := strconv.Atoi(r.Form.Get("level"))
	opponent := r.Form.Get("opponent")
	if opponent == "guest" {
		level = 0
	}
	name := strings.TrimSpace(r.Form.Get("name"))
	if opponent == "bot" {
		name = "Rapfi"
	}
	return store.Setup{Name: name, Color: r.Form.Get("color"), Opponent: opponent, Level: level, Initial: game.Position{Size: n, Cells: r.Form.Get("cells"), Turn: r.Form.Get("turn")}}
}
func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "New game")
	p.Active = "new"
	p.Editor = r.Form.Get("editor") == "true"
	p.Setup = setupForm(r)
	p.Setup.CreatorName = p.User.Name
	p.Position = p.Setup.Initial
	if id, err := uuid.Parse(r.Form.Get("request_id")); err == nil {
		p.RequestID = id.String()
	}
	out, e := s.store.Create(r.Context(), p.User.ID, r.Form.Get("request_id"), p.Setup)
	if e != nil {
		status := 503
		key := "Gomoku is temporarily unavailable. Please retry."
		switch {
		case errors.Is(e, store.ErrInvalid), errors.Is(e, game.ErrInvalid):
			status = 422
			key = "Choose a valid unfinished position and complete the match details."
		case errors.Is(e, store.ErrPayload):
			status = 409
			key = store.ErrPayload.Error()
			p.RequestID = uuid.NewString()
		case errors.Is(e, bot.ErrUnavailable):
			key = bot.ErrUnavailable.Error()
		default:
			logging.Fail(r.Context(), slog.LevelError, "create", e)
		}
		p.Error = p.T(key)
		if p.Position.Validate() != nil {
			p.Position = game.Empty(15)
		}
		s.render(w, r, "setup", p, status)
		return
	}

	if out.Deleted {
		s.errorText(w, r, "This game was deleted.", 410)
		return
	}
	if out.PlayToken == "" && out.ViewToken == "" {
		http.Redirect(w, r, "/matches/"+out.ID, 303)
		return
	}
	s.showMatch(w, r, out.ID, out, 200)
}
func (s *Server) auth(r *http.Request) store.Auth {
	u, _ := r.Context().Value(identityKey{}).(identity)
	if u.ID != "" {
		return store.Auth{Owner: u.ID}
	}
	if token := r.PathValue("token"); token != "" {
		return store.Auth{View: token}
	}
	c, e := r.Cookie("gomoku_guest_" + r.PathValue("id"))
	if e == nil {
		return store.Auth{Session: c.Value}
	}
	return store.Auth{}
}
func (s *Server) match(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if r.PathValue("token") != "" {
		var e error
		id, e = s.store.ViewID(r.Context(), r.PathValue("token"))
		if e != nil {
			s.failure(w, r, e)
			return
		}
	}
	s.showMatch(w, r, id, store.Created{}, 200)
}
func (s *Server) showMatch(w http.ResponseWriter, r *http.Request, id string, out store.Created, status int) {
	m, e := s.store.Read(r.Context(), id, s.auth(r))
	if e != nil {
		s.failure(w, r, e)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/state") && r.URL.Query().Get("revision") == strconv.FormatInt(m.Revision, 10) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	p := s.page(r, "Gomoku")
	p.Match = &m
	p.Position = m.Position
	p.Active = "sessions"
	if m.Archived || m.Result != "" {
		p.Active = "archive"
	}
	p.Base = "/matches/" + id
	if m.Role == "guest" {
		p.Base = "/play/" + id
	}
	if m.Role == "viewer" {
		p.Base = "/watch/" + r.PathValue("token")
	}
	p.CanPlay = m.Role != "viewer" && m.Status == "active" && m.Result == "" && m.UndoStatus != "pending" && m.Position.Turn == m.Color
	p.CanUndo = m.Role != "viewer" && m.UndoStatus != "pending" && store.UndoIndex(m.Match, m.Color) >= 0
	if out.PlayToken != "" {
		p.PlayURL = s.cfg.ShareOrigin + "/g#" + out.PlayToken
	}
	if out.ViewToken != "" {
		p.ViewURL = s.cfg.ShareOrigin + "/watch/" + out.ViewToken
	}
	name := "match"
	if strings.HasSuffix(r.URL.Path, "/state") || r.Header.Get("X-Gomoku-Request") == "true" {
		name = "match-state"
	}
	s.render(w, r, name, p, status)
}
func (s *Server) mutate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rev, e := strconv.ParseInt(r.Form.Get("revision"), 10, 64)
	if e != nil {
		s.failure(w, r, store.ErrInvalid)
		return
	}
	_, action, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	action = action[strings.LastIndex(action, "/")+1:]
	value := r.Form.Get("value")
	if action == "moves" {
		value = r.Form.Get("cell")
	}
	out, e := s.store.Mutate(r.Context(), id, s.auth(r), store.Mutation{RequestID: r.Form.Get("request_id"), Revision: rev, Action: action, Value: value})
	if e != nil {
		s.failure(w, r, e)
		return
	}
	if out.Deleted {
		http.Redirect(w, r, "/matches", 303)
		return
	}
	if r.Header.Get("X-Gomoku-Request") == "true" || out.PlayToken != "" || out.ViewToken != "" {
		s.showMatch(w, r, id, out, 200)
		return
	}
	base := "/matches/"
	if r.Host == s.shareHost {
		base = "/play/"
	}
	http.Redirect(w, r, base+id, 303)
}
func (s *Server) guest(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "guest", s.page(r, "Join game"), 200)
}
func (s *Server) exchange(w http.ResponseWriter, r *http.Request) {
	id, token, e := s.store.Exchange(r.Context(), r.Form.Get("token"))
	if e != nil {
		s.failure(w, r, e)
		return
	}
	u, _ := url.Parse(s.cfg.ShareOrigin)
	http.SetCookie(w, &http.Cookie{Name: "gomoku_guest_" + id, Value: token, Path: "/play/" + id, HttpOnly: true, Secure: u.Scheme == "https", SameSite: http.SameSiteStrictMode, MaxAge: 30 * 24 * 60 * 60, Expires: time.Now().Add(30 * 24 * time.Hour)})
	http.Redirect(w, r, "/play/"+id, 303)
}
func (s *Server) puzzles(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "Puzzles")
	p.Active = "puzzles"
	p.Puzzles = puzzle.All
	var e error
	p.Completed, e = s.store.Completed(r.Context(), p.User.ID)
	if e != nil {
		s.failure(w, r, e)
		return
	}
	s.render(w, r, "puzzles", p, 200)
}
func (s *Server) puzzle(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "Puzzles")
	p.Active = "puzzles"
	item, ok := puzzle.Get(r.PathValue("puzzle"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	p.Puzzle = &item

	p.PuzzleState = puzzle.InitialState(item)
	status := 200
	if r.Method == "POST" {
		var moves []puzzle.Decision
		if err := json.Unmarshal([]byte(r.Form.Get("decisions")), &moves); err != nil {
			s.failure(w, r, store.ErrInvalid)
			return
		}
		state, err := puzzle.Replay(r.Context(), item, moves)
		if err != nil {
			s.failure(w, r, store.ErrInvalid)
			return
		}
		p.PuzzleState = state
		cell, err := game.ParseCell(item.Initial.Size, r.Form.Get("cell"))
		if err != nil {
			s.failure(w, r, store.ErrInvalid)
			return
		}
		advanced, err := puzzle.Advance(r.Context(), item, state, puzzle.Decision{Branch: r.Form.Get("branch"), Cell: cell})
		if err != nil {
			p.Error = p.T("Try another move. Find a forced win.")
			status = 422
		} else {
			p.PuzzleState = advanced
		}
		if p.PuzzleState.Done() {
			if err := s.store.Complete(r.Context(), p.User.ID, item.ID); err != nil {
				s.failure(w, r, err)
				return
			}
		}
	}
	p.Solved = p.PuzzleState.Done()
	for _, b := range p.PuzzleState.Boards {
		p.PuzzleBranches = append(p.PuzzleBranches, PuzzleBranch{Language: p.Language, Board: b, Base: "/puzzles/" + item.ID, Moves: p.PuzzleState.Moves})
	}
	completed, e := s.store.Completed(r.Context(), p.User.ID)
	if e != nil {
		s.failure(w, r, e)
		return
	}
	p.Completed = completed
	p.NextPuzzle = nextPuzzle(item.ID, completed)
	p.CanPlay = !p.Solved
	p.Base = "/puzzles/" + item.ID
	s.render(w, r, "puzzle", p, status)
}

// nextPuzzle stays within the current edition and wraps past completed puzzles.
func nextPuzzle(id string, completed map[string]bool) string {
	// Old bookmarks stay playable, while their navigation follows the current
	// collection so it never offers another superseded replacement.
	for _, old := range puzzle.Original {
		if old.ID != id {
			continue
		}
		for _, current := range puzzle.All {
			if current.Number == old.Number {
				if current.ID != id && !completed[current.ID] {
					return "/puzzles/" + current.ID
				}
				id = current.ID
				break
			}
		}
		break
	}
	for _, collection := range [][]puzzle.Puzzle{puzzle.All, puzzle.Legacy} {
		for i, item := range collection {
			if item.ID != id {
				continue
			}
			for offset := 1; offset < len(collection); offset++ {
				next := collection[(i+offset)%len(collection)]
				if !completed[next.ID] {
					return "/puzzles/" + next.ID
				}
			}
			return ""
		}
	}
	return ""
}
