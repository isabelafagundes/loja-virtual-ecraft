-- +goose Up
CREATE TABLE estoque_reserva (
  sku        VARCHAR(40) COLLATE utf8mb4_0900_as_ci NOT NULL,
  pedido     VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  quantidade INT NOT NULL,
  vence_em   DATETIME(6) NOT NULL,
  PRIMARY KEY (sku, pedido),
  KEY por_vencimento (vence_em),
  FOREIGN KEY (sku) REFERENCES estoque (sku),
  CHECK (quantidade > 0)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE estoque_reserva;
