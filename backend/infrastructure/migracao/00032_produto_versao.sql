-- +goose Up
-- Sobe a cada gravação. Quem salva em cima de uma versão antiga é avisado.
ALTER TABLE produto ADD COLUMN versao INT NOT NULL DEFAULT 1;

-- +goose Down
ALTER TABLE produto DROP COLUMN versao;
