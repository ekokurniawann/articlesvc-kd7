EXPLAIN (ANALYZE, BUFFERS)
SELECT
    id,
    author_id,
    title,
    created_at
FROM articles_kd7
WHERE author_id = '2328'
  AND created_at IS NOT NULL
ORDER BY created_at DESC NULLS LAST, id DESC
LIMIT 21;
