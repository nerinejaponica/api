-- name: ListSiteSettings :many
SELECT * FROM site_settings ORDER BY key;

-- name: UpsertSiteSettings :exec
INSERT INTO site_settings (key, value)
SELECT unnest(sqlc.arg(keys)::text[]), unnest(sqlc.arg(values)::text[])
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now();
