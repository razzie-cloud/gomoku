// Package store serializes every game mutation and authorization check under
// the same PostgreSQL row lock. No process-local game or session authority exists.
package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/razzie-cloud/gomoku/internal/game"
)

var (
	ErrDenied   = errors.New("This game is unavailable or your access expired.")
	ErrConflict = errors.New("The position changed. Reload and try again.")
	ErrInvalid  = errors.New("Invalid position or request.")
	ErrPayload  = errors.New("This request was already used with different details.")
)

type Store struct {
	DB  *sql.DB
	Bot func(context.Context, game.Position, int) (int, error)
}

func New(db *sql.DB) *Store { return &Store{DB: db} }

type Auth struct{ Owner, Session, View string }
type Setup struct {
	Name, CreatorName, Color, Opponent string
	Level                              int
	Initial                            game.Position
}
type Match struct {
	ID, CreatorID, CreatorName, GuestName, CreatorColor, Opponent string
	Level                                                         int
	Initial, Position                                             game.Position
	Moves                                                         []game.Move
	Revision                                                      int64
	Status, Result                                                string
	Archived                                                      bool
	UndoColor, UndoStatus                                         string
	UndoPly                                                       int
	UndoApprovedAt                                                *time.Time
	CreatedAt, UpdatedAt                                          time.Time
}
type Snapshot struct {
	Match
	Role, Color string
}
type Created struct {
	ID, PlayToken, ViewToken string
	Replay, Deleted          bool
}
type Mutation struct {
	RequestID     string
	Revision      int64
	Action, Value string
}

