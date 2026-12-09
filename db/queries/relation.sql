-- name: AddSongArtist :exec
INSERT INTO song_artists (song_id, artist_id)
VALUES (sqlc.arg(song_id), sqlc.arg(artist_id))
ON CONFLICT DO NOTHING;

-- name: ListSongArtists :many
SELECT a.*
FROM artists a
JOIN song_artists sa ON sa.artist_id = a.id
WHERE sa.song_id = sqlc.arg(song_id)
ORDER BY a.name_ja;

-- name: AddSongSource :exec
INSERT INTO song_sources (song_id, source_id)
VALUES (sqlc.arg(song_id), sqlc.arg(source_id))
ON CONFLICT DO NOTHING;

-- name: ListSongSources :many
SELECT s.*
FROM sources s
JOIN song_sources ss ON ss.source_id = s.id
WHERE ss.song_id = sqlc.arg(song_id)
ORDER BY s.name_ja;

-- name: AddSongTag :exec
INSERT INTO content_tags (tag_id, song_id)
VALUES (sqlc.arg(tag_id), sqlc.arg(song_id))
ON CONFLICT DO NOTHING;

-- name: AddLiteratureTag :exec
INSERT INTO content_tags (tag_id, literature_id)
VALUES (sqlc.arg(tag_id), sqlc.arg(literature_id))
ON CONFLICT DO NOTHING;

-- name: ListSongTags :many
SELECT t.*
FROM tags t
JOIN content_tags ct ON ct.tag_id = t.id
WHERE ct.song_id = sqlc.arg(song_id)::bigint
ORDER BY t.name;

-- name: ListLiteratureTags :many
SELECT t.*
FROM tags t
JOIN content_tags ct ON ct.tag_id = t.id
WHERE ct.literature_id = sqlc.arg(literature_id)::bigint
ORDER BY t.name;

-- name: AddPostTag :exec
INSERT INTO content_tags (tag_id, post_id)
VALUES (sqlc.arg(tag_id), sqlc.arg(post_id))
ON CONFLICT DO NOTHING;

-- name: ListPostTags :many
SELECT t.*
FROM tags t
JOIN content_tags ct ON ct.tag_id = t.id
WHERE ct.post_id = sqlc.arg(post_id)::bigint
ORDER BY t.name;

-- name: ReplaceSongRelations :one
WITH removed_artists AS (
    DELETE FROM song_artists
    WHERE song_id = sqlc.arg(song_id)::bigint AND artist_id <> ALL(sqlc.arg(artist_ids)::bigint[])
), added_artists AS (
    INSERT INTO song_artists (song_id, artist_id)
    SELECT sqlc.arg(song_id)::bigint, unnest(sqlc.arg(artist_ids)::bigint[])
    ON CONFLICT DO NOTHING
), removed_sources AS (
    DELETE FROM song_sources
    WHERE song_id = sqlc.arg(song_id)::bigint AND source_id <> ALL(sqlc.arg(source_ids)::bigint[])
), added_sources AS (
    INSERT INTO song_sources (song_id, source_id)
    SELECT sqlc.arg(song_id)::bigint, unnest(sqlc.arg(source_ids)::bigint[])
    ON CONFLICT DO NOTHING
), removed_tags AS (
    DELETE FROM content_tags
    WHERE song_id = sqlc.arg(song_id)::bigint AND tag_id <> ALL(sqlc.arg(tag_ids)::bigint[])
), added_tags AS (
    INSERT INTO content_tags (tag_id, song_id)
    SELECT unnest(sqlc.arg(tag_ids)::bigint[]), sqlc.arg(song_id)::bigint
    ON CONFLICT DO NOTHING
)
SELECT id FROM songs WHERE id = sqlc.arg(song_id)::bigint;

-- name: ReplaceLiteratureTags :one
WITH removed_tags AS (
    DELETE FROM content_tags
    WHERE literature_id = sqlc.arg(literature_id)::bigint AND tag_id <> ALL(sqlc.arg(tag_ids)::bigint[])
), added_tags AS (
    INSERT INTO content_tags (tag_id, literature_id)
    SELECT unnest(sqlc.arg(tag_ids)::bigint[]), sqlc.arg(literature_id)::bigint
    ON CONFLICT DO NOTHING
)
SELECT id FROM literature WHERE id = sqlc.arg(literature_id)::bigint;

-- name: ReplacePostTags :one
WITH removed_tags AS (
    DELETE FROM content_tags
    WHERE post_id = sqlc.arg(post_id)::bigint AND tag_id <> ALL(sqlc.arg(tag_ids)::bigint[])
), added_tags AS (
    INSERT INTO content_tags (tag_id, post_id)
    SELECT unnest(sqlc.arg(tag_ids)::bigint[]), sqlc.arg(post_id)::bigint
    ON CONFLICT DO NOTHING
)
SELECT id FROM posts WHERE id = sqlc.arg(post_id)::bigint;
