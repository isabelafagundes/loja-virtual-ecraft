-- +goose Up
-- Gravado antes de falar com quem devolve o dinheiro. O id é o mesmo em toda tentativa.
CREATE TABLE pedido_reembolso (
  pedido          INT NOT NULL,
  id              VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL,
  posicao         INT NOT NULL,
  pagamento       VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL,
  valor_centavos  BIGINT NOT NULL,
  motivo          VARCHAR(255) NOT NULL,
  responsavel     VARCHAR(120) NOT NULL,
  em              DATETIME(6) NOT NULL,
  voltam_pecas    BOOLEAN NOT NULL,
  situacao        VARCHAR(20) COLLATE utf8mb4_0900_bin NOT NULL,
  recusa          VARCHAR(255) NOT NULL,
  PRIMARY KEY (pedido, id),
  KEY por_situacao (situacao),
  FOREIGN KEY (pedido, pagamento) REFERENCES pedido_pagamento (pedido, id) ON DELETE CASCADE,
  CHECK (valor_centavos > 0)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE pedido_reembolso;