func Token() string {
	var b [32]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func Digest(s string) string { b := sha256.Sum256([]byte(s)); return hex.EncodeToString(b[:]) }
func validID(s string) bool  { u, e := uuid.Parse(s); return e == nil && u.String() == s }
func ValidToken(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func canonical(v any) string { b, _ := json.Marshal(v); return Digest(string(b)) }
func validName(s string) bool {
	return strings.TrimSpace(s) == s && utf8.RuneCountInString(s) > 0 && utf8.RuneCountInString(s) <= 80 && !strings.ContainsAny(s, "\r\n\x00")
}
func (s *Store) updateBot(ctx context.Context, m *Match) error {
	if m.Opponent != "bot" || m.Result != "" || m.Position.Turn == m.CreatorColor {
		return nil
	}
	if s.Bot == nil {
		return ErrInvalid
	}
	cell, e := s.Bot(ctx, m.Position, m.Level)
	if e != nil {
		return e
	}
	return apply(m, cell)
}
func apply(m *Match, cell int) error {
	p, e := m.Position.Play(cell)
	if e != nil {
		return ErrInvalid
	}
	m.Moves = append(m.Moves, game.Move{Cell: cell, Color: m.Position.Turn})
	m.Position = p
	m.Result = p.Winner()
	if m.Result != "" {
		m.Status = "completed"
	}
	return nil
}
func (s *Store) Create(ctx context.Context, owner, request string, setup Setup) (Created, error) {
	var out Created
	if !validID(owner) || !validID(request) || !validName(setup.CreatorName) || !validName(setup.Name) || (setup.Color != "b" && setup.Color != "w") || setup.Initial.Validate() != nil || setup.Initial.Winner() != "" {
		return out, ErrInvalid
	}
	if setup.Opponent != "guest" && setup.Opponent != "bot" || setup.Opponent == "bot" && (setup.Level < 1 || setup.Level > 5) || setup.Opponent == "guest" && setup.Level != 0 {
		return out, ErrInvalid
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, owner+":"+request); e != nil {
		return out, e
	}
	var prior string
	e = tx.QueryRowContext(ctx, `SELECT digest,match_id::text FROM creation_receipts WHERE owner_id=$1 AND request_id=$2`, owner, request).Scan(&prior, &out.ID)
	if e == nil {
		if prior != canonical(setup) {
			return out, ErrPayload
		}
		out.Replay = true
		var exists bool
		e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM matches WHERE id=$1 AND owner_id=$2)`, out.ID, owner).Scan(&exists)
		out.Deleted = !exists
		if e != nil {
			return out, e
		}
		return out, tx.Commit()
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return out, e
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	out.ID = uuid.NewString()
	m := Match{ID: out.ID, CreatorID: owner, CreatorName: setup.CreatorName, GuestName: setup.Name, CreatorColor: setup.Color, Opponent: setup.Opponent, Level: setup.Level, Initial: setup.Initial, Position: setup.Initial, Revision: 1, Status: "pending", CreatedAt: now, UpdatedAt: now, Moves: []game.Move{}}
	if setup.Opponent == "bot" {
		m.Status = "active"
		m.GuestName = "Gomoku bot"
		if e = s.updateBot(ctx, &m); e != nil {
			return out, e
		}
	} else {
		out.PlayToken = Token()
	}
	out.ViewToken = Token()
	raw, _ := json.Marshal(m)
	playHash := ""
	if out.PlayToken != "" {
		playHash = Digest(out.PlayToken)
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO matches(id,owner_id,document,play_hash,view_hash,updated_at) VALUES($1,$2,$3,$4,$5,$6)`, m.ID, owner, raw, playHash, Digest(out.ViewToken), m.UpdatedAt); e != nil {
		return out, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO creation_receipts VALUES($1,$2,$3,$4)`, owner, request, canonical(setup), m.ID); e != nil {
		return out, e
	}
	return out, tx.Commit()
}
func decode(raw []byte) (Match, error) { var m Match; e := json.Unmarshal(raw, &m); return m, e }
func (s *Store) lock(ctx context.Context, tx *sql.Tx, id string) (Match, error) {
	if !validID(id) {
		return Match{}, ErrDenied
	}
	var raw []byte
	e := tx.QueryRowContext(ctx, `SELECT document FROM matches WHERE id=$1 FOR UPDATE`, id).Scan(&raw)
	if errors.Is(e, sql.ErrNoRows) {
		return Match{}, ErrDenied
	}
	if e != nil {
		return Match{}, e
	}
	return decode(raw)
}
func authorize(ctx context.Context, tx *sql.Tx, m Match, a Auth) (role, color, actor string, err error) {
	if a.Owner != "" {
		if a.Owner != m.CreatorID {
			return "", "", "", ErrDenied
		}
		return "owner", m.CreatorColor, "owner:" + a.Owner, nil
	}
	if ValidToken(a.Session) {
		var ok bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM guest_sessions g JOIN matches m ON m.id=g.match_id WHERE g.digest=$1 AND g.match_id=$2 AND g.generation=m.generation AND g.expires_at>now() AND m.play_hash<>'')`, Digest(a.Session), m.ID).Scan(&ok)
		if err != nil {
			return
		}
		if ok {
			return "guest", game.Other(m.CreatorColor), "guest:" + Digest(a.Session), nil
		}
	}
	if ValidToken(a.View) {
		var ok bool
		err = tx.QueryRowContext(ctx, `SELECT view_hash=$1 FROM matches WHERE id=$2`, Digest(a.View), m.ID).Scan(&ok)
		if err != nil {
			return
		}
		if ok {
			return "viewer", "", "", nil
		}
	}
	return "", "", "", ErrDenied
}
func (s *Store) Read(ctx context.Context, id string, a Auth) (Snapshot, error) {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return Snapshot{}, e
	}
	defer tx.Rollback()
	m, e := s.lock(ctx, tx, id)
	if e != nil {
		return Snapshot{}, e
	}
	role, color, _, e := authorize(ctx, tx, m, a)
	if e != nil {
		return Snapshot{}, e
	}
	return Snapshot{m, role, color}, tx.Commit()
}
func (s *Store) ViewID(ctx context.Context, token string) (string, error) {
	if !ValidToken(token) {
		return "", ErrDenied
	}
	var id string
	e := s.DB.QueryRowContext(ctx, `SELECT id::text FROM matches WHERE view_hash=$1`, Digest(token)).Scan(&id)
	if errors.Is(e, sql.ErrNoRows) {
		return "", ErrDenied
	}
	return id, e
}
func (s *Store) Exchange(ctx context.Context, token string) (id, session string, err error) {
	if !ValidToken(token) {
		return "", "", ErrDenied
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return "", "", e
	}
	defer tx.Rollback()
	var raw []byte
	var generation int64
	e = tx.QueryRowContext(ctx, `SELECT id::text,document,generation FROM matches WHERE play_hash=$1 FOR UPDATE`, Digest(token)).Scan(&id, &raw, &generation)
	if errors.Is(e, sql.ErrNoRows) {
		return "", "", ErrDenied
	}
	if e != nil {
		return "", "", e
	}
	m, e := decode(raw)
	if e != nil {
		return "", "", e
	}
	session = Token()
	if _, e = tx.ExecContext(ctx, `INSERT INTO guest_sessions VALUES($1,$2,$3,now()+interval '30 days')`, Digest(session), id, generation); e != nil {
		return "", "", e
	}
	if m.Status == "pending" {
		m.Status = "active"
		m.Revision++
		if e = save(ctx, tx, &m); e != nil {
			return "", "", e
		}
	}
	return id, session, tx.Commit()
}
func save(ctx context.Context, tx *sql.Tx, m *Match) error {
	m.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)
	raw, _ := json.Marshal(m)
	_, e := tx.ExecContext(ctx, `UPDATE matches SET document=$1,updated_at=$2 WHERE id=$3`, raw, m.UpdatedAt, m.ID)
	return e
}
func UndoIndex(m Match, color string) int {
	for i := len(m.Moves) - 1; i >= 0; i-- {
		if m.Moves[i].Color == color {
			return i
		}
	}
	return -1
}
func restore(m *Match) error {
	p, e := game.Replay(m.Initial, m.Moves[:m.UndoPly])
	if e != nil {
		return e
	}
	m.Moves = m.Moves[:m.UndoPly]
	m.Position = p
	m.Result = p.Winner()
	m.Status = "active"
	if m.Result != "" {
		m.Status = "completed"
	}
	m.UndoStatus = "approved"
	now := time.Now().UTC().Truncate(time.Microsecond)
	m.UndoApprovedAt = &now
	return nil
}
func (s *Store) Mutate(ctx context.Context, id string, a Auth, in Mutation) (Created, error) {
	out := Created{ID: id}
	if !validID(in.RequestID) {
		return out, ErrInvalid
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	m, e := s.lock(ctx, tx, id)
	if e != nil {
		return out, e
	}
	role, color, actor, e := authorize(ctx, tx, m, a)
	if e != nil || role == "viewer" {
		return out, ErrDenied
	}
	var prior string
	digest := canonical(in)
	e = tx.QueryRowContext(ctx, `SELECT digest FROM mutation_receipts WHERE match_id=$1 AND actor=$2 AND request_id=$3`, id, actor, in.RequestID).Scan(&prior)
	if e == nil {
		if prior != digest {
			return out, ErrPayload
		}
		out.Replay = true
		return out, tx.Commit()
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return out, e
	}
	if in.Revision != m.Revision {
		return out, ErrConflict
	}
	switch in.Action {
	case "moves":
		if m.Status != "active" || m.Result != "" || m.UndoStatus == "pending" || m.Position.Turn != color {
			return out, ErrInvalid
		}
		cell, e := game.ParseCell(m.Position.Size, in.Value)
		if e != nil {
			return out, ErrInvalid
		}
		if e = apply(&m, cell); e != nil {
			return out, e
		}
		if e = s.updateBot(ctx, &m); e != nil {
			return out, e
		}
	case "resign":
		if m.Result != "" || m.Status == "pending" {
			return out, ErrInvalid
		}
		m.Result = game.Other(color)
		m.Status = "completed"
		if m.UndoStatus == "pending" {
			m.UndoStatus = "rejected"
		}
	case "undo":
		idx := UndoIndex(m, color)
		if idx < 0 || m.UndoStatus == "pending" {
			return out, ErrInvalid
		}
		m.UndoColor = color
		m.UndoPly = idx
		m.UndoStatus = "pending"
		m.UndoApprovedAt = nil
		if m.Opponent == "bot" {
			if e = restore(&m); e != nil {
				return out, e
			}
			m.UndoStatus = ""
		}
	case "undo-approve", "undo-reject":
		if m.UndoStatus != "pending" || m.UndoColor == color {
			return out, ErrInvalid
		}
		if in.Action == "undo-approve" {
			if e = restore(&m); e != nil {
				return out, e
			}
		} else {
			m.UndoStatus = "rejected"
		}
	case "archive", "resume":
		if role != "owner" {
			return out, ErrDenied
		}
		m.Archived = in.Action == "archive"
	case "guest-link", "view-link":
		if role != "owner" || in.Action == "guest-link" && m.Opponent == "bot" {
			return out, ErrDenied
		}
		token := ""
		hash := ""
		if in.Value == "replace" {
			token = Token()
			hash = Digest(token)
		} else if in.Value != "revoke" {
			return out, ErrInvalid
		}
		if in.Action == "guest-link" {
			out.PlayToken = token
			_, e = tx.ExecContext(ctx, `UPDATE matches SET play_hash=$1,generation=generation+1 WHERE id=$2`, hash, id)
			if m.UndoStatus == "pending" {
				m.UndoStatus = "rejected"
			}
		} else {
			out.ViewToken = token
			_, e = tx.ExecContext(ctx, `UPDATE matches SET view_hash=$1 WHERE id=$2`, hash, id)
		}
		if e != nil {
			return out, e
		}
	case "delete":
		if role != "owner" || in.Value != "confirmed" {
			return out, ErrDenied
		}
		_, e = tx.ExecContext(ctx, `DELETE FROM matches WHERE id=$1 AND owner_id=$2`, id, a.Owner)
		out.Deleted = true
		if e != nil {
			return out, e
		}
		return out, tx.Commit()
	default:
		return out, ErrInvalid
	}
	m.Revision++
	if e = save(ctx, tx, &m); e != nil {
		return out, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO mutation_receipts VALUES($1,$2,$3,$4)`, id, actor, in.RequestID, digest); e != nil {
		return out, e
	}
	return out, tx.Commit()
}

// Lists are owner-scoped and bounded. A stable timestamp/UUID cursor avoids
// unbounded offsets and duplicates with games sharing a timestamp.
func (s *Store) List(ctx context.Context, owner string, archive bool, before string) ([]Match, error) {
	if !validID(owner) {
		return nil, ErrDenied
	}
	stamp := time.Now().Add(24 * time.Hour)
	id := "ffffffff-ffff-ffff-ffff-ffffffffffff"
	if before != "" {
		a, b, ok := strings.Cut(before, "|")
		t, e := time.Parse(time.RFC3339Nano, a)
		if !ok || e != nil || !validID(b) {
			return nil, ErrInvalid
		}
		stamp, id = t, b
	}
	rows, e := s.DB.QueryContext(ctx, `SELECT document FROM matches WHERE owner_id=$1 AND ((document->>'Archived')::boolean OR document->>'Status'='completed')=$2 AND (updated_at,id)<($3,$4::uuid) ORDER BY updated_at DESC,id DESC LIMIT 25`, owner, archive, stamp, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Match{}
	for rows.Next() {
		var raw []byte
		if e = rows.Scan(&raw); e != nil {
			return nil, e
		}
		m, e := decode(raw)
		if e != nil {
			return nil, e
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
func (s *Store) Complete(ctx context.Context, owner, puzzle string) error {
	if !validID(owner) {
		return ErrDenied
	}
	_, e := s.DB.ExecContext(ctx, `INSERT INTO puzzle_completions(owner_id,puzzle_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, owner, puzzle)
	return e
}
func (s *Store) Completed(ctx context.Context, owner string) (map[string]bool, error) {
	if !validID(owner) {
		return nil, ErrDenied
	}
	rows, e := s.DB.QueryContext(ctx, `SELECT puzzle_id FROM puzzle_completions WHERE owner_id=$1`, owner)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			return nil, e
		}
		out[id] = true
	}
	return out, rows.Err()
}
