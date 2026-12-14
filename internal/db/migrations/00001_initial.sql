-- +goose Up
CREATE TABLE matches (
 id uuid PRIMARY KEY,
 owner_id uuid NOT NULL,
 document jsonb NOT NULL,
 play_hash text NOT NULL DEFAULT '',
 view_hash text NOT NULL DEFAULT '',
 generation bigint NOT NULL DEFAULT 1,
 updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX matches_owner_updated ON matches(owner_id,updated_at DESC,id DESC);
CREATE INDEX matches_play_hash ON matches(play_hash) WHERE play_hash<>'';
CREATE UNIQUE INDEX matches_view_hash ON matches(view_hash) WHERE view_hash<>'';
CREATE TABLE guest_sessions (
 digest text PRIMARY KEY,
 match_id uuid NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
 generation bigint NOT NULL,
 expires_at timestamptz NOT NULL
);
CREATE TABLE creation_receipts (
 owner_id uuid NOT NULL,
 request_id uuid NOT NULL,
 digest text NOT NULL,
 match_id uuid NOT NULL,
 PRIMARY KEY(owner_id,request_id)
);
CREATE TABLE mutation_receipts (
 match_id uuid NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
 actor text NOT NULL,
 request_id uuid NOT NULL,
 digest text NOT NULL,
 PRIMARY KEY(match_id,actor,request_id)
);
CREATE TABLE puzzle_definitions (
 id text PRIMARY KEY,
 definition jsonb NOT NULL
);
CREATE TABLE puzzle_completions (
 owner_id uuid NOT NULL,
 puzzle_id text NOT NULL REFERENCES puzzle_definitions(id),
 completed_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(owner_id,puzzle_id)
);
-- +goose Down
DROP TABLE puzzle_completions,puzzle_definitions,mutation_receipts,creation_receipts,guest_sessions,matches;
