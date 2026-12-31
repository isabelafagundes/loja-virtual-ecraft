-- +goose Up
CREATE TABLE estoque_movimentacao (
  id             BIGINT AUTO_INCREMENT PRIMARY KEY,
  sku            VARCHAR(40) COLLATE utf8mb4_0900_as_ci NOT NULL,
  em             DATETIME(6) NOT NULL,
  saldo_anterior INT NOT NULL,
  saldo_novo     INT NOT NULL,
  motivo         VARCHAR(255) NOT NULL,
  responsavel    VARCHAR(120) NOT NULL,
  KEY por_sku (sku, id),
  FOREIGN KEY (sku) REFERENCES estoque (sku)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE estoque_movimentacao;
