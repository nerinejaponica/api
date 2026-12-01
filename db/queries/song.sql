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
-- Kolom opsional NULL jika tidak diisi; media_links, lyrics, footnotes wajib diisi (default ditentukan di Go).
INSERT INTO songs (
  slug, title_ja, title_romaji, title_id, cover_url, year, album, description, lyricist, composer,
  media_links, lyrics, footnotes, status, published_at
)
VALUES (
  sqlc.arg(slug), sqlc.arg(title_ja), sqlc.narg(title_romaji), sqlc.narg(title_id), sqlc.narg(cover_url),
  sqlc.narg(year), sqlc.narg(album), sqlc.narg(description), sqlc.narg(lyricist), sqlc.narg(composer),
  sqlc.arg(media_links)::jsonb, sqlc.arg(lyrics)::jsonb, sqlc.arg(footnotes)::jsonb,
  sqlc.arg(status), sqlc.narg(published_at)
)
RETURNING *;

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
