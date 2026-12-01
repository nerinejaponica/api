-- name: ListAdminSongs :many
-- Keyset: urutan id DESC (terbaru dibuat dulu), semua status; ambil page_size (limit+1) baris setelah cursor.
SELECT id, slug, title_ja, status, published_at
FROM songs
WHERE sqlc.narg(cursor_id)::bigint IS NULL OR id < sqlc.narg(cursor_id)::bigint
ORDER BY id DESC
LIMIT sqlc.arg(page_size);

-- name: GetSongByID :one
SELECT *
FROM songs
WHERE id = sqlc.arg(id);

-- name: CreateSong :one
INSERT INTO songs (slug, title_ja, status, published_at)
VALUES (sqlc.arg(slug), sqlc.arg(title_ja), sqlc.arg(status), sqlc.narg(published_at))
RETURNING id, slug, title_ja, status, published_at;

-- name: ListPublishedSongs :many
-- Keyset: urutan published_at DESC, id DESC; ambil page_size (limit+1) baris setelah cursor.
SELECT id, slug, title_ja, status, published_at
FROM songs
WHERE status = 'published'
  AND (
    sqlc.narg(cursor_published_at)::timestamptz IS NULL
    OR (published_at, id) < (sqlc.narg(cursor_published_at)::timestamptz, sqlc.narg(cursor_id)::bigint)
  )
ORDER BY published_at DESC, id DESC
LIMIT sqlc.arg(page_size);

-- name: GetPublishedSongBySlug :one
SELECT *
FROM songs
WHERE slug = sqlc.arg(slug) AND status = 'published';
