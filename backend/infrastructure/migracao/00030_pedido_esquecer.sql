-- +goose Up
-- A cliente excluiu a conta. Os dados pessoais saem assim que o pedido terminar.
ALTER TABLE pedido ADD COLUMN esquecer BOOLEAN NOT NULL DEFAULT FALSE, ADD KEY por_esquecer (esquecer, situacao);

-- +goose Down
ALTER TABLE pedido DROP KEY por_esquecer, DROP COLUMN esquecer;
