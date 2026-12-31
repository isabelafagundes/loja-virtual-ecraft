-- +goose Up
CREATE TABLE pedido_pagamento (
  pedido          INT NOT NULL,
  -- Número dado por quem recebe o dinheiro.
  id              VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL,
  posicao         INT NOT NULL,
  forma           VARCHAR(20) COLLATE utf8mb4_0900_bin NOT NULL,
  situacao        VARCHAR(20) COLLATE utf8mb4_0900_bin NOT NULL,
  valor_centavos  BIGINT NOT NULL,
  criado_em       DATETIME(6) NOT NULL,
  PRIMARY KEY (pedido, id),
  FOREIGN KEY (pedido) REFERENCES pedido (numero) ON DELETE CASCADE,
  CHECK (valor_centavos > 0)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE pedido_pagamento;
