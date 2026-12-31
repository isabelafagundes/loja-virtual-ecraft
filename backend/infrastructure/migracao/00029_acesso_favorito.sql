-- +goose Up
-- O endereço do produto que ela quis favoritar antes de entrar.
ALTER TABLE acesso ADD COLUMN favorito VARCHAR(150) NOT NULL DEFAULT '' AFTER volta;

-- +goose Down
ALTER TABLE acesso DROP COLUMN favorito;
