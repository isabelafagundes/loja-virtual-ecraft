-- +goose Up
-- Sem chave estrangeira para a variação: o carrinho sabe avisar que um produto saiu da loja.
CREATE TABLE cliente_carrinho (
  cliente     VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  posicao     INT NOT NULL,
  sku         VARCHAR(60) COLLATE utf8mb4_0900_as_ci NOT NULL,
  quantidade  INT NOT NULL,
  PRIMARY KEY (cliente, posicao),
  FOREIGN KEY (cliente) REFERENCES cliente (id) ON DELETE CASCADE,
  CHECK (quantidade > 0)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE cliente_carrinho;
