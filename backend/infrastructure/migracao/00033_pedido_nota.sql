-- +goose Up
ALTER TABLE pedido
  -- Número da etiqueta na transportadora.
  ADD COLUMN etiqueta VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL DEFAULT '',
  ADD COLUMN nota_numero VARCHAR(60) NOT NULL DEFAULT '',
  -- Nome do PDF na pasta das notas, que não é pública.
  ADD COLUMN nota_arquivo VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE pedido DROP COLUMN etiqueta, DROP COLUMN nota_numero, DROP COLUMN nota_arquivo;
