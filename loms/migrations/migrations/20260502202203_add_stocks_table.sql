-- +goose Up
-- +goose StatementBegin
CREATE TABLE loms.available_stocks
(
    sku    INTEGER PRIMARY KEY REFERENCES loms.products (sku) ON DELETE CASCADE,
    amount INTEGER NOT NULL CHECK (amount >= 0)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS loms.available_stocks;
-- +goose StatementEnd
