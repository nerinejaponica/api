-- name: ListPublishedPosts :many
-- Keyset: urutan published_at DESC, id DESC; ambil page_size (limit+1) baris setelah cursor.
SELECT id, slug, title, excerpt, cover_url, status, published_at
FROM posts
WHERE status = 'published'
  AND (
    sqlc.narg(cursor_published_at)::timestamptz IS NULL
    OR (published_at, id) < (sqlc.narg(cursor_published_at)::timestamptz, sqlc.narg(cursor_id)::bigint)
  )
ORDER BY published_at DESC, id DESC
LIMIT sqlc.arg(page_size);

-- name: GetPublishedPostBySlug :one
SELECT *
FROM posts
WHERE slug = sqlc.arg(slug) AND status = 'published';

-- name: ListAdminPosts :many
-- Keyset: urutan id DESC (terbaru dibuat dulu), semua status kecuali difilter; ambil page_size (limit+1) baris setelah cursor.
SELECT id, slug, title, excerpt, cover_url, status, published_at
FROM posts
WHERE (sqlc.narg(cursor_id)::bigint IS NULL OR id < sqlc.narg(cursor_id)::bigint)
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
ORDER BY id DESC
LIMIT sqlc.arg(page_size);

-- name: GetPostByID :one
SELECT *
FROM posts
WHERE id = sqlc.arg(id);

-- name: CreatePost :one
INSERT INTO posts (slug, title, excerpt, cover_url, body, status, published_at)
VALUES (
    sqlc.arg(slug), sqlc.arg(title), sqlc.narg(excerpt), sqlc.narg(cover_url),
    sqlc.arg(body), sqlc.arg(status), sqlc.narg(published_at)
)
RETURNING *;

-- name: UpdatePost :one
UPDATE posts
SET slug = sqlc.arg(slug),
    title = sqlc.arg(title),
    excerpt = sqlc.narg(excerpt),
    cover_url = sqlc.narg(cover_url),
    body = sqlc.arg(body),
    status = sqlc.arg(status),
    published_at = sqlc.narg(published_at),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteDraftPost :execrows
-- Hanya menghapus yang belum published; slug post published dipakai tautan publik.
DELETE FROM posts WHERE id = sqlc.arg(id) AND status <> 'published';
