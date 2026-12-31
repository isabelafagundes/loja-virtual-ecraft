-- +goose Up
ALTER TABLE cliente ADD COLUMN telefone VARCHAR(11) NOT NULL DEFAULT '' AFTER nome;

-- +goose Down
ALTER TABLE cliente DROP COLUMN telefone;
