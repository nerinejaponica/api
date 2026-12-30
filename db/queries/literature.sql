-- name: ListPublishedLiterature :many
-- Keyset: urutan published_at DESC, id DESC; ambil page_size (limit+1) baris setelah cursor.
SELECT id, slug, title_ja, title_id, original_author, year, cover_url, status, published_at
FROM literature
WHERE status = 'published'
  AND (
    sqlc.narg(cursor_published_at)::timestamptz IS NULL
    OR (published_at, id) < (sqlc.narg(cursor_published_at)::timestamptz, sqlc.narg(cursor_id)::bigint)
  )
ORDER BY published_at DESC, id DESC
LIMIT sqlc.arg(page_size);

-- name: GetPublishedLiteratureBySlug :one
SELECT *
FROM literature
WHERE slug = sqlc.arg(slug) AND status = 'published';

-- name: ListAdminLiterature :many
-- Keyset: urutan id DESC (terbaru dibuat dulu), semua status kecuali difilter; ambil page_size (limit+1) baris setelah cursor.
SELECT id, slug, title_ja, title_id, original_author, year, cover_url, status, published_at
FROM literature
WHERE (sqlc.narg(cursor_id)::bigint IS NULL OR id < sqlc.narg(cursor_id)::bigint)
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
ORDER BY id DESC
LIMIT sqlc.arg(page_size);

-- name: GetLiteratureByID :one
SELECT *
FROM literature
WHERE id = sqlc.arg(id);

-- name: CreateLiterature :one
INSERT INTO literature (slug, title_ja, title_id, original_author, year, aozora_url, cover_url, body, footnotes, status, published_at)
VALUES (
    sqlc.arg(slug), sqlc.arg(title_ja), sqlc.narg(title_id), sqlc.narg(original_author), sqlc.narg(year),
    sqlc.narg(aozora_url), sqlc.narg(cover_url), sqlc.arg(body), sqlc.arg(footnotes), sqlc.arg(status), sqlc.narg(published_at)
)
RETURNING *;

-- name: UpdateLiterature :one
UPDATE literature
SET slug = sqlc.arg(slug),
    title_ja = sqlc.arg(title_ja),
    title_id = sqlc.narg(title_id),
    original_author = sqlc.narg(original_author),
    year = sqlc.narg(year),
    aozora_url = sqlc.narg(aozora_url),
    cover_url = sqlc.narg(cover_url),
    body = sqlc.arg(body),
    footnotes = sqlc.arg(footnotes),
    status = sqlc.arg(status),
    published_at = sqlc.narg(published_at),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteDraftLiterature :execrows
-- Sastra published tidak ikut terhapus; hanya draft (atau yang sudah dikembalikan ke draft) yang bisa dihapus.
DELETE FROM literature
WHERE id = sqlc.arg(id) AND status <> 'published';
