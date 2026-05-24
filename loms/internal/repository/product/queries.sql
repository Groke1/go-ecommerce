-- name: AddProduct :one
INSERT INTO loms.products (name, price)
VALUES (sqlc.arg(name), sqlc.arg(price))
RETURNING sku;

-- name: GetProduct :one
SELECT name, price FROM loms.products
WHERE sku = sqlc.arg(sku);