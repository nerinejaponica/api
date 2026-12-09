-- name: ListArtists :many
SELECT * FROM artists ORDER BY name_romaji, name_ja;

-- name: GetArtistBySlug :one
SELECT * FROM artists WHERE slug = sqlc.arg(slug);

-- name: CreateArtist :one
INSERT INTO artists (slug, name_ja, name_romaji)
VALUES (sqlc.arg(slug), sqlc.arg(name_ja), sqlc.narg(name_romaji))
RETURNING *;

-- name: UpdateArtist :one
UPDATE artists
SET slug = sqlc.arg(slug), name_ja = sqlc.arg(name_ja), name_romaji = sqlc.narg(name_romaji)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteArtist :execrows
DELETE FROM artists WHERE id = sqlc.arg(id);

-- name: ListSources :many
SELECT * FROM sources ORDER BY kind, name_romaji, name_ja;

-- name: GetSourceBySlug :one
SELECT * FROM sources WHERE slug = sqlc.arg(slug);

-- name: CreateSource :one
INSERT INTO sources (slug, name_ja, name_romaji, kind)
VALUES (sqlc.arg(slug), sqlc.arg(name_ja), sqlc.narg(name_romaji), sqlc.arg(kind))
RETURNING *;

-- name: UpdateSource :one
UPDATE sources
SET slug = sqlc.arg(slug), name_ja = sqlc.arg(name_ja), name_romaji = sqlc.narg(name_romaji), kind = sqlc.arg(kind)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteSource :execrows
DELETE FROM sources WHERE id = sqlc.arg(id);

-- name: ListTags :many
SELECT * FROM tags ORDER BY name;

-- name: GetTagBySlug :one
SELECT * FROM tags WHERE slug = sqlc.arg(slug);

-- name: CreateTag :one
INSERT INTO tags (slug, name)
VALUES (sqlc.arg(slug), sqlc.arg(name))
RETURNING *;

-- name: UpdateTag :one
UPDATE tags
SET slug = sqlc.arg(slug), name = sqlc.arg(name)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteTag :execrows
DELETE FROM tags WHERE id = sqlc.arg(id);
