-- name: AddItem :exec
INSERT INTO cart.items (user_id, sku, count)
VALUES (sqlc.arg(user_id), sqlc.arg(sku), sqlc.arg(count))
    ON CONFLICT (user_id, sku)
DO UPDATE SET count = cart.items.count + EXCLUDED.count;

-- name: DeleteItem :exec
DELETE FROM cart.items
WHERE user_id = sqlc.arg(user_id) AND sku = sqlc.arg(sku);

-- name: ClearCart :exec
DELETE FROM cart.items
WHERE user_id = sqlc.arg(user_id);

-- name: GetCart :many
SELECT sku, count
FROM cart.items
WHERE user_id = sqlc.arg(user_id);
