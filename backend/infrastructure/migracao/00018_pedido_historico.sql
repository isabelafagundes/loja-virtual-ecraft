-- +goose Up
CREATE TABLE pedido_historico (
  pedido       INT NOT NULL,
  posicao      INT NOT NULL,
  situacao     VARCHAR(30) COLLATE utf8mb4_0900_bin NOT NULL,
  em           DATETIME(6) NOT NULL,
  responsavel  VARCHAR(120) NOT NULL,
  observacao   VARCHAR(255) NOT NULL,
  PRIMARY KEY (pedido, posicao),
  FOREIGN KEY (pedido) REFERENCES pedido (numero) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE pedido_historico;
