-- name: ListAdminSongs :many
-- Keyset: urutan id DESC (terbaru dibuat dulu), semua status kecuali difilter; ambil page_size (limit+1) baris setelah cursor.
SELECT id, slug, title_ja, status, published_at
FROM songs
WHERE (sqlc.narg(cursor_id)::bigint IS NULL OR id < sqlc.narg(cursor_id)::bigint)
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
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

-- name: UpdateSong :one
UPDATE songs
SET slug = sqlc.arg(slug),
    title_ja = sqlc.arg(title_ja),
    title_romaji = sqlc.narg(title_romaji),
    title_id = sqlc.narg(title_id),
    cover_url = sqlc.narg(cover_url),
    year = sqlc.narg(year),
    album = sqlc.narg(album),
    description = sqlc.narg(description),
    lyricist = sqlc.narg(lyricist),
    composer = sqlc.narg(composer),
    media_links = sqlc.arg(media_links)::jsonb,
    status = sqlc.arg(status),
    published_at = sqlc.narg(published_at),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: UpdateSongLyrics :one
-- Hanya lyrics dan footnotes; status, slug, dan published_at tidak disentuh.
UPDATE songs
SET lyrics = sqlc.arg(lyrics)::jsonb,
    footnotes = sqlc.arg(footnotes)::jsonb,
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteDraftSong :execrows
-- Lagu published tidak ikut terhapus; baris relasi (artis, sumber, tag) ikut terhapus lewat ON DELETE CASCADE.
DELETE FROM songs
WHERE id = sqlc.arg(id) AND status <> 'published';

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
