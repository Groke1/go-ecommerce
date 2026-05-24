-- name: DecrementAvailableStock :execrows
UPDATE loms.available_stocks
SET amount = amount - sqlc.arg(count)
WHERE sku = sqlc.arg(sku) AND amount >= sqlc.arg(count);

-- name: AddToAvailableStock :exec
INSERT INTO loms.available_stocks AS a (sku, amount)
VALUES (sqlc.arg(sku), sqlc.arg(count)) ON CONFLICT (sku) DO UPDATE
SET amount = a.amount + EXCLUDED.amount;

-- name: GetAvailableStockAmount :one
SELECT COALESCE(
               (SELECT amount
                FROM loms.available_stocks
                WHERE sku = sqlc.arg(sku)),
               0
       )::integer AS amount;

-- name: UpsertAvailableStock :exec
INSERT INTO loms.available_stocks (sku, amount)
VALUES (sqlc.arg(sku), sqlc.arg(count))
    ON CONFLICT (sku) DO UPDATE SET amount = EXCLUDED.amount;
