-- name: ListLatest :many
-- Gabungan song, literature, dan post yang published; urutan published_at DESC, lalu type, lalu id DESC.
-- kind: all, song, literature, atau post; bagian yang tidak cocok menghasilkan nol baris.
SELECT type, id, slug, title, summary, cover_url, published_at
FROM (
  SELECT 'song'::text AS type, id, slug, title_ja AS title, description AS summary, cover_url, published_at
  FROM songs
  WHERE status = 'published' AND sqlc.arg(kind)::text IN ('all', 'song')
  UNION ALL
  SELECT 'literature'::text, id, slug, title_ja, original_author, cover_url, published_at
  FROM literature
  WHERE status = 'published' AND sqlc.arg(kind)::text IN ('all', 'literature')
  UNION ALL
  SELECT 'post'::text, id, slug, title, excerpt, cover_url, published_at
  FROM posts
  WHERE status = 'published' AND sqlc.arg(kind)::text IN ('all', 'post')
) AS latest
ORDER BY published_at DESC, type, id DESC
LIMIT sqlc.arg(page_size);
